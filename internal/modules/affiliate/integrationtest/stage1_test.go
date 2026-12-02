package integrationtest

import (
	"errors"
	"testing"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	affiliategormstore "github.com/dujiao-next/internal/modules/affiliate/infrastructure/gormstore"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	"github.com/dujiao-next/internal/testkit/memorysettings"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

// 阶段1：推广码校验必须区分有效/无效，同时重复点击仍算有效码但不能重复写点击。
func TestTrackClickReturnsCodeValidity(t *testing.T) {
	svc, db, store := setupAffiliateServiceTest(t)
	user := createAffiliateTestUser(t, db, "click-validity@example.com")
	profile := createAffiliateTestProfile(t, db, user.ID, "CLICK001", constants.AffiliateProfileStatusActive)

	valid, err := svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: "NOTEXIST",
		VisitorKey:    "visitor-1",
		LandingPath:   "/",
	})
	if err != nil {
		t.Fatalf("invalid code TrackClick: %v", err)
	}
	if valid {
		t.Fatal("invalid code must return valid=false")
	}

	valid, err = svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: profile.AffiliateCode,
		VisitorKey:    "visitor-1",
		LandingPath:   "/",
	})
	if err != nil {
		t.Fatalf("valid code TrackClick: %v", err)
	}
	if !valid {
		t.Fatal("valid code must return valid=true")
	}

	// 同访客同路径的重复点击仍是有效码，但不重复写点击。
	valid, err = svc.TrackClick(affiliateapp.TrackClickInput{
		AffiliateCode: profile.AffiliateCode,
		VisitorKey:    "visitor-1",
		LandingPath:   "/",
	})
	if err != nil {
		t.Fatalf("duplicate TrackClick: %v", err)
	}
	if !valid {
		t.Fatal("duplicate click of a valid code must return valid=true")
	}
	count, err := store.CountClicksByProfile(profile.ID)
	if err != nil {
		t.Fatalf("count clicks: %v", err)
	}
	if count != 1 {
		t.Fatalf("click count = %d, want 1", count)
	}
}

// 阶段1：唯一键冲突后必须回查已存在的档案，而不是盲目换码重试。
type concurrentOpenStore struct {
	affiliatecontract.Store
	existing      *affiliatedomain.Profile
	createWasCall bool
}

func (s *concurrentOpenStore) GetProfileByUserID(userID uint) (*affiliatedomain.Profile, error) {
	// 模拟两个请求同时通过“未开通”检查：第一次查不到，创建冲突后回查能查到。
	if !s.createWasCall {
		return nil, nil
	}
	if s.existing != nil && s.existing.UserID == userID {
		return s.existing, nil
	}
	return s.Store.GetProfileByUserID(userID)
}

func (s *concurrentOpenStore) CreateProfile(profile *affiliatedomain.Profile) error {
	s.createWasCall = true
	return errors.New("UNIQUE constraint failed: affiliate_profiles.user_id")
}

func TestOpenAffiliateRecoversFromConcurrentCreate(t *testing.T) {
	_, db, realStore := setupAffiliateServiceTest(t)
	user := createAffiliateTestUser(t, db, "concurrent-open@example.com")
	existing := createAffiliateTestProfile(t, db, user.ID, "RACE0001", constants.AffiliateProfileStatusActive)

	wrapped := &concurrentOpenStore{Store: realStore, existing: &existing}
	settings := settingsapp.NewService(memorysettings.New())
	if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{Enabled: true, CommissionRate: 20}); err != nil {
		t.Fatalf("init affiliate setting: %v", err)
	}
	svc := affiliateapp.NewService(wrapped, userstore.New(db), nil, nil, nil, settings)

	got, err := svc.OpenAffiliate(user.ID)
	if err != nil {
		t.Fatalf("OpenAffiliate after concurrent create: %v", err)
	}
	if got == nil || got.ID != existing.ID || got.AffiliateCode != existing.AffiliateCode {
		t.Fatalf("got %+v, want existing profile %+v", got, existing)
	}
}

// 阶段1：延迟佣金任务遇到部分退款时，只能按剩余金额折算，不能按全额补发。
func TestHandleOrderPaidProratesPartiallyRefundedOrder(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		refunded   string
		wantBase   string
		wantAmount string
		wantNone   bool
	}{
		{name: "partial refund prorates base and commission", status: constants.OrderStatusPartiallyRefunded, refunded: "40", wantBase: "60.00", wantAmount: "12.00"},
		{name: "full refund creates no commission even if status is partial", status: constants.OrderStatusPartiallyRefunded, refunded: "100", wantNone: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, db, _ := setupAffiliateServiceTest(t)
			if err := db.AutoMigrate(&affiliatedomain.Commission{}); err != nil {
				t.Fatalf("migrate commission: %v", err)
			}
			promoter := createAffiliateTestUser(t, db, "prorate@example.com")
			profile := createAffiliateTestProfile(t, db, promoter.ID, "PRORATE1", constants.AffiliateProfileStatusActive)

			order := &orderdomain.Order{
				ID:                 10,
				UserID:             promoter.ID + 1,
				Status:             tc.status,
				TotalAmount:        money.FromDecimal(decimal.NewFromInt(100)),
				RefundedAmount:     money.FromDecimal(decimal.RequireFromString(tc.refunded)),
				AffiliateProfileID: &profile.ID,
				Items:              []orderdomain.OrderItem{{ProductID: 1, TotalPrice: money.FromDecimal(decimal.NewFromInt(100))}},
			}
			store := affiliategormstore.New(db)
			settings := settingsapp.NewService(memorysettings.New())
			if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{Enabled: true, CommissionRate: 20}); err != nil {
				t.Fatalf("init affiliate setting: %v", err)
			}
			svc := affiliateapp.NewService(store, userstore.New(db), staticOrderReader{order}, staticProductReader{}, nil, settings)
			if err := svc.HandleOrderPaid(order.ID); err != nil {
				t.Fatalf("HandleOrderPaid: %v", err)
			}
			got, err := store.GetCommissionByOrderAndProfile(order.ID, profile.ID, constants.AffiliateCommissionTypeOrder)
			if err != nil {
				t.Fatalf("load commission: %v", err)
			}
			if tc.wantNone {
				if got != nil {
					t.Fatalf("expected no commission, got base=%s amount=%s", got.BaseAmount.String(), got.CommissionAmount.String())
				}
				return
			}
			if got == nil {
				t.Fatal("expected commission, got nil")
			}
			if got.BaseAmount.String() != tc.wantBase || got.CommissionAmount.String() != tc.wantAmount {
				t.Fatalf("base=%s amount=%s, want base=%s amount=%s", got.BaseAmount.String(), got.CommissionAmount.String(), tc.wantBase, tc.wantAmount)
			}
		})
	}
}

// 阶段1：退款冲销本身必须支持游客订单（user_id=0）。
func TestHandleOrderRefundedAppliesToGuestOrder(t *testing.T) {
	_, db, _ := setupAffiliateServiceTest(t)
	if err := db.AutoMigrate(&affiliatedomain.Commission{}); err != nil {
		t.Fatalf("migrate commission: %v", err)
	}
	promoter := createAffiliateTestUser(t, db, "guest-refund@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "GUEST001", constants.AffiliateProfileStatusActive)

	order := &orderdomain.Order{
		ID:          77,
		UserID:      0,
		Status:      constants.OrderStatusPaid,
		TotalAmount: money.FromDecimal(decimal.NewFromInt(100)),
	}
	commission := affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            order.ID,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		BaseAmount:         money.FromDecimal(decimal.NewFromInt(100)),
		RatePercent:        money.FromDecimal(decimal.NewFromInt(20)),
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(20)),
		Status:             constants.AffiliateCommissionStatusAvailable,
	}
	if err := db.Create(&commission).Error; err != nil {
		t.Fatalf("seed commission: %v", err)
	}

	store := affiliategormstore.New(db)
	settings := settingsapp.NewService(memorysettings.New())
	if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{Enabled: true, CommissionRate: 20}); err != nil {
		t.Fatalf("init affiliate setting: %v", err)
	}
	svc := affiliateapp.NewService(store, userstore.New(db), staticOrderReader{order}, staticProductReader{}, nil, settings)
	if err := svc.HandleOrderRefunded(store, order, decimal.NewFromInt(50), decimal.Zero, "guest_refund"); err != nil {
		t.Fatalf("HandleOrderRefunded: %v", err)
	}
	got, err := store.GetCommissionByOrderAndProfile(order.ID, profile.ID, constants.AffiliateCommissionTypeOrder)
	if err != nil {
		t.Fatalf("load commission: %v", err)
	}
	if got == nil {
		t.Fatal("commission disappeared after guest refund")
	}
	if got.CommissionAmount.String() != "10.00" || got.BaseAmount.String() != "50.00" {
		t.Fatalf("base=%s amount=%s, want base=50.00 amount=10.00", got.BaseAmount.String(), got.CommissionAmount.String())
	}
}
