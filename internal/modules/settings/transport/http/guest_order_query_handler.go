package settingshttp

import (
	"errors"

	"github.com/dujiao-next/internal/cache"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// GuestOrderQueryAdminService 是游客查单后台配置端口。
type GuestOrderQueryAdminService interface {
	GetGuestOrderQuerySetting() (settingsstorefront.GuestOrderQuerySetting, error)
	PatchGuestOrderQuerySetting(patch settingsapp.GuestOrderQueryPatch) (settingsstorefront.GuestOrderQuerySetting, error)
}

// GuestOrderQueryHandler 处理游客查单后台配置。
type GuestOrderQueryHandler struct {
	settings GuestOrderQueryAdminService
}

func NewGuestOrderQueryHandler(settings GuestOrderQueryAdminService) *GuestOrderQueryHandler {
	if settings == nil {
		panic("settings guest order query handler: settings is nil")
	}
	return &GuestOrderQueryHandler{settings: settings}
}

// GetGuestOrderQuery 获取配置（不返回密码摘要）。
func (h *GuestOrderQueryHandler) GetGuestOrderQuery(c *gin.Context) {
	setting, err := h.settings.GetGuestOrderQuerySetting()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	response.Success(c, guestOrderQueryAdminView(setting))
}

// UpdateGuestOrderQuery 更新配置。
func (h *GuestOrderQueryHandler) UpdateGuestOrderQuery(c *gin.Context) {
	var patch settingsapp.GuestOrderQueryPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	setting, err := h.settings.PatchGuestOrderQuerySetting(patch)
	if err != nil {
		switch {
		case errors.Is(err, settingsapp.ErrGuestOrderQueryVersionConflict):
			ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, "config version conflict", nil)
		case errors.Is(err, settingsapp.ErrGuestOrderQueryInvalid):
			ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, "guest query password invalid", nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.settings_save_failed", err)
		}
		return
	}
	_ = cache.DelAllPublicConfig(c.Request.Context())
	response.Success(c, guestOrderQueryAdminView(setting))
}

func guestOrderQueryAdminView(setting settingsstorefront.GuestOrderQuerySetting) gin.H {
	return gin.H{
		"enabled":           setting.Enabled,
		"password_set":      setting.PasswordHash != "",
		"password_required": setting.PasswordHash != "",
		"config_version":    setting.ConfigVersion,
		"max_orders":        settingsstorefront.GuestOrderQueryMaxOrders,
	}
}
