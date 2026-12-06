package settingsstorefront

import (
	"fmt"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

const (
	FeatureArrivalReminder      = "arrival_reminder"
	FeatureGuestOrderSummary    = "guest_order_summary"
	FeatureGuestOrderBalance    = "guest_order_balance_pay"
	FeatureFlyToCart            = "fly_to_cart"
	FeatureCurrencyFormat       = "currency_format"
	FeatureScrollRestoration    = "scroll_restoration"
	FeaturePrismTopActions      = "prism_top_actions"
	FeaturePrismBottomActions   = "prism_bottom_actions"
	FeaturePrismThemeTransition = "prism_theme_transition"
	FeatureApiAccess            = "api_access"
	FeatureResellerConsole      = "reseller_console"
)

// StorefrontFeatureFlags 前台功能开关。存量开关默认开启，新增对外入口默认关闭。
type StorefrontFeatureFlags struct {
	ArrivalReminder      bool `json:"arrival_reminder"`
	GuestOrderSummary    bool `json:"guest_order_summary"`
	GuestOrderBalancePay bool `json:"guest_order_balance_pay"`
	FlyToCart            bool `json:"fly_to_cart"`
	CurrencyFormat       bool `json:"currency_format"`
	ScrollRestoration    bool `json:"scroll_restoration"`
	PrismTopActions      bool `json:"prism_top_actions"`
	PrismBottomActions   bool `json:"prism_bottom_actions"`
	PrismThemeTransition bool `json:"prism_theme_transition"`
	ApiAccess            bool `json:"api_access"`
	ResellerConsole      bool `json:"reseller_console"`
}

var storefrontFeatureFlagKeys = []string{
	FeatureArrivalReminder,
	FeatureGuestOrderSummary,
	FeatureGuestOrderBalance,
	FeatureFlyToCart,
	FeatureCurrencyFormat,
	FeatureScrollRestoration,
	FeaturePrismTopActions,
	FeaturePrismBottomActions,
	FeaturePrismThemeTransition,
	FeatureApiAccess,
	FeatureResellerConsole,
}

// DefaultStorefrontFeatureFlags 返回全开默认值。
func DefaultStorefrontFeatureFlags() StorefrontFeatureFlags {
	return StorefrontFeatureFlags{
		ArrivalReminder:      true,
		GuestOrderSummary:    true,
		GuestOrderBalancePay: true,
		FlyToCart:            true,
		CurrencyFormat:       true,
		ScrollRestoration:    true,
		PrismTopActions:      true,
		PrismBottomActions:   true,
		PrismThemeTransition: true,
		ApiAccess:            false,
		ResellerConsole:      false,
	}
}

// DefaultStorefrontFeatureFlagsMap 返回公共配置可直接输出的全开默认值。
func DefaultStorefrontFeatureFlagsMap() map[string]interface{} {
	return StorefrontFeatureFlagsToMap(DefaultStorefrontFeatureFlags())
}

// StorefrontFeatureFlagsToMap 将结构体转为设置 JSON。
func StorefrontFeatureFlagsToMap(flags StorefrontFeatureFlags) map[string]interface{} {
	return map[string]interface{}{
		FeatureArrivalReminder:      flags.ArrivalReminder,
		FeatureGuestOrderSummary:    flags.GuestOrderSummary,
		FeatureGuestOrderBalance:    flags.GuestOrderBalancePay,
		FeatureFlyToCart:            flags.FlyToCart,
		FeatureCurrencyFormat:       flags.CurrencyFormat,
		FeatureScrollRestoration:    flags.ScrollRestoration,
		FeaturePrismTopActions:      flags.PrismTopActions,
		FeaturePrismBottomActions:   flags.PrismBottomActions,
		FeaturePrismThemeTransition: flags.PrismThemeTransition,
		FeatureApiAccess:            flags.ApiAccess,
		FeatureResellerConsole:      flags.ResellerConsole,
	}
}

// DecodeStorefrontFeatureFlags 解码设置；缺键或非布尔值回退默认 true，未知键忽略。
func DecodeStorefrontFeatureFlags(raw interface{}) StorefrontFeatureFlags {
	flags := DefaultStorefrontFeatureFlags()
	value := featureFlagValueMap(raw)
	if value == nil {
		return flags
	}
	flags.ArrivalReminder = featureFlagBool(value[FeatureArrivalReminder], flags.ArrivalReminder)
	flags.GuestOrderSummary = featureFlagBool(value[FeatureGuestOrderSummary], flags.GuestOrderSummary)
	flags.GuestOrderBalancePay = featureFlagBool(value[FeatureGuestOrderBalance], flags.GuestOrderBalancePay)
	flags.FlyToCart = featureFlagBool(value[FeatureFlyToCart], flags.FlyToCart)
	flags.CurrencyFormat = featureFlagBool(value[FeatureCurrencyFormat], flags.CurrencyFormat)
	flags.ScrollRestoration = featureFlagBool(value[FeatureScrollRestoration], flags.ScrollRestoration)
	flags.PrismTopActions = featureFlagBool(value[FeaturePrismTopActions], flags.PrismTopActions)
	flags.PrismBottomActions = featureFlagBool(value[FeaturePrismBottomActions], flags.PrismBottomActions)
	flags.PrismThemeTransition = featureFlagBool(value[FeaturePrismThemeTransition], flags.PrismThemeTransition)
	flags.ApiAccess = featureFlagBool(value[FeatureApiAccess], flags.ApiAccess)
	flags.ResellerConsole = featureFlagBool(value[FeatureResellerConsole], flags.ResellerConsole)
	return flags
}

// NormalizeStorefrontFeatureFlagsJSON Registry 写入策略：只保留已知布尔键。
func NormalizeStorefrontFeatureFlagsJSON(value jsonmap.JSON) jsonmap.JSON {
	return jsonmap.JSON(DefaultStorefrontFeatureFlagsMapWith(value))
}

// NormalizeStorefrontFeatureFlagsAny 公共配置读取归一化，兼容 map / jsonmap.JSON / nil。
func NormalizeStorefrontFeatureFlagsAny(raw interface{}) map[string]interface{} {
	return DefaultStorefrontFeatureFlagsMapWith(raw)
}

// ValidateStorefrontFeatureFlagsJSON 校验归一化结果完整且均为布尔值。
func ValidateStorefrontFeatureFlagsJSON(value jsonmap.JSON) error {
	for _, key := range storefrontFeatureFlagKeys {
		raw, ok := value[key]
		if !ok {
			return fmt.Errorf("storefront feature flags: missing %s", key)
		}
		if _, ok := raw.(bool); !ok {
			return fmt.Errorf("storefront feature flags: %s must be boolean", key)
		}
	}
	return nil
}

// GuestOrderBalancePayEnabled 读取游客订单余额支付开关，缺省开启。
func GuestOrderBalancePayEnabled(raw interface{}) bool {
	return DecodeStorefrontFeatureFlags(raw).GuestOrderBalancePay
}

func DefaultStorefrontFeatureFlagsMapWith(raw interface{}) map[string]interface{} {
	return StorefrontFeatureFlagsToMap(DecodeStorefrontFeatureFlags(raw))
}

func featureFlagValueMap(raw interface{}) map[string]interface{} {
	switch value := raw.(type) {
	case nil:
		return nil
	case map[string]interface{}:
		return value
	case jsonmap.JSON:
		return map[string]interface{}(value)
	default:
		return nil
	}
}

func featureFlagBool(raw interface{}, fallback bool) bool {
	value, ok := raw.(bool)
	if !ok {
		return fallback
	}
	return value
}
