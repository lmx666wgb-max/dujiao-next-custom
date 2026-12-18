package settingsbootstrap

import (
	"context"

	"github.com/dujiao-next/internal/app/container"
	"github.com/dujiao-next/internal/config"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	settingstransport "github.com/dujiao-next/internal/modules/settings/transport/http"
	"github.com/dujiao-next/internal/modules/support"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func NewSMTPHandler(c *container.Container, cfg *config.Config) *settingstransport.SMTPHandler {
	return settingstransport.NewSMTPHandler(settingsSMTPAdapter{
		settings: c.SettingService, cfg: cfg, email: c.EmailSender,
	})
}

func NewCaptchaHandler(c *container.Container, cfg *config.Config) *settingstransport.CaptchaHandler {
	return settingstransport.NewCaptchaHandler(settingsCaptchaAdapter{
		settings: c.SettingService, cfg: cfg, captcha: c.CaptchaService,
	})
}

func NewTelegramAuthHandler(c *container.Container, cfg *config.Config) *settingstransport.TelegramAuthHandler {
	return settingstransport.NewTelegramAuthHandler(settingsTelegramAuthAdapter{
		settings: c.SettingService, cfg: cfg, telegramAuth: c.TelegramAuthService,
	})
}

func NewGoogleAuthHandler(c *container.Container, cfg *config.Config) *settingstransport.GoogleAuthHandler {
	return settingstransport.NewGoogleAuthHandler(settingsGoogleAuthAdapter{
		settings: c.SettingService, cfg: cfg, googleAuth: c.GoogleAuthService,
	})
}

type supportConnectionAdapter struct {
	store *support.ConfigStore
}

func (a supportConnectionAdapter) GetAdminView() (jsonmap.JSON, error) {
	return a.store.GetAdminView()
}

func (a supportConnectionAdapter) Save(patch settingsstorefront.SupportConnectionPatch) (jsonmap.JSON, error) {
	return a.store.Save(patch)
}

func (a supportConnectionAdapter) Test(ctx context.Context, patch settingsstorefront.SupportConnectionPatch) settingstransport.SupportConnectionTestResult {
	result := a.store.Test(ctx, patch)
	return settingstransport.SupportConnectionTestResult{
		OK:     result.OK,
		Code:   result.Code,
		Detail: result.Detail,
	}
}

func NewSupportConnectionHandler(c *container.Container) *settingstransport.SupportConnectionHandler {
	return settingstransport.NewSupportConnectionHandler(supportConnectionAdapter{store: c.SupportConfig})
}
