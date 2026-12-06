package settingsstorefront

import (
	"reflect"
	"testing"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestDefaultStorefrontFeatureFlagsAllEnabled(t *testing.T) {
	got := DefaultStorefrontFeatureFlags()
	want := StorefrontFeatureFlags{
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
	if got != want {
		t.Fatalf("defaults mismatch: %#v", got)
	}
}

func TestDecodeStorefrontFeatureFlags(t *testing.T) {
	tests := []struct {
		name string
		raw  interface{}
		want bool
	}{
		{name: "nil falls back to true", raw: nil, want: true},
		{name: "missing key falls back to true", raw: map[string]interface{}{}, want: true},
		{name: "explicit false wins", raw: map[string]interface{}{"arrival_reminder": false}, want: false},
		{name: "string false is invalid", raw: map[string]interface{}{"arrival_reminder": "false"}, want: true},
		{name: "number is invalid", raw: jsonmap.JSON{"arrival_reminder": float64(0)}, want: true},
		{name: "jsonmap false wins", raw: jsonmap.JSON{"arrival_reminder": false}, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := DecodeStorefrontFeatureFlags(test.raw).ArrivalReminder; got != test.want {
				t.Fatalf("arrival reminder = %v, want %v", got, test.want)
			}
		})
	}
}

func TestStorefrontExternalFeatureFlagsDefaultDisabled(t *testing.T) {
	got := DecodeStorefrontFeatureFlags(nil)
	if got.ApiAccess || got.ResellerConsole {
		t.Fatalf("api_access/reseller_console must default false, got %#v", got)
	}
	enabled := DecodeStorefrontFeatureFlags(map[string]interface{}{
		"api_access":       true,
		"reseller_console": true,
	})
	if !enabled.ApiAccess || !enabled.ResellerConsole {
		t.Fatalf("explicit true must win, got %#v", enabled)
	}
}

func TestNormalizeStorefrontFeatureFlagsDropsUnknownAndFillsDefaults(t *testing.T) {
	got := NormalizeStorefrontFeatureFlagsJSON(jsonmap.JSON{
		"guest_order_balance_pay": false,
		"unknown_key":             false,
	})
	want := DefaultStorefrontFeatureFlagsMap()
	want["guest_order_balance_pay"] = false
	if !reflect.DeepEqual(got, jsonmap.JSON(want)) {
		t.Fatalf("normalized flags mismatch:\nwant: %#v\n got: %#v", want, got)
	}
	if _, ok := got["unknown_key"]; ok {
		t.Fatalf("unknown key was persisted: %#v", got)
	}
}

func TestValidateStorefrontFeatureFlags(t *testing.T) {
	if err := ValidateStorefrontFeatureFlagsJSON(jsonmap.JSON(DefaultStorefrontFeatureFlagsMap())); err != nil {
		t.Fatalf("default flags invalid: %v", err)
	}
	if err := ValidateStorefrontFeatureFlagsJSON(jsonmap.JSON{"arrival_reminder": true}); err == nil {
		t.Fatal("expected missing keys to fail validation")
	}
	if err := ValidateStorefrontFeatureFlagsJSON(jsonmap.JSON{"arrival_reminder": "true"}); err == nil {
		t.Fatal("expected non-boolean to fail validation")
	}
}
