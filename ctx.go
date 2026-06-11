// Package fiber is a minimal HTTP context implementation focused on the
// Ctx.IP() helper. It intentionally uses only the Go standard library so
// the bounty fix can be exercised without external dependencies.
package main

import (
	"net"
	"net/http"
	"strings"
)

// HeaderXForwardedFor is the canonical header name for the proxy chain.
const HeaderXForwardedFor = "X-Forwarded-For"

// Config holds App-level configuration. Only the field needed by Ctx.IP()
// is implemented here.
type Config struct {
	// ProxyHeader, when set, instructs Ctx.IP() to read the client IP
	// from this header instead of the direct connection's remote IP.
	ProxyHeader string
}

// App is the top-level application object. It exposes the active Config
// so a Ctx can consult it when resolving the client IP.
type App struct {
	config Config
}

// New constructs a new App with default configuration.
func New(cfg ...Config) *App {
	app := &App{}
	if len(cfg) > 0 {
		app.config = cfg[0]
	}
	return app
}

// Config returns a pointer to the App's configuration so callers can read
// fields such as ProxyHeader.
func (app *App) Config() *Config {
	return &app.config
}

// RequestCtx is the minimal subset of the request context that Ctx.IP()
// needs: access to headers and the remote address of the direct peer.
type RequestCtx struct {
	header     http.Header
	remoteAddr string
}

// RemoteIP returns the parsed IP of the direct connection peer. If the
// remote address cannot be parsed, it returns a zero-value net.IP, which
// stringifies to "<nil>" — matching the fiber/fasthttp contract that the
// caller is responsible for handling unusual transports.
func (r *RequestCtx) RemoteIP() net.IP {
	if r == nil {
		return nil
	}
	host, _, err := net.SplitHostPort(r.remoteAddr)
	if err != nil {
		// fall back to the raw address — covers the case where the
		// transport stored just an IP without a port.
		host = r.remoteAddr
	}
	return net.ParseIP(host)
}

// Header returns the value of the named header, or the empty string if
// the header is not present.
func (r *RequestCtx) Header(key string) string {
	if r == nil || r.header == nil {
		return ""
	}
	return r.header.Get(key)
}

// Ctx is the per-request context handed to handlers.
type Ctx struct {
	app *App
	ctx *RequestCtx
}

// NewCtx constructs a Ctx bound to the given App and RequestCtx. It is
// exported so tests can build a Ctx without spinning up a real server.
func NewCtx(app *App, rc *RequestCtx) *Ctx {
	return &Ctx{app: app, ctx: rc}
}

// App returns the App this Ctx belongs to.
func (c *Ctx) App() *App {
	return c.app
}

// Context returns the underlying RequestCtx.
func (c *Ctx) Context() *RequestCtx {
	return c.ctx
}

// Get returns the value of the named request header.
func (c *Ctx) Get(key string) string {
	return c.ctx.Header(key)
}

// IP returns the client IP address. When the App's ProxyHeader is set,
// IP parses that header (typically X-Forwarded-For), skipping empty,
// whitespace-only, or otherwise malformed entries, and returns the first
// valid IP. If every entry is empty or invalid, IP falls back to the
// direct connection's remote IP.
//
// The header is parsed left-to-right because fiber treats the first
// entry as the original client when ProxyHeader is configured.
func (c *Ctx) IP() string {
	if c == nil || c.ctx == nil {
		return ""
	}

	if c.app != nil && c.app.config.ProxyHeader != "" {
		if ip := extractIP(c.ctx.Header(c.app.config.ProxyHeader)); ip != "" {
			return ip
		}
	}

	return c.ctx.RemoteIP().String()
}

// extractIP walks the comma-separated header value, trims whitespace
// around each segment, skips empty segments, and returns the first
// segment that parses as a valid IP address. It returns "" when no valid
// IP is found so the caller can decide on a fallback.
func extractIP(header string) string {
	if header == "" {
		return ""
	}

	// Manual byte-level scan so consecutive commas, leading commas, and
	// trailing commas all collapse to empty segments that are skipped
	// without an extra allocation per segment.
	start := 0
	for i := 0; i <= len(header); i++ {
		if i < len(header) && header[i] != ',' {
			continue
		}

		segment := strings.TrimSpace(header[start:i])
		start = i + 1

		if segment == "" {
			continue
		}
		if net.ParseIP(segment) != nil {
			return segment
		}
	}

	return ""
}
