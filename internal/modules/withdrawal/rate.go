package withdrawal

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"golang.org/x/sync/singleflight"
)

const (
	coingeckoURL   = "https://api.coingecko.com/api/v3/simple/price?ids=tether&vs_currencies=cny"
	erapiURL       = "https://open.er-api.com/v6/latest/USD"
	frankfurterURL = "https://api.frankfurter.app/latest?from=USD&to=CNY"
)

type rateSnapshot struct {
	MarketRate    decimal.Decimal
	Source        string
	Status        string
	Error         string
	FetchedAt     time.Time
	LastAttemptAt time.Time
}

// RateService 负责汇率抓取、主备切换、缓存与异常保护。
type RateService struct {
	client       *http.Client
	mu           sync.RWMutex
	refreshGroup singleflight.Group
	snapshot     *rateSnapshot
}

func NewRateService(client *http.Client) *RateService {
	if client == nil {
		client = &http.Client{Timeout: 5 * time.Second}
	}
	return &RateService{client: client}
}

// Get 返回当前可用汇率。force=true 时忽略新鲜缓存，强制请求外部 API。
// 同一时刻只允许一个外部请求，其余调用共享结果，避免冷启动并发打满上游。
func (s *RateService) Get(ctx context.Context, cfg Config, force bool) (QuoteRate, error) {
	if cfg.USDT.RateMode == RateModeManual {
		return manualQuoteRate(cfg)
	}
	if s == nil {
		return QuoteRate{}, ErrRateUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}

	ch := s.refreshGroup.DoChan("market-rate", func() (interface{}, error) {
		if !force {
			if cached, ok := s.freshSnapshot(cfg); ok {
				return rateFromSnapshot(cached, cfg), nil
			}
		}
		// 共享请求不跟随单个调用方取消，避免一个超时请求把其他等待者一起打断。
		fetchCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return s.refresh(fetchCtx, cfg)
	})

	select {
	case <-ctx.Done():
		return QuoteRate{}, ctx.Err()
	case result := <-ch:
		if result.Err != nil {
			return QuoteRate{}, result.Err
		}
		rate, _ := result.Val.(QuoteRate)
		return rate, nil
	}
}

// GetCached 只读取内存快照，绝不发起外部请求，供用户页面读路径使用。
// 快照超过刷新间隔但仍在 max stale 内时返回 stale，页面可继续展示旧值。
func (s *RateService) GetCached(cfg Config) (QuoteRate, error) {
	if cfg.USDT.RateMode == RateModeManual {
		return manualQuoteRate(cfg)
	}
	if s == nil {
		return QuoteRate{}, ErrRateUnavailable
	}
	snapshot := s.currentSnapshot()
	if snapshot == nil || snapshot.FetchedAt.IsZero() {
		if cfg.USDT.ManualFallbackRate.GreaterThan(decimal.Zero) {
			return QuoteRate{
				MarketRate:    cfg.USDT.ManualFallbackRate,
				MarkupRate:    cfg.USDT.MarkupRate,
				EffectiveRate: effectiveRate(cfg.USDT.ManualFallbackRate, cfg.USDT.MarkupRate),
				Source:        "manual",
				Status:        RateStatusManual,
			}, nil
		}
		return QuoteRate{}, ErrRateUnavailable
	}

	result := *snapshot
	if result.Status == "" {
		result.Status = rateStatusForSource(result.Source)
	}
	if result.Status != RateStatusManual && result.Status != RateStatusUnavailable {
		ttl := refreshTTL(cfg)
		if time.Since(result.FetchedAt) > ttl {
			if result.Status != RateStatusStale {
				result.Status = RateStatusStale
			}
			if result.Error == "" {
				result.Error = "cached rate is stale"
			}
		}
	}
	return rateFromSnapshot(&result, cfg), nil
}

// View 返回后台展示用的最近一次汇率快照，不触发外部请求。
func (s *RateService) View(cfg Config) RateView {
	if cfg.USDT.RateMode == RateModeManual {
		return RateView{
			Mode:          RateModeManual,
			MarketRate:    cfg.USDT.ManualRate,
			MarkupRate:    decimal.Zero,
			EffectiveRate: cfg.USDT.ManualRate,
			Source:        "manual",
			Status:        RateStatusManual,
		}
	}
	snapshot := s.currentSnapshot()
	view := RateView{
		Mode:       cfg.USDT.RateMode,
		MarkupRate: cfg.USDT.MarkupRate,
		Status:     RateStatusUnavailable,
	}
	if snapshot == nil {
		return view
	}
	if snapshot.Status != RateStatusManual && snapshot.Status != RateStatusUnavailable {
		if time.Since(snapshot.FetchedAt) > refreshTTL(cfg) {
			snapshot.Status = RateStatusStale
		}
	}
	view.MarketRate = snapshot.MarketRate
	view.EffectiveRate = effectiveRate(snapshot.MarketRate, cfg.USDT.MarkupRate)
	view.Source = snapshot.Source
	view.Status = snapshot.Status
	view.Error = snapshot.Error
	fetchedAt := snapshot.FetchedAt
	view.FetchedAt = &fetchedAt
	return view
}

func (s *RateService) refresh(ctx context.Context, cfg Config) (QuoteRate, error) {
	now := time.Now()
	market, source, fetchErr := s.fetchMarketRate(ctx)
	if fetchErr == nil {
		if err := validateMarketRate(market, s.lastMarketRate(), cfg.USDT.MaxDeviationRate); err != nil {
			fetchErr = err
		} else {
			snapshot := &rateSnapshot{
				MarketRate:    market,
				Source:        source,
				Status:        rateStatusForSource(source),
				FetchedAt:     now,
				LastAttemptAt: now,
			}
			s.storeSnapshot(snapshot)
			return rateFromSnapshot(snapshot, cfg), nil
		}
	}

	// 外部 API 全失败：优先使用未超过 max stale 的缓存，再用后台手工兜底价。
	if cached := s.currentSnapshot(); cached != nil && !cached.FetchedAt.IsZero() {
		age := now.Sub(cached.FetchedAt)
		if age >= 0 && age <= time.Duration(cfg.USDT.MaxStaleSeconds)*time.Second {
			stale := *cached
			stale.Status = RateStatusStale
			stale.Error = errorText(fetchErr)
			stale.LastAttemptAt = now
			// 记录最近尝试时间，刷新间隔内不再重复打上游；FetchedAt 仍保留真实旧值。
			s.storeSnapshot(&stale)
			return rateFromSnapshot(&stale, cfg), nil
		}
	}

	if cfg.USDT.ManualFallbackRate.GreaterThan(decimal.Zero) {
		snapshot := &rateSnapshot{
			MarketRate:    cfg.USDT.ManualFallbackRate,
			Source:        "manual",
			Status:        RateStatusManual,
			Error:         errorText(fetchErr),
			FetchedAt:     now,
			LastAttemptAt: now,
		}
		s.storeSnapshot(snapshot)
		return rateFromSnapshot(snapshot, cfg), nil
	}

	return QuoteRate{}, fmt.Errorf("%w: %s", ErrRateUnavailable, errorText(fetchErr))
}

func (s *RateService) freshSnapshot(cfg Config) (*rateSnapshot, bool) {
	snapshot := s.currentSnapshot()
	if snapshot == nil || snapshot.FetchedAt.IsZero() {
		return nil, false
	}
	lastAttempt := snapshot.LastAttemptAt
	if lastAttempt.IsZero() {
		lastAttempt = snapshot.FetchedAt
	}
	if time.Since(lastAttempt) <= refreshTTL(cfg) {
		copy := *snapshot
		return &copy, true
	}
	return nil, false
}

func refreshTTL(cfg Config) time.Duration {
	ttl := time.Duration(cfg.USDT.RefreshSeconds) * time.Second
	if ttl < time.Minute {
		return time.Minute
	}
	return ttl
}

func (s *RateService) currentSnapshot() *rateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.snapshot == nil {
		return nil
	}
	copy := *s.snapshot
	return &copy
}

func (s *RateService) lastMarketRate() decimal.Decimal {
	snapshot := s.currentSnapshot()
	if snapshot == nil {
		return decimal.Zero
	}
	return snapshot.MarketRate
}

func (s *RateService) storeSnapshot(snapshot *rateSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := *snapshot
	s.snapshot = &copy
}

// Reset 清空内存快照；切换自动/手工模式后避免继续复用旧的兜底价格。
func (s *RateService) Reset() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot = nil
}

func (s *RateService) fetchMarketRate(ctx context.Context) (decimal.Decimal, string, error) {
	primaryCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	rate, err := s.fetchCoinGecko(primaryCtx)
	cancel()
	if err == nil {
		return rate, "coingecko", nil
	}

	frankfurterCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	rate, frankfurterErr := s.fetchFrankfurter(frankfurterCtx)
	cancel()
	if frankfurterErr == nil {
		return rate, "frankfurter", nil
	}

	fallbackCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	rate, fallbackErr := s.fetchERAPI(fallbackCtx)
	cancel()
	if fallbackErr == nil {
		return rate, "erapi", nil
	}
	return decimal.Zero, "", fmt.Errorf("coingecko: %v; frankfurter: %v; erapi: %v", err, frankfurterErr, fallbackErr)
}

func (s *RateService) fetchCoinGecko(ctx context.Context) (decimal.Decimal, error) {
	var payload struct {
		Tether struct {
			CNY json.Number `json:"cny"`
		} `json:"tether"`
	}
	if err := s.getJSON(ctx, coingeckoURL, &payload); err != nil {
		return decimal.Zero, err
	}
	return decimal.NewFromString(payload.Tether.CNY.String())
}

func (s *RateService) fetchERAPI(ctx context.Context) (decimal.Decimal, error) {
	var payload struct {
		Result string                 `json:"result"`
		Rates  map[string]json.Number `json:"rates"`
	}
	if err := s.getJSON(ctx, erapiURL, &payload); err != nil {
		return decimal.Zero, err
	}
	if payload.Result != "" && !strings.EqualFold(payload.Result, "success") {
		return decimal.Zero, fmt.Errorf("erapi result=%s", payload.Result)
	}
	value, ok := payload.Rates["CNY"]
	if !ok {
		return decimal.Zero, fmt.Errorf("erapi missing CNY rate")
	}
	return decimal.NewFromString(value.String())
}

func (s *RateService) fetchFrankfurter(ctx context.Context) (decimal.Decimal, error) {
	var payload struct {
		Rates map[string]json.Number `json:"rates"`
	}
	if err := s.getJSON(ctx, frankfurterURL, &payload); err != nil {
		return decimal.Zero, err
	}
	value, ok := payload.Rates["CNY"]
	if !ok {
		return decimal.Zero, fmt.Errorf("frankfurter missing CNY rate")
	}
	return decimal.NewFromString(value.String())
}

func (s *RateService) getJSON(ctx context.Context, url string, target interface{}) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	response, err := s.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1024))
		return fmt.Errorf("http status %d", response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 1024*1024)).Decode(target)
}

func validateMarketRate(rate, previous, maxDeviation decimal.Decimal) error {
	if rate.LessThan(decimal.NewFromInt(1)) || rate.GreaterThan(decimal.NewFromInt(50)) {
		return fmt.Errorf("market rate %.8s out of range", rate.String())
	}
	if previous.GreaterThan(decimal.Zero) && maxDeviation.GreaterThan(decimal.Zero) {
		deviation := rate.Sub(previous).Abs().Div(previous)
		if deviation.GreaterThan(maxDeviation) {
			return fmt.Errorf("market rate deviation %s exceeds %s", deviation.StringFixed(4), maxDeviation.StringFixed(4))
		}
	}
	return nil
}

func manualQuoteRate(cfg Config) (QuoteRate, error) {
	if cfg.USDT.ManualRate.LessThanOrEqual(decimal.Zero) {
		return QuoteRate{}, ErrRateUnavailable
	}
	return QuoteRate{
		MarketRate:    cfg.USDT.ManualRate,
		MarkupRate:    decimal.Zero,
		EffectiveRate: cfg.USDT.ManualRate,
		Source:        "manual",
		Status:        RateStatusManual,
	}, nil
}

func rateFromSnapshot(snapshot *rateSnapshot, cfg Config) QuoteRate {
	if snapshot == nil {
		return QuoteRate{}
	}
	return QuoteRate{
		MarketRate:    snapshot.MarketRate,
		MarkupRate:    cfg.USDT.MarkupRate,
		EffectiveRate: effectiveRate(snapshot.MarketRate, cfg.USDT.MarkupRate),
		Source:        snapshot.Source,
		Status:        snapshot.Status,
		FetchedAt:     snapshot.FetchedAt,
		Error:         snapshot.Error,
	}
}

func effectiveRate(market, markup decimal.Decimal) decimal.Decimal {
	return market.Mul(decimal.NewFromInt(1).Add(markup)).Round(8)
}

func rateStatusForSource(source string) string {
	if source == "erapi" || source == "frankfurter" {
		return RateStatusFallback
	}
	return RateStatusFresh
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
