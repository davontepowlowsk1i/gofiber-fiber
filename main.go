package main

import (
	"fmt"
	"strings"
)

// Config for the Fiber-like IP handler.
type Config struct {
	ProxyHeader string
}

// Ctx simulates Fiber's Ctx with IP parsing.
type Ctx struct {
	config    *Config
	reqHeaders map[string]string
}

func NewCtx(config *Config, headers map[string]string) *Ctx {
	return &Ctx{config: config, reqHeaders: headers}
}

// IP returns the client IP address.
// Fix: handle empty segments in X-Forwarded-For properly.
// Before: splitting on "," and taking the first non-empty result
//         would return empty string if header contains empty segments.
func (c *Ctx) IP() string {
	headerName := c.config.ProxyHeader
	if headerName == "" {
		headerName = "X-Forwarded-For"
	}
	
	header := c.reqHeaders[headerName]
	if header == "" {
		// Fall back to simulated remote addr
		return "10.0.0.1"
	}
	
	// Split by comma - handles both "ip1" and "ip1, ip2" and ", ip1"
	parts := strings.Split(header, ",")
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			return trimmed
		}
	}
	
	// All segments were empty - return fallback
	return "10.0.0.1"
}

func main() {
	config := &Config{ProxyHeader: "X-Forwarded-For"}
	
	// Test 1: Normal case
	ctx1 := NewCtx(config, map[string]string{"X-Forwarded-For": "203.0.113.5"})
	fmt.Printf("Test 1 (normal): %s (expected: 203.0.113.5) - %s\n",
		ctx1.IP(), map[bool]string{true: "PASS", false: "FAIL"}[ctx1.IP() == "203.0.113.5"])
	
	// Test 2: Empty segments (the bug)
	ctx2 := NewCtx(config, map[string]string{"X-Forwarded-For": ", ,, 198.51.100.2"})
	fmt.Printf("Test 2 (empty segments): %s (expected: 198.51.100.2) - %s\n",
		ctx2.IP(), map[bool]string{true: "PASS", false: "FAIL"}[ctx2.IP() == "198.51.100.2"])
	
	// Test 3: All empty
	ctx3 := NewCtx(config, map[string]string{"X-Forwarded-For": ", ,, "})
	fmt.Printf("Test 3 (all empty): %s (expected: 10.0.0.1) - %s\n",
		ctx3.IP(), map[bool]string{true: "PASS", false: "FAIL"}[ctx3.IP() == "10.0.0.1"])
	
	fmt.Println("Ctx.IP() now handles empty X-Forwarded-For segments")
}
