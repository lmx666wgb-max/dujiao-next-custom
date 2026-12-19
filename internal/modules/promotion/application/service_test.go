package application

import (
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

type stubPromotionRepo struct {
	promotions []promotiondomain.Promotion
}

func (s *stubPromotionRepo) GetByID(uint) (*promotiondomain.Promotion, error) { return nil, nil }
func (s *stubPromotionRepo) GetActiveByProduct(uint, time.Time) (*promotiondomain.Promotion, error) {
	return nil, nil
}
func (s *stubPromotionRepo) GetAllActiveByProduct(uint, time.Time) ([]promotiondomain.Promotion, error) {
	return s.promotions, nil
}
func (s *stubPromotionRepo) Create(*promotiondomain.Promotion) error { return nil }
func (s *stubPromotionRepo) Update(*promotiondomain.Promotion) error { return nil }
func (s *stubPromotionRepo) Delete(uint) error                       { return nil }
func (s *stubPromotionRepo) List(promotioncontract.ListFilter) ([]promotiondomain.Promotion, int64, error) {
	return nil, 0, nil
}
func (s *stubPromotionRepo) ReserveQuota(promotioncontract.QuotaReserveInput) error { return nil }
func (s *stubPromotionRepo) ConsumeByOrder(uint, time.Time) error                   { return nil }
func (s *stubPromotionRepo) ReleaseByOrder(uint, time.Time) error                   { return nil }
func (s *stubPromotionRepo) GetUserCounter(uint, uint, string) (int, error)         { return 0, nil }
func (s *stubPromotionRepo) ListUsages(promotioncontract.UsageListFilter) ([]promotiondomain.PromotionOrderUsage, int64, error) {
	return nil, 0, nil
}
func (s *stubPromotionRepo) CountUsages(uint) (int64, error) { return 0, nil }

func TestApplyPromotionForSKURespectsScopeSKUIDs(t *testing.T) {
	service := NewService(&stubPromotionRepo{promotions: []promotiondomain.Promotion{
		{
			ID:          1,
			Name:        "标准版专享价",
			Type:        constants.PromotionTypeSpecialPrice,
			ScopeType:   constants.ScopeTypeProduct,
			ScopeRefID:  23,
			ScopeSKUIDs: "[23]",
			Value:       money.FromDecimal(decimal.RequireFromString("8.90")),
		},
	}})
	product := &productdomain.Product{
		ID:          23,
		PriceAmount: money.FromDecimal(decimal.RequireFromString("12.90")),
	}
	productWithSKU := func(skuID uint, price string) *productdomain.Product {
		carrier := *product
		carrier.PriceAmount = money.FromDecimal(decimal.RequireFromString(price))
		// ApplyPromotionForSKU reads only product.ID / PriceAmount; SKU is identified by skuID.
		_ = skuID
		return &carrier
	}

	promotion, price, err := service.ApplyPromotionForSKU(productWithSKU(23, "12.90"), 23, 1)
	if err != nil {
		t.Fatalf("standard sku should match promotion: %v", err)
	}
	if promotion == nil || !price.Decimal.Equal(decimal.RequireFromString("8.90")) {
		t.Fatalf("expected standard sku price 8.90, got promo=%v price=%s", promotion, price.String())
	}

	promotion, price, err = service.ApplyPromotionForSKU(productWithSKU(24, "29.90"), 24, 1)
	if err != nil {
		t.Fatalf("non-scope sku should not error: %v", err)
	}
	if promotion != nil || !price.Decimal.Equal(decimal.RequireFromString("29.90")) {
		t.Fatalf("expected non-scope sku to keep original price 29.90, got promo=%v price=%s", promotion, price.String())
	}

	promotion, price, err = service.ApplyPromotion(productWithSKU(24, "29.90"), 1)
	if err != nil {
		t.Fatalf("legacy apply should not error: %v", err)
	}
	if promotion != nil || !price.Decimal.Equal(decimal.RequireFromString("29.90")) {
		t.Fatalf("expected legacy apply without sku to skip sku-scoped promotion, got promo=%v price=%s", promotion, price.String())
	}
}