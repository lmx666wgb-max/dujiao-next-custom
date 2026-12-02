package integrationtest

import (
	"fmt"
	"testing"
	"time"

	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatecontract "github.com/dujiao-next/internal/modules/affiliate/contract"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	affiliategormstore "github.com/dujiao-next/internal/modules/affiliate/infrastructure/gormstore"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	"github.com/dujiao-next/internal/testkit/memorysettings"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func newStage3Service(t *testing.T, enabled bool) (*affiliateapp.Service, *gorm.DB, affiliatecontract.Store) {
	t.Helper()

	dsn := fmt.Sprintf("file:affiliate_stage3_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(
		&userdomain.User{},
		&affiliatedomain.Profile{},
		&affiliatedomain.Click{},
		&affiliatedomain.Commission{},
	); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}

	settings := settingsapp.NewService(memorysettings.New())
	if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{
		Enabled:        enabled,
		CommissionRate: 20,
	}); err != nil {
		t.Fatalf("init affiliate setting failed: %v", err)
	}

	store := affiliategormstore.New(db)
	return affiliateapp.NewService(store, userstore.New(db), nil, nil, nil, settings), db, store
}

func TestEnsureDefaultProfileCreatesAndPreservesAdminDisabled(t *testing.T) {
	svc, db, store := newStage3Service(t, true)
	user := createAffiliateTestUser(t, db, "stage3-default@example.com")

	if err := svc.EnsureDefaultProfile(user.ID); err != nil {
		t.Fatalf("EnsureDefaultProfile: %v", err)
	}
	profile, err := store.GetProfileByUserID(user.ID)
	if err != nil {
		t.Fatalf("load profile: %v", err)
	}
	if profile == nil || profile.Status != constants.AffiliateProfileStatusActive {
		t.Fatalf("profile = %+v, want active", profile)
	}

	// 重复调用只复用已有档案，不重复创建。
	if err := svc.EnsureDefaultProfile(user.ID); err != nil {
		t.Fatalf("EnsureDefaultProfile second call: %v", err)
	}
	var count int64
	if err := db.Model(&affiliatedomain.Profile{}).Where("user_id = ?", user.ID).Count(&count).Error; err != nil {
		t.Fatalf("count profiles: %v", err)
	}
	if count != 1 {
		t.Fatalf("profile count = %d, want 1", count)
	}

	// 管理员手动停用后，后续自动开通不能把状态改回 active。
	if _, err := svc.UpdateAffiliateProfileStatus(profile.ID, constants.AffiliateProfileStatusDisabled); err != nil {
		t.Fatalf("disable profile: %v", err)
	}
	if err := svc.EnsureDefaultProfile(user.ID); err != nil {
		t.Fatalf("EnsureDefaultProfile after disable: %v", err)
	}
	reloaded, err := store.GetProfileByUserID(user.ID)
	if err != nil {
		t.Fatalf("reload profile: %v", err)
	}
	if reloaded == nil || reloaded.Status != constants.AffiliateProfileStatusDisabled {
		t.Fatalf("profile = %+v, want disabled", reloaded)
	}
}

func TestEnsureDefaultProfileSkipsDisabledSettingAndDisabledUser(t *testing.T) {
	svc, db, store := newStage3Service(t, false)
	user := createAffiliateTestUser(t, db, "stage3-setting-off@example.com")
	if err := svc.EnsureDefaultProfile(user.ID); err != nil {
		t.Fatalf("EnsureDefaultProfile with setting off: %v", err)
	}
	if profile, _ := store.GetProfileByUserID(user.ID); profile != nil {
		t.Fatalf("profile created while affiliate disabled: %+v", profile)
	}

	svc, db, store = newStage3Service(t, true)
	disabledUser := createAffiliateTestUser(t, db, "stage3-user-disabled@example.com")
	if err := db.Model(&userdomain.User{}).Where("id = ?", disabledUser.ID).Update("status", constants.UserStatusDisabled).Error; err != nil {
		t.Fatalf("disable user: %v", err)
	}
	if err := svc.EnsureDefaultProfile(disabledUser.ID); err != nil {
		t.Fatalf("EnsureDefaultProfile with disabled user: %v", err)
	}
	if profile, _ := store.GetProfileByUserID(disabledUser.ID); profile != nil {
		t.Fatalf("profile created for disabled user: %+v", profile)
	}
}

func TestGetUserDashboardAutoOpensDefaultProfile(t *testing.T) {
	svc, db, _ := newStage3Service(t, true)
	user := createAffiliateTestUser(t, db, "stage3-dashboard@example.com")

	dashboard, err := svc.GetUserDashboard(user.ID)
	if err != nil {
		t.Fatalf("GetUserDashboard: %v", err)
	}
	if !dashboard.Opened || dashboard.AffiliateCode == "" || dashboard.Status != constants.AffiliateProfileStatusActive {
		t.Fatalf("dashboard = %+v, want auto-opened active profile", dashboard)
	}
}

func TestHandleOrderRefundedKeepsWithdrawnCommission(t *testing.T) {
	svc, db, store := newStage3Service(t, true)
	promoter := createAffiliateTestUser(t, db, "stage3-paid-refund@example.com")
	profile := createAffiliateTestProfile(t, db, promoter.ID, "STAGE3WD", constants.AffiliateProfileStatusActive)

	withdrawID := uint(99)
	commission := affiliatedomain.Commission{
		AffiliateProfileID: profile.ID,
		OrderID:            501,
		CommissionType:     constants.AffiliateCommissionTypeOrder,
		BaseAmount:         money.FromDecimal(decimal.NewFromInt(100)),
		RatePercent:        money.FromDecimal(decimal.NewFromInt(20)),
		CommissionAmount:   money.FromDecimal(decimal.NewFromInt(20)),
		Status:             constants.AffiliateCommissionStatusWithdrawn,
		WithdrawRequestID:  &withdrawID,
	}
	if err := db.Create(&commission).Error; err != nil {
		t.Fatalf("seed withdrawn commission: %v", err)
	}

	order := &orderdomain.Order{
		ID:          501,
		Status:      constants.OrderStatusRefunded,
		TotalAmount: money.FromDecimal(decimal.NewFromInt(100)),
	}
	if err := svc.HandleOrderRefunded(store, order, decimal.NewFromInt(100), decimal.Zero, "stage3_refund"); err != nil {
		t.Fatalf("HandleOrderRefunded: %v", err)
	}

	var reloaded affiliatedomain.Commission
	if err := db.First(&reloaded, commission.ID).Error; err != nil {
		t.Fatalf("reload commission: %v", err)
	}
	if reloaded.Status != constants.AffiliateCommissionStatusWithdrawn {
		t.Fatalf("status = %s, want withdrawn", reloaded.Status)
	}
	if reloaded.CommissionAmount.String() != "20.00" || reloaded.BaseAmount.String() != "100.00" {
		t.Fatalf("base=%s amount=%s, want base=100.00 amount=20.00", reloaded.BaseAmount.String(), reloaded.CommissionAmount.String())
	}
}
