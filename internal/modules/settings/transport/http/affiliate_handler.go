package settingshttp

import (
	"errors"

	"github.com/dujiao-next/internal/cache"
	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"

	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// AffiliateAdminService 是后台推广返利设置端口。
type AffiliateAdminService interface {
	GetAffiliateSetting() (settingsintegration.AffiliateSetting, error)
	UpdateAffiliateSetting(setting settingsintegration.AffiliateSetting) (settingsintegration.AffiliateSetting, error)
}

// AffiliateHandler 处理后台推广返利设置请求。
type AffiliateHandler struct {
	affiliate AffiliateAdminService
}

func NewAffiliateHandler(affiliate AffiliateAdminService) *AffiliateHandler {
	if affiliate == nil {
		panic("settings affiliate handler: affiliate is nil")
	}
	return &AffiliateHandler{affiliate: affiliate}
}

// GetAffiliate 获取推广返利设置。
func (h *AffiliateHandler) GetAffiliate(c *gin.Context) {
	setting, err := h.affiliate.GetAffiliateSetting()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	response.Success(c, setting)
}

// UpdateAffiliate 更新推广返利设置。
func (h *AffiliateHandler) UpdateAffiliate(c *gin.Context) {
	var req settingsintegration.AffiliateSetting
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	setting, err := h.affiliate.UpdateAffiliateSetting(req)
	if err != nil {
		if errors.Is(err, settingsintegration.ErrAffiliateConfigInvalid) {
			ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.settings_save_failed", err)
		return
	}
	// 返利总开关/提现配置会进入公共配置，更新后立即失效缓存，避免前台最长 60 秒仍显示旧入口。
	_ = cache.DelAllPublicConfig(c.Request.Context())
	response.Success(c, setting)
}
