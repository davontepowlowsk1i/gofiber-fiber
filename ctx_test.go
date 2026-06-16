package fiber

import (
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2/utils"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttputil"
)

// TestCtxIPProxyHeader tests that Ctx.IP() correctly handles various
// X-Forwarded-For (or other ProxyHeader) formats including empty and
// malformed entries.
func Test_Ctx_IP_ProxyHeader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		headerValue string
		expectedIP  string
	}{
		{
			name:        "single valid IP",
			headerValue: "203.0.113.195",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "multiple valid IPs",
			headerValue: "203.0.113.195, 70.41.3.18, 150.172.238.178",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "leading empty segment",
			headerValue: ", 203.0.113.195, 70.41.3.18",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "middle empty segment",
			headerValue: "203.0.113.195, , 70.41.3.18",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "trailing empty segment",
			headerValue: "203.0.113.195, 70.41.3.18, ",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "whitespace-only entries",
			headerValue: "   , 203.0.113.195,   ,70.41.3.18",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "all empty segments",
			headerValue: " ,  ,   ",
			expectedIP:  "0.0.0.0", // falls back to remote address
		},
		{
			name:        "IPv6 address",
			headerValue: "2001:db8::1, 203.0.113.195",
			expectedIP:  "2001:db8::1",
		},
		{
			name:        "IP with port",
			headerValue: "203.0.113.195:8080, 70.41.3.18",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "invalid then valid IP",
			headerValue: "not-an-ip, 203.0.113.195",
			expectedIP:  "203.0.113.195",
		},
		{
			name:        "only invalid IPs",
			headerValue: "not-an-ip, also-not-an-ip",
			expectedIP:  "0.0.0.0", // falls back to remote address
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			app := New(Config{
				ProxyHeader:       HeaderXForwardedFor,
				TrustedProxies:    []string{"0.0.0.0/0"},
				EnableTrustedProxyCheck: true,
			})

			var gotIP string
			app.Get("/", func(c *Ctx) error {
				gotIP = c.IP()
				return nil
			})

			req := httptest.NewRequest(MethodGet, "/", nil)
			req.Header.Set(HeaderXForwardedFor, tt.headerValue)
			resp, err := app.Test(req)
			require.NoError(t, err)
			require.Equal(t, 200, resp.StatusCode)

			if tt.expectedIP == "0.0.0.0" {
				// Falls back to remote address, just check it's not empty and is a valid IP
				require.NotEmpty(t, gotIP)
				require.NotNil(t, net.ParseIP(gotIP))
			} else {
				require.Equal(t, tt.expectedIP, gotIP)
			}
		})
	}
}

// Test_Ctx_IP_NoProxyHeader tests that when no ProxyHeader is configured,
// Ctx.IP() returns the remote address directly.
func Test_Ctx_IP_NoProxyHeader(t *testing.T) {
	t.Parallel()
	app := New()

	app.Get("/", func(c *Ctx) error {
		ip := c.IP()
		require.NotEmpty(t, ip)
		require.NotNil(t, net.ParseIP(ip))
		return nil
	})

	req := httptest.NewRequest(MethodGet, "/", nil)
	req.Header.Set(HeaderXForwardedFor, "203.0.113.195")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
}

// Test_Ctx_IP_EmptyProxyHeader tests that when the configured proxy header
// is present but empty, Ctx.IP() falls back to the remote address.
func Test_Ctx_IP_EmptyProxyHeader(t *testing.T) {
	t.Parallel()
	app := New(Config{
		ProxyHeader:             HeaderXForwardedFor,
		TrustedProxies:          []string{"0.0.0.0/0"},
		EnableTrustedProxyCheck: true,
	})

	app.Get("/", func(c *Ctx) error {
		ip := c.IP()
		require.NotEmpty(t, ip)
		require.NotNil(t, net.ParseIP(ip))
		return nil
	})

	req := httptest.NewRequest(MethodGet, "/", nil)
	req.Header.Set(HeaderXForwardedFor, "")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
}

// Benchmark_Ctx_IP_ProxyHeader benchmarks the IP extraction with various header formats.
func Benchmark_Ctx_IP_ProxyHeader(b *testing.B) {
	app := New(Config{
		ProxyHeader:             HeaderXForwardedFor,
		TrustedProxies:          []string{"0.0.0.0/0"},
		EnableTrustedProxyCheck: true,
	})

	c := app.AcquireCtx(&fasthttp.RequestCtx{})
	defer app.ReleaseCtx(c)

	headers := []string{
		"203.0.113.195",
		", 203.0.113.195, 70.41.3.18",
		"203.0.113.195, , 70.41.3.18",
		"   , 203.0.113.195,   ,70.41.3.18",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Request().Header.Set(HeaderXForwardedFor, headers[i%len(headers)])
		_ = c.IP()
	}
}
