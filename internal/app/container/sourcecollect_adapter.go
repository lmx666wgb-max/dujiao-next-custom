package container

import (
	"strconv"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	sourcecontract "github.com/dujiao-next/internal/modules/sourcecollect/contract"
)

type sourceProductReader interface {
	List(filter productcontract.ListFilter) ([]productdomain.Product, int64, error)
	GetByID(id string) (*productdomain.Product, error)
	Update(item *productdomain.Product) error
}

type sourceSKUStore interface {
	GetByID(id uint) (*productdomain.ProductSKU, error)
	UpdateManualStockWithSummary(skuID uint, stock int) (int, error)
}

type sourceCatalogAdapter struct {
	products sourceProductReader
	skus     sourceSKUStore
}

func newSourceCatalogAdapter(products sourceProductReader, skus sourceSKUStore) *sourceCatalogAdapter {
	return &sourceCatalogAdapter{products: products, skus: skus}
}

var _ sourcecontract.CatalogPort = (*sourceCatalogAdapter)(nil)

func sourceLocalizedText(values map[string]interface{}) string {
	if len(values) == 0 {
		return ""
	}
	for _, key := range []string{"zh-CN", "zh-TW", "en-US"} {
		if text, ok := values[key].(string); ok && text != "" {
			return text
		}
	}
	for _, value := range values {
		if text, ok := value.(string); ok && text != "" {
			return text
		}
	}
	return ""
}

func mapSourceProduct(product productdomain.Product) sourcecontract.LocalProduct {
	categoryName := sourceLocalizedText(map[string]interface{}(product.Category.NameJSON))
	skus := make([]sourcecontract.LocalSKU, 0, len(product.SKUs))
	for _, sku := range product.SKUs {
		skus = append(skus, sourcecontract.LocalSKU{
			ID:               sku.ID,
			ProductID:        sku.ProductID,
			SKUCode:          sku.SKUCode,
			SpecValues:       map[string]interface{}(sku.SpecValuesJSON),
			PriceAmount:      sku.PriceAmount.Decimal,
			ManualStockTotal: sku.ManualStockTotal,
			IsActive:         sku.IsActive,
			SortOrder:        sku.SortOrder,
		})
	}
	return sourcecontract.LocalProduct{
		ID:               product.ID,
		TitleJSON:        map[string]interface{}(product.TitleJSON),
		CategoryName:     categoryName,
		IsActive:         product.IsActive,
		FulfillmentType:  product.FulfillmentType,
		ManualStockTotal: product.ManualStockTotal,
		UpdatedAt:        product.UpdatedAt,
		SKUs:             skus,
	}
}

func (a *sourceCatalogAdapter) ListManualProducts() ([]sourcecontract.LocalProduct, error) {
	const pageSize = 200
	result := make([]sourcecontract.LocalProduct, 0)
	for page := 1; page <= 100; page++ {
		products, total, err := a.products.List(productcontract.ListFilter{
			Page:            page,
			PageSize:        pageSize,
			FulfillmentType: "manual",
			WithCategory:    true,
		})
		if err != nil {
			return nil, err
		}
		for _, item := range products {
			result = append(result, mapSourceProduct(item))
		}
		if len(products) < pageSize || int64(len(result)) >= total {
			break
		}
	}
	return result, nil
}

func (a *sourceCatalogAdapter) GetProduct(productID uint) (*sourcecontract.LocalProduct, error) {
	product, err := a.products.GetByID(strconv.FormatUint(uint64(productID), 10))
	if err != nil || product == nil {
		return nil, err
	}
	mapped := mapSourceProduct(*product)
	return &mapped, nil
}

func (a *sourceCatalogAdapter) GetSKU(skuID uint) (*sourcecontract.LocalSKU, *sourcecontract.LocalProduct, error) {
	sku, err := a.skus.GetByID(skuID)
	if err != nil || sku == nil {
		return nil, nil, err
	}
	product, err := a.GetProduct(sku.ProductID)
	if err != nil || product == nil {
		return nil, nil, err
	}
	for i := range product.SKUs {
		if product.SKUs[i].ID == skuID {
			return &product.SKUs[i], product, nil
		}
	}
	mapped := sourcecontract.LocalSKU{
		ID:               sku.ID,
		ProductID:        sku.ProductID,
		SKUCode:          sku.SKUCode,
		SpecValues:       map[string]interface{}(sku.SpecValuesJSON),
		PriceAmount:      sku.PriceAmount.Decimal,
		ManualStockTotal: sku.ManualStockTotal,
		IsActive:         sku.IsActive,
		SortOrder:        sku.SortOrder,
	}
	return &mapped, product, nil
}

func (a *sourceCatalogAdapter) UpdateSKULocalStock(skuID uint, stock int) (int, error) {
	return a.skus.UpdateManualStockWithSummary(skuID, stock)
}

func (a *sourceCatalogAdapter) UpdateProductTitleLocale(productID uint, locale, title string) error {
	product, err := a.products.GetByID(strconv.FormatUint(uint64(productID), 10))
	if err != nil || product == nil {
		return err
	}
	if product.TitleJSON == nil {
		product.TitleJSON = make(map[string]interface{})
	}
	if locale == "" {
		locale = "zh-CN"
	}
	product.TitleJSON[locale] = title
	return a.products.Update(product)
}
