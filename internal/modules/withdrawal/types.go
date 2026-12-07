// Package withdrawal 提供推广返利与分销代销共用的提现渠道、策略、报价与汇率能力。
package withdrawal

import (
	"errors"
	"time"

	"github.com/shopspring/decimal"
)

const (
	ChannelAlipay    = "alipay"
	ChannelUSDTTRC20 = "usdt_trc20"

	CurrencyCNY  = "CNY"
	CurrencyUSDT = "USDT"
	CurrencyUSD  = "USD"

	FeeModePercent = "percent"
	FeeModeFixed   = "fixed"

	RateModeAuto   = "auto"
	RateModeManual = "manual"

	RateStatusFresh       = "fresh"
	RateStatusFallback    = "fallback"
	RateStatusStale       = "stale"
	RateStatusManual      = "manual"
	RateStatusUnavailable = "unavailable"
)

var (
	ErrConfigInvalid     = errors.New("withdrawal config invalid")
	ErrChannelInvalid    = errors.New("withdrawal channel invalid")
	ErrAmountInvalid     = errors.New("withdrawal amount invalid")
	ErrAmountBelowMin    = errors.New("withdrawal amount below minimum")
	ErrBalanceCurrency   = errors.New("withdrawal balance currency invalid")
	ErrRateUnavailable   = errors.New("withdrawal rate unavailable")
	ErrAccountInvalid    = errors.New("withdrawal account invalid")
	ErrTxIDInvalid       = errors.New("withdrawal txid invalid")
	ErrTxIDAlreadyUsed   = errors.New("withdrawal txid already used")
	ErrPayoutRefRequired = errors.New("withdrawal payout reference required")
)

// AlipayConfig 支付宝提现规则。
type AlipayConfig struct {
	Enabled   bool            `json:"enabled"`
	MinAmount decimal.Decimal `json:"min_amount"`
	FeeRate   decimal.Decimal `json:"fee_rate"`
}

// USDTConfig USDT-TRC20 提现规则。手续费币种固定 USDT，不允许通过配置改成人民币。
// RateMode=auto 时按市场汇率加 MarkupRate；RateMode=manual 时直接使用 ManualRate，
// 不再叠加加点，便于行情剧烈波动或运营临时调价时立即生效。
type USDTConfig struct {
	Enabled            bool            `json:"enabled"`
	Network            string          `json:"network"`
	MinAmount          decimal.Decimal `json:"min_amount"`
	FeeAmount          decimal.Decimal `json:"fee_amount"`
	RateMode           string          `json:"rate_mode"`
	ManualRate         decimal.Decimal `json:"manual_rate"`
	MarkupRate         decimal.Decimal `json:"markup_rate"`
	ManualFallbackRate decimal.Decimal `json:"manual_fallback_rate"`
	RefreshSeconds     int             `json:"refresh_seconds"`
	MaxStaleSeconds    int             `json:"max_stale_seconds"`
	MaxDeviationRate   decimal.Decimal `json:"max_deviation_rate"`
	USDPerUSDT         decimal.Decimal `json:"usd_per_usdt"`
}

// Config 全项目统一提现配置，持久化在 settings.withdrawal_config。
type Config struct {
	Version int          `json:"version"`
	Alipay  AlipayConfig `json:"alipay"`
	USDT    USDTConfig   `json:"usdt"`
}

// PublicAlipayPolicy 用户侧支付宝规则，可展示费率。
type PublicAlipayPolicy struct {
	Enabled   bool   `json:"enabled"`
	Currency  string `json:"currency"`
	MinAmount string `json:"min_amount"`
	FeeRate   string `json:"fee_rate"`
}

// PublicUSDTPolicy 用户侧 USDT 规则。只暴露对用户汇率，不暴露市场汇率和加点。
type PublicUSDTPolicy struct {
	Enabled           bool   `json:"enabled"`
	Currency          string `json:"currency"`
	Network           string `json:"network"`
	MinAmount         string `json:"min_amount"`
	FeeAmount         string `json:"fee_amount"`
	FeeCurrency       string `json:"fee_currency"`
	DisplayRate       string `json:"display_rate"`
	RateStatus        string `json:"rate_status"`
	RateUpdatedAt     string `json:"rate_updated_at,omitempty"`
	UnavailableReason string `json:"unavailable_reason,omitempty"`
}

// PublicPolicy 用户提现页所需的全部策略。
type PublicPolicy struct {
	Channels []string           `json:"channels"`
	Alipay   PublicAlipayPolicy `json:"alipay"`
	USDT     PublicUSDTPolicy   `json:"usdt"`
}

// QuoteRate 一次报价使用的汇率快照。
type QuoteRate struct {
	MarketRate    decimal.Decimal
	MarkupRate    decimal.Decimal
	EffectiveRate decimal.Decimal
	Source        string
	Kind          string
	Status        string
	FetchedAt     time.Time
	AsOf          time.Time
	Error         string
}

// Quote 统一提现报价。所有金额均为两位小数，汇率保留八位。
type Quote struct {
	Channel       string
	GrossAmount   decimal.Decimal
	GrossCurrency string
	FeeMode       string
	FeeRate       decimal.Decimal
	FeeAmount     decimal.Decimal
	FeeCurrency   string
	NetAmount     decimal.Decimal
	NetCurrency   string
	DebitAmount   decimal.Decimal
	DebitCurrency string
	MarketRate    decimal.Decimal
	MarkupRate    decimal.Decimal
	EffectiveRate decimal.Decimal
	RateSource    string
	RateFetchedAt time.Time
	Network       string
}

// RateProviderStatus 后台展示的单个汇率源最近一次探测结果。
type RateProviderStatus struct {
	ID        string     `json:"id"`
	Role      string     `json:"role"`
	Pair      string     `json:"pair"`
	Rate      string     `json:"rate,omitempty"`
	AsOf      *time.Time `json:"as_of,omitempty"`
	LatencyMS int64      `json:"latency_ms"`
	Status    string     `json:"status"`
	Error     string     `json:"error,omitempty"`
}

// RateView 后台汇率卡片数据。
type RateView struct {
	Mode          string               `json:"mode"`
	MarketRate    decimal.Decimal      `json:"market_rate"`
	MarkupRate    decimal.Decimal      `json:"markup_rate"`
	EffectiveRate decimal.Decimal      `json:"effective_rate"`
	Source        string               `json:"source"`
	Kind          string               `json:"kind,omitempty"`
	Status        string               `json:"status"`
	Quality       string               `json:"quality,omitempty"`
	Warning       string               `json:"warning,omitempty"`
	Error         string               `json:"error,omitempty"`
	FetchedAt     *time.Time           `json:"fetched_at,omitempty"`
	AsOf          *time.Time           `json:"as_of,omitempty"`
	Providers     []RateProviderStatus `json:"providers,omitempty"`
}
