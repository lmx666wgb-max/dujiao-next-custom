package withdrawal

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/shopspring/decimal"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func testHTTPResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func testHTTPTransport(t *testing.T, now time.Time) http.RoundTripper {
	t.Helper()
	cst := time.FixedZone("CST", 8*3600)
	today := now.In(cst).Format("2006-01-02")
	sinaTime := now.In(cst).Format("15:04:05")
	return roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Host {
		case "hq.sinajs.cn":
			return testHTTPResponse(`var hq_str_fx_susdcny="` + sinaTime + `,6.6673000000,6.6675000000,6.6650000000,86.0000000000,6.6624000000,6.6710000000,6.6624000000,6.6675000000,在岸人民币,0.0375,0.0025,0.0086,此行情由新浪财经计算得出,0.0000,0.0000,,` + today + `";`), nil
		case "api.fxratesapi.com":
			return testHTTPResponse(`{"success":true,"timestamp":` + decimal.NewFromInt(now.Unix()).String() + `,"date":"` + now.UTC().Format(time.RFC3339) + `","base":"USD","rates":{"CNY":6.6669010182}}`), nil
		case "api.coinlore.net":
			return testHTTPResponse(`{"data":[{"symbol":"USDT","name":"Tether","price_usd":"1.00"}]}`), nil
		case "www.chinamoney.com.cn":
			return testHTTPResponse(`{"data":{"lastDate":"` + now.In(cst).Format("2006-01-02") + ` 9:15"},"records":[{"vrtEName":"USD/CNY","price":"6.7073"}]}`), nil
		case "open.er-api.com":
			return testHTTPResponse(`{"result":"success","time_last_update_unix":` + decimal.NewFromInt(now.Unix()).String() + `,"rates":{"CNY":6.674023}}`), nil
		case "api.frankfurter.app":
			return testHTTPResponse(`{"date":"` + today + `","rates":{"CNY":6.6600}}`), nil
		default:
			return nil, errors.New("unexpected host " + request.URL.Host)
		}
	})
}

func TestRateServiceUsesFreshCrossSources(t *testing.T) {
	now := time.Now()
	transport := testHTTPTransport(t, now)
	service := NewRateService(&http.Client{Transport: transport})
	cfg := DefaultConfig()

	rate, err := service.Get(context.Background(), cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if rate.Status != RateStatusFresh {
		t.Fatalf("status = %s, want fresh", rate.Status)
	}
	if rate.Kind != "cross" {
		t.Fatalf("kind = %s, want cross", rate.Kind)
	}
	if rate.Source != "sina_fx+coinlore" {
		t.Fatalf("source = %s, want sina_fx+coinlore", rate.Source)
	}
	if !rate.MarketRate.Equal(decimal.RequireFromString("6.6674")) {
		t.Fatalf("market rate = %s", rate.MarketRate)
	}
	view := service.View(cfg)
	if view.Kind != "cross" || view.Quality != "consensus" {
		t.Fatalf("view = %+v", view)
	}
	if len(view.Providers) != 6 {
		t.Fatalf("provider statuses = %d", len(view.Providers))
	}
}

func TestRateServiceFallsBackToDailySourceWithoutMarkingFresh(t *testing.T) {
	now := time.Now()
	cst := time.FixedZone("CST", 8*3600)
	oldDate := now.In(cst).AddDate(0, 0, -3).Format("2006-01-02")
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Host {
		case "api.coinlore.net":
			return testHTTPResponse(`{"data":[{"symbol":"USDT","price_usd":"1.00"}]}`), nil
		case "api.frankfurter.app":
			return testHTTPResponse(`{"date":"` + oldDate + `","rates":{"CNY":6.6600}}`), nil
		default:
			return nil, errors.New("live source unavailable")
		}
	})
	service := NewRateService(&http.Client{Transport: transport})
	cfg := DefaultConfig()

	rate, err := service.Get(context.Background(), cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if rate.Status != RateStatusFallback {
		t.Fatalf("status = %s, want fallback", rate.Status)
	}
	if rate.Source != "frankfurter+coinlore" {
		t.Fatalf("source = %s", rate.Source)
	}
}

func TestRateServiceRejectsOutlierAndKeepsLastGood(t *testing.T) {
	now := time.Now()
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		switch request.URL.Host {
		case "hq.sinajs.cn":
			return testHTTPResponse(`var hq_str_fx_susdcny="` + now.In(time.FixedZone("CST", 8*3600)).Format("15:04:05") + `,7.3000000000,7.3000000000,0,0,0,0,0,0,0,0,0,0,0,0,0,0,` + now.In(time.FixedZone("CST", 8*3600)).Format("2006-01-02") + `";`), nil
		case "api.coinlore.net":
			return testHTTPResponse(`{"data":[{"symbol":"USDT","price_usd":"1.00"}]}`), nil
		default:
			return nil, errors.New("only outlier source")
		}
	})
	service := NewRateService(&http.Client{Transport: transport})
	service.storeSnapshot(&rateSnapshot{
		MarketRate:    decimal.RequireFromString("6.6700"),
		Source:        "sina_fx+coinlore",
		Kind:          "cross",
		Status:        RateStatusFresh,
		FetchedAt:     now,
		LastAttemptAt: now,
	})
	cfg := DefaultConfig()

	rate, err := service.Get(context.Background(), cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if rate.Status != RateStatusStale {
		t.Fatalf("status = %s, want stale", rate.Status)
	}
	if !rate.MarketRate.Equal(decimal.RequireFromString("6.6700")) {
		t.Fatalf("last good overwritten: %s", rate.MarketRate)
	}
	view := service.View(cfg)
	if view.Status != RateStatusStale || !strings.Contains(view.Error, "deviation") {
		t.Fatalf("view = %+v", view)
	}
}

func TestRateServiceSingleFlightCoalescesConcurrentRefreshes(t *testing.T) {
	now := time.Now()
	var calls atomic.Int32
	base := testHTTPTransport(t, now)
	transport := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		time.Sleep(50 * time.Millisecond)
		return base.RoundTrip(request)
	})
	service := NewRateService(&http.Client{Transport: transport})
	cfg := DefaultConfig()
	results := make(chan error, 2)
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		go func() {
			<-start
			_, err := service.Get(context.Background(), cfg, true)
			results <- err
		}()
	}
	close(start)
	for i := 0; i < 2; i++ {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 6 {
		t.Fatalf("provider calls = %d, want 6 (one refresh, six providers)", calls.Load())
	}
}

func TestRateSnapshotPersistenceHydratesOnRestart(t *testing.T) {
	settings := &memorySettings{value: jsonmap.JSON(ConfigToMap(DefaultConfig()))}
	service := NewService(settings)
	service.rates.storeSnapshot(&rateSnapshot{
		MarketRate:    decimal.RequireFromString("6.6674"),
		Source:        "sina_fx+coinlore",
		Kind:          "cross",
		Status:        RateStatusFresh,
		Quality:       "consensus",
		FetchedAt:     time.Now(),
		LastAttemptAt: time.Now(),
		AsOf:          time.Now(),
		Providers: []RateProviderStatus{
			{ID: "sina_fx", Role: "live", Pair: "USD/CNY", Rate: "6.6674", Status: "ok"},
		},
	})
	service.persistRateSnapshot()

	restarted := NewService(settings)
	restarted.hydrateRateSnapshot()
	snapshot := restarted.rates.Snapshot()
	if snapshot == nil {
		t.Fatal("expected hydrated snapshot")
	}
	if !snapshot.MarketRate.Equal(decimal.RequireFromString("6.6674")) || snapshot.Source != "sina_fx+coinlore" {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	if len(snapshot.Providers) != 1 || snapshot.Providers[0].ID != "sina_fx" {
		t.Fatalf("providers = %+v", snapshot.Providers)
	}
	if _, ok := settings.snapshots[constants.SettingKeyWithdrawalRateSnapshot]; !ok {
		t.Fatal("snapshot setting was not written")
	}
}

func TestUserQuoteDoesNotTriggerExternalRefresh(t *testing.T) {
	transport := &failingTransport{}
	cfg := DefaultConfig()
	cfg.USDT.RateMode = RateModeAuto
	cfg.USDT.ManualFallbackRate = decimal.Zero
	service := NewService(&memorySettings{value: jsonmap.JSON(ConfigToMap(cfg))})
	service.SetRateService(NewRateService(&http.Client{Transport: transport}))

	_, err := service.Quote(context.Background(), ChannelUSDTTRC20, decimal.RequireFromString("2.00"), CurrencyCNY)
	if !errors.Is(err, ErrRateUnavailable) {
		t.Fatalf("expected rate unavailable, got %v", err)
	}
	if transport.calls.Load() != 0 {
		t.Fatalf("user quote called external API %d times", transport.calls.Load())
	}
}
