package integrationtest

import (
	"errors"
	"testing"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
)

type stubAffiliateReferralResolver struct {
	profileID uint
	code      string
	enabled   bool
	err       error
}

func (s stubAffiliateReferralResolver) ResolveReferralCode(string) (uint, string, bool, error) {
	return s.profileID, s.code, s.enabled, s.err
}

func TestRegisterWithAffiliateBindsOnlyAtRegistration(t *testing.T) {
	svc, _, db := setupTelegramOAuthTestService(t)
	svc.SetAffiliateReferralResolver(stubAffiliateReferralResolver{
		profileID: 42,
		code:      "PROMO2026",
		enabled:   true,
	})

	user, _, _, err := svc.RegisterWithAffiliate("affiliate-bound@example.com", "Secret123", "", "", "promo2026", true, false)
	if err != nil {
		t.Fatalf("register with affiliate: %v", err)
	}
	if user.ReferrerAffiliateProfileID == nil || *user.ReferrerAffiliateProfileID != 42 {
		t.Fatalf("referrer profile id = %v, want 42", user.ReferrerAffiliateProfileID)
	}
	if user.ReferrerAffiliateCode != "PROMO2026" {
		t.Fatalf("referrer code = %q, want PROMO2026", user.ReferrerAffiliateCode)
	}
	if user.ReferrerBoundAt == nil {
		t.Fatal("referrer bound at should be set")
	}

	var stored userdomain.User
	if err := db.Where("email = ?", "affiliate-bound@example.com").First(&stored).Error; err != nil {
		t.Fatalf("load stored user: %v", err)
	}
	if stored.ReferrerAffiliateProfileID == nil || *stored.ReferrerAffiliateProfileID != 42 {
		t.Fatalf("stored referrer profile id = %v, want 42", stored.ReferrerAffiliateProfileID)
	}
}

func TestRegisterWithAffiliateRejectsInvalidCodeBeforeCreatingUser(t *testing.T) {
	svc, _, db := setupTelegramOAuthTestService(t)
	svc.SetAffiliateReferralResolver(stubAffiliateReferralResolver{
		code:    "BADCODE",
		enabled: true,
	})

	_, _, _, err := svc.RegisterWithAffiliate("invalid-affiliate@example.com", "Secret123", "", "", "BADCODE", true, false)
	if !errors.Is(err, userauthapp.ErrAffiliateCodeInvalid) {
		t.Fatalf("err = %v, want ErrAffiliateCodeInvalid", err)
	}
	var count int64
	if err := db.Model(&userdomain.User{}).Where("email = ?", "invalid-affiliate@example.com").Count(&count).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 0 {
		t.Fatalf("invalid affiliate code must not create user, got %d", count)
	}
}

func TestRegisterWithAffiliateIgnoresCodeWhenProgramDisabled(t *testing.T) {
	svc, _, _ := setupTelegramOAuthTestService(t)
	svc.SetAffiliateReferralResolver(stubAffiliateReferralResolver{
		profileID: 42,
		code:      "PROMO2026",
		enabled:   false,
	})

	user, _, _, err := svc.RegisterWithAffiliate("affiliate-disabled@example.com", "Secret123", "", "", "PROMO2026", true, false)
	if err != nil {
		t.Fatalf("register with disabled affiliate program: %v", err)
	}
	if user.ReferrerAffiliateProfileID != nil || user.ReferrerAffiliateCode != "" {
		t.Fatalf("disabled affiliate program must not bind, got id=%v code=%q", user.ReferrerAffiliateProfileID, user.ReferrerAffiliateCode)
	}
}
