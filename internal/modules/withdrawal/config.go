package withdrawal

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/shopspring/decimal"
)

const (
	defaultAlipayMinAmount  = "10.00"
	defaultAlipayFeeRate    = "0.06"
	defaultUSDTMinAmount    = "2.00"
	defaultUSDTFeeAmount    = "1.00"
	defaultRateMode         = RateModeAuto
	defaultManualRate       = "7.2000"
	defaultMarkupRate       = "0.06"
	defaultManualFallback   = "7.2000"
	defaultMaxDeviationRate = "0.02"
	defaultRefreshSeconds   = 300
	defaultMaxStaleSeconds  = 1800
	defaultUSDPerUSDT       = "1.00"
	withdrawalConfigVersion = 2
)

// DefaultConfig 返回未配置时的安全默认值。业务运行时必须优先读取 settings。
func DefaultConfig() Config {
	return Config{
		Version: withdrawalConfigVersion,
		Alipay: AlipayConfig{
			Enabled:   true,
			MinAmount: decimal.RequireFromString(defaultAlipayMinAmount),
			FeeRate:   decimal.RequireFromString(defaultAlipayFeeRate),
		},
		USDT: USDTConfig{
			Enabled:            true,
			Network:            "TRC20",
			MinAmount:          decimal.RequireFromString(defaultUSDTMinAmount),
			FeeAmount:          decimal.RequireFromString(defaultUSDTFeeAmount),
			RateMode:           defaultRateMode,
			ManualRate:         decimal.RequireFromString(defaultManualRate),
			MarkupRate:         decimal.RequireFromString(defaultMarkupRate),
			ManualFallbackRate: decimal.RequireFromString(defaultManualFallback),
			RefreshSeconds:     defaultRefreshSeconds,
			MaxStaleSeconds:    defaultMaxStaleSeconds,
			MaxDeviationRate:   decimal.RequireFromString(defaultMaxDeviationRate),
			USDPerUSDT:         decimal.RequireFromString(defaultUSDPerUSDT),
		},
	}
}

// DecodeConfig 用默认值打底，只覆盖请求中明确出现的字段，避免后台漏传字段被清零。
func DecodeConfig(raw jsonmap.JSON) Config {
	cfg := DefaultConfig()
	if raw == nil {
		return cfg
	}
	if value := intValue(raw["version"]); value > 0 {
		cfg.Version = value
	}
	alipay := mapValue(raw["alipay"])
	if alipay != nil {
		cfg.Alipay.Enabled = boolValue(alipay["enabled"], cfg.Alipay.Enabled)
		cfg.Alipay.MinAmount = decimalValue(alipay["min_amount"], cfg.Alipay.MinAmount)
		cfg.Alipay.FeeRate = decimalValue(alipay["fee_rate"], cfg.Alipay.FeeRate)
	}
	usdt := mapValue(raw["usdt"])
	if usdt != nil {
		cfg.USDT.Enabled = boolValue(usdt["enabled"], cfg.USDT.Enabled)
		cfg.USDT.MinAmount = decimalValue(usdt["min_amount"], cfg.USDT.MinAmount)
		cfg.USDT.FeeAmount = decimalValue(usdt["fee_amount"], cfg.USDT.FeeAmount)
		cfg.USDT.RateMode = stringValue(usdt["rate_mode"], cfg.USDT.RateMode)
		cfg.USDT.ManualRate = decimalValue(usdt["manual_rate"], cfg.USDT.ManualRate)
		cfg.USDT.MarkupRate = decimalValue(usdt["markup_rate"], cfg.USDT.MarkupRate)
		cfg.USDT.ManualFallbackRate = decimalValue(usdt["manual_fallback_rate"], cfg.USDT.ManualFallbackRate)
		cfg.USDT.RefreshSeconds = intValueDefault(usdt["refresh_seconds"], cfg.USDT.RefreshSeconds)
		cfg.USDT.MaxStaleSeconds = intValueDefault(usdt["max_stale_seconds"], cfg.USDT.MaxStaleSeconds)
		cfg.USDT.MaxDeviationRate = decimalValue(usdt["max_deviation_rate"], cfg.USDT.MaxDeviationRate)
		cfg.USDT.USDPerUSDT = decimalValue(usdt["usd_per_usdt"], cfg.USDT.USDPerUSDT)
	}
	cfg.USDT.Network = "TRC20"
	return cfg
}

// NormalizeConfigJSON 归一化设置值；未知字段被丢弃，缺失字段补默认值。
func NormalizeConfigJSON(value jsonmap.JSON) jsonmap.JSON {
	return jsonmap.JSON(ConfigToMap(DecodeConfig(value)))
}

// ConfigToMap 序列化为设置存储结构。
func ConfigToMap(cfg Config) map[string]interface{} {
	return map[string]interface{}{
		"version": cfg.Version,
		"alipay": map[string]interface{}{
			"enabled":    cfg.Alipay.Enabled,
			"min_amount": cfg.Alipay.MinAmount.StringFixed(2),
			"fee_rate":   cfg.Alipay.FeeRate.StringFixed(4),
		},
		"usdt": map[string]interface{}{
			"enabled":              cfg.USDT.Enabled,
			"network":              "TRC20",
			"min_amount":           cfg.USDT.MinAmount.StringFixed(2),
			"fee_amount":           cfg.USDT.FeeAmount.StringFixed(2),
			"rate_mode":            cfg.USDT.RateMode,
			"manual_rate":          cfg.USDT.ManualRate.StringFixed(4),
			"markup_rate":          cfg.USDT.MarkupRate.StringFixed(4),
			"manual_fallback_rate": cfg.USDT.ManualFallbackRate.StringFixed(4),
			"refresh_seconds":      cfg.USDT.RefreshSeconds,
			"max_stale_seconds":    cfg.USDT.MaxStaleSeconds,
			"max_deviation_rate":   cfg.USDT.MaxDeviationRate.StringFixed(4),
			"usd_per_usdt":         cfg.USDT.USDPerUSDT.StringFixed(4),
		},
	}
}

// ValidateConfig 校验后台保存值。费率按小数存储，0.06 表示 6%。
func ValidateConfig(cfg Config) error {
	if cfg.Alipay.FeeRate.LessThan(decimal.Zero) || cfg.Alipay.FeeRate.GreaterThan(decimal.NewFromInt(1)) {
		return fmt.Errorf("%w: 支付宝费率必须在 0-100%% 之间", ErrConfigInvalid)
	}
	if cfg.Alipay.MinAmount.LessThan(decimal.Zero) {
		return fmt.Errorf("%w: 支付宝最低额不能为负数", ErrConfigInvalid)
	}
	if !cfg.Alipay.MinAmount.IsInteger() {
		return fmt.Errorf("%w: 支付宝最低提现额必须为整数", ErrConfigInvalid)
	}
	if cfg.USDT.MinAmount.LessThan(decimal.Zero) {
		return fmt.Errorf("%w: USDT 最低额不能为负数", ErrConfigInvalid)
	}
	if !cfg.USDT.MinAmount.IsInteger() {
		return fmt.Errorf("%w: USDT 最低提现额必须为整数", ErrConfigInvalid)
	}
	if cfg.USDT.FeeAmount.LessThan(decimal.Zero) {
		return fmt.Errorf("%w: USDT 固定手续费不能为负数", ErrConfigInvalid)
	}
	if cfg.USDT.RateMode != RateModeAuto && cfg.USDT.RateMode != RateModeManual {
		return fmt.Errorf("%w: 汇率模式只能是 auto 或 manual", ErrConfigInvalid)
	}
	if cfg.USDT.ManualRate.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: 手工汇率必须大于 0", ErrConfigInvalid)
	}
	if cfg.USDT.MarkupRate.LessThan(decimal.Zero) || cfg.USDT.MarkupRate.GreaterThan(decimal.NewFromInt(1)) {
		return fmt.Errorf("%w: 汇率加点必须在 0-100%% 之间", ErrConfigInvalid)
	}
	if cfg.USDT.ManualFallbackRate.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: 手工兜底汇率必须大于 0", ErrConfigInvalid)
	}
	if cfg.USDT.RefreshSeconds < 60 {
		return fmt.Errorf("%w: 汇率刷新间隔不能小于 60 秒", ErrConfigInvalid)
	}
	if cfg.USDT.MaxStaleSeconds < 60 {
		return fmt.Errorf("%w: 汇率最大 stale 不能小于 60 秒", ErrConfigInvalid)
	}
	if cfg.USDT.MaxDeviationRate.LessThanOrEqual(decimal.Zero) || cfg.USDT.MaxDeviationRate.GreaterThan(decimal.RequireFromString("0.05")) {
		return fmt.Errorf("%w: 异常偏离阈值必须在 0-5%% 之间", ErrConfigInvalid)
	}
	if cfg.USDT.USDPerUSDT.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: USD/USDT 折算必须大于 0", ErrConfigInvalid)
	}
	return nil
}

func mapValue(value interface{}) map[string]interface{} {
	switch typed := value.(type) {
	case map[string]interface{}:
		return typed
	case jsonmap.JSON:
		return map[string]interface{}(typed)
	default:
		return nil
	}
}

func decimalValue(value interface{}, fallback decimal.Decimal) decimal.Decimal {
	if value == nil {
		return fallback
	}
	var (
		parsed decimal.Decimal
		ok     bool
	)
	switch typed := value.(type) {
	case string:
		var err error
		parsed, err = decimal.NewFromString(strings.TrimSpace(typed))
		ok = err == nil
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return fallback
		}
		parsed = decimal.NewFromFloat(typed)
		ok = true
	case float32:
		parsed = decimal.NewFromFloat32(typed)
		ok = true
	case int:
		parsed = decimal.NewFromInt(int64(typed))
		ok = true
	case int64:
		parsed = decimal.NewFromInt(typed)
		ok = true
	case json.Number:
		var err error
		parsed, err = decimal.NewFromString(typed.String())
		ok = err == nil
	default:
		var err error
		parsed, err = decimal.NewFromString(strings.TrimSpace(fmt.Sprint(value)))
		ok = err == nil
	}
	if !ok {
		return fallback
	}
	return parsed
}

func stringValue(value interface{}, fallback string) string {
	if value == nil {
		return fallback
	}
	parsed := strings.TrimSpace(fmt.Sprint(value))
	if parsed == "" {
		return fallback
	}
	return parsed
}

func boolValue(value interface{}, fallback bool) bool {
	if value == nil {
		return fallback
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		parsed, err := strconv.ParseBool(strings.TrimSpace(typed))
		if err == nil {
			return parsed
		}
	}
	return fallback
}

func intValue(value interface{}) int {
	return intValueDefault(value, 0)
}

func intValueDefault(value interface{}, fallback int) int {
	if value == nil {
		return fallback
	}
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil {
			return parsed
		}
	case json.Number:
		parsed, err := typed.Int64()
		if err == nil {
			return int(parsed)
		}
	}
	return fallback
}
