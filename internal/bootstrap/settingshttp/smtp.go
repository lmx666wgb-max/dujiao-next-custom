package settingsbootstrap

import (
	"errors"

	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	notificationsmtp "github.com/dujiao-next/internal/modules/notification/infrastructure/smtp"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"

	"github.com/dujiao-next/internal/config"
	settingstransport "github.com/dujiao-next/internal/modules/settings/transport/http"
)

type settingsSMTPAdapter struct {
	settings *settingsapp.Service
	cfg      *config.Config
	email    *notificationsmtp.Service
}

func (a settingsSMTPAdapter) GetSMTPSetting() (settingsmessaging.SMTPSetting, error) {
	return a.settings.GetSMTPSetting(a.cfg.Email)
}

func (a settingsSMTPAdapter) PatchSMTPSetting(patch settingsmessaging.SMTPSettingPatch) (settingsmessaging.SMTPSetting, error) {
	return a.settings.PatchSMTPSetting(a.cfg.Email, patch)
}

func (a settingsSMTPAdapter) ApplyRuntime(setting settingsmessaging.SMTPSetting) {
	a.cfg.Email = settingsmessaging.SMTPSettingToConfig(setting)
	if a.email != nil {
		a.email.SetConfig(&a.cfg.Email)
	}
}

func (a settingsSMTPAdapter) SendTest(setting settingsmessaging.SMTPSetting, toEmail, subject, body, mode string) (settingstransport.SMTPTestResult, error) {
	configForSend := settingsmessaging.SMTPSettingToConfig(setting)
	configForSend.Enabled = true
	result, err := notificationsmtp.New(&configForSend).SendCustomEmailWithResult(toEmail, subject, body, mode)
	if err != nil {
		switch {
		case errors.Is(err, notificationcontract.ErrInvalidEmail):
			return settingstransport.SMTPTestResult{}, settingstransport.ErrSMTPTestInvalidEmail
		case errors.Is(err, notificationcontract.ErrEmailRecipientRejected):
			return settingstransport.SMTPTestResult{}, settingstransport.ErrSMTPTestRecipientRejected
		case errors.Is(err, notificationcontract.ErrEmailServiceDisabled):
			return settingstransport.SMTPTestResult{}, settingstransport.ErrSMTPTestServiceDisabled
		case errors.Is(err, notificationcontract.ErrEmailNotConfigured):
			return settingstransport.SMTPTestResult{}, settingstransport.ErrSMTPTestServiceNotConfigured
		default:
			return settingstransport.SMTPTestResult{}, err
		}
	}
	return settingstransport.SMTPTestResult{
		Sent:              true,
		RecipientDomain:   result.RecipientDomain,
		Channel:           result.Channel,
		PrimaryChannel:    result.PrimaryChannel,
		MatchedDomain:     result.MatchedDomain,
		Reason:            result.Reason,
		FailoverUsed:      result.FailoverUsed,
		AttemptedChannels: append([]string(nil), result.AttemptedChannels...),
	}, nil
}
