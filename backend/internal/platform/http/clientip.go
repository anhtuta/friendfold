package httpx

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

type clientIPKey struct{}

// TrustProxies resolves the visitor's IP from X-Forwarded-For when the direct
// peer is one of the trusted proxies. From anyone else the header is ignored,
// because any client can send it. An empty list trusts nobody.
func TrustProxies(trusted []netip.Prefix) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if len(trusted) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip, ok := forwardedIP(r, trusted); ok {
				r = r.WithContext(context.WithValue(r.Context(), clientIPKey{}, ip))
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClientIP returns the visitor's IP: the one TrustProxies resolved, otherwise
// the direct peer.
func ClientIP(r *http.Request) string {
	if ip, ok := r.Context().Value(clientIPKey{}).(string); ok {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}

// forwardedIP walks X-Forwarded-For from the right. Each proxy appends the peer
// it saw, so the first address that is not a trusted proxy is the visitor, and
// everything to its left is whatever the visitor claimed.
func forwardedIP(r *http.Request, trusted []netip.Prefix) (string, bool) {
	ip, ok := parseIP(r.RemoteAddr)
	if !ok || !isTrusted(ip, trusted) {
		return "", false
	}
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(hops) - 1; i >= 0; i-- {
		hop, ok := parseIP(hops[i])
		if !ok {
			break // keep the last address a trusted proxy vouched for
		}
		ip = hop
		if !isTrusted(ip, trusted) {
			break
		}
	}
	return ip.String(), true
}

func isTrusted(ip netip.Addr, trusted []netip.Prefix) bool {
	for _, p := range trusted {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

// parseIP accepts an address with or without a port.
func parseIP(raw string) (netip.Addr, bool) {
	raw = strings.TrimSpace(raw)
	ip, err := netip.ParseAddr(raw)
	if err != nil {
		ap, err := netip.ParseAddrPort(raw)
		if err != nil {
			return netip.Addr{}, false
		}
		ip = ap.Addr()
	}
	return ip.Unmap().WithZone(""), true
}
