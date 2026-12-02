package guestquery

import (
	"errors"
	"testing"

	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
)

type staticSettingProvider struct {
	setting settingsstorefront.GuestOrderQuerySetting
	err     error
}

func (p staticSettingProvider) GetGuestOrderQuerySetting() (settingsstorefront.GuestOrderQuerySetting, error) {
	return p.setting, p.err
}

func TestGateCheckDisabled(t *testing.T) {
	gate := NewGate(staticSettingProvider{setting: settingsstorefront.GuestOrderQuerySetting{Enabled: false}})
	if err := gate.Check(); !errors.Is(err, ErrDisabled) {
		t.Fatalf("expected ErrDisabled, got %v", err)
	}
}

func TestGateCheckEnabled(t *testing.T) {
	gate := NewGate(staticSettingProvider{setting: settingsstorefront.GuestOrderQuerySetting{Enabled: true}})
	if err := gate.Check(); err != nil {
		t.Fatalf("expected open access, got %v", err)
	}
}

func TestGateCheckSettingError(t *testing.T) {
	gate := NewGate(staticSettingProvider{err: errors.New("database unavailable")})
	if err := gate.Check(); !errors.Is(err, ErrDisabled) {
		t.Fatalf("expected fail closed, got %v", err)
	}
}
