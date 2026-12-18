package settingshttp

import (
	"context"
	"errors"

	"github.com/dujiao-next/internal/cache"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/gin-gonic/gin"
)

// SupportConnectionTestResult 是测试连接接口返回的结构化结果。
type SupportConnectionTestResult struct {
	OK     bool   `json:"ok"`
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// SupportConnectionAdminService 是后台在线客服连接配置端口。
type SupportConnectionAdminService interface {
	GetAdminView() (jsonmap.JSON, error)
	Save(patch settingsstorefront.SupportConnectionPatch) (jsonmap.JSON, error)
	Test(ctx context.Context, patch settingsstorefront.SupportConnectionPatch) SupportConnectionTestResult
}

// SupportConnectionHandler 处理后台在线客服连接配置请求。
type SupportConnectionHandler struct {
	service SupportConnectionAdminService
}

// NewSupportConnectionHandler 创建处理器。
func NewSupportConnectionHandler(service SupportConnectionAdminService) *SupportConnectionHandler {
	if service == nil {
		panic("settings support connection handler: service is nil")
	}
	return &SupportConnectionHandler{service: service}
}

// GetSupportConnection 获取客服连接配置（密钥脱敏）。
func (h *SupportConnectionHandler) GetSupportConnection(c *gin.Context) {
	view, err := h.service.GetAdminView()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	response.Success(c, view)
}

// UpdateSupportConnection 保存客服连接配置并立即清公共配置缓存。
func (h *SupportConnectionHandler) UpdateSupportConnection(c *gin.Context) {
	var patch settingsstorefront.SupportConnectionPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	view, err := h.service.Save(patch)
	if err != nil {
		if errors.Is(err, settingsstorefront.ErrSupportConnectionInvalid) {
			ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, err.Error(), nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.settings_save_failed", err)
		return
	}
	_ = cache.DelAllPublicConfig(c.Request.Context())
	response.Success(c, view)
}

// TestSupportConnection 使用当前表单草稿测试 Libredesk 握手。
func (h *SupportConnectionHandler) TestSupportConnection(c *gin.Context) {
	var patch settingsstorefront.SupportConnectionPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	response.Success(c, h.service.Test(c.Request.Context(), patch))
}
