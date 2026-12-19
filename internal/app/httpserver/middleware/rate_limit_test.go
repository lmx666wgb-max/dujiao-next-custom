package middleware

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	paymenttransport "github.com/dujiao-next/internal/modules/payment/transport/http"
	paymentcallbacktransport "github.com/dujiao-next/internal/modules/payment/transport/http/callback"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	upstreamtransport "github.com/dujiao-next/internal/modules/upstreamapi/transport/http"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func TestKeyByIPAndJSONField(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/auth", strings.NewReader(`{"email":" Test@Example.com "}`))
	c.Request.Header.Set("Content-Type", "application/json")
	c.Request.RemoteAddr = "1.2.3.4:5678"

	key := KeyByIPAndJSONField("email")(c)
	if key != "test@example.com|1.2.3.4" {
		t.Fatalf("key want test@example.com|1.2.3.4 got %s", key)
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		t.Fatalf("read body after key extraction failed: %v", err)
	}
	if !strings.Contains(string(body), "Test@Example.com") {
		t.Fatalf("request body should be restored after reading field")
	}
}

func TestRateLimitMiddlewareWithoutClient(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(RateLimitMiddleware(nil, RateLimitRule{WindowSeconds: 60, MaxRequests: 1}, KeyByIP))
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status want 200 got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"ok":true`) {
		t.Fatalf("expected handler response body, got %s", w.Body.String())
	}

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/ping", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("second request must be limited even without Redis: status want 429 got %d", w.Code)
	}
}

func TestLocalRateLimiterCapacityDoesNotEvictLiveEntries(t *testing.T) {
	now := time.Now()
	limiter := &localRateLimiter{entries: make(map[string]localRateLimitEntry, localRateLimitMaxEntries)}
	for i := 0; i < localRateLimitMaxEntries; i++ {
		limiter.entries[fmt.Sprintf("live-%d", i)] = localRateLimitEntry{
			count:     1,
			expiresAt: now.Add(10 * time.Minute),
		}
	}

	rule := RateLimitRule{WindowSeconds: 60, MaxRequests: 5}
	count, _, warned := limiter.increment("new-key", rule, now)
	if count <= int64(rule.MaxRequests) {
		t.Fatalf("new key must fail closed when local limiter is at capacity, count=%d", count)
	}
	if !warned {
		t.Fatal("first capacity rejection must request an operator warning")
	}
	_, _, warned = limiter.increment("another-new-key", rule, now.Add(time.Second))
	if warned {
		t.Fatal("capacity warning must be throttled")
	}
	_, _, warned = limiter.increment("later-new-key", rule, now.Add(localRateLimitWarningInterval))
	if !warned {
		t.Fatal("capacity warning should be emitted again after the throttle interval")
	}
	if len(limiter.entries) != localRateLimitMaxEntries {
		t.Fatalf("live entry count changed: got %d want %d", len(limiter.entries), localRateLimitMaxEntries)
	}
	if _, ok := limiter.entries["live-0"]; !ok {
		t.Fatal("capacity handling must not evict live counters")
	}
	if _, ok := limiter.entries["new-key"]; ok {
		t.Fatal("rejected new key must not be stored")
	}
}

func TestLocalRateLimiterPurgesExpiredEntriesBeforeRejectingNewKey(t *testing.T) {
	now := time.Now()
	limiter := &localRateLimiter{entries: make(map[string]localRateLimitEntry, localRateLimitMaxEntries)}
	for i := 0; i < localRateLimitMaxEntries; i++ {
		expiresAt := now.Add(time.Minute)
		if i == 0 {
			expiresAt = now.Add(-time.Second)
		}
		limiter.entries[fmt.Sprintf("entry-%d", i)] = localRateLimitEntry{
			count:     1,
			expiresAt: expiresAt,
		}
	}

	count, _, warned := limiter.increment("new-key", RateLimitRule{WindowSeconds: 60, MaxRequests: 5}, now)
	if count != 1 {
		t.Fatalf("new key count = %d, want 1 after expired entry cleanup", count)
	}
	if warned {
		t.Fatal("successful expired-entry cleanup must not emit a capacity warning")
	}
	if _, ok := limiter.entries["new-key"]; !ok {
		t.Fatal("new key should be stored after expired entry cleanup")
	}
	if _, ok := limiter.entries["entry-0"]; ok {
		t.Fatal("expired entry should be removed")
	}
}

func TestRateLimitMiddlewareFallsBackLocallyWhenRedisIsUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local address: %v", err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("close reserved address: %v", err)
	}
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		DialTimeout:  50 * time.Millisecond,
		ReadTimeout:  50 * time.Millisecond,
		WriteTimeout: 50 * time.Millisecond,
		MaxRetries:   -1,
	})
	t.Cleanup(func() { _ = client.Close() })

	r := gin.New()
	r.Use(RateLimitMiddleware(client, RateLimitRule{
		Prefix:        "redis-fallback-test",
		WindowSeconds: 60,
		MaxRequests:   1,
	}, KeyByIP))
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	first := httptest.NewRecorder()
	r.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first fallback request status = %d, want 200", first.Code)
	}

	second := httptest.NewRecorder()
	r.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second fallback request status = %d, want 429", second.Code)
	}
}

func TestToInt64(t *testing.T) {
	cases := []struct {
		name  string
		input interface{}
		want  int64
		ok    bool
	}{
		{name: "int64", input: int64(10), want: 10, ok: true},
		{name: "int", input: int(11), want: 11, ok: true},
		{name: "uint8", input: uint8(12), want: 12, ok: true},
		{name: "float64", input: float64(13.9), want: 13, ok: true},
		{name: "string", input: "bad", want: 0, ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := toInt64(tc.input)
			if ok != tc.ok {
				t.Fatalf("ok want %v got %v", tc.ok, ok)
			}
			if got != tc.want {
				t.Fatalf("value want %d got %d", tc.want, got)
			}
		})
	}
}

type callbackRoutesTestStore struct {
	value jsonmap.JSON
}

func (s *callbackRoutesTestStore) GetByKey(key string) (jsonmap.JSON, bool, error) {
	if key == constants.SettingKeyCallbackRoutesConfig {
		return s.value, true, nil
	}
	return nil, false, nil
}

func (s *callbackRoutesTestStore) Upsert(_ string, value jsonmap.JSON) (jsonmap.JSON, error) {
	return value, nil
}

func newCallbackRouteTestServiceFor(field string, customPath string) *settingsapp.Service {
	value := jsonmap.JSON{
		field: customPath,
	}
	service := settingsapp.NewService(&callbackRoutesTestStore{value: value})
	service.InvalidateCallbackRoutesCache()
	return service
}

func TestCallbackRouteMiddlewareRejectsBeforeHandlerWhenRateLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := newCallbackRouteTestServiceFor(constants.SettingFieldPaymentCallback, "/api/custom/pay")
	t.Cleanup(service.InvalidateCallbackRoutesCache)

	limiterCalls := 0
	rateLimit := func(c *gin.Context) bool {
		limiterCalls++
		c.Status(http.StatusTooManyRequests)
		c.Abort()
		return false
	}

	downstreamCalled := false
	r := gin.New()
	r.Use(CallbackRouteMiddleware(service, nil, nil, nil, rateLimit))
	r.POST("/api/custom/pay", func(c *gin.Context) {
		downstreamCalled = true
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/custom/pay", nil)
	req.RemoteAddr = "203.0.113.10:1234"
	r.ServeHTTP(w, req)

	if limiterCalls != 1 {
		t.Fatalf("rate limiter calls = %d, want 1", limiterCalls)
	}
	if downstreamCalled {
		t.Fatal("downstream handler must not run after limiter rejects custom callback")
	}
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", w.Code)
	}
}

func TestCallbackRouteMiddlewareRateLimitsAllCustomCallbackBranches(t *testing.T) {
	gin.SetMode(gin.TestMode)
	cases := []struct {
		name  string
		field string
		path  string
	}{
		{"payment callback", constants.SettingFieldPaymentCallback, "/api/custom/pay"},
		{"dujiaopay webhook", constants.SettingFieldDujiaoPayWebhook, "/api/custom/dujiaopay"},
		{"paypal webhook", constants.SettingFieldPaypalWebhook, "/api/custom/paypal"},
		{"stripe webhook", constants.SettingFieldStripeWebhook, "/api/custom/stripe"},
		{"upstream callback", constants.SettingFieldUpstreamCallback, "/api/custom/upstream"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service := newCallbackRouteTestServiceFor(tc.field, tc.path)
			t.Cleanup(service.InvalidateCallbackRoutesCache)

			limiterCalls := 0
			rateLimit := func(c *gin.Context) bool {
				limiterCalls++
				c.Status(http.StatusTooManyRequests)
				c.Abort()
				return false
			}

			downstreamCalled := false
			r := gin.New()
			r.Use(CallbackRouteMiddleware(
				service,
				&paymentcallbacktransport.Handler{},
				&paymenttransport.WebhookHandler{},
				&upstreamtransport.Handler{},
				rateLimit,
			))
			r.POST(tc.path, func(c *gin.Context) {
				downstreamCalled = true
				c.Status(http.StatusOK)
			})

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			req.RemoteAddr = "203.0.113.30:1234"
			r.ServeHTTP(w, req)

			if limiterCalls != 1 {
				t.Fatalf("rate limiter calls = %d, want 1", limiterCalls)
			}
			if downstreamCalled {
				t.Fatal("downstream handler must not run when custom callback branch is rate limited")
			}
			if w.Code != http.StatusTooManyRequests {
				t.Fatalf("status = %d, want 429", w.Code)
			}
		})
	}
}

func TestCallbackRouteMiddlewareSkipsRateLimitWhenNoCustomRouteMatches(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := newCallbackRouteTestServiceFor(constants.SettingFieldPaymentCallback, "/api/custom/pay")
	t.Cleanup(service.InvalidateCallbackRoutesCache)

	limiterCalls := 0
	rateLimit := func(c *gin.Context) bool {
		limiterCalls++
		return false
	}

	downstreamCalled := false
	r := gin.New()
	r.Use(CallbackRouteMiddleware(service, nil, nil, nil, rateLimit))
	r.GET("/api/custom/other", func(c *gin.Context) {
		downstreamCalled = true
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/custom/other", nil)
	r.ServeHTTP(w, req)

	if limiterCalls != 0 {
		t.Fatalf("rate limiter calls = %d, want 0 for non-matching path", limiterCalls)
	}
	if !downstreamCalled || w.Code != http.StatusOK {
		t.Fatalf("non-matching route should continue normally, called=%v status=%d", downstreamCalled, w.Code)
	}
}

func TestCallbackRouteMiddlewareUsesRealCheckerBeforeDispatching(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := newCallbackRouteTestServiceFor(constants.SettingFieldPaymentCallback, "/api/custom/pay")
	t.Cleanup(service.InvalidateCallbackRoutesCache)

	allow := NewRateLimitChecker(nil, RateLimitRule{
		Prefix:        "test-callback-rate-limit",
		WindowSeconds: 60,
		MaxRequests:   1,
	}, KeyByIP)

	// 先消耗唯一一次额度，确保随后命中自定义回调路径时被限流拦截，
	// 不会进入空的回调 handler（nil handler 仅用于确认拦截发生在分发前）。
	firstW := httptest.NewRecorder()
	firstC, _ := gin.CreateTestContext(firstW)
	firstReq := httptest.NewRequest(http.MethodPost, "/api/custom/pay", nil)
	firstReq.RemoteAddr = "203.0.113.20:1234"
	firstC.Request = firstReq
	if !allow(firstC) {
		t.Fatal("first request should be allowed")
	}

	downstreamCalled := false
	r := gin.New()
	r.Use(CallbackRouteMiddleware(service, nil, nil, nil, allow))
	r.POST("/api/custom/pay", func(c *gin.Context) {
		downstreamCalled = true
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/custom/pay", nil)
	req.RemoteAddr = "203.0.113.20:1234"
	r.ServeHTTP(w, req)

	if downstreamCalled {
		t.Fatal("downstream handler must not run when real checker rejects request")
	}
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("Retry-After header should be set when rate limited")
	}
}
