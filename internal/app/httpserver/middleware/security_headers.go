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

func contentSecurityPolicyFor(path, adminPath string) string {
	if pathHasPrefix(path, normalizeAdminPathPrefix(adminPath)) {
		return adminContentSecurityPolicy
	}
	return contentSecurityPolicy
}

// normalizeAdminPathPrefix 把 web.admin_path 规范成用于前缀比较的形式。
//
// 后台路径是可配置的，判断必须跟着配置走：写死 "/admin" 会让所有改成自定义
// 前缀的部署在登录页被严格 CSP 拦掉。空值、根路径等无效写法退回默认值，
// 保证没有 web 段配置时行为与旧版本完全一致。
func normalizeAdminPathPrefix(adminPath string) string {
	p := strings.TrimSpace(adminPath)
	if p == "" || p == "/" {
		return "/admin"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	p = strings.TrimSuffix(p, "/")
	if p == "" {
		return "/admin"
	}
	return p
}

// pathHasPrefix 判断 path 是否等于 prefix，或落在 prefix 的子路径下。
// 裸 HasPrefix 会把 /console-privatex 误判成 /console-private 的后台请求。
func pathHasPrefix(path, prefix string) bool {
	if path == prefix {
		return true
	}
	return strings.HasPrefix(path, prefix+"/")
}

// SecurityHeaders 为所有响应补充基础安全头。
//
// CSP 暂保留 'unsafe-inline'：首页在 index.html 内联了主题初始化脚本，
// 直接收紧会把页面打成白屏。后台单独允许 'unsafe-eval'，避免登录页被 CSP 拦截——
// 后台 Vue 在登录页会用 new Function 编译模板，缺 'unsafe-eval' 时整个登录卡片渲染为空。
//
// adminPath 必须传配置里的真实后台路径，不能假设是 "/admin"。
func SecurityHeaders(adminPath string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Writer.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "SAMEORIGIN")
		header.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		header.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		header.Set("Content-Security-Policy", contentSecurityPolicyFor(c.Request.URL.Path, adminPath))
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
