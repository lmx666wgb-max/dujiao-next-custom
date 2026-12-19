package productwrite

import (
	"errors"
	"strings"

	"github.com/dujiao-next/internal/constants"
	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// Duplicate 复制商品为新的下架草稿。
//
// 复制会保留商品主体、SKU 价格/规格/返利和批发价配置，但不会复制库存、
// 卡密或上游对接关系。复制后的 slug 始终重新生成，不复用原 slug，也不追加 -copy。
func (s *WriteService) Duplicate(id string) (*productdomain.Product, error) {
	source, err := s.products.GetAdminByID(id)
	if err != nil {
		return nil, err
	}
	if source == nil {
		return nil, productcontract.ErrNotFound
	}
	if source.IsMapped || strings.TrimSpace(source.FulfillmentType) == constants.FulfillmentTypeUpstream {
		return nil, productcontract.ErrProductDuplicateUnsupported
	}

	input, err := buildDuplicateProductInput(source)
	if err != nil {
		return nil, err
	}

	// 随机 slug 在生成时已经查重；并发写入仍可能撞唯一索引，这里做少量重试。
	for attempt := 0; attempt < 3; attempt++ {
		slug, err := s.GenerateUniqueSlug()
		if err != nil {
			return nil, err
		}
		input.Slug = slug
		product, err := s.Create(input)
		if err == nil {
			return product, nil
		}
		if errors.Is(err, productcontract.ErrSlugExists) {
			continue
		}
		return nil, err
	}
	return nil, productcontract.ErrSlugGenerationFailed
}

func buildDuplicateProductInput(source *productdomain.Product) (CreateProductInput, error) {
	manualStockTotal := duplicatedStockTotal(source.FulfillmentType, source.ManualStockTotal)
	isActive := false
	minPurchase := source.MinPurchaseQuantity
	maxPurchase := source.MaxPurchaseQuantity
	wholesalePrices, err := duplicatedWholesalePrices(source)
	if err != nil {
		return CreateProductInput{}, err
	}

	skus := make([]ProductSKUInput, 0, len(source.SKUs))
	for index := range source.SKUs {
		sku := source.SKUs[index]
		skuActive := sku.IsActive
		skuStockTotal := duplicatedStockTotal(source.FulfillmentType, sku.ManualStockTotal)
		skus = append(skus, ProductSKUInput{
			SKUCode:                 sku.SKUCode,
			SpecValuesJSON:          cloneJSONMap(sku.SpecValuesJSON),
			SpecKeyValuesJSON:       cloneJSONMap(sku.SpecKeyValuesJSON),
			PriceAmount:             sku.PriceAmount.Decimal,
			CostPriceAmount:         sku.CostPriceAmount.Decimal,
			ManualStockTotal:        &skuStockTotal,
			AffiliateRatePercent:    sku.AffiliateRatePercent,
			AffiliateRatePercentSet: true,
			IsActive:                &skuActive,
			SortOrder:               sku.SortOrder,
		})
	}

	return CreateProductInput{
		CategoryID:              source.CategoryID,
		SeoMetaJSON:             cloneJSONMap(source.SeoMetaJSON),
		TitleJSON:               duplicatedTitleJSON(source.TitleJSON),
		DescriptionJSON:         cloneJSONMap(source.DescriptionJSON),
		ContentJSON:             cloneJSONMap(source.ContentJSON),
		InstructionsJSON:        cloneJSONMap(source.InstructionsJSON),
		ManualFormSchemaJSON:    cloneJSONMap(source.ManualFormSchemaJSON),
		SpecDimensionsJSON:      cloneJSONMap(source.SpecDimensionsJSON),
		PriceAmount:             source.PriceAmount.Decimal,
		CostPriceAmount:         source.CostPriceAmount.Decimal,
		WholesalePrices:         wholesalePrices,
		Images:                  append([]string(nil), []string(source.Images)...),
		Tags:                    append([]string(nil), []string(source.Tags)...),
		PurchaseType:            source.PurchaseType,
		MinPurchaseQuantity:     &minPurchase,
		MaxPurchaseQuantity:     &maxPurchase,
		StockDisplayMode:        source.StockDisplayMode,
		FulfillmentType:         source.FulfillmentType,
		ManualStockTotal:        &manualStockTotal,
		SKUs:                    skus,
		PaymentChannelIDs:       productdomain.DecodePaymentChannelIDs(source.PaymentChannelIDs),
		AffiliateRatePercent:    source.AffiliateRatePercent,
		AffiliateRatePercentSet: true,
		IsActive:                &isActive,
		SortOrder:               source.SortOrder + 1,
	}, nil
}

func duplicatedStockTotal(fulfillmentType string, original int) int {
	if strings.TrimSpace(fulfillmentType) == constants.FulfillmentTypeManual && original == constants.ManualStockUnlimited {
		return constants.ManualStockUnlimited
	}
	return 0
}

func duplicatedWholesalePrices(source *productdomain.Product) (*[]productdomain.WholesalePriceInput, error) {
	skuCodeByID := make(map[uint]string, len(source.SKUs))
	for index := range source.SKUs {
		skuCodeByID[source.SKUs[index].ID] = source.SKUs[index].SKUCode
	}

	inputs := make([]productdomain.WholesalePriceInput, 0, len(source.WholesalePrices))
	for index := range source.WholesalePrices {
		tier := source.WholesalePrices[index]
		skuCode := strings.TrimSpace(tier.SKUCode)
		if skuCode == "" && tier.SKUID > 0 {
			skuCode = skuCodeByID[tier.SKUID]
			if skuCode == "" {
				return nil, productcontract.ErrProductPriceInvalid
			}
		}
		inputs = append(inputs, productdomain.WholesalePriceInput{
			SKUID:       0,
			SKUCode:     skuCode,
			MinQuantity: tier.MinQuantity,
			UnitPrice:   tier.UnitPrice.Decimal,
		})
	}
	return &inputs, nil
}

func duplicatedTitleJSON(source jsonmap.JSON) jsonmap.JSON {
	result := make(jsonmap.JSON, len(source))
	for locale, value := range source {
		title, ok := value.(string)
		if !ok || strings.TrimSpace(title) == "" {
			result[locale] = value
			continue
		}
		suffix := "（副本）"
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(locale)), "en") {
			suffix = " (Copy)"
		}
		result[locale] = title + suffix
	}
	return result
}

func cloneJSONMap(source jsonmap.JSON) map[string]interface{} {
	result := make(map[string]interface{}, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}
