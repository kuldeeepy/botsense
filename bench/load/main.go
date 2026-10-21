// Load generator: every request opens a fresh TLS connection to the collector (its most expensive path).
package main

import (
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

func main() {
	url := flag.String("url", "https://bot.130-210-17-63.sslip.io:8443/fp", "target")
	conc := flag.Int("c", 10, "concurrent clients")
	dur := flag.Duration("d", 20*time.Second, "duration")
	ka := flag.Bool("keepalive", false, "reuse connections (how browsers send the rest of a page view)")
	flag.Parse()
	var mu sync.Mutex
	var lat []time.Duration
	codes := map[int]int{}
	errs := 0
	end := time.Now().Add(*dur)
	var wg sync.WaitGroup
	for i := 0; i < *conc; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			shared := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{}}}
			for time.Now().Before(end) {
				c := shared
				if !*ka {
					c = &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, TLSClientConfig: &tls.Config{}}}
				}
				t := time.Now()
				r, err := c.Get(*url)
				d := time.Since(t)
				mu.Lock()
				if err != nil {
					errs++
				} else {
					codes[r.StatusCode]++
					io.Copy(io.Discard, r.Body)
					r.Body.Close()
					lat = append(lat, d)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	p := func(q float64) time.Duration {
		if len(lat) == 0 {
			return 0
		}
		return lat[int(q*float64(len(lat)-1))]
	}
	fmt.Printf("c=%d  %.0f req/s  p50=%v p95=%v p99=%v  codes=%v errors=%d\n", *conc, float64(len(lat))/dur.Seconds(), p(.5).Round(time.Millisecond), p(.95).Round(time.Millisecond), p(.99).Round(time.Millisecond), codes, errs)
}
