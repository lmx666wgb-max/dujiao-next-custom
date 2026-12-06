package application

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	productgormstore "github.com/dujiao-next/internal/modules/catalog/product/store/gormstore"
	ordercontract "github.com/dujiao-next/internal/modules/order/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	promotiongormstore "github.com/dujiao-next/internal/modules/promotion/infrastructure/gormstore"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type guestAffiliateGateStub struct {
	profileID *uint
}

func (s guestAffiliateGateStub) ResolveOrderAffiliateSnapshot(uint, string, string) (*uint, string, error) {
	return s.profileID, "", nil
}

func (guestAffiliateGateStub) ResolveBoundAffiliate(uint) (*uint, string, error) {
	return nil, "", nil
}

func (guestAffiliateGateStub) HandleOrderPaid(uint) error             { return nil }
func (guestAffiliateGateStub) HandleOrderCanceled(uint, string) error { return nil }

type enabledQueueStub struct{}

func (enabledQueueStub) Enabled() bool                                  { return true }
func (enabledQueueStub) EnqueueTimeoutCancel(uint, time.Duration) error { return nil }
func (enabledQueueStub) EnqueueStatusEmail(uint, string) error          { return nil }

func TestCreateGuestOrderRejectsAffiliateAttributionBeforePersistingOrder(t *testing.T) {
	dsn := fmt.Sprintf("file:guest_affiliate_gate_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&categorydomain.Category{}, &productdomain.Product{}, &productdomain.ProductSKU{}, &promotiondomain.Promotion{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}

	now := time.Now()
	category := categorydomain.Category{Slug: "guest-gate", NameJSON: jsonmap.JSON{"zh-CN": "测试分类"}, CreatedAt: now}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category: %v", err)
	}
	product := productdomain.Product{
		CategoryID:      category.ID,
		Slug:            "guest-gate-product",
		TitleJSON:       jsonmap.JSON{"zh-CN": "测试商品"},
		PriceAmount:     money.FromDecimal(decimal.NewFromInt(10)),
		PurchaseType:    constants.ProductPurchaseGuest,
		FulfillmentType: constants.FulfillmentTypeManual,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := db.Create(&product).Error; err != nil {
		t.Fatalf("create product: %v", err)
	}
	sku := productdomain.ProductSKU{
		ProductID:        product.ID,
		SKUCode:          productdomain.DefaultSKUCode,
		PriceAmount:      money.FromDecimal(decimal.NewFromInt(10)),
		IsActive:         true,
		ManualStockTotal: constants.ManualStockUnlimited,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := db.Create(&sku).Error; err != nil {
		t.Fatalf("create sku: %v", err)
	}

	affiliateID := uint(99)
	svc := NewOrderService(OrderServiceOptions{
		ProductStore:     productgormstore.NewProductStore(db),
		ProductSKUStore:  productgormstore.NewSKUStore(db),
		PromotionRepo:    promotiongormstore.New(db),
		Queue:            enabledQueueStub{},
		AffiliateService: guestAffiliateGateStub{profileID: &affiliateID},
		ExpireMinutes:    15,
	})

	_, err = svc.CreateGuestOrder(CreateGuestOrderInput{
		Email:         "guest@example.com",
		AffiliateCode: "PROMO2026",
		Items: []CreateOrderItem{{
			ProductID: product.ID,
			SKUID:     sku.ID,
			Quantity:  1,
		}},
	})
	if !errors.Is(err, ErrAffiliateLoginRequired) {
		t.Fatalf("err = %v, want ErrAffiliateLoginRequired", err)
	}
}

var _ ordercontract.Queue = enabledQueueStub{}
