package arrivalreminderbootstrap

import (
	"context"
	"strconv"
	"strings"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/arrivalreminder/contract"
	mappingcontract "github.com/dujiao-next/internal/modules/catalog/mapping/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
)

type productService interface {
	GetAdminByID(id string) (*productdomain.Product, error)
	ApplyAutoStockCounts(products []productdomain.Product) error
}

// ProductReader 把商品、映射和自动发货库存转换为邮件巡检所需的库存快照。
type ProductReader struct {
	products    productService
	mappings    mappingcontract.MappingRepository
	skuMappings mappingcontract.SKUMappingRepository
}

func NewProductReader(
	products productService,
	mappings mappingcontract.MappingRepository,
	skuMappings mappingcontract.SKUMappingRepository,
) *ProductReader {
	return &ProductReader{products: products, mappings: mappings, skuMappings: skuMappings}
}

func (r *ProductReader) GetAvailability(ctx context.Context, productID uint) (contract.ProductAvailability, error) {
	if err := ctx.Err(); err != nil {
		return contract.ProductAvailability{}, err
	}
	product, err := r.products.GetAdminByID(strconv.FormatUint(uint64(productID), 10))
	if err != nil {
		return contract.ProductAvailability{}, err
	}
	if product == nil {
		return contract.ProductAvailability{ID: productID}, nil
	}
	availability := contract.ProductAvailability{
		ID:     product.ID,
		Slug:   product.Slug,
		Active: product.IsActive,
		Title:  localizedTitles(product.TitleJSON),
	}
	if !product.IsActive {
		return availability, nil
	}

	fulfillmentType := strings.TrimSpace(product.FulfillmentType)
	if fulfillmentType == "" {
		fulfillmentType = constants.FulfillmentTypeManual
	}
	switch fulfillmentType {
	case constants.FulfillmentTypeAuto:
		if err := r.products.ApplyAutoStockCounts([]productdomain.Product{*product}); err != nil {
			return contract.ProductAvailability{}, err
		}
		availability.InStock = autoInStock(product)
	case constants.FulfillmentTypeUpstream:
		availability.InStock, err = r.upstreamInStock(product.ID)
		if err != nil {
			return contract.ProductAvailability{}, err
		}
	default:
		availability.InStock = manualInStock(product)
	}
	return availability, nil
}

func manualInStock(product *productdomain.Product) bool {
	hasActiveSKU := false
	for _, sku := range product.SKUs {
		if !sku.IsActive {
			continue
		}
		hasActiveSKU = true
		if sku.ManualStockTotal == constants.ManualStockUnlimited || sku.ManualStockTotal > 0 {
			return true
		}
	}
	if hasActiveSKU {
		return false
	}
	return product.ManualStockTotal == constants.ManualStockUnlimited || product.ManualStockTotal > 0
}

func autoInStock(product *productdomain.Product) bool {
	for _, sku := range product.SKUs {
		if !sku.IsActive {
			continue
		}
		if sku.AutoStockAvailable > 0 || sku.AutoStockAvailable == -1 {
			return true
		}
	}
	return product.AutoStockAvailable > 0 || product.AutoStockAvailable == -1
}

func (r *ProductReader) upstreamInStock(productID uint) (bool, error) {
	if r.mappings == nil {
		return true, nil
	}
	mapping, err := r.mappings.GetByLocalProductID(productID)
	if err != nil {
		return false, err
	}
	if mapping == nil {
		// 没有映射时与前台策略保持一致：按有货展示，避免误发售罄通知。
		return true, nil
	}
	if r.skuMappings == nil {
		return true, nil
	}
	rows, err := r.skuMappings.ListByProductMapping(mapping.ID)
	if err != nil {
		return false, err
	}
	if len(rows) == 0 {
		return true, nil
	}
	for _, row := range rows {
		if !row.UpstreamIsActive {
			continue
		}
		if row.UpstreamStock == constants.ManualStockUnlimited || row.UpstreamStock > 0 {
			return true, nil
		}
	}
	return false, nil
}

func localizedTitles(raw map[string]interface{}) map[string]string {
	result := make(map[string]string, len(raw))
	for key, value := range raw {
		if text, ok := value.(string); ok {
			result[key] = text
		}
	}
	return result
}

type BrandReader struct {
	settings *settingsapp.Service
}

func NewBrandReader(settings *settingsapp.Service) *BrandReader {
	return &BrandReader{settings: settings}
}

func (r *BrandReader) GetBrand() (string, string, error) {
	if r == nil || r.settings == nil {
		return "", "", nil
	}
	brand, err := r.settings.GetSiteBrand()
	if err != nil {
		return "", "", err
	}
	return brand.SiteName, brand.SiteURL, nil
}
