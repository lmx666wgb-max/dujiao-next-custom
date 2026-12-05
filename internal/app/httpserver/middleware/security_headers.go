package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
)

const contentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https:; " +
	"font-src 'self' data:; " +
	"connect-src 'self' https: wss:; " +
	"frame-ancestors 'self'; " +
	"base-uri 'self'; " +
	"form-action 'self'"

// adminContentSecurityPolicy 仅对后台放开 'unsafe-eval'。
// 后台 Vue 运行时在登录页会调用 new Function 编译模板；用户前台已预编译，
// 不能因此把整个站点的 CSP 一起放宽。
const adminContentSecurityPolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline' 'unsafe-eval'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: https:; " +
	"font-src 'self' data:; " +
	"connect-src 'self' https: wss:; " +
	"frame-ancestors 'self'; " +
	"base-uri 'self'; " +
	"form-action 'self'"

func contentSecurityPolicyFor(path string) string {
	if strings.HasPrefix(path, "/admin") {
		return adminContentSecurityPolicy
	}
	return contentSecurityPolicy
}

// SecurityHeaders 为所有响应补充基础安全头。
//
// CSP 暂保留 'unsafe-inline'：首页在 index.html 内联了主题初始化脚本，
// 直接收紧会把页面打成白屏。后台单独允许 'unsafe-eval'，避免登录页被 CSP 拦截。
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "SAMEORIGIN")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		header.Set("Content-Security-Policy", contentSecurityPolicyFor(c.Request.URL.Path))
		if requestIsHTTPS(c) {
			header.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

func requestIsHTTPS(c *gin.Context) bool {
	if c.Request != nil && c.Request.TLS != nil {
		return true
	}
	return strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
}
