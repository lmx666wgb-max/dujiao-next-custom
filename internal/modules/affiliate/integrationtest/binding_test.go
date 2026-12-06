package integrationtest

import (
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
)

func TestResolveBoundAffiliateUsesRegistrationBinding(t *testing.T) {
	svc, db, _ := setupAffiliateServiceTest(t)

	promoter := createAffiliateTestUser(t, db, "bound-promoter@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "BOUND001", constants.AffiliateProfileStatusActive)
	buyer := createAffiliateTestUser(t, db, "bound-buyer@example.com")
	boundAt := time.Now()
	if err := db.Model(&userdomain.User{}).Where("id = ?", buyer.ID).Updates(map[string]interface{}{
		"referrer_affiliate_profile_id": profile.ID,
		"referrer_affiliate_code":       profile.AffiliateCode,
		"referrer_bound_at":             boundAt,
	}).Error; err != nil {
		t.Fatalf("bind user: %v", err)
	}

	profileID, code, err := svc.ResolveBoundAffiliate(buyer.ID)
	if err != nil {
		t.Fatalf("resolve bound affiliate: %v", err)
	}
	if profileID == nil || *profileID != profile.ID {
		t.Fatalf("profile id = %v, want %d", profileID, profile.ID)
	}
	if code != profile.AffiliateCode {
		t.Fatalf("code = %q, want %q", code, profile.AffiliateCode)
	}
}

func TestResolveBoundAffiliateIgnoresInactiveAndUnboundUsers(t *testing.T) {
	svc, db, _ := setupAffiliateServiceTest(t)

	promoter := createAffiliateTestUser(t, db, "inactive-promoter@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "INACTIVE1", constants.AffiliateProfileStatusDisabled)
	buyer := createAffiliateTestUser(t, db, "inactive-buyer@example.com")
	if err := db.Model(&userdomain.User{}).Where("id = ?", buyer.ID).Updates(map[string]interface{}{
		"referrer_affiliate_profile_id": profile.ID,
		"referrer_affiliate_code":       profile.AffiliateCode,
		"referrer_bound_at":             time.Now(),
	}).Error; err != nil {
		t.Fatalf("bind user: %v", err)
	}
	if profileID, code, err := svc.ResolveBoundAffiliate(buyer.ID); err != nil || profileID != nil || code != "" {
		t.Fatalf("inactive profile must not pay commission, got id=%v code=%q err=%v", profileID, code, err)
	}

	unbound := createAffiliateTestUser(t, db, "unbound-buyer@example.com")
	if profileID, code, err := svc.ResolveBoundAffiliate(unbound.ID); err != nil || profileID != nil || code != "" {
		t.Fatalf("unbound user must have no affiliate, got id=%v code=%q err=%v", profileID, code, err)
	}
}

func TestResolveReferralCodeReturnsInvalidOnlyWhenProgramEnabled(t *testing.T) {
	svc, db, _ := setupAffiliateServiceTest(t)

	promoter := createAffiliateTestUser(t, db, "referral-resolver@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "RESOLVE1", constants.AffiliateProfileStatusActive)

	profileID, code, enabled, err := svc.ResolveReferralCode(" resolve1 ")
	if err != nil || !enabled || profileID != profile.ID || code != profile.AffiliateCode {
		t.Fatalf("valid code: id=%d code=%q enabled=%v err=%v", profileID, code, enabled, err)
	}

	profileID, _, enabled, err = svc.ResolveReferralCode("NOTEXIST")
	if err != nil || !enabled || profileID != 0 {
		t.Fatalf("invalid code: id=%d enabled=%v err=%v", profileID, enabled, err)
	}

	if err := db.Model(&affiliatedomain.Profile{}).Where("id = ?", profile.ID).Update("status", constants.AffiliateProfileStatusDisabled).Error; err != nil {
		t.Fatalf("disable profile: %v", err)
	}
	profileID, _, enabled, err = svc.ResolveReferralCode("RESOLVE1")
	if err != nil || !enabled || profileID != 0 {
		t.Fatalf("disabled profile: id=%d enabled=%v err=%v", profileID, enabled, err)
	}
}
