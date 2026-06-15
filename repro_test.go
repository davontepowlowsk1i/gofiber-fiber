package fiber

import (
	"testing"
	"net"
	"github.com/stretchr/testify/require"
	"github.com/valyala/fasthttp"
)

func Test_Ctx_IP_Malformed_XForwardedFor(t *testing.T) {
    app := New(Config{
        ProxyHeader: HeaderXForwardedFor,
        TrustProxy: true,
        TrustProxyConfig: TrustProxyConfig{
            Loopback: true,
        },
        EnableIPValidation: false,
    })

    tests := []struct {
        headerVal string
        expected  string
    }{
        {", 203.0.113.195", "203.0.113.195"},
        {"203.0.113.195, , 70.41.3.18", "203.0.113.195"},
        {"  ,  203.0.113.195  , 70.41.3.18", "203.0.113.195"},
        {",,", "127.0.0.1"}, 
    }

    for _, tt := range tests {
		fctx := &fasthttp.RequestCtx{}
		// Initialize fctx with remote address 127.0.0.1 to pass TrustProxy check
		fctx.Init(&fasthttp.Request{}, &net.TCPAddr{IP: net.ParseIP("127.0.0.1")}, nil)
		
		c := app.AcquireCtx(fctx).(*DefaultCtx)
		c.fasthttp.Request.Header.Set(HeaderXForwardedFor, tt.headerVal)
		
		ip := c.IP()
		if tt.expected != "" {
			require.Equal(t, tt.expected, ip, "Header: "+tt.headerVal)
		}
		app.ReleaseCtx(c)
    }
}
