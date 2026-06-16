package fiber

import (
	"crypto/tls"
	"encoding/xml"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2/utils"
	"github.com/valyala/bytebufferpool"
	"github.com/valyala/fasthttp"
)

// Ctx represents the Context which hold the HTTP request and response.
// It has methods for the request query string, parameters, body, HTTP headers and so on.
type Ctx struct {
	app          *App            // Reference to *App
	route        *Route          // Reference to *Route
	indexRoute   int             // Index of the current route
	indexHandler int             // Index of the current handler
	method       string          // HTTP method
	methodINT    int             // HTTP method INT equivalent
	baseURI      string          // HTTP base uri
	error        error           // Contains error if raised
	values       [maxParams]string // Route parameter values
	fasthttp     *fasthttp.RequestCtx // Reference to *fasthttp.RequestCtx
	matched      bool            // Non-nil if route matched
	treePath     string          // Path for the search in the tree
	pathBuffer   []byte          // Buffer for the path with param values
	detectionPath      string    // Route detection path                   -> string copy from pathBuffer
	detectionPathBuffer []byte   // Buffer for the detection path
	isReq        bool            // Bool if request or response
}

// IP returns the real client IP.
// When ProxyHeader is configured (e.g. X-Forwarded-For), it parses the header,
// skipping empty or whitespace-only segments, and returns the first valid IP.
func (c *Ctx) IP() string {
	if c.IsProxyTrusted() {
		if ip, valid := c.extractIPFromHeader(c.app.config.ProxyHeader); valid {
			return ip
		}
	}
	return c.fasthttp.RemoteIP().String()
}

// extractIPFromHeader splits a comma-separated proxy header value,
// trims whitespace from each segment, skips empty segments, and returns
// the first valid IP address it finds.
func (c *Ctx) extractIPFromHeader(header string) (string, bool) {
	if header == "" {
		return "", false
	}
	headerValue := utils.UnsafeString(c.fasthttp.Request.Header.Peek(header))
	if headerValue == "" {
		return "", false
	}

	// Split by comma to handle multi-value proxy headers like X-Forwarded-For
	parts := strings.Split(headerValue, ",")
	for _, part := range parts {
		ip := strings.TrimSpace(part)
		if ip == "" {
			continue
		}
		// Strip port if present (e.g. "203.0.113.1:8080")
		if host, _, err := net.SplitHostPort(ip); err == nil {
			ip = host
		}
		if net.ParseIP(ip) != nil {
			return ip, true
		}
	}
	return "", false
}
