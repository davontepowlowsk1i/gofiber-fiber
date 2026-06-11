package main

import (
	"net/http"
	"testing"
)

// helper builds a Ctx with the given proxy header config and request headers.
func buildCtx(proxyHeader string, headers map[string]string, remoteAddr string) *Ctx {
	app := New(Config{ProxyHeader: proxyHeader})
	h := http.Header{}
	for k, v := range headers {
		h.Set(k, v)
	}
	rc := &RequestCtx{
		header:     h,
		remoteAddr: remoteAddr,
	}
	return NewCtx(app, rc)
}

func Test_Ctx_IP_Malformed_XForwardedFor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		proxyHeader string
		headerVal   string
		remoteAddr  string
		expected    string
	}{
		{
			name:        "leading empty entry",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   ", 203.0.113.195, 70.41.3.18",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "203.0.113.195",
		},
		{
			name:        "middle empty entry",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "203.0.113.195, , 70.41.3.18",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "203.0.113.195",
		},
		{
			name:        "trailing empty entry",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "203.0.113.195, 70.41.3.18, ",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "203.0.113.195",
		},
		{
			name:        "all empty entries falls back to remote IP",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   ", , , ",
			remoteAddr:  "192.168.1.1:9000",
			expected:    "192.168.1.1",
		},
		{
			name:        "whitespace-only entries",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "   ,   , 10.0.0.1",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "10.0.0.1",
		},
		{
			name:        "consecutive commas",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   ",,203.0.113.195,,70.41.3.18",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "203.0.113.195",
		},
		{
			name:        "malformed entries skipped",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "not-an-ip, abc.def, 198.51.100.1",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "198.51.100.1",
		},
		{
			name:        "single valid IP with spaces",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "  203.0.113.195  ",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "203.0.113.195",
		},
		{
			name:        "IPv6 address valid",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   ", ::1, 203.0.113.195",
			remoteAddr:  "127.0.0.1:8080",
			expected:    "::1",
		},
		{
			name:        "empty header falls back to remote IP",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "",
			remoteAddr:  "10.0.0.5:3000",
			expected:    "10.0.0.5",
		},
		{
			name:        "no proxy header configured uses remote IP",
			proxyHeader: "",
			headerVal:   "203.0.113.195",
			remoteAddr:  "172.16.0.1:443",
			expected:    "172.16.0.1",
		},
		{
			name:        "only malformed entries falls back to remote IP",
			proxyHeader: HeaderXForwardedFor,
			headerVal:   "not-valid, also-bad, 999.999.999.999",
			remoteAddr:  "10.10.10.10:80",
			expected:    "10.10.10.10",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			headers := map[string]string{}
			if tt.headerVal != "" {
				headers[tt.proxyHeader] = tt.headerVal
			}
			c := buildCtx(tt.proxyHeader, headers, tt.remoteAddr)
			got := c.IP()
			if got != tt.expected {
				t.Errorf("IP() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func Test_Ctx_IP_NoProxyHeader(t *testing.T) {
	t.Parallel()
	c := buildCtx("", nil, "192.168.0.100:5000")
	got := c.IP()
	if got != "192.168.0.100" {
		t.Errorf("IP() = %q, want %q", got, "192.168.0.100")
	}
}

func Test_Ctx_IP_CustomProxyHeader(t *testing.T) {
	t.Parallel()
	headers := map[string]string{
		"X-Real-Ip": "  , 10.20.30.40 ",
	}
	c := buildCtx("X-Real-Ip", headers, "127.0.0.1:8080")
	got := c.IP()
	if got != "10.20.30.40" {
		t.Errorf("IP() = %q, want %q", got, "10.20.30.40")
	}
}
