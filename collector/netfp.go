package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"syscall"

	"golang.org/x/sys/unix"
)

// ---- Listener that saves the SYN packet and tees the TLS ClientHello ----

type fpListener struct{ net.Listener }

func listenFP(addr string) (net.Listener, error) {
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var serr error
		c.Control(func(fd uintptr) { serr = unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_SAVE_SYN, 1) })
		return serr
	}}
	ln, err := lc.Listen(nil, "tcp4", addr)
	if err != nil {
		return nil, err
	}
	return &fpListener{ln}, nil
}

func (l *fpListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	tc := c.(*net.TCPConn)
	fc := &fpConn{TCPConn: tc, id: nextConnID()}
	fc.syn = readSavedSYN(tc)
	return fc, nil
}

type fpConn struct {
	*net.TCPConn
	id    uint64
	syn   SYNInfo
	mu    sync.Mutex
	hello []byte // raw bytes until we have the full ClientHello record
	ja4   string
	done  bool
}

func (c *fpConn) Read(b []byte) (int, error) {
	n, err := c.TCPConn.Read(b)
	c.mu.Lock()
	if !c.done && n > 0 {
		c.hello = append(c.hello, b[:n]...)
		if ja4, ok := parseJA4(c.hello); ok {
			c.ja4, c.done, c.hello = ja4, true, nil
		} else if len(c.hello) > 32<<10 {
			c.done, c.hello = true, nil
		}
	}
	c.mu.Unlock()
	return n, err
}

func (c *fpConn) JA4() string { c.mu.Lock(); defer c.mu.Unlock(); return c.ja4 }

// MinRTT returns the kernel's minimum observed RTT for this connection in microseconds.
func (c *fpConn) MinRTT() (minRTT, srtt uint32) {
	raw, err := c.TCPConn.SyscallConn()
	if err != nil {
		return
	}
	raw.Control(func(fd uintptr) {
		if ti, err := unix.GetsockoptTCPInfo(int(fd), unix.IPPROTO_TCP, unix.TCP_INFO); err == nil {
			minRTT, srtt = ti.Min_rtt, ti.Rtt
		}
	})
	return
}

var (
	connMu  sync.Mutex
	connSeq uint64
)

func nextConnID() uint64 { connMu.Lock(); defer connMu.Unlock(); connSeq++; return connSeq }

// ---- SYN fingerprint (p0f-style) from TCP_SAVED_SYN ----

type SYNInfo struct {
	TTL     int    `json:"ttl"`
	Win     int    `json:"win"`
	MSS     int    `json:"mss"`
	WScale  int    `json:"ws"`
	Opts    string `json:"opts"`
	OS      string `json:"os"` // coarse guess: windows / linux / apple / unknown
	HasData bool   `json:"-"`
}

func readSavedSYN(tc *net.TCPConn) (s SYNInfo) {
	raw, err := tc.SyscallConn()
	if err != nil {
		return
	}
	buf := make([]byte, 512)
	var n int
	raw.Control(func(fd uintptr) {
		// x/sys has no helper for TCP_SAVED_SYN; use the raw getsockopt.
		l := uint32(len(buf))
		_, _, e := unix.Syscall6(unix.SYS_GETSOCKOPT, fd, unix.IPPROTO_TCP, unix.TCP_SAVED_SYN,
			uintptrOf(buf), uintptrOfU32(&l), 0)
		if e == 0 {
			n = int(l)
		}
	})
	if n < 40 || buf[0]>>4 != 4 {
		return
	}
	ihl := int(buf[0]&0x0f) * 4
	s.TTL = int(buf[8])
	tcp := buf[ihl:n]
	if len(tcp) < 20 {
		return
	}
	s.Win = int(binary.BigEndian.Uint16(tcp[14:16]))
	off := int(tcp[12]>>4) * 4
	if off > len(tcp) {
		off = len(tcp)
	}
	var opts []string
	o := tcp[20:off]
	for i := 0; i < len(o); {
		switch o[i] {
		case 0:
			opts = append(opts, "E")
			i = len(o)
		case 1:
			opts = append(opts, "N")
			i++
		default:
			if i+1 >= len(o) || o[i+1] < 2 {
				i = len(o)
				break
			}
			l := int(o[i+1])
			switch o[i] {
			case 2:
				opts = append(opts, "M")
				if i+4 <= len(o) {
					s.MSS = int(binary.BigEndian.Uint16(o[i+2 : i+4]))
				}
			case 3:
				opts = append(opts, "W")
				if i+2 < len(o) {
					s.WScale = int(o[i+2])
				}
			case 4:
				opts = append(opts, "S")
			case 8:
				opts = append(opts, "T")
			default:
				opts = append(opts, fmt.Sprintf("?%d", o[i]))
			}
			i += l
		}
	}
	s.Opts = strings.Join(opts, ",")
	s.HasData = true
	s.OS = guessOS(s)
	return
}

func guessOS(s SYNInfo) string {
	switch {
	case s.TTL > 64 && s.TTL <= 128:
		return "windows"
	case s.TTL > 128:
		return "unknown"
	case strings.HasPrefix(s.Opts, "M,N,W,N,N,T,S,E"):
		return "apple"
	case strings.HasPrefix(s.Opts, "M,S,T,N,W"):
		return "linux"
	}
	return "unknown"
}

// ---- JA4 from the raw ClientHello bytes ----

func isGREASE(v uint16) bool { return v&0x0f0f == 0x0a0a && v>>8 == v&0xff }

// parseJA4 returns (ja4, true) once a complete ClientHello is present in b.
func parseJA4(b []byte) (string, bool) {
	// Reassemble handshake bytes from TLS records.
	var hs []byte
	for len(b) >= 5 {
		if b[0] != 22 {
			return "", len(hs) > 0 // not a handshake record; give up
		}
		l := int(binary.BigEndian.Uint16(b[3:5]))
		if len(b) < 5+l {
			break
		}
		hs = append(hs, b[5:5+l]...)
		b = b[5+l:]
		if len(hs) >= 4 && len(hs) >= 4+int(hs[1])<<16|int(hs[2])<<8|int(hs[3]) {
			break
		}
	}
	if len(hs) < 4 || hs[0] != 1 {
		return "", false
	}
	hl := int(hs[1])<<16 | int(hs[2])<<8 | int(hs[3])
	if len(hs) < 4+hl {
		return "", false
	}
	p := hs[4 : 4+hl]
	if len(p) < 35 {
		return "", true
	}
	legacyVer := binary.BigEndian.Uint16(p[0:2])
	p = p[34:]
	sid := int(p[0])
	if len(p) < 1+sid+2 {
		return "", true
	}
	p = p[1+sid:]
	cl := int(binary.BigEndian.Uint16(p[0:2]))
	if len(p) < 2+cl+1 {
		return "", true
	}
	var ciphers []string
	for i := 0; i+1 < cl; i += 2 {
		v := binary.BigEndian.Uint16(p[2+i:])
		if !isGREASE(v) {
			ciphers = append(ciphers, fmt.Sprintf("%04x", v))
		}
	}
	p = p[2+cl:]
	comp := int(p[0])
	if len(p) < 1+comp+2 {
		return "", true
	}
	p = p[1+comp:]
	el := int(binary.BigEndian.Uint16(p[0:2]))
	p = p[2:]
	if len(p) < el {
		return "", true
	}
	p = p[:el]
	var exts, sigs []string
	sni, alpn, ver := "i", "00", legacyVer
	for len(p) >= 4 {
		t := binary.BigEndian.Uint16(p[0:2])
		l := int(binary.BigEndian.Uint16(p[2:4]))
		if len(p) < 4+l {
			break
		}
		d := p[4 : 4+l]
		p = p[4+l:]
		if isGREASE(t) {
			continue
		}
		exts = append(exts, fmt.Sprintf("%04x", t))
		switch t {
		case 0x0000:
			sni = "d"
		case 0x0010:
			if len(d) >= 4 {
				n := int(d[2])
				if n > 0 && len(d) >= 3+n {
					a := d[3 : 3+n]
					alpn = string([]byte{a[0], a[len(a)-1]})
				}
			}
		case 0x002b:
			if len(d) >= 1 {
				var best uint16
				for i := 1; i+1 < len(d); i += 2 {
					v := binary.BigEndian.Uint16(d[i:])
					if !isGREASE(v) && v > best {
						best = v
					}
				}
				if best > 0 {
					ver = best
				}
			}
		case 0x000d:
			if len(d) >= 2 {
				for i := 2; i+1 < len(d); i += 2 {
					v := binary.BigEndian.Uint16(d[i:])
					if !isGREASE(v) {
						sigs = append(sigs, fmt.Sprintf("%04x", v))
					}
				}
			}
		}
	}
	verStr := map[uint16]string{0x0304: "13", 0x0303: "12", 0x0302: "11", 0x0301: "10"}[ver]
	if verStr == "" {
		verStr = "00"
	}
	a := fmt.Sprintf("t%s%s%02d%02d%s", verStr, sni, min(len(ciphers), 99), min(len(exts), 99), alpn)

	sorted := append([]string(nil), ciphers...)
	sort.Strings(sorted)
	bpart := "000000000000"
	if len(sorted) > 0 {
		bpart = hash12(strings.Join(sorted, ","))
	}
	var ce []string
	for _, e := range exts {
		if e != "0000" && e != "0010" {
			ce = append(ce, e)
		}
	}
	sort.Strings(ce)
	cin := strings.Join(ce, ",")
	if len(sigs) > 0 {
		cin += "_" + strings.Join(sigs, ",")
	}
	cpart := "000000000000"
	if len(ce) > 0 {
		cpart = hash12(cin)
	}
	return a + "_" + bpart + "_" + cpart, true
}

func hash12(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:])[:12] }
