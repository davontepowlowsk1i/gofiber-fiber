package main

import (
	"testing"
)

func Test_Ctx_IP_Malformed_XForwardedFor(t *testing.T) {
	tests := []struct {
		name       string
		headerVal  string
		remoteIP   string
		expected   string
	}{
		{
			name:      "leading comma and space before IP",
			headerVal: ", 203.0.113.195",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "empty middle entry between commas",
			headerVal: "203.0.113.195, , 70.41.3.18",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "leading spaces, comma, spaces before IP",
			headerVal: "  ,  203.0.113.195  , 70.41.3.18",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "consecutive commas (all empty)",
			headerVal: ",,",
			remoteIP:  "10.0.0.1",
			expected:  "10.0.0.1", // should fall back to remote IP
		},
		{
			name:      "normal case - no malformed entries",
			headerVal: "203.0.113.195, 70.41.3.18",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "single IP with trailing comma and space",
			headerVal: "203.0.113.195, ",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "whitespace-only header",
			headerVal: "   ",
			remoteIP:  "192.168.1.1",
			expected:  "192.168.1.1", // should fall back to remote IP
		},
		{
			name:      "empty header",
			headerVal: "",
			remoteIP:  "10.0.0.1",
			expected:  "10.0.0.1", // should fall back to remote IP
		},
		{
			name:      "consecutive commas without spaces",
			headerVal: "203.0.113.195,,70.41.3.18",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "spaces and commas mixed",
			headerVal: " ,  203.0.113.195 , ",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{
				ProxyHeader:        HeaderXForwardedFor,
				EnableIPValidation: true,
			}
			headers := map[string]string{
				HeaderXForwardedFor: tt.headerVal,
			}
			c := NewCtx(config, tt.remoteIP, headers)

			got := c.IP()
			if got != tt.expected {
				t.Errorf("Ctx.IP() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func Test_Ctx_IP_NoProxyHeader(t *testing.T) {
	config := &Config{
		ProxyHeader:        "",
		EnableIPValidation: true,
	}
	headers := map[string]string{
		HeaderXForwardedFor: "203.0.113.195, 70.41.3.18",
	}
	c := NewCtx(config, "10.0.0.1", headers)

	got := c.IP()
	expected := "10.0.0.1"
	if got != expected {
		t.Errorf("Ctx.IP() = %q, want %q (should return remote IP when no proxy header configured)", got, expected)
	}
}

func Test_Ctx_IP_ValidationDisabled(t *testing.T) {
	config := &Config{
		ProxyHeader:        HeaderXForwardedFor,
		EnableIPValidation: false,
	}
	headers := map[string]string{
		HeaderXForwardedFor: ", 203.0.113.195, 70.41.3.18",
	}
	c := NewCtx(config, "127.0.0.1", headers)

	got := c.IP()
	expected := ", 203.0.113.195, 70.41.3.18"
	if got != expected {
		t.Errorf("Ctx.IP() = %q, want %q (raw header value when validation disabled)", got, expected)
	}
}

func Test_Ctx_IP_InvalidIPsInHeader(t *testing.T) {
	tests := []struct {
		name      string
		headerVal string
		remoteIP  string
		expected  string
	}{
		{
			name:      "invalid IP skipped, valid IP returned",
			headerVal: "not-an-ip, 203.0.113.195",
			remoteIP:  "127.0.0.1",
			expected:  "203.0.113.195",
		},
		{
			name:      "all invalid IPs fall back",
			headerVal: "not-an-ip, also-invalid",
			remoteIP:  "10.0.0.1",
			expected:  "10.0.0.1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{
				ProxyHeader:        HeaderXForwardedFor,
				EnableIPValidation: true,
			}
			headers := map[string]string{
				HeaderXForwardedFor: tt.headerVal,
			}
			c := NewCtx(config, tt.remoteIP, headers)

			got := c.IP()
			if got != tt.expected {
				t.Errorf("Ctx.IP() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func Test_Ctx_IPs(t *testing.T) {
	config := &Config{
		ProxyHeader:        HeaderXForwardedFor,
		EnableIPValidation: true,
	}
	headers := map[string]string{
		HeaderXForwardedFor: ", 203.0.113.195, , 70.41.3.18,  ",
	}
	c := NewCtx(config, "127.0.0.1", headers)

	got := c.IPs()
	expected := []string{"203.0.113.195", "70.41.3.18"}

	if len(got) != len(expected) {
		t.Errorf("Ctx.IPs() length = %d, want %d; got %v", len(got), len(expected), got)
	}

	for i := range expected {
		if i >= len(got) {
			t.Errorf("Ctx.IPs()[%d] missing, want %q", i, expected[i])
			continue
		}
		if got[i] != expected[i] {
			t.Errorf("Ctx.IPs()[%d] = %q, want %q", i, got[i], expected[i])
		}
	}
}

func Test_Ctx_IP_LeadingTrailingSpaces(t *testing.T) {
	config := &Config{
		ProxyHeader:        HeaderXForwardedFor,
		EnableIPValidation: true,
	}
	headers := map[string]string{
		HeaderXForwardedFor: "  203.0.113.195  ",
	}
	c := NewCtx(config, "127.0.0.1", headers)

	got := c.IP()
	expected := "203.0.113.195"
	if got != expected {
		t.Errorf("Ctx.IP() = %q, want %q (leading/trailing spaces should be trimmed)", got, expected)
	}
}
