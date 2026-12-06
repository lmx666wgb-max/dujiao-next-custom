package withdrawal

import (
	"testing"

	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/shopspring/decimal"
)

func TestDefaultConfigHasEditableWithdrawalNumbers(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Alipay.MinAmount.StringFixed(2) != "10.00" {
		t.Fatalf("alipay min = %s", cfg.Alipay.MinAmount)
	}
	if cfg.Alipay.FeeRate.StringFixed(2) != "0.06" {
		t.Fatalf("alipay fee = %s", cfg.Alipay.FeeRate)
	}
	if cfg.USDT.MinAmount.StringFixed(2) != "2.00" {
		t.Fatalf("usdt min = %s", cfg.USDT.MinAmount)
	}
	if cfg.USDT.FeeAmount.StringFixed(2) != "1.00" {
		t.Fatalf("usdt fee = %s", cfg.USDT.FeeAmount)
	}
	if cfg.USDT.RateMode != RateModeAuto {
		t.Fatalf("rate mode = %s", cfg.USDT.RateMode)
	}
	if cfg.USDT.ManualRate.StringFixed(4) != "7.2000" {
		t.Fatalf("manual rate = %s", cfg.USDT.ManualRate)
	}
}

func TestDecodeConfigKeepsManualRateFields(t *testing.T) {
	cfg := DecodeConfig(jsonmap.JSON{
		"usdt": map[string]interface{}{
			"rate_mode":   "manual",
			"manual_rate": "6.8000",
			"fee_amount":  "1.50",
			"min_amount":  "5.00",
		},
	})
	if cfg.USDT.RateMode != RateModeManual {
		t.Fatalf("rate mode = %s", cfg.USDT.RateMode)
	}
	if !cfg.USDT.ManualRate.Equal(decimal.RequireFromString("6.8")) {
		t.Fatalf("manual rate = %s", cfg.USDT.ManualRate)
	}
	if !cfg.USDT.FeeAmount.Equal(decimal.RequireFromString("1.5")) {
		t.Fatalf("fee = %s", cfg.USDT.FeeAmount)
	}
	if !cfg.USDT.MinAmount.Equal(decimal.RequireFromString("5")) {
		t.Fatalf("min = %s", cfg.USDT.MinAmount)
	}
}

func TestDecodeConfigMissingFieldsFallBackToDefaults(t *testing.T) {
	cfg := DecodeConfig(jsonmap.JSON{"usdt": map[string]interface{}{"enabled": true}})
	if cfg.USDT.RateMode != RateModeAuto || !cfg.USDT.ManualRate.Equal(decimal.RequireFromString("7.2")) {
		t.Fatalf("unexpected defaults: mode=%s manual=%s", cfg.USDT.RateMode, cfg.USDT.ManualRate)
	}
}

func TestValidateConfigRejectsUnknownRateMode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.USDT.RateMode = "fixed"
	if err := ValidateConfig(cfg); err == nil {
		t.Fatal("expected invalid rate mode error")
	}
}

func TestValidateConfigRejectsNonPositiveManualRate(t *testing.T) {
	cfg := DefaultConfig()
	cfg.USDT.RateMode = RateModeManual
	cfg.USDT.ManualRate = decimal.Zero
	if err := ValidateConfig(cfg); err == nil {
		t.Fatal("expected invalid manual rate error")
	}
}
