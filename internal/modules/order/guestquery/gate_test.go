package guestquery

import (
	"errors"
	"testing"
	"time"

	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"

	"golang.org/x/crypto/bcrypt"
)

type staticSettingProvider struct {
	setting settingsstorefront.GuestOrderQuerySetting
	err     error
}

func (p staticSettingProvider) GetGuestOrderQuerySetting() (settingsstorefront.GuestOrderQuerySetting, error) {
	return p.setting, p.err
}

func passwordHash(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	return string(hash)
}

func TestGateCheckDisabled(t *testing.T) {
	gate := NewGate(staticSettingProvider{setting: settingsstorefront.GuestOrderQuerySetting{Enabled: false}}, "secret")
	if err := gate.Check(reseller.TenantContext{}, ""); !errors.Is(err, ErrDisabled) {
		t.Fatalf("expected ErrDisabled, got %v", err)
	}
}

func TestGateCheckWithoutPassword(t *testing.T) {
	gate := NewGate(staticSettingProvider{setting: settingsstorefront.GuestOrderQuerySetting{Enabled: true, ConfigVersion: 1}}, "secret")
	if err := gate.Check(reseller.TenantContext{}, ""); err != nil {
		t.Fatalf("expected open access, got %v", err)
	}
}

func TestGateUnlockAndValidateToken(t *testing.T) {
	provider := staticSettingProvider{setting: settingsstorefront.GuestOrderQuerySetting{
		Enabled:       true,
		PasswordHash:  passwordHash(t, "123456"),
		ConfigVersion: 2,
	}}
	gate := NewGate(provider, "secret")
	tenant := reseller.TenantContext{}

	if err := gate.Check(tenant, ""); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("expected locked before unlock, got %v", err)
	}
	if _, _, err := gate.Unlock(tenant, "wrong"); !errors.Is(err, ErrPasswordInvalid) {
		t.Fatalf("expected invalid password, got %v", err)
	}
	token, expiresAt, err := gate.Unlock(tenant, "123456")
	if err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if expiresAt.Before(time.Now().Add(29 * time.Minute)) {
		t.Fatalf("unexpected token expiry: %v", expiresAt)
	}
	if err := gate.Check(tenant, token); err != nil {
		t.Fatalf("expected valid token, got %v", err)
	}
	if err := gate.Check(tenant, token+"x"); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("expected tampered token rejection, got %v", err)
	}

	provider.setting.ConfigVersion = 3
	gate.settings = provider
	if err := gate.Check(tenant, token); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("expected version change to invalidate token, got %v", err)
	}
}

func TestGateTokenExpiryAndTenantBinding(t *testing.T) {
	provider := staticSettingProvider{setting: settingsstorefront.GuestOrderQuerySetting{
		Enabled:       true,
		PasswordHash:  passwordHash(t, "123456"),
		ConfigVersion: 1,
	}}
	gate := NewGate(provider, "secret")
	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	gate.now = func() time.Time { return now }

	token, _, err := gate.Unlock(reseller.TenantContext{}, "123456")
	if err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if err := gate.ValidateToken(provider.setting, reseller.TenantContext{}, token); err != nil {
		t.Fatalf("expected token valid at issue time, got %v", err)
	}

	gate.now = func() time.Time { return now.Add(tokenTTL) }
	if err := gate.ValidateToken(provider.setting, reseller.TenantContext{}, token); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("expected expired token rejection, got %v", err)
	}

	now = time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	gate.now = func() time.Time { return now }
	resellerID := uint(9)
	otherTenant := reseller.TenantContext{ResellerID: &resellerID}
	if err := gate.ValidateToken(provider.setting, otherTenant, token); !errors.Is(err, ErrTokenInvalid) {
		t.Fatalf("expected tenant mismatch rejection, got %v", err)
	}
}
