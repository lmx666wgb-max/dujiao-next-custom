package http

import "github.com/gin-gonic/gin"

// RegisterUserRoutes 注册登录用户的到货提醒接口。
func RegisterUserRoutes(group *gin.RouterGroup, handler *Handler) {
	if group == nil || handler == nil {
		return
	}
	group.GET("/products/arrival-reminders", handler.List)
	group.POST("/products/:id/arrival-reminder", handler.Enable)
	group.DELETE("/products/:id/arrival-reminder", handler.Disable)
}
