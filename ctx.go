package main

import (
	"net"
	"strings"
)

// HTTP headers
const (
	HeaderXForwardedFor = "X-Forwarded-For"
)

// Config holds the application configuration for the Fiber app.
type Config struct {
	ProxyHeader        string
	EnableIPValidation bool
}

// Ctx represents the contextual data and methods for an incoming HTTP request.
type Ctx struct {
	config   *Config
	remoteIP string
	headers  map[string]string
}

// NewCtx creates a new Ctx with the given config, remote IP, and headers.
func NewCtx(config *Config, remoteIP string, headers map[string]string) *Ctx {
	return &Ctx{
		config:   config,
		remoteIP: remoteIP,
		headers:  headers,
	}
}

// IP returns the client's real IP address.
// When ProxyHeader is configured, it extracts the IP from the proxy header.
// When EnableIPValidation is enabled, it validates found IPs and skips malformed entries.
// Falls back to the direct connection's remote IP if no valid IP is found in the header.
func (c *Ctx) IP() string {
	if len(c.config.ProxyHeader) > 0 {
		return c.extractIPFromHeader(c.config.ProxyHeader)
	}

	return c.remoteIP
}

// Get returns the value of the request header with the given key.
func (c *Ctx) Get(key string) string {
	if c.headers == nil {
		return ""
	}
	return c.headers[key]
}

// extractIPFromHeader extracts the first valid client IP from the given proxy header.
// It trims leading/trailing whitespace and commas, skips empty segments, and validates IPs
// when EnableIPValidation is enabled. Falls back to remoteIP if no valid IP is found.
//
// The fix: the leading-trim loop now also removes commas (not just spaces),
// matching the behavior already present in extractIPsFromHeader. This prevents
// headers like ", 203.0.113.195" from returning empty/malformed results.
func (c *Ctx) extractIPFromHeader(header string) string {
	headerValue := c.Get(header)

	if c.config.EnableIPValidation {
		i := 0
		j := -1

	iploop:
		for {
			var v4, v6 bool

			// Manually split by comma without allocating a slice
			i, j = j+1, j+2

			if j > len(headerValue) {
				break
			}

			for j < len(headerValue) && headerValue[j] != ',' {
				if headerValue[j] == ':' {
					v6 = true
				} else if headerValue[j] == '.' {
					v4 = true
				}
				j++
			}

			// Trim leading spaces AND commas (the fix: commas were missing)
			for i < j && (headerValue[i] == ' ' || headerValue[i] == ',') {
				i++
			}

			s := strings.TrimRight(headerValue[i:j], " ")

			// Skip empty/whitespace-only segments (e.g., from ",," or "  ,")
			if s == "" {
				continue iploop
			}

			if (!v6 && !v4) || (v6 && !isIPv6(s)) || (v4 && !isIPv4(s)) {
				continue iploop
			}

			return s
		}

		return c.remoteIP
	}

	// When IP validation is disabled, return raw header value
	return c.Get(c.config.ProxyHeader)
}

// extractIPsFromHeader extracts all IPs from the given proxy header, validating them
// when EnableIPValidation is enabled. This function already correctly handles commas.
func (c *Ctx) extractIPsFromHeader(header string) []string {
	headerValue := c.Get(header)

	// Estimate capacity: roughly 1 IP per 8 chars
	const maxEstimatedCount = 8
	estimatedCount := len(headerValue) / maxEstimatedCount
	if estimatedCount > maxEstimatedCount {
		estimatedCount = maxEstimatedCount
	}

	ipsFound := make([]string, 0, estimatedCount)

	i := 0
	j := -1

iploop:
	for {
		var v4, v6 bool

		i, j = j+1, j+2

		if j > len(headerValue) {
			break
		}

		for j < len(headerValue) && headerValue[j] != ',' {
			if headerValue[j] == ':' {
				v6 = true
			} else if headerValue[j] == '.' {
				v4 = true
			}
			j++
		}

		// Trim leading spaces AND commas (already handled correctly here)
		for i < j && (headerValue[i] == ' ' || headerValue[i] == ',') {
			i++
		}

		s := strings.TrimRight(headerValue[i:j], " ")

		if c.config.EnableIPValidation {
			if (!v6 && !v4) || (v6 && !isIPv6(s)) || (v4 && !isIPv4(s)) {
				continue iploop
			}
		}

		ipsFound = append(ipsFound, s)
	}

	return ipsFound
}

// IPs returns all IP addresses from the X-Forwarded-For header.
func (c *Ctx) IPs() []string {
	return c.extractIPsFromHeader(HeaderXForwardedFor)
}

// isIPv4 checks if s is a valid IPv4 address.
func isIPv4(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil
}

// isIPv6 checks if s is a valid IPv6 address.
func isIPv6(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() == nil
}
