package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/gin-gonic/gin"
)

func TestSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders(""))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	r.ServeHTTP(w, req)

	want := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	}
	for name, value := range want {
		if got := w.Header().Get(name); got != value {
			t.Fatalf("%s = %q, want %q", name, got, value)
		}
	}
	if got := w.Header().Get("Content-Security-Policy"); got == "" {
		t.Fatal("Content-Security-Policy is empty")
	}
	if got := w.Header().Get("Strict-Transport-Security"); got != "" {
		t.Fatalf("HSTS must not be set on plain HTTP, got %q", got)
	}
}

func TestSecurityHeadersAdminCSPAllowsEval(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders(""))
	r.GET("/admin/login", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/login", nil)
	r.ServeHTTP(w, req)

	got := w.Header().Get("Content-Security-Policy")
	if !strings.Contains(got, "'unsafe-eval'") {
		t.Fatalf("admin CSP must allow unsafe-eval for Vue runtime, got %q", got)
	}
}

// 后台路径改成自定义前缀后，CSP 必须跟着配置走，否则登录页会被严格策略拦掉。
func TestSecurityHeadersFollowsCustomAdminPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders("/mmxd2026"))
	r.GET("/mmxd2026/login", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	adminRec := httptest.NewRecorder()
	r.ServeHTTP(adminRec, httptest.NewRequest(http.MethodGet, "/mmxd2026/login", nil))
	if got := adminRec.Header().Get("Content-Security-Policy"); !strings.Contains(got, "'unsafe-eval'") {
		t.Fatalf("custom admin path must allow unsafe-eval, got %q", got)
	}

	userRec := httptest.NewRecorder()
	r.ServeHTTP(userRec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := userRec.Header().Get("Content-Security-Policy"); strings.Contains(got, "'unsafe-eval'") {
		t.Fatalf("user CSP must stay strict, got %q", got)
	}
}

// 前缀匹配必须按路径分段，/mmxd2026x 不是 /mmxd2026 的后台页面。
func TestSecurityHeadersAdminPrefixBoundary(t *testing.T) {
	cases := []struct {
		path       string
		adminPath  string
		allowEval  bool
		desc       string
	}{
		{"/mmxd2026", "/mmxd2026", true, "exact admin root"},
		{"/mmxd2026/", "/mmxd2026", true, "admin root with slash"},
		{"/mmxd2026/login", "/mmxd2026", true, "admin sub path"},
		{"/mmxd2026x", "/mmxd2026", false, "similar prefix is not admin"},
		{"/admin/login", "", true, "empty config falls back to /admin"},
		{"/mmxd2026/login", "/mmxd2026/", true, "trailing slash in config"},
	}
	for _, tc := range cases {
		got := contentSecurityPolicyFor(tc.path, tc.adminPath)
		hasEval := strings.Contains(got, "'unsafe-eval'")
		if hasEval != tc.allowEval {
			t.Fatalf("%s: path=%q adminPath=%q allowEval=%v, got %q", tc.desc, tc.path, tc.adminPath, tc.allowEval, got)
		}
	}
}

func TestSecurityHeadersUserCSPDoesNotAllowEval(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders(""))
	r.GET("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	r.ServeHTTP(w, req)

	got := w.Header().Get("Content-Security-Policy")
	if strings.Contains(got, "'unsafe-eval'") {
		t.Fatalf("user CSP must not allow unsafe-eval, got %q", got)
	}
}

func TestCORSMiddlewareWildcardWithCredentials(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware(config.CORSConfig{
		AllowedOrigins:   []string{"*"},
		AllowCredentials: true,
	}))
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "https://evil.example")
	r.ServeHTTP(w, req)

	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("wildcard+credentials must not echo origin, got %q", got)
	}
	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("wildcard+credentials must not allow credentials, got %q", got)
	}
}