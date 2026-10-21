package main

import (
	"bufio"
	"encoding/binary"
	"log"
	"net"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

// Public lists of privacy networks. Visitors on them look proxied by design, so the network check
// must not count against them on its own.
const (
	privateRelayURL = "https://mask-api.icloud.com/egress-ip-ranges.csv"
	torExitURL      = "https://check.torproject.org/torbulkexitlist"
)

type ipRanges struct {
	mu     sync.RWMutex
	ranges [][2]uint32 // sorted, inclusive
}

var (
	relayIPs = &ipRanges{}
	torIPs   = &ipRanges{}
)

func (r *ipRanges) has(ip string) bool {
	p := net.ParseIP(ip).To4()
	if p == nil {
		return false
	}
	v := binary.BigEndian.Uint32(p)
	r.mu.RLock()
	defer r.mu.RUnlock()
	i := sort.Search(len(r.ranges), func(i int) bool { return r.ranges[i][1] >= v })
	return i < len(r.ranges) && r.ranges[i][0] <= v
}

func (r *ipRanges) load(url string) {
	c := &http.Client{Timeout: 60 * time.Second}
	resp, err := c.Get(url)
	if err != nil {
		log.Printf("list %s: %v", url, err)
		return
	}
	defer resp.Body.Close()
	var out [][2]uint32
	sc := bufio.NewScanner(resp.Body)
	for sc.Scan() {
		f := strings.TrimSpace(strings.Split(sc.Text(), ",")[0])
		if !strings.Contains(f, "/") {
			f += "/32"
		}
		_, n, err := net.ParseCIDR(f)
		if err != nil || n.IP.To4() == nil {
			continue
		}
		lo := binary.BigEndian.Uint32(n.IP.To4())
		ones, _ := n.Mask.Size()
		out = append(out, [2]uint32{lo, lo | (1<<(32-ones) - 1)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i][0] < out[j][0] })
	r.mu.Lock()
	r.ranges = out
	r.mu.Unlock()
	log.Printf("list %s: %d ranges", url, len(out))
}

func refreshLists() {
	for {
		relayIPs.load(privateRelayURL)
		torIPs.load(torExitURL)
		time.Sleep(24 * time.Hour)
	}
}
