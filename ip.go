package main

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Cloudflare edge ranges (https://www.cloudflare.com/ips/). CF-Connecting-IP
// is only trusted when the connecting peer is in one of these, so direct-to-Fly
// hosts (ip4/ip6) can't have their answer spoofed by a forged header.
var cloudflarePrefixes = mustPrefixes(
	"173.245.48.0/20", "103.21.244.0/22", "103.22.200.0/22", "103.31.4.0/22",
	"141.101.64.0/18", "108.162.192.0/18", "190.93.240.0/20", "188.114.96.0/20",
	"197.234.240.0/22", "198.41.128.0/17", "162.158.0.0/15", "104.16.0.0/13",
	"104.24.0.0/14", "172.64.0.0/13", "131.0.72.0/22",
	"2400:cb00::/32", "2606:4700::/32", "2803:f800::/32", "2405:b500::/32",
	"2405:8100::/32", "2a06:98c0::/29", "2c0f:f248::/32",
)

func mustPrefixes(ss ...string) []netip.Prefix {
	out := make([]netip.Prefix, len(ss))
	for i, s := range ss {
		out[i] = netip.MustParsePrefix(s)
	}
	return out
}

func isCloudflare(addr netip.Addr) bool {
	for _, p := range cloudflarePrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}

func extractClientIP(r *http.Request) netip.Addr {
	// Priority: Fly-Client-IP (or CF-Connecting-IP if that peer is Cloudflare)
	// → X-Forwarded-For (first) → X-Real-IP → RemoteAddr
	if v := r.Header.Get("Fly-Client-IP"); v != "" {
		if addr, err := netip.ParseAddr(strings.TrimSpace(v)); err == nil {
			addr = addr.Unmap()
			if isCloudflare(addr) {
				if cf, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("CF-Connecting-IP"))); err == nil {
					return cf.Unmap()
				}
			}
			return addr
		}
	}

	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		first := strings.TrimSpace(strings.SplitN(v, ",", 2)[0])
		if addr, err := netip.ParseAddr(first); err == nil {
			return addr.Unmap()
		}
	}

	if v := r.Header.Get("X-Real-IP"); v != "" {
		if addr, err := netip.ParseAddr(strings.TrimSpace(v)); err == nil {
			return addr.Unmap()
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Unmap()
	}

	return netip.Addr{}
}
