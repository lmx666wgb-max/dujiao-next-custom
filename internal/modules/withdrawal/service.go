package withdrawal

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/shopspring/decimal"
)

var trc20AddressPattern = regexp.MustCompile(`^T[1-9A-HJ-NP-Za-km-z]{33}$`)
var txIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

// SettingsStore 是提现配置所需的设置读写端口。
type SettingsStore interface {
	GetByKey(key string) (jsonmap.JSON, error)
	Update(key string, value map[string]interface{}) (jsonmap.JSON, error)
}

// Service 统一提现策略与报价入口。
type Service struct {
	settings        SettingsStore
	rates           *RateService
	rateRefreshWake chan struct{}
	rateStartOnce   sync.Once
	rateHydrateOnce sync.Once
}

func NewService(settings SettingsStore) *Service {
	return &Service{
		settings:        settings,
		rates:           NewRateService(nil),
		rateRefreshWake: make(chan struct{}, 1),
	}
}

// SetRateService 供测试或自定义 HTTP 客户端替换汇率服务。
func (s *Service) SetRateService(rates *RateService) {
	if s == nil || rates == nil {
		return
	}
	s.rates = rates
}

// StartRateRefresh 启动后台汇率预热与定时刷新。首屏只读缓存，不等待外部 API。
// 刷新只由本后台任务和后台手动按钮触发，用户读路径不会发起外部请求。
func (s *Service) StartRateRefresh(ctx context.Context) {
	if s == nil || s.rates == nil {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	s.rateStartOnce.Do(func() {
		s.hydrateRateSnapshot()
		go s.runRateRefresh(ctx)
	})
}

func (s *Service) runRateRefresh(ctx context.Context) {
	s.refreshRate(ctx)
	for {
		timer := time.NewTimer(rateRefreshInterval(s.GetConfig()))
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-s.rateRefreshWake:
			timer.Stop()
		case <-timer.C:
		}
		s.refreshRate(ctx)
	}
}

func (s *Service) refreshRate(ctx context.Context) {
	cfg := s.GetConfig()
	if cfg.USDT.RateMode == RateModeManual {
		return
	}
	refreshCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	_, err := s.rates.Get(refreshCtx, cfg, true)
	cancel()
	s.persistRateSnapshot()
	if err != nil {
		if ctx.Err() == nil {
			logger.Debugw("withdrawal_rate_refresh_failed", "error", err)
		}
		return
	}
	logger.Debugw("withdrawal_rate_refresh_succeeded")
}

func rateRefreshInterval(cfg Config) time.Duration {
	interval := time.Duration(cfg.USDT.RefreshSeconds) * time.Second
	if interval < time.Minute {
		return time.Minute
	}
	return interval
}

func (s *Service) wakeRateRefresh() {
	if s == nil || s.rateRefreshWake == nil {
		return
	}
	select {
	case s.rateRefreshWake <- struct{}{}:
	default:
	}
}

// MigrateLegacyAffiliateWithdrawal 把旧 affiliate_config 中的提现最低额与渠道一次性迁入
// withdrawal_config。仅当 withdrawal_config 还没有 alipay/usdt 分区时执行，避免覆盖新配置。
func (s *Service) MigrateLegacyAffiliateWithdrawal() (bool, error) {
	if s == nil || s.settings == nil {
		return false, nil
	}
	withdrawalRaw, err := s.settings.GetByKey(constants.SettingKeyWithdrawalConfig)
	if err != nil {
		return false, err
	}
	if mapValue(withdrawalRaw["alipay"]) != nil || mapValue(withdrawalRaw["usdt"]) != nil {
		return false, nil
	}
	affiliateRaw, err := s.settings.GetByKey(constants.SettingKeyAffiliateConfig)
	if err != nil {
		return false, err
	}
	if affiliateRaw == nil {
		return false, nil
	}
	minAmount := decimalValue(affiliateRaw["min_withdraw_amount"], decimal.Zero)
	channels := settingsValueList(affiliateRaw["withdraw_channels"])
	if minAmount.LessThanOrEqual(decimal.Zero) && len(channels) == 0 {
		return false, nil
	}

	cfg := DefaultConfig()
	if minAmount.GreaterThan(decimal.Zero) {
		// 阶段 2 起提现金额只允许整数，旧小数统一向上取整。
		integerMin := decimal.NewFromInt(minAmount.Ceil().IntPart())
		cfg.Alipay.MinAmount = integerMin
		cfg.USDT.MinAmount = integerMin
	}
	if len(channels) > 0 {
		cfg.Alipay.Enabled = false
		cfg.USDT.Enabled = false
		for _, channel := range channels {
			switch strings.ToLower(strings.TrimSpace(channel)) {
			case ChannelAlipay, "支付宝":
				cfg.Alipay.Enabled = true
			case ChannelUSDTTRC20, "usdt", "trc20", "usdt-trc20":
				cfg.USDT.Enabled = true
			}
		}
	}
	if _, err := s.settings.Update(constants.SettingKeyWithdrawalConfig, ConfigToMap(cfg)); err != nil {
		return false, err
	}
	return true, nil
}

// LoadConfig 读取并归一化设置；读取失败时返回默认配置和错误。
func (s *Service) LoadConfig() (Config, error) {
	if s == nil || s.settings == nil {
		return DefaultConfig(), nil
	}
	raw, err := s.settings.GetByKey(constants.SettingKeyWithdrawalConfig)
	if err != nil {
		return DefaultConfig(), err
	}
	return DecodeConfig(raw), nil
}

// GetConfig 读取配置，错误时回退默认值，保证用户页面不至于整体不可用。
func (s *Service) GetConfig() Config {
	cfg, err := s.LoadConfig()
	if err != nil {
		return DefaultConfig()
	}
	return cfg
}

// UpdateConfig 保存后台配置，保存前做完整校验。
func (s *Service) UpdateConfig(value map[string]interface{}) (Config, error) {
	if s == nil || s.settings == nil {
		return Config{}, ErrConfigInvalid
	}
	previous := s.GetConfig()
	cfg := DecodeConfig(jsonmap.JSON(value))
	if err := ValidateConfig(cfg); err != nil {
		return Config{}, err
	}
	if _, err := s.settings.Update(constants.SettingKeyWithdrawalConfig, ConfigToMap(cfg)); err != nil {
		return Config{}, err
	}
	if previous.USDT.RateMode != cfg.USDT.RateMode {
		s.rates.Reset()
	}
	if cfg.USDT.RateMode == RateModeAuto {
		s.wakeRateRefresh()
	}
	return cfg, nil
}

// RateView 返回最近一次汇率快照。
func (s *Service) RateView() RateView {
	if s == nil {
		return RateView{Status: RateStatusUnavailable}
	}
	return s.rates.View(s.GetConfig())
}

// RefreshRate 强制刷新汇率。后台手动刷新最多等待 8 秒，多源并行探测；
// 有 last good / 手工兜底时仍返回成功，由后台展示 warning。
func (s *Service) RefreshRate(ctx context.Context) (RateView, error) {
	if s == nil || s.rates == nil {
		return RateView{Status: RateStatusUnavailable}, ErrRateUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	refreshCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cfg := s.GetConfig()
	_, err := s.rates.Get(refreshCtx, cfg, true)
	s.persistRateSnapshot()
	if err != nil {
		return s.rates.View(cfg), err
	}
	return s.rates.View(cfg), nil
}

// Quote 按渠道、申请金额和扣减币种计算手续费、到账与汇率快照。
func (s *Service) Quote(ctx context.Context, channel string, gross decimal.Decimal, debitCurrency string) (Quote, error) {
	cfg := s.GetConfig()
	channel, err := NormalizeChannel(channel)
	if err != nil {
		return Quote{}, err
	}
	gross = gross.Round(2)
	if gross.LessThanOrEqual(decimal.Zero) {
		return Quote{}, ErrAmountInvalid
	}
	switch channel {
	case ChannelAlipay:
		return s.quoteAlipay(cfg, gross, debitCurrency)
	case ChannelUSDTTRC20:
		return s.quoteUSDT(ctx, cfg, gross, debitCurrency)
	default:
		return Quote{}, ErrChannelInvalid
	}
}

func (s *Service) quoteAlipay(cfg Config, gross decimal.Decimal, debitCurrency string) (Quote, error) {
	if !cfg.Alipay.Enabled {
		return Quote{}, ErrChannelInvalid
	}
	debitCurrency = strings.ToUpper(strings.TrimSpace(debitCurrency))
	if debitCurrency != CurrencyCNY {
		return Quote{}, ErrBalanceCurrency
	}
	if gross.LessThan(cfg.Alipay.MinAmount) {
		return Quote{}, ErrAmountBelowMin
	}
	fee := gross.Mul(cfg.Alipay.FeeRate).Round(2)
	if fee.GreaterThan(gross) {
		fee = gross
	}
	net := gross.Sub(fee).Round(2)
	if net.LessThanOrEqual(decimal.Zero) {
		return Quote{}, ErrAmountInvalid
	}
	return Quote{
		Channel:       ChannelAlipay,
		GrossAmount:   gross,
		GrossCurrency: CurrencyCNY,
		FeeMode:       FeeModePercent,
		FeeRate:       cfg.Alipay.FeeRate,
		FeeAmount:     fee,
		FeeCurrency:   CurrencyCNY,
		NetAmount:     net,
		NetCurrency:   CurrencyCNY,
		DebitAmount:   gross,
		DebitCurrency: CurrencyCNY,
		MarketRate:    decimal.Zero,
		MarkupRate:    decimal.Zero,
		EffectiveRate: decimal.Zero,
		RateSource:    "legacy",
	}, nil
}

func (s *Service) quoteRate(_ context.Context, cfg Config) (QuoteRate, error) {
	// 用户报价只读取后台快照。外部请求只由 StartRateRefresh 的后台任务和
	// 后台手动刷新触发，避免多个用户同时打开提现页时重复打上游。
	rate, err := s.rates.GetCached(cfg)
	if err != nil {
		return QuoteRate{}, ErrRateUnavailable
	}
	return rate, nil
}

func (s *Service) quoteUSDT(ctx context.Context, cfg Config, gross decimal.Decimal, debitCurrency string) (Quote, error) {
	if !cfg.USDT.Enabled {
		return Quote{}, ErrChannelInvalid
	}
	debitCurrency = strings.ToUpper(strings.TrimSpace(debitCurrency))
	switch debitCurrency {
	case CurrencyCNY, CurrencyUSDT, CurrencyUSD:
	default:
		return Quote{}, ErrBalanceCurrency
	}
	if gross.LessThan(cfg.USDT.MinAmount) {
		return Quote{}, ErrAmountBelowMin
	}
	fee := cfg.USDT.FeeAmount.Round(2)
	net := gross.Sub(fee).Round(2)
	if net.LessThanOrEqual(decimal.Zero) {
		return Quote{}, ErrAmountInvalid
	}
	if s == nil || s.rates == nil {
		return Quote{}, ErrRateUnavailable
	}
	rate, err := s.quoteRate(ctx, cfg)
	if err != nil {
		return Quote{}, err
	}
	if rate.EffectiveRate.LessThanOrEqual(decimal.Zero) {
		return Quote{}, ErrRateUnavailable
	}
	debit := decimal.Zero
	switch debitCurrency {
	case CurrencyCNY:
		debit = gross.Mul(rate.EffectiveRate).Round(2)
	case CurrencyUSDT:
		debit = gross
	case CurrencyUSD:
		if cfg.USDT.USDPerUSDT.LessThanOrEqual(decimal.Zero) {
			return Quote{}, ErrConfigInvalid
		}
		debit = gross.Div(cfg.USDT.USDPerUSDT).Round(2)
	}
	if debit.LessThanOrEqual(decimal.Zero) {
		return Quote{}, ErrAmountInvalid
	}
	return Quote{
		Channel:       ChannelUSDTTRC20,
		GrossAmount:   gross,
		GrossCurrency: CurrencyUSDT,
		FeeMode:       FeeModeFixed,
		FeeRate:       decimal.Zero,
		FeeAmount:     fee,
		FeeCurrency:   CurrencyUSDT,
		NetAmount:     net,
		NetCurrency:   CurrencyUSDT,
		DebitAmount:   debit,
		DebitCurrency: debitCurrency,
		MarketRate:    rate.MarketRate,
		MarkupRate:    rate.MarkupRate,
		EffectiveRate: rate.EffectiveRate,
		RateSource:    rate.Source,
		RateFetchedAt: rate.FetchedAt,
		Network:       "TRC20",
	}, nil
}

// PublicPolicy 构造用户侧展示策略。USDT 只暴露对用户汇率，不暴露市场汇率和加点。
func (s *Service) PublicPolicy(ctx context.Context) PublicPolicy {
	cfg := s.GetConfig()
	policy := PublicPolicy{
		Channels: make([]string, 0, 2),
		Alipay: PublicAlipayPolicy{
			Enabled:   cfg.Alipay.Enabled,
			Currency:  CurrencyCNY,
			MinAmount: cfg.Alipay.MinAmount.StringFixed(2),
			FeeRate:   cfg.Alipay.FeeRate.StringFixed(4),
		},
		USDT: PublicUSDTPolicy{
			Enabled:     cfg.USDT.Enabled,
			Currency:    CurrencyUSDT,
			Network:     "TRC20",
			MinAmount:   cfg.USDT.MinAmount.StringFixed(2),
			FeeAmount:   cfg.USDT.FeeAmount.StringFixed(2),
			FeeCurrency: CurrencyUSDT,
			RateStatus:  RateStatusUnavailable,
		},
	}
	if cfg.Alipay.Enabled {
		policy.Channels = append(policy.Channels, ChannelAlipay)
	}
	if cfg.USDT.Enabled {
		policy.Channels = append(policy.Channels, ChannelUSDTTRC20)
	}
	if !cfg.USDT.Enabled || s.rates == nil {
		if !cfg.USDT.Enabled {
			policy.USDT.UnavailableReason = "channel_disabled"
		}
		return policy
	}
	rate, err := s.rates.GetCached(cfg)
	if err != nil {
		policy.USDT.Enabled = false
		policy.USDT.UnavailableReason = "rate_unavailable"
		return policy
	}
	policy.USDT.DisplayRate = rate.EffectiveRate.StringFixed(4)
	policy.USDT.RateStatus = rate.Status
	if !rate.FetchedAt.IsZero() {
		policy.USDT.RateUpdatedAt = rate.FetchedAt.Format(time.RFC3339)
	}
	return policy
}

// NormalizeChannel 将历史别名归一到当前渠道，历史 bank/wechat 等不在新提交中开放。
func NormalizeChannel(channel string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case ChannelAlipay, "支付宝":
		return ChannelAlipay, nil
	case ChannelUSDTTRC20, "usdt", "trc20", "usdt-trc20":
		return ChannelUSDTTRC20, nil
	default:
		return "", ErrChannelInvalid
	}
}

// ValidateAccount 校验新提交的收款账号。
func ValidateAccount(channel, account string) error {
	channel, err := NormalizeChannel(channel)
	if err != nil {
		return err
	}
	account = strings.TrimSpace(account)
	if account == "" {
		return ErrAccountInvalid
	}
	switch channel {
	case ChannelAlipay:
		if len(account) < 3 || len(account) > 64 || strings.ContainsAny(account, "\r\n\t") {
			return ErrAccountInvalid
		}
	case ChannelUSDTTRC20:
		if !trc20AddressPattern.MatchString(account) {
			return ErrAccountInvalid
		}
	}
	return nil
}

// ValidatePayout 校验打款凭证。USDT 必须填 64 位 TxID，支付宝交易号选填。
func ValidatePayout(channel, txID, reference string) error {
	channel, err := NormalizeChannel(channel)
	if err != nil {
		return err
	}
	txID = strings.TrimSpace(txID)
	reference = strings.TrimSpace(reference)
	if channel == ChannelUSDTTRC20 {
		if txID == "" {
			return ErrPayoutRefRequired
		}
		if !txIDPattern.MatchString(txID) {
			return ErrTxIDInvalid
		}
	}
	if txID != "" && len(txID) > 128 {
		return ErrTxIDInvalid
	}
	if reference != "" && len(reference) > 128 {
		return ErrTxIDInvalid
	}
	return nil
}

// IsRetryableQuoteError 判断用户是否可以通过修改金额/渠道重试。
func IsRetryableQuoteError(err error) bool {
	return errors.Is(err, ErrAmountBelowMin) ||
		errors.Is(err, ErrAmountInvalid) ||
		errors.Is(err, ErrChannelInvalid) ||
		errors.Is(err, ErrBalanceCurrency) ||
		errors.Is(err, ErrRateUnavailable) ||
		errors.Is(err, ErrAccountInvalid)
}

func (s *Service) String() string {
	cfg := s.GetConfig()
	return fmt.Sprintf("withdrawal(alipay=%.4f,usdt_fee=%s,markup=%.4f)",
		cfg.Alipay.FeeRate.InexactFloat64(),
		cfg.USDT.FeeAmount.StringFixed(2),
		cfg.USDT.MarkupRate.InexactFloat64(),
	)
}

func settingsValueList(value interface{}) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []interface{}:
		result := make([]string, 0, len(typed))
		for _, item := range typed {
			text := strings.TrimSpace(fmt.Sprint(item))
			if text != "" {
				result = append(result, text)
			}
		}
		return result
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return nil
		}
		return []string{text}
	default:
		return nil
	}
}
