package integrationtest

import (
	"testing"

	"github.com/dujiao-next/internal/constants"
	affiliateapp "github.com/dujiao-next/internal/modules/affiliate/application"
	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsintegration "github.com/dujiao-next/internal/modules/settings/schema/integration"
	withdrawalapp "github.com/dujiao-next/internal/modules/withdrawal"
	"github.com/dujiao-next/internal/testkit/memorysettings"
	"github.com/shopspring/decimal"
)

// 阶段2：用户端 dashboard 必须带全站开关、最低提现和渠道，关闭后仍能读取已有档案。
func TestGetUserDashboardReturnsAffiliateSettingState(t *testing.T) {
	_, db, store := setupAffiliateServiceTest(t)
	if err := db.AutoMigrate(&affiliatedomain.Commission{}); err != nil {
		t.Fatalf("migrate commission: %v", err)
	}
	user := createAffiliateTestUser(t, db, "stage2-dashboard@example.com")
	profile := createAffiliateTestProfile(t, db, user.ID, "STAGE2D1", constants.AffiliateProfileStatusActive)

	settings := settingsapp.NewService(memorysettings.New())
	if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{
		Enabled:           true,
		CommissionRate:    20,
		MinWithdrawAmount: 5,
		WithdrawChannels:  []string{"alipay", "usdt"},
	}); err != nil {
		t.Fatalf("init affiliate setting: %v", err)
	}
	withdrawalSvc := withdrawalapp.NewService(settings)
	withdrawalCfg := withdrawalapp.DefaultConfig()
	withdrawalCfg.Alipay.MinAmount = decimal.NewFromInt(5)
	if _, err := withdrawalSvc.UpdateConfig(withdrawalapp.ConfigToMap(withdrawalCfg)); err != nil {
		t.Fatalf("init withdrawal setting: %v", err)
	}
	svc := affiliateapp.NewService(store, userstore.New(db), nil, nil, nil, settings)
	svc.SetWithdrawalService(withdrawalSvc)

	dashboard, err := svc.GetUserDashboard(user.ID)
	if err != nil {
		t.Fatalf("GetUserDashboard enabled: %v", err)
	}
	if !dashboard.Enabled {
		t.Fatal("expected enabled=true")
	}
	if dashboard.MinWithdrawAmount != 5 {
		t.Fatalf("min withdraw = %v, want 5", dashboard.MinWithdrawAmount)
	}
	if len(dashboard.WithdrawChannels) != 2 || dashboard.WithdrawChannels[0] != "alipay" || dashboard.WithdrawChannels[1] != "usdt_trc20" {
		t.Fatalf("withdraw channels = %#v, want [alipay usdt_trc20]", dashboard.WithdrawChannels)
	}
	if !dashboard.Opened || dashboard.AffiliateCode != profile.AffiliateCode {
		t.Fatalf("dashboard profile = opened:%v code:%s, want opened:true code:%s", dashboard.Opened, dashboard.AffiliateCode, profile.AffiliateCode)
	}

	if _, err := settings.UpdateAffiliateSetting(settingsintegration.AffiliateSetting{
		Enabled:           false,
		CommissionRate:    20,
		MinWithdrawAmount: 5,
		WithdrawChannels:  []string{"alipay", "usdt"},
	}); err != nil {
		t.Fatalf("disable affiliate setting: %v", err)
	}
	dashboard, err = svc.GetUserDashboard(user.ID)
	if err != nil {
		t.Fatalf("GetUserDashboard disabled: %v", err)
	}
	if dashboard.Enabled {
		t.Fatal("expected enabled=false after global switch off")
	}
	if !dashboard.Opened {
		t.Fatal("existing profile must stay readable when global switch is off")
	}
}
