package settingsapp

import (
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type mockSettingRepo struct {
	store map[string]jsonmap.JSON
}

func newMockSettingRepo() *mockSettingRepo {
	return &mockSettingRepo{store: map[string]jsonmap.JSON{}}
}

func (m *mockSettingRepo) GetByKey(key string) (jsonmap.JSON, bool, error) {
	value, ok := m.store[key]
	if !ok {
		return nil, false, nil
	}
	return value, true, nil
}

func (m *mockSettingRepo) Upsert(key string, value jsonmap.JSON) (jsonmap.JSON, error) {
	m.store[key] = value
	return value, nil
}

func TestNormalizeSMTPSetting(t *testing.T) {
	setting := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{})
	if setting.Port != 587 {
		t.Fatalf("expected default port 587, got %d", setting.Port)
	}
	if setting.VerifyCode.Length != 6 {
		t.Fatalf("expected default verify length 6, got %d", setting.VerifyCode.Length)
	}
	if setting.VerifyCode.ExpireMinutes != 10 {
		t.Fatalf("expected default expire minutes 10, got %d", setting.VerifyCode.ExpireMinutes)
	}
}

func TestValidateSMTPSetting(t *testing.T) {
	invalid := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled: true,
		Host:    "smtp.example.com",
		From:    "notify@example.com",
		UseTLS:  true,
		UseSSL:  true,
	})
	if err := settingsmessaging.ValidateSMTPSetting(invalid); err == nil {
		t.Fatal("expected tls/ssl conflict validation error")
	}

	valid := settingsmessaging.NormalizeSMTPSetting(settingsmessaging.SMTPSetting{
		Enabled:  true,
		Host:     "smtp.example.com",
		Port:     587,
		From:     "notify@example.com",
		UseTLS:   true,
		UseSSL:   false,
		Password: "secret",
		VerifyCode: settingsmessaging.SMTPVerifyCodeSetting{
			ExpireMinutes:       10,
			SendIntervalSeconds: 60,
			MaxAttempts:         5,
			Length:              6,
		},
	})
	if err := settingsmessaging.ValidateSMTPSetting(valid); err != nil {
		t.Fatalf("expected valid smtp config, got error: %v", err)
	}
}

func TestPatchSMTPSettingKeepsPasswordWhenEmpty(t *testing.T) {
	repo := newMockSettingRepo()
	svc := NewService(repo)

	defaultCfg := config.EmailConfig{
		Enabled:  true,
		Host:     "smtp.default.com",
		Port:     587,
		Username: "default-user",
		Password: "default-secret",
		From:     "default@example.com",
		FromName: "Default",
		UseTLS:   true,
		UseSSL:   false,
		VerifyCode: config.VerifyCodeConfig{
			ExpireMinutes:       10,
			SendIntervalSeconds: 60,
			MaxAttempts:         5,
			Length:              6,
		},
	}

	updated, err := svc.PatchSMTPSetting(defaultCfg, settingsmessaging.SMTPSettingPatch{
		Host:     ptrString("smtp.custom.com"),
		Password: ptrString(""),
	})
	if err != nil {
		t.Fatalf("patch smtp setting failed: %v", err)
	}
	if updated.Password != "default-secret" || updated.Channels.Domestic.Password != "default-secret" {
		t.Fatalf("expected password keep default-secret, got legacy=%q channel=%q", updated.Password, updated.Channels.Domestic.Password)
	}

	saved, ok := repo.store[constants.SettingKeySMTPConfig]
	if !ok {
		t.Fatalf("smtp setting was not saved")
	}
	channels, ok := saved["channels"].(map[string]interface{})
	if !ok {
		t.Fatalf("smtp setting should be saved in v2 channels structure: %#v", saved)
	}
	domestic, ok := channels["domestic"].(map[string]interface{})
	if !ok || domestic["password"] != "default-secret" {
		t.Fatalf("expected saved domestic channel password keep old value, got %#v", channels["domestic"])
	}
	if domestic["host"] != "smtp.custom.com" {
		t.Fatalf("expected legacy host patch applied to domestic channel, got %v", domestic["host"])
	}
}

func TestGetAndPatchSMTPSettingMigratesLegacyStoredConfig(t *testing.T) {
	repo := newMockSettingRepo()
	repo.store[constants.SettingKeySMTPConfig] = jsonmap.JSON{
		"enabled":                    true,
		"host":                       "smtp.gmail.com",
		"port":                       float64(587),
		"username":                   "sender@gmail.com",
		"password":                   "gmail-secret",
		"from":                       "sender@gmail.com",
		"from_name":                  "Shop",
		"use_tls":                    true,
		"use_ssl":                    false,
		"order_notification_enabled": true,
		"verify_code": map[string]interface{}{
			"expire_minutes": float64(10), "send_interval_seconds": float64(60), "max_attempts": float64(5), "length": float64(6),
		},
	}
	svc := NewService(repo)
	setting, err := svc.GetSMTPSetting(config.EmailConfig{})
	if err != nil {
		t.Fatalf("get legacy smtp setting failed: %v", err)
	}
	if setting.LegacyMigration == nil || setting.LegacyMigration.TargetChannel != settingsmessaging.SMTPChannelOverseas {
		t.Fatalf("legacy gmail config should migrate to overseas channel: %+v", setting.LegacyMigration)
	}
	if !setting.Channels.Overseas.Enabled || setting.Channels.Overseas.Password != "gmail-secret" {
		t.Fatalf("overseas channel not migrated correctly: %+v", setting.Channels.Overseas)
	}

	updated, err := svc.PatchSMTPSetting(config.EmailConfig{}, settingsmessaging.SMTPSettingPatch{
		OrderNotificationEnabled: ptrBool(false),
	})
	if err != nil {
		t.Fatalf("patch migrated smtp setting failed: %v", err)
	}
	if updated.LegacyMigration != nil {
		t.Fatalf("migration notice should clear after save")
	}
	saved := repo.store[constants.SettingKeySMTPConfig]
	if _, ok := saved["channels"]; !ok {
		t.Fatalf("saved setting should be canonical v2 structure")
	}
	reloaded, err := svc.GetSMTPSetting(config.EmailConfig{})
	if err != nil {
		t.Fatalf("reload smtp setting failed: %v", err)
	}
	if reloaded.LegacyMigration != nil {
		t.Fatalf("reloaded canonical setting should not show migration notice")
	}
	if reloaded.Channels.Overseas.Password != "gmail-secret" || reloaded.OrderNotificationEnabled {
		t.Fatalf("reloaded setting lost migrated channel data: %+v", reloaded)
	}
}

func ptrString(value string) *string {
	return &value
}

func ptrBool(value bool) *bool {
	return &value
}
