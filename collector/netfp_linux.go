//go:build linux

package main

import (
	"net"
	"syscall"

	"golang.org/x/sys/unix"
)

// ---- Listener that saves the SYN packet and tees the TLS ClientHello (Linux only: TCP_SAVE_SYN, TCP_INFO) ----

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

func readSavedSYN(tc *net.TCPConn) SYNInfo {
	raw, err := tc.SyscallConn()
	if err != nil {
		return SYNInfo{}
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
	return parseSYN(buf, n)
}
