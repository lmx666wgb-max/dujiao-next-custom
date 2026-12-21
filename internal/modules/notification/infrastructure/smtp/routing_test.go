package smtp

import (
	"errors"
	"strings"
	"testing"

	"github.com/dujiao-next/internal/config"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/mailbrand"
)

type deliveredCall struct {
	channel      string
	channelCfg   config.SMTPChannelConfig
	envelopeFrom string
	toEmail      string
	msg          string
}

func dualChannelConfig() config.EmailConfig {
	return config.EmailConfig{
		Enabled: true,
		Channels: config.EmailChannelsConfig{
			Domestic: config.SMTPChannelConfig{
				Enabled: true, Host: "smtp.qq.com", Port: 465,
				Username: "service@qq.com", Password: "dom-secret",
				From: "service@qq.com", FromName: "国内店", UseSSL: true,
			},
			Overseas: config.SMTPChannelConfig{
				Enabled: true, Host: "smtp.overseas.example", Port: 587,
				Username: "no-reply@miaoxd.icu", Password: "ov-secret",
				From: "no-reply@miaoxd.icu", FromName: "Overseas Shop", UseTLS: true,
			},
		},
		Routing: config.SMTPRoutingConfig{
			Enabled:         true,
			DefaultChannel:  settingsmessaging.SMTPChannelDomestic,
			DomesticDomains: settingsmessaging.DefaultDomesticSMTPDomains(),
			OverseasDomains: settingsmessaging.DefaultOverseasSMTPDomains(),
		},
		VerifyCodeRetry: config.VerifyCodeRetryConfig{
			Enabled:         true,
			SwitchOnAttempt: 3,
			FailoverEnabled: true,
		},
		VerifyCode: config.VerifyCodeConfig{ExpireMinutes: 10, SendIntervalSeconds: 60, MaxAttempts: 5, Length: 6},
	}
}

func newRoutingTestService(cfg *config.EmailConfig, failByChannel map[string]error) (*Service, *[]deliveredCall) {
	calls := &[]deliveredCall{}
	svc := New(cfg)
	svc.deliverFn = func(channel string, channelCfg config.SMTPChannelConfig, envelopeFrom, toEmail string, msg []byte) error {
		*calls = append(*calls, deliveredCall{
			channel: channel, channelCfg: channelCfg, envelopeFrom: envelopeFrom, toEmail: toEmail, msg: string(msg),
		})
		if failByChannel != nil {
			if err := failByChannel[channel]; err != nil {
				return err
			}
		}
		return nil
	}
	return svc, calls
}

func TestSendRoutesRecipientsByDomainAndDefault(t *testing.T) {
	tests := []struct {
		name         string
		to           string
		mutate       func(*config.EmailConfig)
		wantChannel  string
		wantReason   string
		wantMatched  string
		wantEnvelope string
	}{
		{"qq_domestic", "buyer@qq.com", nil, settingsmessaging.SMTPChannelDomestic, RouteReasonDomainMatch, "qq.com", "service@qq.com"},
		{"vip_qq_subdomain_longest", "buyer@vip.qq.com", nil, settingsmessaging.SMTPChannelDomestic, RouteReasonDomainMatch, "vip.qq.com", "service@qq.com"},
		{"notqq_unknown_default", "buyer@notqq.com", nil, settingsmessaging.SMTPChannelDomestic, RouteReasonUnknownDefault, "", "service@qq.com"},
		{"gmail_overseas", "buyer@gmail.com", nil, settingsmessaging.SMTPChannelOverseas, RouteReasonDomainMatch, "gmail.com", "no-reply@miaoxd.icu"},
		{"gmail_subdomain_overseas", "buyer@mail.gmail.com", nil, settingsmessaging.SMTPChannelOverseas, RouteReasonDomainMatch, "gmail.com", "no-reply@miaoxd.icu"},
		{"unknown_default_overseas", "buyer@company.cn", func(c *config.EmailConfig) {
			c.Routing.DefaultChannel = settingsmessaging.SMTPChannelOverseas
		}, settingsmessaging.SMTPChannelOverseas, RouteReasonUnknownDefault, "", "no-reply@miaoxd.icu"},
		{"routing_disabled_uses_default", "buyer@gmail.com", func(c *config.EmailConfig) {
			c.Routing.Enabled = false
			c.Routing.DefaultChannel = settingsmessaging.SMTPChannelDomestic
		}, settingsmessaging.SMTPChannelDomestic, RouteReasonRoutingDisabled, "", "service@qq.com"},
		{"custom_rules", "buyer@mail.corp.com", func(c *config.EmailConfig) {
			c.Routing.DomesticDomains = append(c.Routing.DomesticDomains, "corp.cn")
			c.Routing.OverseasDomains = append(c.Routing.OverseasDomains, "corp.com")
		}, settingsmessaging.SMTPChannelOverseas, RouteReasonDomainMatch, "corp.com", "no-reply@miaoxd.icu"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := dualChannelConfig()
			if tt.mutate != nil {
				tt.mutate(&cfg)
			}
			svc, calls := newRoutingTestService(&cfg, nil)
			result, err := svc.SendCustomEmailWithResult(tt.to, "subject", "body", "auto")
			if err != nil {
				t.Fatalf("send failed: %v", err)
			}
			if result.Channel != tt.wantChannel || result.PrimaryChannel != tt.wantChannel ||
				result.Reason != tt.wantReason || result.MatchedDomain != tt.wantMatched {
				t.Fatalf("unexpected route result: %+v", result)
			}
			if result.FailoverUsed || len(*calls) != 1 {
				t.Fatalf("expected single delivery, calls=%d result=%+v", len(*calls), result)
			}
			if (*calls)[0].channel != tt.wantChannel || (*calls)[0].envelopeFrom != tt.wantEnvelope {
				t.Fatalf("unexpected delivery call: %+v", (*calls)[0])
			}
			if !strings.Contains((*calls)[0].msg, tt.wantEnvelope) {
				t.Fatalf("message should use channel from address %s", tt.wantEnvelope)
			}
		})
	}
}

func TestSingleChannelAlwaysUsedForAllRecipients(t *testing.T) {
	t.Run("only_domestic_active", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Overseas.Enabled = false
		svc, calls := newRoutingTestService(&cfg, nil)
		result, err := svc.SendCustomEmailWithResult("buyer@gmail.com", "s", "b", "auto")
		if err != nil {
			t.Fatalf("send failed: %v", err)
		}
		if result.Channel != settingsmessaging.SMTPChannelDomestic || result.Reason != RouteReasonSingleChannel {
			t.Fatalf("unexpected route: %+v", result)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelDomestic {
			t.Fatalf("expected domestic delivery, got %+v", *calls)
		}

		// preferBackup 在单通道下也不切换。
		*calls = (*calls)[:0]
		if err := svc.SendVerifyCodeWithChannelPreference("buyer@gmail.com", "123456", "register", "zh-CN", mailbrand.Brand{}, true); err != nil {
			t.Fatalf("send verify code failed: %v", err)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelDomestic {
			t.Fatalf("single channel must ignore preferBackup, got %+v", *calls)
		}
	})

	t.Run("only_overseas_active", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Domestic.Enabled = false
		svc, calls := newRoutingTestService(&cfg, nil)
		result, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if err != nil {
			t.Fatalf("send failed: %v", err)
		}
		if result.Channel != settingsmessaging.SMTPChannelOverseas || result.Reason != RouteReasonSingleChannel {
			t.Fatalf("unexpected route: %+v", result)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelOverseas {
			t.Fatalf("expected overseas delivery, got %+v", *calls)
		}
	})
}

func TestVerifyCodePreferBackupSwitchesToOtherChannel(t *testing.T) {
	t.Run("switch_enabled", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, nil)
		if err := svc.SendVerifyCodeWithChannelPreference("buyer@qq.com", "123456", "register", "zh-CN", mailbrand.Brand{}, true); err != nil {
			t.Fatalf("send verify code failed: %v", err)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelOverseas {
			t.Fatalf("expected overseas backup channel, got %+v", *calls)
		}
		if (*calls)[0].channelCfg.Password != "ov-secret" {
			t.Fatalf("backup channel config not used")
		}
	})

	t.Run("switch_disabled_ignores_prefer_backup", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.VerifyCodeRetry.Enabled = false
		svc, calls := newRoutingTestService(&cfg, nil)
		if err := svc.SendVerifyCodeWithChannelPreference("buyer@qq.com", "123456", "register", "zh-CN", mailbrand.Brand{}, true); err != nil {
			t.Fatalf("send verify code failed: %v", err)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelDomestic {
			t.Fatalf("disabled retry switch must keep main channel, got %+v", *calls)
		}
	})
}

func TestSMTPFailoverRetriesOtherChannelOnce(t *testing.T) {
	t.Run("primary_fails_backup_succeeds", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, map[string]error{
			settingsmessaging.SMTPChannelDomestic: errors.New("primary connection refused"),
		})
		result, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if err != nil {
			t.Fatalf("expected failover success, got %v", err)
		}
		if !result.FailoverUsed || result.PrimaryChannel != settingsmessaging.SMTPChannelDomestic || result.Channel != settingsmessaging.SMTPChannelOverseas {
			t.Fatalf("unexpected failover result: %+v", result)
		}
		if len(*calls) != 2 || (*calls)[0].channel != settingsmessaging.SMTPChannelDomestic || (*calls)[1].channel != settingsmessaging.SMTPChannelOverseas {
			t.Fatalf("unexpected failover calls: %+v", *calls)
		}
	})

	t.Run("both_fail_returns_joined_error", func(t *testing.T) {
		cfg := dualChannelConfig()
		errPrimary := errors.New("primary connection refused")
		errBackup := errors.New("backup connection timed out")
		svc, calls := newRoutingTestService(&cfg, map[string]error{
			settingsmessaging.SMTPChannelDomestic: errPrimary,
			settingsmessaging.SMTPChannelOverseas: errBackup,
		})
		result, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if err == nil {
			t.Fatalf("expected error when both channels fail")
		}
		if !errors.Is(err, errPrimary) || !errors.Is(err, errBackup) {
			t.Fatalf("joined error should retain both causes: %v", err)
		}
		if !result.FailoverUsed || len(*calls) != 2 {
			t.Fatalf("expected exactly two attempts, calls=%d result=%+v", len(*calls), result)
		}
	})

	t.Run("failover_disabled", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.VerifyCodeRetry.FailoverEnabled = false
		errPrimary := errors.New("primary connection refused")
		svc, calls := newRoutingTestService(&cfg, map[string]error{
			settingsmessaging.SMTPChannelDomestic: errPrimary,
		})
		_, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if !errors.Is(err, errPrimary) {
			t.Fatalf("expected primary error, got %v", err)
		}
		if len(*calls) != 1 {
			t.Fatalf("failover disabled should not retry, calls=%+v", *calls)
		}
	})

	t.Run("recipient_rejected_not_retried", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, map[string]error{
			settingsmessaging.SMTPChannelDomestic: errors.New("550 5.1.1 recipient address rejected"),
		})
		_, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if !errors.Is(err, notificationcontract.ErrEmailRecipientRejected) {
			t.Fatalf("expected recipient rejected error, got %v", err)
		}
		if len(*calls) != 1 {
			t.Fatalf("recipient rejected should not failover, calls=%+v", *calls)
		}
	})

	t.Run("single_channel_does_not_failover", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Overseas.Enabled = false
		errPrimary := errors.New("primary connection refused")
		svc, calls := newRoutingTestService(&cfg, map[string]error{
			settingsmessaging.SMTPChannelDomestic: errPrimary,
		})
		_, err := svc.SendCustomEmailWithResult("buyer@gmail.com", "s", "b", "auto")
		if !errors.Is(err, errPrimary) {
			t.Fatalf("expected primary error, got %v", err)
		}
		if len(*calls) != 1 {
			t.Fatalf("single channel cannot failover, calls=%+v", *calls)
		}
	})

	t.Run("preferred_backup_fails_failover_to_primary", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, map[string]error{
			settingsmessaging.SMTPChannelOverseas: errors.New("backup connection refused"),
		})
		if err := svc.SendVerifyCodeWithChannelPreference("buyer@qq.com", "123456", "register", "zh-CN", mailbrand.Brand{}, true); err != nil {
			t.Fatalf("expected failover to primary channel, got %v", err)
		}
		if len(*calls) != 2 || (*calls)[0].channel != settingsmessaging.SMTPChannelOverseas || (*calls)[1].channel != settingsmessaging.SMTPChannelDomestic {
			t.Fatalf("unexpected calls: %+v", *calls)
		}
	})
}

func TestSendCustomEmailWithResultForcedChannel(t *testing.T) {
	t.Run("force_domestic_even_for_gmail", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, nil)
		result, err := svc.SendCustomEmailWithResult("tester@gmail.com", "s", "b", "domestic")
		if err != nil {
			t.Fatalf("forced domestic send failed: %v", err)
		}
		if result.Channel != settingsmessaging.SMTPChannelDomestic || result.Reason != RouteReasonForcedChannel ||
			result.RecipientDomain != "gmail.com" {
			t.Fatalf("unexpected forced result: %+v", result)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelDomestic {
			t.Fatalf("unexpected calls: %+v", *calls)
		}
	})

	t.Run("force_overseas_even_for_qq", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, nil)
		result, err := svc.SendCustomEmailWithResult("tester@qq.com", "s", "b", "overseas")
		if err != nil {
			t.Fatalf("forced overseas send failed: %v", err)
		}
		if result.Channel != settingsmessaging.SMTPChannelOverseas || len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelOverseas {
			t.Fatalf("unexpected forced overseas result=%+v calls=%+v", result, *calls)
		}
	})

	t.Run("force_disabled_but_complete_channel_allowed", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Domestic.Enabled = false
		svc, calls := newRoutingTestService(&cfg, nil)
		_, err := svc.SendCustomEmailWithResult("tester@gmail.com", "s", "b", "domestic")
		if err != nil {
			t.Fatalf("forced test should allow complete disabled channel: %v", err)
		}
		if len(*calls) != 1 || (*calls)[0].channel != settingsmessaging.SMTPChannelDomestic {
			t.Fatalf("unexpected calls: %+v", *calls)
		}
	})

	t.Run("force_incomplete_channel_not_configured", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Domestic.Host = ""
		svc, calls := newRoutingTestService(&cfg, nil)
		_, err := svc.SendCustomEmailWithResult("tester@gmail.com", "s", "b", "domestic")
		if !errors.Is(err, notificationcontract.ErrEmailNotConfigured) {
			t.Fatalf("expected ErrEmailNotConfigured, got %v", err)
		}
		if len(*calls) != 0 {
			t.Fatalf("incomplete channel should not attempt delivery")
		}
	})

	t.Run("invalid_email_rejected", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, nil)
		_, err := svc.SendCustomEmailWithResult("not-an-email", "s", "b", "auto")
		if !errors.Is(err, notificationcontract.ErrInvalidEmail) {
			t.Fatalf("expected ErrInvalidEmail, got %v", err)
		}
		if len(*calls) != 0 {
			t.Fatalf("invalid email should not attempt delivery")
		}
	})

	t.Run("unknown_mode_falls_back_to_auto", func(t *testing.T) {
		cfg := dualChannelConfig()
		svc, calls := newRoutingTestService(&cfg, nil)
		result, err := svc.SendCustomEmailWithResult("tester@gmail.com", "s", "b", "something-else")
		if err != nil {
			t.Fatalf("auto fallback failed: %v", err)
		}
		if result.Channel != settingsmessaging.SMTPChannelOverseas || len(*calls) != 1 {
			t.Fatalf("unknown mode should use auto routing: result=%+v calls=%+v", result, *calls)
		}
	})
}

func TestSendErrorsForDisabledAndUnconfiguredChannels(t *testing.T) {
	t.Run("service_disabled", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Enabled = false
		svc, calls := newRoutingTestService(&cfg, nil)
		_, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if !errors.Is(err, notificationcontract.ErrEmailServiceDisabled) {
			t.Fatalf("expected disabled error, got %v", err)
		}
		if len(*calls) != 0 {
			t.Fatalf("should not deliver when disabled")
		}
	})

	t.Run("no_ready_channel", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Domestic.Enabled = false
		cfg.Channels.Overseas.Enabled = false
		svc, calls := newRoutingTestService(&cfg, nil)
		_, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if !errors.Is(err, notificationcontract.ErrEmailNotConfigured) {
			t.Fatalf("expected not configured error, got %v", err)
		}
		if len(*calls) != 0 {
			t.Fatalf("should not deliver without active channel")
		}
	})

	t.Run("enabled_channel_without_host_not_ready", func(t *testing.T) {
		cfg := dualChannelConfig()
		cfg.Channels.Domestic.Host = ""
		cfg.Channels.Overseas.Enabled = false
		svc, _ := newRoutingTestService(&cfg, nil)
		_, err := svc.SendCustomEmailWithResult("buyer@qq.com", "s", "b", "auto")
		if !errors.Is(err, notificationcontract.ErrEmailNotConfigured) {
			t.Fatalf("expected not configured error, got %v", err)
		}
	})
}

func TestLegacyEmailConfigRuntimeCompatibility(t *testing.T) {
	cfg := config.EmailConfig{
		Enabled: true, Host: "smtp.qq.com", Port: 465, Username: "service@qq.com",
		Password: "secret", From: "service@qq.com", FromName: "Shop", UseSSL: true,
		VerifyCode: config.VerifyCodeConfig{ExpireMinutes: 10, SendIntervalSeconds: 60, MaxAttempts: 5, Length: 6},
	}
	svc, calls := newRoutingTestService(&cfg, nil)
	result, err := svc.SendCustomEmailWithResult("buyer@gmail.com", "s", "b", "auto")
	if err != nil {
		t.Fatalf("legacy config send failed: %v", err)
	}
	if result.Channel != settingsmessaging.SMTPChannelDomestic || result.Reason != RouteReasonSingleChannel {
		t.Fatalf("legacy config should act as single domestic channel: %+v", result)
	}
	if len(*calls) != 1 || (*calls)[0].channelCfg.Host != "smtp.qq.com" {
		t.Fatalf("legacy channel config not used: %+v", *calls)
	}
}