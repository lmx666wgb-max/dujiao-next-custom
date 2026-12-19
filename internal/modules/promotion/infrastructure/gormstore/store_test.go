package gormstore_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	"github.com/dujiao-next/internal/modules/promotion/infrastructure/gormstore"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func setupPromotionRepositoryTest(t *testing.T) (*gormstore.Store, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:promotion_repository_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&promotiondomain.Promotion{}, &promotiondomain.PromotionOrderUsage{}, &promotiondomain.PromotionUserCounter{}); err != nil {
		t.Fatalf("migrate promotion failed: %v", err)
	}
	return gormstore.New(db), db
}

func createTestPromotion(t *testing.T, repo *gormstore.Store, name string) *promotiondomain.Promotion {
	t.Helper()
	promo := &promotiondomain.Promotion{
		Name:       name,
		ScopeType:  constants.ScopeTypeProduct,
		ScopeRefID: 1,
		Type:       constants.PromotionTypePercent,
		Value:      money.FromDecimal(decimal.NewFromInt(90)),
		IsActive:   true,
	}
	if err := repo.Create(promo); err != nil {
		t.Fatalf("create promotion %q failed: %v", name, err)
	}
	return promo
}

// 按活动名称模糊检索：只返回名称包含关键字的活动
func TestPromotionRepositoryListFilterByName(t *testing.T) {
	repo, _ := setupPromotionRepositoryTest(t)
	createTestPromotion(t, repo, "双十一大促")
	createTestPromotion(t, repo, "双十二活动")
	createTestPromotion(t, repo, "New Year Sale")

	rows, total, err := repo.List(promotioncontract.ListFilter{Name: "双十一"})
	if err != nil {
		t.Fatalf("list promotions failed: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("expected 1 match for 双十一, got total=%d rows=%d", total, len(rows))
	}
	if rows[0].Name != "双十一大促" {
		t.Fatalf("expected 双十一大促, got %s", rows[0].Name)
	}
}

// 名称检索需大小写不敏感，保证 SQLite 与 PostgreSQL 行为一致
func TestPromotionRepositoryListFilterByNameCaseInsensitive(t *testing.T) {
	repo, _ := setupPromotionRepositoryTest(t)
	createTestPromotion(t, repo, "New Year Sale")
	createTestPromotion(t, repo, "Summer Clearance")

	rows, total, err := repo.List(promotioncontract.ListFilter{Name: "year sale"})
	if err != nil {
		t.Fatalf("list promotions failed: %v", err)
	}
	if total != 1 || len(rows) != 1 {
		t.Fatalf("expected 1 case-insensitive match, got total=%d rows=%d", total, len(rows))
	}
	if rows[0].Name != "New Year Sale" {
		t.Fatalf("expected New Year Sale, got %s", rows[0].Name)
	}
}

// 空名称过滤不应影响结果（保持向后兼容）
func TestPromotionRepositoryListEmptyNameReturnsAll(t *testing.T) {
	repo, _ := setupPromotionRepositoryTest(t)
	createTestPromotion(t, repo, "活动A")
	createTestPromotion(t, repo, "活动B")

	rows, total, err := repo.List(promotioncontract.ListFilter{Name: ""})
	if err != nil {
		t.Fatalf("list promotions failed: %v", err)
	}
	if total != 2 || len(rows) != 2 {
		t.Fatalf("expected all 2 promotions with empty name filter, got total=%d rows=%d", total, len(rows))
	}
}

func TestPromotionRepositorySoftDeleteHidesPromotionFromEveryReadPath(t *testing.T) {
	repo, db := setupPromotionRepositoryTest(t)
	promo := createTestPromotion(t, repo, "即将删除")

	if err := repo.Delete(promo.ID); err != nil {
		t.Fatalf("delete promotion: %v", err)
	}
	if got, err := repo.GetByID(promo.ID); err != nil || got != nil {
		t.Fatalf("GetByID after delete = (%v, %v), want (nil, nil)", got, err)
	}
	now := time.Now()
	if got, err := repo.GetActiveByProduct(promo.ScopeRefID, now); err != nil || got != nil {
		t.Fatalf("GetActiveByProduct after delete = (%v, %v), want (nil, nil)", got, err)
	}
	if got, err := repo.GetAllActiveByProduct(promo.ScopeRefID, now); err != nil || len(got) != 0 {
		t.Fatalf("GetAllActiveByProduct after delete = (%v, %v), want empty", got, err)
	}
	if got, total, err := repo.List(promotioncontract.ListFilter{}); err != nil || total != 0 || len(got) != 0 {
		t.Fatalf("List after delete = (%v, %d, %v), want empty", got, total, err)
	}

	var raw promotiondomain.Promotion
	if err := db.First(&raw, promo.ID).Error; err != nil {
		t.Fatalf("load raw deleted promotion: %v", err)
	}
	if raw.DeletedAt == nil {
		t.Fatal("deleted promotion must retain a non-nil deleted_at marker")
	}
}

func TestPromotionQuotaReserveConsumeRelease(t *testing.T) {
	repo, db := setupPromotionRepositoryTest(t)
	promo := &promotiondomain.Promotion{
		Name: "限购特价", ScopeType: constants.ScopeTypeProduct, ScopeRefID: 1,
		Type: constants.PromotionTypePercent, Value: money.FromDecimal(decimal.NewFromInt(80)),
		IsActive: true, PerOrderLimit: 2, DailyLimit: 3, PerUserTotalLimit: 4, TotalQuota: 5,
	}
	if err := repo.Create(promo); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	in := promotioncontract.QuotaReserveInput{PromotionID: promo.ID, UserID: 7, OrderID: 101, Quantity: 2, Now: now}
	if err := repo.ReserveQuota(in); err != nil {
		t.Fatalf("first reserve: %v", err)
	}
	in.OrderID = 102
	if err := repo.ReserveQuota(in); err == nil {
		t.Fatal("daily limit should reject 2+2")
	}
	if err := repo.ConsumeByOrder(101, now); err != nil {
		t.Fatal(err)
	}
	if err := repo.ConsumeByOrder(101, now); err != nil {
		t.Fatal(err)
	}
	var got promotiondomain.Promotion
	if err := db.First(&got, promo.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.LockedQuantity != 0 || got.SoldQuantity != 2 {
		t.Fatalf("unexpected consumed quota locked=%d sold=%d", got.LockedQuantity, got.SoldQuantity)
	}
	in.OrderID = 103
	in.Quantity = 1
	if err := repo.ReserveQuota(in); err != nil {
		t.Fatalf("reserve after consume: %v", err)
	}
	if err := repo.ReleaseByOrder(103, now); err != nil {
		t.Fatal(err)
	}
	if err := repo.ReleaseByOrder(103, now); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&got, promo.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.LockedQuantity != 0 || got.SoldQuantity != 2 {
		t.Fatalf("unexpected released quota locked=%d sold=%d", got.LockedQuantity, got.SoldQuantity)
	}
	daily, _ := repo.GetUserCounter(promo.ID, 7, promotiondomain.DailyPeriodKey(promotiondomain.StatDate(now)))
	total, _ := repo.GetUserCounter(promo.ID, 7, promotiondomain.TotalPeriodKey())
	if daily != 2 || total != 2 {
		t.Fatalf("unexpected counters daily=%d total=%d", daily, total)
	}
}
