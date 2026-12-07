package settingshttp

import (
	"errors"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/modules/withdrawal"
	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// WithdrawalHandler 处理后台统一提现设置请求。
type WithdrawalHandler struct {
	service *withdrawal.Service
}

func NewWithdrawalHandler(service *withdrawal.Service) *WithdrawalHandler {
	if service == nil {
		panic("settings withdrawal handler: service is nil")
	}
	return &WithdrawalHandler{service: service}
}

// GetWithdrawal 获取提现配置和最近一次汇率快照。
func (h *WithdrawalHandler) GetWithdrawal(c *gin.Context) {
	cfg, err := h.service.LoadConfig()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	response.Success(c, gin.H{
		"config": cfg,
		"rate":   h.service.RateView(),
	})
}

// UpdateWithdrawal 更新提现配置，所有业务数字都从后台读取。
func (h *WithdrawalHandler) UpdateWithdrawal(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if nested, ok := payload["config"].(map[string]interface{}); ok {
		payload = nested
	}
	cfg, err := h.service.UpdateConfig(payload)
	if err != nil {
		if errors.Is(err, withdrawal.ErrConfigInvalid) {
			ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, err.Error(), nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.settings_save_failed", err)
		return
	}
	_ = cache.DelAllPublicConfig(c.Request.Context())
	response.Success(c, gin.H{
		"config": cfg,
		"rate":   h.service.RateView(),
	})
}

// RefreshWithdrawalRate 强制刷新汇率。
func (h *WithdrawalHandler) RefreshWithdrawalRate(c *gin.Context) {
	view, err := h.service.RefreshRate(c.Request.Context())
	if err != nil {
		ginutil.RespondError(c, response.CodeServiceUnavailable, "error.withdrawal_rate_all_sources_failed", err)
		return
	}
	response.Success(c, view)
}

// RegisterAdminWithdrawalRoutes 注册后台统一提现设置路由。
func RegisterAdminWithdrawalRoutes(admin gin.IRoutes, handler *WithdrawalHandler) {
	admin.GET("/settings/withdrawal", handler.GetWithdrawal)
	admin.PUT("/settings/withdrawal", handler.UpdateWithdrawal)
	admin.POST("/settings/withdrawal/rate/refresh", handler.RefreshWithdrawalRate)
}
