package supporthttp

import (
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/dujiao-next/internal/modules/support"

	"github.com/gin-gonic/gin"
)

// RegisterProxy mounts the same-origin Libredesk proxy used by the visitor widget.
// Routes are always registered and resolve the current connection settings per
// request, so saving new settings in the admin panel takes effect immediately.
func RegisterProxy(engine *gin.Engine, store *support.ConfigStore) error {
	if engine == nil {
		return nil
	}

	engine.Any(support.SupportAPIPrefix+"/*path", func(c *gin.Context) {
		if strings.TrimSpace(c.GetHeader("Authorization")) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authorization required"})
			return
		}
		rawPath := c.Param("path")
		if !allowedWidgetPath(rawPath) {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		target, ok := resolveProxyTarget(c, store)
		if !ok {
			return
		}
		newLibredeskProxy(target, false, support.SupportAPIPrefix).ServeHTTP(c.Writer, c.Request)
	})

	engine.GET(support.SupportMediaPrefix+"/*path", func(c *gin.Context) {
		if !strings.HasPrefix(c.Param("path"), "/uploads/") {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}
		target, ok := resolveProxyTarget(c, store)
		if !ok {
			return
		}
		newLibredeskProxy(target, false, support.SupportMediaPrefix).ServeHTTP(c.Writer, c.Request)
	})

	engine.GET(support.SupportWSPath, func(c *gin.Context) {
		if !sameOrigin(c.Request) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		target, ok := resolveProxyTarget(c, store)
		if !ok {
			return
		}
		newLibredeskProxy(target, true, "").ServeHTTP(c.Writer, c.Request)
	})
	return nil
}

func resolveProxyTarget(c *gin.Context, store *support.ConfigStore) (*url.URL, bool) {
	if store == nil {
		abortSupportUnavailable(c)
		return nil, false
	}
	target, err := store.ProxyTargetURL()
	if err != nil {
		abortSupportUnavailable(c)
		return nil, false
	}
	return target, true
}

func abortSupportUnavailable(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"status": "error", "message": "support unavailable"})
}

func newLibredeskProxy(target *url.URL, websocket bool, stripPrefix string) *httputil.ReverseProxy {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.Out.URL.Scheme = target.Scheme
			pr.Out.URL.Host = target.Host
			pr.Out.Host = target.Host
			if websocket {
				pr.Out.URL.Path = "/widget/ws"
				pr.Out.URL.RawPath = ""
				pr.Out.URL.RawQuery = ""
			} else {
				pr.Out.URL.Path = strings.TrimPrefix(pr.In.URL.Path, stripPrefix)
				pr.Out.URL.RawPath = ""
			}
			pr.Out.Header.Del("Cookie")
			pr.Out.Header.Del("Origin")
			pr.Out.Header.Set("X-Client-IP", clientIP(pr.In))
			pr.Out.Header.Set("X-Forwarded-Proto", forwardedProto(pr.In))
			if pr.In.Header.Get("X-Forwarded-For") == "" {
				pr.Out.Header.Set("X-Forwarded-For", clientIP(pr.In))
			}
		},
		ModifyResponse: func(resp *http.Response) error {
			resp.Header.Del("Set-Cookie")
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"status":"error","message":"support upstream unavailable"}`))
		},
	}
	return proxy
}

func allowedWidgetPath(path string) bool {
	path = "/" + strings.TrimLeft(path, "/")
	if path == "/api/v1/widget/chat/auth/exchange" {
		return false
	}
	if path == "/api/v1/widget/media/upload" {
		return true
	}
	return strings.HasPrefix(path, "/api/v1/widget/chat/")
}

func sameOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.EqualFold(u.Host, r.Host)
}

func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

func forwardedProto(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	if p := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); p == "https" || p == "http" {
		return p
	}
	return "http"
}
