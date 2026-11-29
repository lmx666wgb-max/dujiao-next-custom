package integrationtest

import (
	"errors"
	"regexp"
	"strconv"
	"testing"

	"github.com/dujiao-next/internal/constants"
	categorydomain "github.com/dujiao-next/internal/modules/catalog/category/domain"
	productwrite "github.com/dujiao-next/internal/modules/catalog/product/application/write"
	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func TestProductServiceCreateAndDuplicateGeneratesNumericSlug(t *testing.T) {
	svc, db := newProductServiceForTest(t)
	category := createDuplicateTestCategory(t, db, "duplicate-category")

	active := true
	source, err := svc.Write.Create(productwrite.CreateProductInput{
		CategoryID:       category.ID,
		Slug:             "",
		TitleJSON:        map[string]interface{}{"zh-CN": "复制测试商品"},
		DescriptionJSON:  map[string]interface{}{"zh-CN": "原始描述"},
		PriceAmount:      decimal.NewFromInt(10),
		CostPriceAmount:  decimal.NewFromInt(4),
		PurchaseType:     constants.ProductPurchaseMember,
		FulfillmentType:  constants.FulfillmentTypeManual,
		ManualStockTotal: intPointer(9),
		SKUs: []productwrite.ProductSKUInput{
			{
				SKUCode:          "A",
				SpecValuesJSON:   map[string]interface{}{"color": "red"},
				PriceAmount:      decimal.NewFromInt(10),
				CostPriceAmount:  decimal.NewFromInt(4),
				ManualStockTotal: intPointer(9),
				IsActive:         &active,
				SortOrder:        1,
			},
			{
				SKUCode:          "B",
				SpecValuesJSON:   map[string]interface{}{"color": "blue"},
				PriceAmount:      decimal.NewFromInt(12),
				CostPriceAmount:  decimal.NewFromInt(5),
				ManualStockTotal: intPointer(5),
				IsActive:         &active,
				SortOrder:        2,
			},
		},
		WholesalePrices: &[]productdomain.WholesalePriceInput{
			{SKUCode: "A", MinQuantity: 2, UnitPrice: decimal.NewFromInt(8)},
		},
	})
	if err != nil {
		t.Fatalf("create source product failed: %v", err)
	}
	if !regexp.MustCompile(`^\d{5}$`).MatchString(source.Slug) {
		t.Fatalf("expected auto-generated 5-digit slug, got %q", source.Slug)
	}

	duplicate, err := svc.Write.Duplicate(strconv.FormatUint(uint64(source.ID), 10))
	if err != nil {
		t.Fatalf("duplicate product failed: %v", err)
	}
	if duplicate.ID == source.ID {
		t.Fatalf("duplicate reused source id %d", source.ID)
	}
	if !regexp.MustCompile(`^\d{5}$`).MatchString(duplicate.Slug) {
		t.Fatalf("expected duplicate 5-digit slug, got %q", duplicate.Slug)
	}
	if duplicate.Slug == source.Slug {
		t.Fatalf("duplicate reused source slug %q", source.Slug)
	}
	if duplicate.IsActive {
		t.Fatal("duplicate should be inactive")
	}
	if duplicate.TitleJSON["zh-CN"] != "复制测试商品（副本）" {
		t.Fatalf("unexpected duplicate title: %v", duplicate.TitleJSON["zh-CN"])
	}
	if duplicate.SortOrder != source.SortOrder+1 {
		t.Fatalf("expected sort order %d, got %d", source.SortOrder+1, duplicate.SortOrder)
	}
	if duplicate.DescriptionJSON["zh-CN"] != "原始描述" {
		t.Fatalf("description was not copied: %v", duplicate.DescriptionJSON)
	}
	if len(duplicate.SKUs) != len(source.SKUs) {
		t.Fatalf("expected %d SKUs, got %d", len(source.SKUs), len(duplicate.SKUs))
	}
	if duplicate.ManualStockTotal != 0 {
		t.Fatalf("expected duplicate stock 0, got %d", duplicate.ManualStockTotal)
	}
	for index := range duplicate.SKUs {
		if duplicate.SKUs[index].ManualStockTotal != 0 {
			t.Fatalf("expected duplicate SKU stock 0, got %d", duplicate.SKUs[index].ManualStockTotal)
		}
		if duplicate.SKUs[index].SKUCode != source.SKUs[index].SKUCode {
			t.Fatalf("SKU code changed: %q -> %q", source.SKUs[index].SKUCode, duplicate.SKUs[index].SKUCode)
		}
	}
	if len(duplicate.WholesalePrices) != 1 {
		t.Fatalf("expected one wholesale tier, got %d", len(duplicate.WholesalePrices))
	}
	tier := duplicate.WholesalePrices[0]
	if tier.SKUCode != "A" || tier.MinQuantity != 2 {
		t.Fatalf("unexpected duplicated wholesale tier: %+v", tier)
	}
	var sourceA *productdomain.ProductSKU
	for index := range source.SKUs {
		if source.SKUs[index].SKUCode == "A" {
			sourceA = &source.SKUs[index]
			break
		}
	}
	if sourceA == nil {
		t.Fatal("source SKU A not found")
	}
	if tier.SKUID == sourceA.ID {
		t.Fatalf("wholesale tier still points to old SKU id %d", tier.SKUID)
	}
	if sourceA.ManualStockTotal != 9 {
		t.Fatalf("source stock changed: %d", sourceA.ManualStockTotal)
	}

	duplicateAgain, err := svc.Write.Duplicate(strconv.FormatUint(uint64(source.ID), 10))
	if err != nil {
		t.Fatalf("duplicate product again failed: %v", err)
	}
	if duplicateAgain.Slug == duplicate.Slug || duplicateAgain.Slug == source.Slug {
		t.Fatalf("repeated duplicate reused slug %q", duplicateAgain.Slug)
	}
	if !regexp.MustCompile(`^\d{5}$`).MatchString(duplicateAgain.Slug) {
		t.Fatalf("expected repeated duplicate 5-digit slug, got %q", duplicateAgain.Slug)
	}
	if duplicateAgain.TitleJSON["zh-CN"] != "复制测试商品（副本）" {
		t.Fatalf("unexpected repeated duplicate title: %v", duplicateAgain.TitleJSON["zh-CN"])
	}
}

func TestProductServiceDuplicateRejectsMappedProduct(t *testing.T) {
	svc, db := newProductServiceForTest(t)
	category := createDuplicateTestCategory(t, db, "duplicate-mapped-category")

	source, err := svc.Write.Create(productwrite.CreateProductInput{
		CategoryID:      category.ID,
		Slug:            "mapped-source",
		TitleJSON:       map[string]interface{}{"zh-CN": "mapped-source"},
		PriceAmount:     decimal.NewFromInt(10),
		PurchaseType:    constants.ProductPurchaseMember,
		FulfillmentType: constants.FulfillmentTypeAuto,
	})
	if err != nil {
		t.Fatalf("create mapped source failed: %v", err)
	}
	if err := db.Model(&productdomain.Product{}).Where("id = ?", source.ID).Updates(map[string]interface{}{
		"is_mapped":        true,
		"fulfillment_type": constants.FulfillmentTypeUpstream,
	}).Error; err != nil {
		t.Fatalf("mark source as mapped failed: %v", err)
	}

	_, err = svc.Write.Duplicate(strconv.FormatUint(uint64(source.ID), 10))
	if !errors.Is(err, productcontract.ErrProductDuplicateUnsupported) {
		t.Fatalf("expected ErrProductDuplicateUnsupported, got %v", err)
	}
}

func TestProductServiceDuplicateKeepsUnlimitedStock(t *testing.T) {
	svc, db := newProductServiceForTest(t)
	category := createDuplicateTestCategory(t, db, "duplicate-unlimited-category")

	source, err := svc.Write.Create(productwrite.CreateProductInput{
		CategoryID:       category.ID,
		Slug:             "unlimited-source",
		TitleJSON:        map[string]interface{}{"zh-CN": "unlimited-source"},
		PriceAmount:      decimal.NewFromInt(10),
		PurchaseType:     constants.ProductPurchaseMember,
		FulfillmentType:  constants.FulfillmentTypeManual,
		ManualStockTotal: intPointer(constants.ManualStockUnlimited),
	})
	if err != nil {
		t.Fatalf("create unlimited source failed: %v", err)
	}

	duplicate, err := svc.Write.Duplicate(strconv.FormatUint(uint64(source.ID), 10))
	if err != nil {
		t.Fatalf("duplicate unlimited source failed: %v", err)
	}
	if duplicate.ManualStockTotal != constants.ManualStockUnlimited {
		t.Fatalf("expected unlimited stock %d, got %d", constants.ManualStockUnlimited, duplicate.ManualStockTotal)
	}
}

func createDuplicateTestCategory(t *testing.T, db *gorm.DB, slug string) categorydomain.Category {
	t.Helper()
	category := categorydomain.Category{
		Slug:     slug,
		NameJSON: jsonmap.JSON{"zh-CN": slug},
	}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create category failed: %v", err)
	}
	return category
}

func intPointer(value int) *int {
	return &value
}
