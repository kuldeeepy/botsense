//go:build !linux

package main

import "net"

// Non-Linux builds (local dev, tests) have no SYN or TCP_INFO access: sessions simply carry no network
// fingerprint, and the plain listener is used. Production runs on Linux.

func listenFP(addr string) (net.Listener, error) { return net.Listen("tcp4", addr) }

func (c *fpConn) MinRTT() (minRTT, srtt uint32) { return 0, 0 }
