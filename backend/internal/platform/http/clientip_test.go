package httpx

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestClientIPSplitsHostPort(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.9:54321"
	if got := ClientIP(req); got != "203.0.113.9" {
		t.Fatalf("ClientIP = %q", got)
	}
}

func TestTrustProxies(t *testing.T) {
	t.Parallel()
	private := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("fd00::/8")}
	tests := map[string]struct {
		trusted []netip.Prefix
		peer    string
		xff     []string
		want    string
	}{
		"nothing configured ignores header": {nil, "10.0.0.5:1000", []string{"203.0.113.9"}, "10.0.0.5"},
		"untrusted peer ignores header":     {private, "198.51.100.7:1000", []string{"203.0.113.9"}, "198.51.100.7"},
		"trusted peer uses header":          {private, "10.0.0.5:1000", []string{"203.0.113.9"}, "203.0.113.9"},
		"skips trusted hops":                {private, "10.0.0.5:1000", []string{"203.0.113.9, 10.0.0.6"}, "203.0.113.9"},
		"ignores what the visitor claimed":  {private, "10.0.0.5:1000", []string{"1.2.3.4, 10.0.0.9, 203.0.113.9, 10.0.0.6"}, "203.0.113.9"},
		"repeated headers are one list":     {private, "10.0.0.5:1000", []string{"1.2.3.4", "203.0.113.9"}, "203.0.113.9"},
		"no header":                         {private, "10.0.0.5:1000", nil, "10.0.0.5"},
		"garbage from a trusted peer":       {private, "10.0.0.5:1000", []string{"not-an-ip"}, "10.0.0.5"},
		"garbage behind a trusted hop":      {private, "10.0.0.5:1000", []string{"203.0.113.9, junk, 10.0.0.6"}, "10.0.0.6"},
		"all hops trusted":                  {private, "10.0.0.5:1000", []string{"10.0.0.7, 10.0.0.6"}, "10.0.0.7"},
		"ipv6":                              {private, "[fd00::5]:1000", []string{"2001:db8::9"}, "2001:db8::9"},
		"ipv4 written as ipv6":              {private, "[::ffff:10.0.0.5]:1000", []string{"::ffff:203.0.113.9"}, "203.0.113.9"},
		"hop with a port":                   {private, "10.0.0.5:1000", []string{"203.0.113.9:4711"}, "203.0.113.9"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.peer
			for _, v := range tc.xff {
				req.Header.Add("X-Forwarded-For", v)
			}
			var got string
			h := TrustProxies(tc.trusted)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = ClientIP(r) }))
			h.ServeHTTP(httptest.NewRecorder(), req)
			if got != tc.want {
				t.Fatalf("ClientIP = %q, want %q", got, tc.want)
			}
		})
	}
}
