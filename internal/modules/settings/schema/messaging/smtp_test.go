package settingsmessaging

import (
	"errors"
	"testing"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestClassifySMTPDomainExactAndSubdomain(t *testing.T) {
	domestic := DefaultDomesticSMTPDomains()
	overseas := DefaultOverseasSMTPDomains()
	tests := []struct {
		domain      string
		wantChannel string
		wantMatched string
	}{
		{"qq.com", SMTPChannelDomestic, "qq.com"},
		{"vip.qq.com", SMTPChannelDomestic, "vip.qq.com"},
		{"mail.vip.qq.com", SMTPChannelDomestic, "vip.qq.com"},
		{"notqq.com", "", ""},
		{"gmail.com", SMTPChannelOverseas, "gmail.com"},
		{"mail.gmail.com", SMTPChannelOverseas, "gmail.com"},
		{"company.cn", "", ""},
	}
	for _, tt := range tests {
		channel, matched := ClassifySMTPDomain(tt.domain, domestic, overseas)
		if channel != tt.wantChannel || matched != tt.wantMatched {
			t.Fatalf("domain %q: got (%q,%q), want (%q,%q)", tt.domain, channel, matched, tt.wantChannel, tt.wantMatched)
		}
	}

	channel, matched := ClassifySMTPDomain("mail.corp.cn", []string{"corp.cn"}, []string{"corp.com"})
	if channel != SMTPChannelDomestic || matched != "corp.cn" {
		t.Fatalf("custom domestic rule not matched: (%q,%q)", channel, matched)
	}
	channel, matched = ClassifySMTPDomain("a.b.corp.com", []string{"corp.cn"}, []string{"corp.com"})
	if channel != SMTPChannelOverseas || matched != "corp.com" {
		t.Fatalf("custom overseas rule not matched: (%q,%q)", channel, matched)
	}
}

func TestDefaultSMTPSettingMigratesLegacyBySenderDomain(t *testing.T) {
	tests := []struct {
		name          string
		from          string
		username      string
		wantChannel   string
		wantDomain    string
		wantUnmatched bool
	}{
		{"domestic_qq", "service@qq.com", "service@qq.com", SMTPChannelDomestic, "qq.com", false},
		{"domestic_163", "service@163.com", "", SMTPChannelDomestic, "163.com", false},
		{"overseas_gmail", "service@gmail.com", "", SMTPChannelOverseas, "gmail.com", false},
		{"overseas_outlook", "service@outlook.com", "", SMTPChannelOverseas, "outlook.com", false},
		{"unknown_domain", "service@company.cn", "", SMTPChannelDomestic, "company.cn", true},
		{"empty_from_falls_back_username", "", "notify@139.com", SMTPChannelDomestic, "139.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.EmailConfig{
				Enabled:  true,
				Host:     "smtp.example.com",
				Port:     465,
				Username: tt.username,
				Password: "secret",
				From:     tt.from,
				FromName: "Shop",
				UseSSL:   true,
				VerifyCode: config.VerifyCodeConfig{
					ExpireMinutes: 10, SendIntervalSeconds: 60, MaxAttempts: 5, Length: 6,
				},
			}
			setting := DefaultSMTPSetting(cfg)
			if setting.LegacyMigration == nil || !setting.LegacyMigration.Migrated {
				t.Fatalf("expected legacy migration info")
			}
			if setting.LegacyMigration.TargetChannel != tt.wantChannel ||
				setting.LegacyMigration.SenderDomain != tt.wantDomain ||
				setting.LegacyMigration.Unrecognized != tt.wantUnmatched {
				t.Fatalf("unexpected migration info: %+v", setting.LegacyMigration)
			}
			target := setting.Channels.Domestic
			other := setting.Channels.Overseas
			if tt.wantChannel == SMTPChannelOverseas {
				target, other = setting.Channels.Overseas, setting.Channels.Domestic
			}
			if !target.Enabled || target.Host != "smtp.example.com" || target.Password != "secret" || !target.UseSSL {
				t.Fatalf("legacy channel not copied correctly: %+v", target)
			}
			if SMTPChannelConfigured(other) || other.Enabled {
				t.Fatalf("other channel should stay empty: %+v", other)
			}
			if !setting.Routing.Enabled || setting.Routing.DefaultChannel != SMTPChannelDomestic {
				t.Fatalf("unexpected routing defaults: %+v", setting.Routing)
			}
			if len(setting.Routing.DomesticDomains) == 0 || len(setting.Routing.OverseasDomains) == 0 {
				t.Fatalf("default domain rules should be populated")
			}
			if !setting.VerifyCodeRetry.Enabled || setting.VerifyCodeRetry.SwitchOnAttempt != 3 || !setting.VerifyCodeRetry.FailoverEnabled {
				t.Fatalf("unexpected retry defaults: %+v", setting.VerifyCodeRetry)
			}
		})
	}
}

func TestDefaultSMTPSettingFreshConfigHasNoMigrationNotice(t *testing.T) {
	setting := DefaultSMTPSetting(config.EmailConfig{Enabled: false, Port: 587, UseTLS: true})
	if setting.LegacyMigration != nil {
		t.Fatalf("fresh config should not marked migrated: %+v", setting.LegacyMigration)
	}
	if setting.Channels.Domestic.Enabled || setting.Channels.Overseas.Enabled {
		t.Fatalf("no channel should be enabled")
	}
	if setting.LegacyMigration == nil && len(setting.Routing.DomesticDomains) == 0 {
		t.Fatalf("routing defaults missing")
	}
}

func TestDecodeLegacySMTPConfigFromStoredJSON(t *testing.T) {
	fallback := DefaultSMTPSetting(config.EmailConfig{})
	raw := jsonmap.JSON{
		"enabled":                    true,
		"host":                       "smtp.qq.com",
		"port":                       float64(465),
		"username":                   "service@qq.com",
		"password":                   "qq-auth-code",
		"from":                       "service@qq.com",
		"from_name":                  "喵喵小店",
		"use_tls":                    false,
		"use_ssl":                    true,
		"order_notification_enabled": true,
		"verify_code": map[string]interface{}{
			"expire_minutes": float64(15), "send_interval_seconds": float64(45), "max_attempts": float64(4), "length": float64(6),
		},
	}
	decoded := DecodeSMTPSetting(raw, fallback)
	if decoded.LegacyMigration == nil || decoded.LegacyMigration.TargetChannel != SMTPChannelDomestic {
		t.Fatalf("expected domestic migration, got %+v", decoded.LegacyMigration)
	}
	if decoded.Channels.Domestic.Password != "qq-auth-code" || !decoded.Channels.Domestic.UseSSL || decoded.Channels.Domestic.Port != 465 {
		t.Fatalf("domestic channel not migrated correctly: %+v", decoded.Channels.Domestic)
	}
	if decoded.Channels.Overseas.Enabled || SMTPChannelConfigured(decoded.Channels.Overseas) {
		t.Fatalf("overseas channel should stay empty")
	}
	if decoded.VerifyCode.ExpireMinutes != 15 || decoded.VerifyCode.SendIntervalSeconds != 45 || decoded.VerifyCode.MaxAttempts != 4 {
		t.Fatalf("verify code policy not preserved: %+v", decoded.VerifyCode)
	}
	if decoded.Channels.Domestic.Password != decoded.Password {
		t.Fatalf("legacy view password should mirror primary channel")
	}
}

func TestEncodeDecodeAndMaskDualChannel(t *testing.T) {
	setting := NormalizeSMTPSetting(SMTPSetting{
		Enabled:                  true,
		OrderNotificationEnabled: true,
		Channels: SMTPChannelsSetting{
			Domestic: SMTPChannelSetting{
				Enabled: true, Host: "smtp.qq.com", Port: 465, Username: "service@qq.com",
				Password: "domestic-secret", From: "service@qq.com", FromName: "喵喵小店", UseSSL: true,
			},
			Overseas: SMTPChannelSetting{
				Enabled: true, Host: "smtp.example.com", Port: 587, Username: "no-reply@miaoxd.icu",
				Password: "overseas-secret", From: "no-reply@miaoxd.icu", FromName: "Shop", UseTLS: true,
			},
		},
		Routing: SMTPRoutingSetting{
			Enabled:         true,
			DefaultChannel:  SMTPChannelDomestic,
			DomesticDomains: []string{"QQ.com", "@163.com", "qq.com"},
			OverseasDomains: []string{"gmail.com", "outlook.com"},
		},
		VerifyCodeRetry: SMTPVerifyCodeRetrySetting{Enabled: true, SwitchOnAttempt: 3, FailoverEnabled: true},
		VerifyCode:      SMTPVerifyCodeSetting{ExpireMinutes: 10, SendIntervalSeconds: 60, MaxAttempts: 5, Length: 6},
	})
	if len(setting.Routing.DomesticDomains) != 2 {
		t.Fatalf("domains should be normalized and deduplicated: %+v", setting.Routing.DomesticDomains)
	}
	encoded := EncodeSMTPSetting(setting)
	if _, hasLegacyPassword := encoded["password"]; hasLegacyPassword {
		t.Fatalf("canonical encoding must not duplicate top-level password")
	}
	fallback := DefaultSMTPSetting(config.EmailConfig{})
	decoded := DecodeSMTPSetting(encoded, fallback)
	if decoded.LegacyMigration != nil {
		t.Fatalf("canonical config should not show migration info")
	}
	if decoded.Channels.Domestic.Password != "domestic-secret" || decoded.Channels.Overseas.Password != "overseas-secret" {
		t.Fatalf("channel passwords lost after roundtrip")
	}
	if decoded.Channels.Domestic.From != "service@qq.com" || decoded.Channels.Overseas.Host != "smtp.example.com" {
		t.Fatalf("channel fields lost after roundtrip")
	}
	if !decoded.Routing.Enabled || decoded.Routing.DefaultChannel != SMTPChannelDomestic || len(decoded.Routing.OverseasDomains) != 2 {
		t.Fatalf("routing lost after roundtrip: %+v", decoded.Routing)
	}
	if decoded.VerifyCodeRetry.SwitchOnAttempt != 3 || !decoded.VerifyCodeRetry.FailoverEnabled {
		t.Fatalf("retry config lost after roundtrip: %+v", decoded.VerifyCodeRetry)
	}

	masked := MaskSMTPSettingForAdmin(decoded)
	channels := masked["channels"].(map[string]interface{})
	domestic := channels["domestic"].(map[string]interface{})
	overseas := channels["overseas"].(map[string]interface{})
	if domestic["password"] != "" || domestic["has_password"] != true || overseas["password"] != "" || overseas["has_password"] != true {
		t.Fatalf("passwords must be masked with has_password flags")
	}
	if _, ok := masked["default_domains"]; !ok {
		t.Fatalf("default domains should be returned to admin UI")
	}
	if _, ok := masked["legacy_migration"]; ok {
		t.Fatalf("canonical mask should not include legacy_migration")
	}
}

func TestApplySMTPSettingPatchDualChannels(t *testing.T) {
	current := DefaultSMTPSetting(config.EmailConfig{
		Enabled: true, Host: "smtp.qq.com", Port: 465, Username: "service@qq.com",
		Password: "domestic-secret", From: "service@qq.com", UseSSL: true,
	})
	enabled := true
	host := "smtp.example.com"
	port := 587
	username := "no-reply@miaoxd.icu"
	password := "overseas-secret"
	from := "no-reply@miaoxd.icu"
	fromName := "Shop"
	useTLS := true
	useSSL := false
	defaultChannel := SMTPChannelDomestic
	routingEnabled := true
	domainsDomestic := []string{"qq.com", "163.com"}
	domainsOverseas := []string{"gmail.com"}
	switchAt := 4
	retryEnabled := true
	failover := true

	updated, err := ApplySMTPSettingPatch(current, SMTPSettingPatch{
		Channels: &SMTPChannelsPatch{
			Domestic: &SMTPChannelPatch{Password: stringPtr(""), Host: stringPtr("smtp.qq.com")},
			Overseas: &SMTPChannelPatch{
				Enabled: &enabled, Host: &host, Port: &port, Username: &username,
				Password: &password, From: &from, FromName: &fromName, UseTLS: &useTLS, UseSSL: &useSSL,
			},
		},
		Routing: &SMTPRoutingPatch{
			Enabled: &routingEnabled, DefaultChannel: &defaultChannel,
			DomesticDomains: &domainsDomestic, OverseasDomains: &domainsOverseas,
		},
		VerifyCodeRetry: &SMTPVerifyCodeRetryPatch{
			Enabled: &retryEnabled, SwitchOnAttempt: &switchAt, FailoverEnabled: &failover,
		},
	})
	if err != nil {
		t.Fatalf("patch failed: %v", err)
	}
	if updated.LegacyMigration != nil {
		t.Fatalf("migration notice must clear after save")
	}
	if updated.Channels.Domestic.Password != "domestic-secret" {
		t.Fatalf("domestic password should be kept when blank, got %q", updated.Channels.Domestic.Password)
	}
	if updated.Channels.Overseas.Password != "overseas-secret" || !updated.Channels.Overseas.Enabled {
		t.Fatalf("overseas channel patch not applied: %+v", updated.Channels.Overseas)
	}
	if updated.VerifyCodeRetry.SwitchOnAttempt != 4 {
		t.Fatalf("switch attempt not updated: %+v", updated.VerifyCodeRetry)
	}
}

func TestValidateSMTPSettingRejectsInvalidDualConfig(t *testing.T) {
	base := SettingsForTest()
	tests := []struct {
		name   string
		mutate func(*SMTPSetting)
	}{
		{"duplicate_domain_across_channels", func(s *SMTPSetting) { s.Routing.OverseasDomains = append(s.Routing.OverseasDomains, "qq.com") }},
		{"invalid_domain", func(s *SMTPSetting) { s.Routing.DomesticDomains = append(s.Routing.DomesticDomains, "bad_domain") }},
		{"domain_without_dot", func(s *SMTPSetting) { s.Routing.DomesticDomains = append(s.Routing.DomesticDomains, "localhost") }},
		{"tls_and_ssl_conflict", func(s *SMTPSetting) { s.Channels.Domestic.UseTLS = true; s.Channels.Domestic.UseSSL = true }},
		{"master_enabled_without_channel", func(s *SMTPSetting) { s.Enabled = true; s.Channels.Domestic.Enabled = false; s.Channels.Overseas.Enabled = false }},
		{"enabled_channel_missing_host", func(s *SMTPSetting) { s.Channels.Domestic.Host = "" }},
		{"enabled_channel_invalid_from", func(s *SMTPSetting) { s.Channels.Domestic.From = "not-an-email" }},
		{"enabled_channel_invalid_port", func(s *SMTPSetting) { s.Channels.Domestic.Port = 70000 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setting := NormalizeSMTPSetting(base)
			tt.mutate(&setting)
			err := ValidateSMTPSetting(setting)
			if err == nil {
				t.Fatalf("expected validation error")
			}
			if !errors.Is(err, ErrSMTPConfigInvalid) {
				t.Fatalf("expected ErrSMTPConfigInvalid, got %v", err)
			}
		})
	}
}

func SettingsForTest() SMTPSetting {
	return NormalizeSMTPSetting(SMTPSetting{
		Enabled:                  true,
		OrderNotificationEnabled: true,
		Channels: SMTPChannelsSetting{
			Domestic: SMTPChannelSetting{Enabled: true, Host: "smtp.qq.com", Port: 465, From: "service@qq.com", UseSSL: true},
			Overseas: SMTPChannelSetting{Enabled: true, Host: "smtp.example.com", Port: 587, From: "service@miaoxd.icu", UseTLS: true},
		},
		Routing: SMTPRoutingSetting{
			Enabled: true, DefaultChannel: SMTPChannelDomestic,
			DomesticDomains: DefaultDomesticSMTPDomains(), OverseasDomains: DefaultOverseasSMTPDomains(),
		},
		VerifyCodeRetry: SMTPVerifyCodeRetrySetting{Enabled: true, SwitchOnAttempt: 3, FailoverEnabled: true},
		VerifyCode:      SMTPVerifyCodeSetting{ExpireMinutes: 10, SendIntervalSeconds: 60, MaxAttempts: 5, Length: 6},
	})
}

func stringPtr(v string) *string { return &v }