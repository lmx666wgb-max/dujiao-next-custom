package withdrawal

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/shopspring/decimal"
)

type memorySettings struct {
	value     jsonmap.JSON
	snapshots map[string]jsonmap.JSON
}

func (m *memorySettings) GetByKey(key string) (jsonmap.JSON, error) {
	if key == constants.SettingKeyWithdrawalRateSnapshot {
		if m.snapshots == nil {
			return jsonmap.JSON{}, nil
		}
		return cloneJSONMap(m.snapshots[key]), nil
	}
	if key != constants.SettingKeyWithdrawalConfig || m.value == nil {
		return jsonmap.JSON{}, nil
	}
	return cloneJSONMap(m.value), nil
}

func (m *memorySettings) Update(key string, value map[string]interface{}) (jsonmap.JSON, error) {
	if key == constants.SettingKeyWithdrawalRateSnapshot {
		if m.snapshots == nil {
			m.snapshots = make(map[string]jsonmap.JSON)
		}
		m.snapshots[key] = jsonmap.JSON(value)
		return m.snapshots[key], nil
	}
	if key != constants.SettingKeyWithdrawalConfig {
		return jsonmap.JSON{}, nil
	}
	m.value = jsonmap.JSON(value)
	return m.value, nil
}

func cloneJSONMap(value jsonmap.JSON) jsonmap.JSON {
	if value == nil {
		return nil
	}
	copy := make(jsonmap.JSON, len(value))
	for key, item := range value {
		copy[key] = item
	}
	return copy
}

func newTestService(cfg Config) *Service {
	return NewService(&memorySettings{value: jsonmap.JSON(ConfigToMap(cfg))})
}

func TestAlipayQuoteUsesEditablePercentFee(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Alipay.MinAmount = decimal.RequireFromString("10.00")
	cfg.Alipay.FeeRate = decimal.RequireFromString("0.06")
	service := newTestService(cfg)

	quote, err := service.Quote(context.Background(), ChannelAlipay, decimal.RequireFromString("10.00"), CurrencyCNY)
	if err != nil {
		t.Fatal(err)
	}
	if !quote.FeeAmount.Equal(decimal.RequireFromString("0.60")) {
		t.Fatalf("fee = %s", quote.FeeAmount)
	}
	if !quote.NetAmount.Equal(decimal.RequireFromString("9.40")) {
		t.Fatalf("net = %s", quote.NetAmount)
	}
	if !quote.DebitAmount.Equal(decimal.RequireFromString("10.00")) {
		t.Fatalf("debit = %s", quote.DebitAmount)
	}

	if _, err := service.Quote(context.Background(), ChannelAlipay, decimal.RequireFromString("9.99"), CurrencyCNY); err == nil {
		t.Fatal("expected amount below minimum")
	}
}

func TestUSDTQuoteUsesManualRateAndFixedFee(t *testing.T) {
	cfg := DefaultConfig()
	cfg.USDT.RateMode = RateModeManual
	cfg.USDT.ManualRate = decimal.RequireFromString("7.0596")
	cfg.USDT.MinAmount = decimal.RequireFromString("2.00")
	cfg.USDT.FeeAmount = decimal.RequireFromString("1.00")
	service := newTestService(cfg)

	quote, err := service.Quote(context.Background(), ChannelUSDTTRC20, decimal.RequireFromString("2.00"), CurrencyCNY)
	if err != nil {
		t.Fatal(err)
	}
	if !quote.FeeAmount.Equal(decimal.RequireFromString("1.00")) {
		t.Fatalf("fee = %s", quote.FeeAmount)
	}
	if !quote.NetAmount.Equal(decimal.RequireFromString("1.00")) {
		t.Fatalf("net = %s", quote.NetAmount)
	}
	if !quote.DebitAmount.Equal(decimal.RequireFromString("14.12")) {
		t.Fatalf("debit = %s", quote.DebitAmount)
	}
	if !quote.EffectiveRate.Equal(decimal.RequireFromString("7.0596")) {
		t.Fatalf("rate = %s", quote.EffectiveRate)
	}
	if quote.RateSource != "manual" {
		t.Fatalf("source = %s", quote.RateSource)
	}

	ten, err := service.Quote(context.Background(), ChannelUSDTTRC20, decimal.RequireFromString("10.00"), CurrencyCNY)
	if err != nil {
		t.Fatal(err)
	}
	if !ten.DebitAmount.Equal(decimal.RequireFromString("70.60")) {
		t.Fatalf("ten debit = %s", ten.DebitAmount)
	}

	usdt, err := service.Quote(context.Background(), ChannelUSDTTRC20, decimal.RequireFromString("2.00"), CurrencyUSDT)
	if err != nil {
		t.Fatal(err)
	}
	if !usdt.DebitAmount.Equal(decimal.RequireFromString("2.00")) {
		t.Fatalf("usdt debit = %s", usdt.DebitAmount)
	}
}

func TestPublicPolicyDoesNotExposeMarketRateOrMarkup(t *testing.T) {
	cfg := DefaultConfig()
	cfg.USDT.RateMode = RateModeManual
	cfg.USDT.ManualRate = decimal.RequireFromString("7.0596")
	policy := newTestService(cfg).PublicPolicy(context.Background())

	if policy.USDT.DisplayRate != "7.0596" {
		t.Fatalf("display rate = %s", policy.USDT.DisplayRate)
	}
	payload, err := json.Marshal(policy)
	if err != nil {
		t.Fatal(err)
	}
	text := string(payload)
	if strings.Contains(text, "market_rate") || strings.Contains(text, "markup_rate") {
		t.Fatalf("policy leaked internals: %s", text)
	}
	if !strings.Contains(text, "display_rate") {
		t.Fatalf("policy missing display rate: %s", text)
	}
}

func TestManualRateServiceBypassesHTTP(t *testing.T) {
	cfg := DefaultConfig()
	cfg.USDT.RateMode = RateModeManual
	cfg.USDT.ManualRate = decimal.RequireFromString("6.80")

	rate, err := NewRateService(nil).Get(context.Background(), cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rate.EffectiveRate.Equal(decimal.RequireFromString("6.80")) {
		t.Fatalf("effective = %s", rate.EffectiveRate)
	}
	if rate.Source != "manual" || rate.Status != RateStatusManual {
		t.Fatalf("source=%s status=%s", rate.Source, rate.Status)
	}

	view := NewRateService(nil).View(cfg)
	if view.Mode != RateModeManual || view.Status != RateStatusManual {
		t.Fatalf("view = %+v", view)
	}
}

func TestEffectiveRateAddsMarkupInAutoMode(t *testing.T) {
	got := effectiveRate(decimal.RequireFromString("6.66"), decimal.RequireFromString("0.06"))
	if !got.Equal(decimal.RequireFromString("7.0596")) {
		t.Fatalf("effective = %s", got)
	}
}

func TestUpdateConfigResetsRateSnapshotWhenModeChanges(t *testing.T) {
	service := newTestService(DefaultConfig())
	service.rates.storeSnapshot(&rateSnapshot{
		MarketRate: decimal.RequireFromString("7.2"),
		Source:     "manual",
		Status:     RateStatusManual,
		FetchedAt:  time.Now(),
	})

	cfg := DefaultConfig()
	cfg.USDT.RateMode = RateModeManual
	cfg.USDT.ManualRate = decimal.RequireFromString("6.8")
	if _, err := service.UpdateConfig(ConfigToMap(cfg)); err != nil {
		t.Fatal(err)
	}
	if service.rates.currentSnapshot() != nil {
		t.Fatal("expected snapshot to be cleared after rate mode change")
	}
}
