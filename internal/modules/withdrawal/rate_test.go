package withdrawal

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

type failingTransport struct {
	calls atomic.Int32
}

func (t *failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	t.calls.Add(1)
	return nil, errors.New("network disabled")
}

func TestGetCachedNeverFetchesWhenSnapshotMissing(t *testing.T) {
	transport := &failingTransport{}
	rates := NewRateService(&http.Client{Transport: transport})
	cfg := DefaultConfig()
	cfg.USDT.ManualFallbackRate = decimal.Zero

	if _, err := rates.GetCached(cfg); !errors.Is(err, ErrRateUnavailable) {
		t.Fatalf("expected rate unavailable, got %v", err)
	}
	if transport.calls.Load() != 0 {
		t.Fatalf("GetCached must not call external API, calls=%d", transport.calls.Load())
	}
}

func TestGetCachedReturnsStaleSnapshotWithoutFetching(t *testing.T) {
	transport := &failingTransport{}
	rates := NewRateService(&http.Client{Transport: transport})
	cfg := DefaultConfig()
	old := time.Now().Add(-10 * time.Minute)
	rates.storeSnapshot(&rateSnapshot{
		MarketRate:    decimal.RequireFromString("7.20"),
		Source:        "coingecko",
		Status:        RateStatusFresh,
		FetchedAt:     old,
		LastAttemptAt: old,
	})

	rate, err := rates.GetCached(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if rate.Status != RateStatusStale {
		t.Fatalf("status = %s, want stale", rate.Status)
	}
	if !rate.EffectiveRate.Equal(decimal.RequireFromString("7.632")) {
		t.Fatalf("effective = %s", rate.EffectiveRate)
	}
	if transport.calls.Load() != 0 {
		t.Fatalf("GetCached must not call external API, calls=%d", transport.calls.Load())
	}
}

func TestPublicPolicyUsesCachedRateOnly(t *testing.T) {
	transport := &failingTransport{}
	service := NewService(&memorySettings{value: map[string]interface{}(ConfigToMap(DefaultConfig()))})
	service.SetRateService(NewRateService(&http.Client{Transport: transport}))
	service.rates.storeSnapshot(&rateSnapshot{
		MarketRate:    decimal.RequireFromString("7.20"),
		Source:        "coingecko",
		Status:        RateStatusFresh,
		FetchedAt:     time.Now(),
		LastAttemptAt: time.Now(),
	})

	start := time.Now()
	policy := service.PublicPolicy(context.Background())
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("PublicPolicy blocked for %s", elapsed)
	}
	if !policy.USDT.Enabled || policy.USDT.RateStatus != RateStatusFresh {
		t.Fatalf("policy = %+v", policy.USDT)
	}
	if policy.USDT.DisplayRate != "7.6320" {
		t.Fatalf("display rate = %s", policy.USDT.DisplayRate)
	}
	if transport.calls.Load() != 0 {
		t.Fatalf("PublicPolicy must not call external API, calls=%d", transport.calls.Load())
	}
}

func TestValidateConfigRejectsFractionalMinimum(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Alipay.MinAmount = decimal.RequireFromString("9.99")
	if err := ValidateConfig(cfg); !errors.Is(err, ErrConfigInvalid) {
		t.Fatalf("expected invalid config, got %v", err)
	}
}
