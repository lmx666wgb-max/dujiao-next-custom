package withdrawal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shopspring/decimal"
	"golang.org/x/sync/singleflight"
)

const (
	sinaFXURL      = "https://hq.sinajs.cn/list=fx_susdcny"
	fxRatesAPIURL  = "https://api.fxratesapi.com/latest?base=USD&currencies=CNY"
	coinLoreURL    = "https://api.coinlore.net/api/tickers/?start=0&limit=100"
	chinaMoneyURL  = "https://www.chinamoney.com.cn/r/cms/www/chinamoney/data/fx/ccpr.json"
	erapiURL       = "https://open.er-api.com/v6/latest/USD"
	frankfurterURL = "https://api.frankfurter.app/latest?from=USD&to=CNY"

	rateProviderRoleLive     = "live"
	rateProviderRoleFallback = "fallback"
	rateProviderRoleAnchor   = "anchor"

	rateProviderKindUSDCNY    = "usd_cny"
	rateProviderKindUSDTCNY   = "usdt_cny"
	rateProviderKindUSDTUSD   = "usdt_usd"
	rateProviderKindAnchor    = "anchor"
	rateProviderKindSynthetic = "synthetic"

	providerStatusOK      = "ok"
	providerStatusTimeout = "timeout"
	providerStatusError   = "error"
	providerStatusOpen    = "open"

	rateCandidateFresh    = "fresh"
	rateCandidateFallback = "fallback"
)

var (
	sinaRatePattern = regexp.MustCompile(`hq_str_fx_susdcny="([^"]*)"`)
	sinaDatePattern = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	sinaTimePattern = regexp.MustCompile(`^\d{2}:\d{2}:\d{2}$`)
)

type rateSnapshot struct {
	MarketRate    decimal.Decimal
	Source        string
	Kind          string
	Status        string
	Quality       string
	Warning       string
	Error         string
	FetchedAt     time.Time
	LastAttemptAt time.Time
	AsOf          time.Time
	Providers     []RateProviderStatus
}

type rateQuote struct {
	Rate decimal.Decimal
	AsOf time.Time
	Kind string
}

type rateProvider struct {
	ID      string
	Role    string
	Pair    string
	Kind    string
	Timeout time.Duration
	Fetch   func(context.Context) (rateQuote, error)
}

type providerOutcome struct {
	spec      rateProvider
	quote     rateQuote
	err       error
	latency   time.Duration
	skipped   bool
	attemptAt time.Time
}

type providerHealth struct {
	failures  int
	openUntil time.Time
	lastError string
}

type rateCandidate struct {
	rate     decimal.Decimal
	source   string
	kind     string
	status   string
	quality  string
	warning  string
	asOf     time.Time
	latency  time.Duration
	provider []string
}

// RateService 负责汇率抓取、多源合成、质量保护、缓存与异常保护。
type RateService struct {
	client       *http.Client
	mu           sync.RWMutex
	refreshMu    sync.Mutex
	refreshGroup singleflight.Group
	snapshot     *rateSnapshot
	providers    []rateProvider
	health       map[string]*providerHealth
	pendingRate  decimal.Decimal
	pendingCount int
}

func NewRateService(client *http.Client) *RateService {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	service := &RateService{
		client: client,
		health: make(map[string]*providerHealth),
	}
	service.providers = []rateProvider{
		{ID: "sina_fx", Role: rateProviderRoleLive, Pair: "USD/CNY", Kind: rateProviderKindUSDCNY, Timeout: 1800 * time.Millisecond, Fetch: service.fetchSinaFX},
		{ID: "fxratesapi", Role: rateProviderRoleLive, Pair: "USD/CNY", Kind: rateProviderKindUSDCNY, Timeout: 2500 * time.Millisecond, Fetch: service.fetchFXRatesAPI},
		{ID: "coinlore", Role: rateProviderRoleLive, Pair: "USDT/USD", Kind: rateProviderKindUSDTUSD, Timeout: 2500 * time.Millisecond, Fetch: service.fetchCoinLore},
		{ID: "chinamoney", Role: rateProviderRoleAnchor, Pair: "USD/CNY", Kind: rateProviderKindAnchor, Timeout: 1800 * time.Millisecond, Fetch: service.fetchChinaMoney},
		{ID: "erapi", Role: rateProviderRoleFallback, Pair: "USD/CNY", Kind: rateProviderKindUSDCNY, Timeout: 2500 * time.Millisecond, Fetch: service.fetchERAPI},
		{ID: "frankfurter", Role: rateProviderRoleFallback, Pair: "USD/CNY", Kind: rateProviderKindUSDCNY, Timeout: 2500 * time.Millisecond, Fetch: service.fetchFrankfurter},
	}
	return service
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

	key := "market-rate-auto"
	if force {
		key = "market-rate-force"
	}
	ch := s.refreshGroup.DoChan(key, func() (interface{}, error) {
		if !force {
			if cached, ok := s.freshSnapshot(cfg); ok {
				return rateFromSnapshot(cached, cfg), nil
			}
		}
		// 共享请求不跟随单个调用方取消，避免一个超时请求把其他等待者一起打断。
		fetchCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		return s.refresh(fetchCtx, cfg, force)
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
				Kind:          "fallback",
				Status:        RateStatusManual,
			}, nil
		}
		return QuoteRate{}, ErrRateUnavailable
	}

	result := *snapshot
	if result.Status == "" {
		result.Status = rateStatusForSnapshot(result)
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
			Kind:          "manual",
			Status:        RateStatusManual,
			Quality:       "manual",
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
	view.Kind = snapshot.Kind
	view.Quality = snapshot.Quality
	view.Warning = snapshot.Warning
	view.Status = snapshot.Status
	view.Error = snapshot.Error
	fetchedAt := snapshot.FetchedAt
	view.FetchedAt = &fetchedAt
	if !snapshot.AsOf.IsZero() {
		asOf := snapshot.AsOf
		view.AsOf = &asOf
	}
	view.Providers = append([]RateProviderStatus(nil), snapshot.Providers...)
	return view
}

// Snapshot 返回当前内存快照副本，供持久化使用。
func (s *RateService) Snapshot() *rateSnapshot {
	return s.currentSnapshot()
}

// Restore 从持久化快照恢复；已有内存快照时不覆盖。
func (s *RateService) Restore(snapshot *rateSnapshot) {
	if s == nil || snapshot == nil || snapshot.MarketRate.LessThanOrEqual(decimal.Zero) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.snapshot != nil {
		return
	}
	copy := *snapshot
	s.snapshot = &copy
}

func (s *RateService) refresh(ctx context.Context, cfg Config, force bool) (QuoteRate, error) {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	now := time.Now()
	outcomes := s.fetchProviderOutcomes(ctx, force)
	s.recordProviderOutcomes(outcomes)

	previous := s.currentSnapshot()
	candidate, selectionErr := s.selectRateCandidate(cfg, outcomes, now, previous)
	if selectionErr == nil {
		rate, debounceWarning := s.settleRate(candidate.rate, previous)
		warning := joinWarnings(candidate.warning, debounceWarning)
		snapshot := &rateSnapshot{
			MarketRate:    rate,
			Source:        candidate.source,
			Kind:          candidate.kind,
			Status:        candidate.status,
			Quality:       candidate.quality,
			Warning:       warning,
			FetchedAt:     now,
			LastAttemptAt: now,
			AsOf:          candidate.asOf,
			Providers:     providerStatuses(outcomes),
		}
		s.storeSnapshot(snapshot)
		return rateFromSnapshot(snapshot, cfg), nil
	}

	// 外部 API 全失败或质量校验未通过：优先使用未超过 max stale 的缓存，再用后台手工兜底价。
	if previous != nil && !previous.FetchedAt.IsZero() {
		age := now.Sub(previous.FetchedAt)
		if age >= 0 && age <= time.Duration(cfg.USDT.MaxStaleSeconds)*time.Second {
			stale := *previous
			stale.Status = RateStatusStale
			stale.Error = errorText(selectionErr)
			stale.Warning = ""
			stale.LastAttemptAt = now
			stale.Providers = providerStatuses(outcomes)
			// 记录最近尝试时间，刷新间隔内不再重复打上游；FetchedAt 仍保留真实旧值。
			s.storeSnapshot(&stale)
			return rateFromSnapshot(&stale, cfg), nil
		}
	}

	if cfg.USDT.ManualFallbackRate.GreaterThan(decimal.Zero) {
		snapshot := &rateSnapshot{
			MarketRate:    cfg.USDT.ManualFallbackRate,
			Source:        "manual",
			Kind:          "fallback",
			Status:        RateStatusManual,
			Quality:       "manual",
			Error:         errorText(selectionErr),
			FetchedAt:     now,
			LastAttemptAt: now,
			Providers:     providerStatuses(outcomes),
		}
		s.storeSnapshot(snapshot)
		return rateFromSnapshot(snapshot, cfg), nil
	}

	return QuoteRate{}, fmt.Errorf("%w: %s", ErrRateUnavailable, errorText(selectionErr))
}

func (s *RateService) fetchProviderOutcomes(ctx context.Context, _ bool) []providerOutcome {
	outcomes := make([]providerOutcome, len(s.providers))
	var wait sync.WaitGroup
	for index, provider := range s.providers {
		if s.circuitOpen(provider.ID, time.Now()) {
			outcomes[index] = providerOutcome{
				spec:      provider,
				skipped:   true,
				err:       fmt.Errorf("provider circuit open"),
				attemptAt: time.Now(),
			}
			continue
		}
		wait.Add(1)
		go func(index int, provider rateProvider) {
			defer wait.Done()
			attemptAt := time.Now()
			providerCtx, cancel := context.WithTimeout(ctx, provider.Timeout)
			defer cancel()
			quote, err := provider.Fetch(providerCtx)
			outcomes[index] = providerOutcome{
				spec:      provider,
				quote:     quote,
				err:       err,
				latency:   time.Since(attemptAt),
				attemptAt: attemptAt,
			}
		}(index, provider)
	}
	wait.Wait()
	return outcomes
}

func (s *RateService) recordProviderOutcomes(outcomes []providerOutcome) {
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, outcome := range outcomes {
		if outcome.skipped {
			continue
		}
		health := s.health[outcome.spec.ID]
		if health == nil {
			health = &providerHealth{}
			s.health[outcome.spec.ID] = health
		}
		if outcome.err == nil {
			health.failures = 0
			health.openUntil = time.Time{}
			health.lastError = ""
			continue
		}
		health.failures++
		health.lastError = outcome.err.Error()
		if health.failures >= 3 {
			health.openUntil = now.Add(5 * time.Minute)
		}
	}
}

func (s *RateService) circuitOpen(id string, now time.Time) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	health := s.health[id]
	return health != nil && now.Before(health.openUntil)
}

func (s *RateService) selectRateCandidate(cfg Config, outcomes []providerOutcome, now time.Time, previous *rateSnapshot) (rateCandidate, error) {
	var liveUSD, fallbackUSD []providerOutcome
	var usdtUSD, anchor *providerOutcome
	var direct *providerOutcome

	for index := range outcomes {
		outcome := outcomes[index]
		if outcome.err != nil || outcome.quote.Rate.LessThanOrEqual(decimal.Zero) {
			continue
		}
		switch outcome.spec.Kind {
		case rateProviderKindUSDTCNY:
			copy := outcome
			direct = &copy
		case rateProviderKindUSDCNY:
			if outcome.spec.Role == rateProviderRoleLive {
				liveUSD = append(liveUSD, outcome)
			} else {
				fallbackUSD = append(fallbackUSD, outcome)
			}
		case rateProviderKindUSDTUSD:
			copy := outcome
			usdtUSD = &copy
		case rateProviderKindAnchor:
			copy := outcome
			anchor = &copy
		}
	}

	var anchorRate decimal.Decimal
	if anchor != nil {
		anchorRate = anchor.quote.Rate
	}

	var candidates []rateCandidate
	if direct != nil {
		candidates = append(candidates, rateCandidate{
			rate:     direct.quote.Rate,
			source:   direct.spec.ID,
			kind:     "direct",
			status:   rateCandidateFresh,
			quality:  "direct",
			asOf:     direct.quote.AsOf,
			latency:  direct.latency,
			provider: []string{direct.spec.ID},
		})
	}

	addCross := func(usd providerOutcome, usdt providerOutcome, synthetic bool, forceFallback bool) {
		rate := usd.quote.Rate.Mul(usdt.quote.Rate).Round(8)
		asOf := olderTime(usd.quote.AsOf, usdt.quote.AsOf)
		status := rateCandidateFresh
		quality := "cross"
		warning := ""
		sourceParts := []string{usd.spec.ID}
		if synthetic {
			status = rateCandidateFallback
			quality = "synthetic"
			warning = "CoinLore unavailable; USDT/USD uses config value"
			sourceParts = append(sourceParts, "config_usdt_usd")
		} else {
			sourceParts = append(sourceParts, usdt.spec.ID)
		}
		if forceFallback {
			status = rateCandidateFallback
		}
		candidates = append(candidates, rateCandidate{
			rate:     rate,
			source:   strings.Join(sourceParts, "+"),
			kind:     "cross",
			status:   status,
			quality:  quality,
			warning:  warning,
			asOf:     asOf,
			latency:  maxDuration(usd.latency, usdt.latency),
			provider: sourceParts,
		})
	}

	usdtLeg := usdtUSD
	if usdtLeg == nil && cfg.USDT.USDPerUSDT.GreaterThan(decimal.Zero) {
		usdtLeg = &providerOutcome{
			spec:      rateProvider{ID: "config_usdt_usd", Role: rateProviderRoleFallback, Pair: "USDT/USD", Kind: rateProviderKindSynthetic},
			quote:     rateQuote{Rate: cfg.USDT.USDPerUSDT, AsOf: now, Kind: rateProviderKindSynthetic},
			attemptAt: now,
		}
	}

	for _, usd := range liveUSD {
		if usdtLeg != nil {
			addCross(usd, *usdtLeg, usdtLeg.spec.ID == "config_usdt_usd", false)
		}
	}
	if len(liveUSD) == 0 {
		for _, usd := range fallbackUSD {
			if usdtLeg != nil {
				addCross(usd, *usdtLeg, usdtLeg.spec.ID == "config_usdt_usd", true)
			}
		}
	}

	if len(candidates) == 0 {
		return rateCandidate{}, fmt.Errorf("no usable market rate source")
	}

	valid := make([]rateCandidate, 0, len(candidates))
	var rejected []string
	for _, candidate := range candidates {
		if err := validateMarketRate(candidate.rate, previousRate(previous), effectiveMaxDeviation(cfg)); err != nil {
			rejected = append(rejected, fmt.Sprintf("%s: %v", candidate.source, err))
			continue
		}
		if anchorRate.GreaterThan(decimal.Zero) {
			deviation := candidate.rate.Sub(anchorRate).Abs().Div(anchorRate)
			if deviation.GreaterThan(decimal.RequireFromString("0.02")) {
				rejected = append(rejected, fmt.Sprintf("%s: anchor deviation %s exceeds 0.0200", candidate.source, deviation.StringFixed(4)))
				continue
			}
		}
		valid = append(valid, candidate)
	}
	if len(valid) == 0 {
		return rateCandidate{}, fmt.Errorf("all market rate candidates rejected: %s", strings.Join(rejected, "; "))
	}

	if len(valid) >= 3 {
		median := medianRate(valid)
		filtered := make([]rateCandidate, 0, len(valid))
		for _, candidate := range valid {
			deviation := candidate.rate.Sub(median).Abs().Div(median)
			if deviation.GreaterThan(decimal.RequireFromString("0.015")) {
				rejected = append(rejected, fmt.Sprintf("%s: median deviation %s exceeds 0.0150", candidate.source, deviation.StringFixed(4)))
				continue
			}
			filtered = append(filtered, candidate)
		}
		if len(filtered) > 0 {
			valid = filtered
		}
	}

	sort.SliceStable(valid, func(i, j int) bool {
		if valid[i].status != valid[j].status {
			return valid[i].status == rateCandidateFresh
		}
		if anchorRate.GreaterThan(decimal.Zero) {
			left := valid[i].rate.Sub(anchorRate).Abs()
			right := valid[j].rate.Sub(anchorRate).Abs()
			if !left.Equal(right) {
				return left.LessThan(right)
			}
		}
		if providerRank(valid[i].source) != providerRank(valid[j].source) {
			return providerRank(valid[i].source) < providerRank(valid[j].source)
		}
		return valid[i].latency < valid[j].latency
	})

	chosen := valid[0]
	if len(valid) >= 2 {
		chosen.quality = "consensus"
	} else if anchorRate.GreaterThan(decimal.Zero) && chosen.quality == "cross" {
		chosen.quality = "anchored"
	}
	if len(valid) == 1 && previousRate(previous).GreaterThan(decimal.Zero) {
		deviation := chosen.rate.Sub(previousRate(previous)).Abs().Div(previousRate(previous))
		if deviation.GreaterThan(decimal.RequireFromString("0.01")) {
			return rateCandidate{}, fmt.Errorf("single source %s deviation %s exceeds 0.0100", chosen.source, deviation.StringFixed(4))
		}
	}
	return chosen, nil
}

func (s *RateService) settleRate(candidate decimal.Decimal, previous *rateSnapshot) (decimal.Decimal, string) {
	if previous == nil || previous.MarketRate.LessThanOrEqual(decimal.Zero) {
		s.clearPendingRate()
		return candidate, ""
	}
	deviation := candidate.Sub(previous.MarketRate).Abs().Div(previous.MarketRate)
	if deviation.LessThan(decimal.RequireFromString("0.001")) {
		s.clearPendingRate()
		return previous.MarketRate, ""
	}
	if deviation.LessThan(decimal.RequireFromString("0.005")) {
		s.mu.Lock()
		if s.pendingRate.GreaterThan(decimal.Zero) {
			pendingDeviation := candidate.Sub(s.pendingRate).Abs().Div(s.pendingRate)
			if pendingDeviation.LessThanOrEqual(decimal.RequireFromString("0.001")) {
				s.pendingCount++
			} else {
				s.pendingRate = candidate
				s.pendingCount = 1
			}
		} else {
			s.pendingRate = candidate
			s.pendingCount = 1
		}
		count := s.pendingCount
		s.mu.Unlock()
		if count >= 2 {
			s.clearPendingRate()
			return candidate, ""
		}
		return previous.MarketRate, "market rate change pending confirmation"
	}
	s.clearPendingRate()
	return candidate, ""
}

func (s *RateService) clearPendingRate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pendingRate = decimal.Zero
	s.pendingCount = 0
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

func effectiveMaxDeviation(cfg Config) decimal.Decimal {
	maxDeviation := cfg.USDT.MaxDeviationRate
	if maxDeviation.LessThanOrEqual(decimal.Zero) || maxDeviation.GreaterThan(decimal.RequireFromString("0.05")) {
		return decimal.RequireFromString("0.02")
	}
	return maxDeviation
}

func (s *RateService) currentSnapshot() *rateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.snapshot == nil {
		return nil
	}
	copy := *s.snapshot
	copy.Providers = append([]RateProviderStatus(nil), s.snapshot.Providers...)
	return &copy
}

func (s *RateService) storeSnapshot(snapshot *rateSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	copy := *snapshot
	copy.Providers = append([]RateProviderStatus(nil), snapshot.Providers...)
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
	s.pendingRate = decimal.Zero
	s.pendingCount = 0
}

func (s *RateService) fetchSinaFX(ctx context.Context) (rateQuote, error) {
	body, err := s.getText(ctx, sinaFXURL, map[string]string{
		"Referer":    "https://finance.sina.com.cn/",
		"User-Agent": "Mozilla/5.0",
	})
	if err != nil {
		return rateQuote{}, err
	}
	match := sinaRatePattern.FindStringSubmatch(body)
	if len(match) < 2 {
		return rateQuote{}, fmt.Errorf("sina response missing quote")
	}
	fields := strings.Split(match[1], ",")
	if len(fields) < 3 {
		return rateQuote{}, fmt.Errorf("sina quote fields too short")
	}
	bid, err := decimal.NewFromString(strings.TrimSpace(fields[1]))
	if err != nil || bid.LessThanOrEqual(decimal.Zero) {
		return rateQuote{}, fmt.Errorf("sina bid invalid")
	}
	ask, err := decimal.NewFromString(strings.TrimSpace(fields[2]))
	if err != nil || ask.LessThanOrEqual(decimal.Zero) {
		return rateQuote{}, fmt.Errorf("sina ask invalid")
	}
	asOf := parseSinaTime(fields)
	if asOf.IsZero() {
		return rateQuote{}, fmt.Errorf("sina quote time missing")
	}
	if time.Since(asOf) > 2*time.Minute {
		return rateQuote{}, fmt.Errorf("sina quote is stale at %s", asOf.Format(time.RFC3339))
	}
	return rateQuote{
		Rate: bid.Add(ask).Div(decimal.NewFromInt(2)).Round(8),
		AsOf: asOf,
		Kind: rateProviderKindUSDCNY,
	}, nil
}

func (s *RateService) fetchFXRatesAPI(ctx context.Context) (rateQuote, error) {
	var payload struct {
		Success   bool                   `json:"success"`
		Timestamp int64                  `json:"timestamp"`
		Date      string                 `json:"date"`
		Rates     map[string]json.Number `json:"rates"`
	}
	if err := s.getJSON(ctx, fxRatesAPIURL, &payload); err != nil {
		return rateQuote{}, err
	}
	if !payload.Success {
		return rateQuote{}, fmt.Errorf("fxratesapi success=false")
	}
	value, ok := payload.Rates["CNY"]
	if !ok {
		return rateQuote{}, fmt.Errorf("fxratesapi missing CNY rate")
	}
	rate, err := decimal.NewFromString(value.String())
	if err != nil || rate.LessThanOrEqual(decimal.Zero) {
		return rateQuote{}, fmt.Errorf("fxratesapi CNY rate invalid")
	}
	asOf := time.Unix(payload.Timestamp, 0).UTC()
	if payload.Timestamp == 0 && payload.Date != "" {
		asOf, err = time.Parse(time.RFC3339, payload.Date)
		if err != nil {
			return rateQuote{}, fmt.Errorf("fxratesapi date invalid")
		}
	}
	if asOf.IsZero() {
		return rateQuote{}, fmt.Errorf("fxratesapi timestamp missing")
	}
	if time.Since(asOf) > 2*time.Minute {
		return rateQuote{}, fmt.Errorf("fxratesapi quote is stale at %s", asOf.Format(time.RFC3339))
	}
	return rateQuote{Rate: rate, AsOf: asOf, Kind: rateProviderKindUSDCNY}, nil
}

func (s *RateService) fetchCoinLore(ctx context.Context) (rateQuote, error) {
	var payload struct {
		Data []struct {
			Symbol   string      `json:"symbol"`
			PriceUSD json.Number `json:"price_usd"`
		} `json:"data"`
	}
	if err := s.getJSON(ctx, coinLoreURL, &payload); err != nil {
		return rateQuote{}, err
	}
	for _, item := range payload.Data {
		if !strings.EqualFold(item.Symbol, "USDT") {
			continue
		}
		rate, err := decimal.NewFromString(item.PriceUSD.String())
		if err != nil || rate.LessThanOrEqual(decimal.Zero) {
			return rateQuote{}, fmt.Errorf("coinlore USDT price invalid")
		}
		return rateQuote{Rate: rate, AsOf: time.Now(), Kind: rateProviderKindUSDTUSD}, nil
	}
	return rateQuote{}, fmt.Errorf("coinlore missing USDT ticker")
}

func (s *RateService) fetchChinaMoney(ctx context.Context) (rateQuote, error) {
	var payload struct {
		Data struct {
			LastDate string `json:"lastDate"`
		} `json:"data"`
		Records []struct {
			Name  string      `json:"vrtEName"`
			Price json.Number `json:"price"`
		} `json:"records"`
	}
	if err := s.getJSON(ctx, chinaMoneyURL, &payload); err != nil {
		return rateQuote{}, err
	}
	for _, record := range payload.Records {
		if !strings.EqualFold(strings.TrimSpace(record.Name), "USD/CNY") {
			continue
		}
		rate, err := decimal.NewFromString(record.Price.String())
		if err != nil || rate.LessThanOrEqual(decimal.Zero) {
			return rateQuote{}, fmt.Errorf("chinamoney USD/CNY price invalid")
		}
		asOf, err := parseChinaMoneyTime(payload.Data.LastDate)
		if err != nil {
			return rateQuote{}, err
		}
		now := time.Now().In(time.FixedZone("CST", 8*3600))
		if asOf.Format("2006-01-02") != now.Format("2006-01-02") {
			return rateQuote{}, fmt.Errorf("chinamoney anchor is not today")
		}
		return rateQuote{Rate: rate, AsOf: asOf, Kind: rateProviderKindAnchor}, nil
	}
	return rateQuote{}, fmt.Errorf("chinamoney missing USD/CNY record")
}

func (s *RateService) fetchERAPI(ctx context.Context) (rateQuote, error) {
	var payload struct {
		Result             string                 `json:"result"`
		TimeLastUpdateUnix int64                  `json:"time_last_update_unix"`
		Rates              map[string]json.Number `json:"rates"`
	}
	if err := s.getJSON(ctx, erapiURL, &payload); err != nil {
		return rateQuote{}, err
	}
	if payload.Result != "" && !strings.EqualFold(payload.Result, "success") {
		return rateQuote{}, fmt.Errorf("erapi result=%s", payload.Result)
	}
	value, ok := payload.Rates["CNY"]
	if !ok {
		return rateQuote{}, fmt.Errorf("erapi missing CNY rate")
	}
	rate, err := decimal.NewFromString(value.String())
	if err != nil || rate.LessThanOrEqual(decimal.Zero) {
		return rateQuote{}, fmt.Errorf("erapi CNY rate invalid")
	}
	asOf := time.Unix(payload.TimeLastUpdateUnix, 0).UTC()
	if payload.TimeLastUpdateUnix == 0 {
		return rateQuote{}, fmt.Errorf("erapi update time missing")
	}
	if time.Since(asOf) > 48*time.Hour {
		return rateQuote{}, fmt.Errorf("erapi quote is older than 48h")
	}
	return rateQuote{Rate: rate, AsOf: asOf, Kind: rateProviderKindUSDCNY}, nil
}

func (s *RateService) fetchFrankfurter(ctx context.Context) (rateQuote, error) {
	var payload struct {
		Date  string                 `json:"date"`
		Rates map[string]json.Number `json:"rates"`
	}
	if err := s.getJSON(ctx, frankfurterURL, &payload); err != nil {
		return rateQuote{}, err
	}
	value, ok := payload.Rates["CNY"]
	if !ok {
		return rateQuote{}, fmt.Errorf("frankfurter missing CNY rate")
	}
	rate, err := decimal.NewFromString(value.String())
	if err != nil || rate.LessThanOrEqual(decimal.Zero) {
		return rateQuote{}, fmt.Errorf("frankfurter CNY rate invalid")
	}
	asOf, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(payload.Date), time.UTC)
	if err != nil {
		return rateQuote{}, fmt.Errorf("frankfurter date invalid")
	}
	if time.Since(asOf) > 4*24*time.Hour {
		return rateQuote{}, fmt.Errorf("frankfurter quote is older than 4 days")
	}
	return rateQuote{Rate: rate, AsOf: asOf, Kind: rateProviderKindUSDCNY}, nil
}

func (s *RateService) getJSON(ctx context.Context, url string, target interface{}) error {
	body, err := s.getText(ctx, url, nil)
	if err != nil {
		return err
	}
	return json.NewDecoder(strings.NewReader(body)).Decode(target)
}

func (s *RateService) getText(ctx context.Context, url string, headers map[string]string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("Accept", "application/json,text/plain,*/*")
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 1024))
		return "", fmt.Errorf("http status %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 1024*1024))
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func providerStatuses(outcomes []providerOutcome) []RateProviderStatus {
	statuses := make([]RateProviderStatus, 0, len(outcomes))
	for _, outcome := range outcomes {
		status := RateProviderStatus{
			ID:        outcome.spec.ID,
			Role:      outcome.spec.Role,
			Pair:      outcome.spec.Pair,
			LatencyMS: outcome.latency.Milliseconds(),
			Status:    providerStatusOK,
		}
		if outcome.skipped {
			status.Status = providerStatusOpen
			status.Error = "circuit open"
		} else if outcome.err != nil {
			status.Status = providerStatusError
			if errors.Is(outcome.err, context.DeadlineExceeded) {
				status.Status = providerStatusTimeout
			}
			status.Error = outcome.err.Error()
		} else {
			status.Rate = outcome.quote.Rate.StringFixed(8)
			if !outcome.quote.AsOf.IsZero() {
				asOf := outcome.quote.AsOf
				status.AsOf = &asOf
			}
		}
		statuses = append(statuses, status)
	}
	return statuses
}

func parseSinaTime(fields []string) time.Time {
	if len(fields) == 0 || !sinaTimePattern.MatchString(strings.TrimSpace(fields[0])) {
		return time.Time{}
	}
	date := ""
	for _, field := range fields {
		if sinaDatePattern.MatchString(strings.TrimSpace(field)) {
			date = strings.TrimSpace(field)
			break
		}
	}
	if date == "" {
		return time.Time{}
	}
	parsed, err := time.ParseInLocation("2006-01-02 15:04:05", date+" "+strings.TrimSpace(fields[0]), time.FixedZone("CST", 8*3600))
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func parseChinaMoneyTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{"2006-01-02 15:04", "2006-01-02 3:04"} {
		parsed, err := time.ParseInLocation(layout, value, time.FixedZone("CST", 8*3600))
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("chinamoney date invalid: %s", value)
}

func olderTime(left, right time.Time) time.Time {
	if left.IsZero() {
		return right
	}
	if right.IsZero() {
		return left
	}
	if left.Before(right) {
		return left
	}
	return right
}

func maxDuration(left, right time.Duration) time.Duration {
	if left > right {
		return left
	}
	return right
}

func medianRate(candidates []rateCandidate) decimal.Decimal {
	values := make([]decimal.Decimal, 0, len(candidates))
	for _, candidate := range candidates {
		values = append(values, candidate.rate)
	}
	sort.Slice(values, func(i, j int) bool { return values[i].LessThan(values[j]) })
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return values[middle-1].Add(values[middle]).Div(decimal.NewFromInt(2))
}

func providerRank(source string) int {
	switch {
	case strings.Contains(source, "sina_fx"):
		return 0
	case strings.Contains(source, "fxratesapi"):
		return 1
	case strings.Contains(source, "coinlore"):
		return 2
	default:
		return 3
	}
}

func previousRate(snapshot *rateSnapshot) decimal.Decimal {
	if snapshot == nil {
		return decimal.Zero
	}
	return snapshot.MarketRate
}

func joinWarnings(values ...string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			parts = append(parts, value)
		}
	}
	return strings.Join(parts, "; ")
}

func validateMarketRate(rate, previous, maxDeviation decimal.Decimal) error {
	if rate.LessThan(decimal.NewFromInt(5)) || rate.GreaterThan(decimal.NewFromInt(9)) {
		return fmt.Errorf("market rate %s out of range", rate.String())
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
		Kind:          "manual",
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
		Kind:          snapshot.Kind,
		Status:        snapshot.Status,
		FetchedAt:     snapshot.FetchedAt,
		AsOf:          snapshot.AsOf,
		Error:         snapshot.Error,
	}
}

func effectiveRate(market, markup decimal.Decimal) decimal.Decimal {
	return market.Mul(decimal.NewFromInt(1).Add(markup)).Round(8)
}

func rateStatusForSnapshot(snapshot rateSnapshot) string {
	if snapshot.Source == "manual" {
		return RateStatusManual
	}
	if snapshot.Source == "erapi" || snapshot.Source == "frankfurter" || strings.Contains(snapshot.Source, "config_usdt_usd") {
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
