package application

import (
	"context"
	"encoding/json"
	"errors"
	"html"
	"strings"
	"time"

	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

// CategoryListResult 是选品页左侧分类与商品总数。
type CategoryListResult struct {
	Total int            `json:"total"`
	Items []CategoryView `json:"items"`
}

func decodeWholesale(raw string) interface{} {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []interface{}{}
	}
	var value interface{}
	if err := json.Unmarshal([]byte(trimmed), &value); err != nil {
		return []interface{}{}
	}
	return value
}

func (s *Service) buildSiteMap() (map[uint]string, error) {
	sites, err := s.repo.ListSites()
	if err != nil {
		return nil, err
	}
	result := make(map[uint]string, len(sites))
	for _, site := range sites {
		result[site.ID] = site.Name
	}
	return result, nil
}

func (s *Service) buildCategoryMaps() (map[uint]*domain.Category, map[uint]map[uint]string, error) {
	sites, err := s.repo.ListSites()
	if err != nil {
		return nil, nil, err
	}
	byID := make(map[uint]*domain.Category)
	names := make(map[uint]map[uint]string)
	for _, site := range sites {
		categories, listErr := s.repo.ListCategoriesBySite(site.ID)
		if listErr != nil {
			return nil, nil, listErr
		}
		names[site.ID] = make(map[uint]string, len(categories))
		for i := range categories {
			cat := &categories[i]
			byID[cat.ID] = cat
			names[site.ID][cat.ID] = cat.Name
		}
	}
	return byID, names, nil
}

func buildGoodsItem(goods domain.Goods, siteName, categoryName, sourceURL string, boundCount int) GoodsItem {
	return GoodsItem{
		ID:              goods.ID,
		SiteID:          goods.SiteID,
		SiteName:        siteName,
		ExternalGoodsID: goods.ExternalGoodsID,
		Name:            goods.Name,
		PreviousName:    goods.PreviousName,
		TitleChanged:    goods.TitleChangedAt != nil,
		PriceAmount:     goods.PriceAmount.Decimal,
		Stock:           goods.Stock,
		BuyLimit:        goods.BuyLimit,
		WholesalePrices: decodeWholesale(goods.WholesaleJSON),
		StockState:      goods.StockState,
		CategoryID:      goods.CategoryID,
		CategoryName:    categoryName,
		SourceURL:       sourceURL,
		LastSeenAt:      goods.LastSeenAt,
		LastSyncedAt:    goods.LastSyncedAt,
		LastError:       goods.LastError,
		BoundCount:      boundCount,
	}
}

func (s *Service) deriveUpstreamURLForGoods(goods domain.Goods) string {
	site, err := s.repo.GetSite(goods.SiteID)
	if err != nil || site == nil {
		return ""
	}
	return s.deriveUpstreamURL(site, &goods)
}

// ListCategories 返回指定站点的分类及每个分类的商品数。
func (s *Service) ListCategories(siteID uint) (*CategoryListResult, error) {
	site, err := s.repo.GetSite(siteID)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, contract.ErrNotFound
	}
	categories, err := s.repo.ListCategoriesBySite(siteID)
	if err != nil {
		return nil, err
	}
	goods, err := s.repo.ListGoodsBySite(siteID)
	if err != nil {
		return nil, err
	}
	counts := make(map[uint]int64)
	for _, item := range goods {
		if item.CategoryID != nil {
			counts[*item.CategoryID]++
		}
	}
	items := make([]CategoryView, 0, len(categories))
	for _, cat := range categories {
		items = append(items, CategoryView{
			ID:         cat.ID,
			SiteID:     cat.SiteID,
			ExternalID: cat.ExternalID,
			Name:       cat.Name,
			GoodsCount: counts[cat.ID],
		})
	}
	return &CategoryListResult{Total: len(goods), Items: items}, nil
}

// ListGoods 查询货源商品快照。
func (s *Service) ListGoods(filter contract.GoodsFilter) ([]GoodsItem, int64, error) {
	goodsList, total, err := s.repo.ListGoods(filter)
	if err != nil {
		return nil, 0, err
	}
	siteNames, err := s.buildSiteMap()
	if err != nil {
		return nil, 0, err
	}
	sites, err := s.repo.ListSites()
	if err != nil {
		return nil, 0, err
	}
	siteByID := make(map[uint]*domain.Site, len(sites))
	for i := range sites {
		siteByID[sites[i].ID] = &sites[i]
	}
	_, categoryNames, err := s.buildCategoryMaps()
	if err != nil {
		return nil, 0, err
	}
	bindings, err := s.repo.ListBindings()
	if err != nil {
		return nil, 0, err
	}
	boundCounts := make(map[uint]int)
	for _, binding := range bindings {
		boundCounts[binding.SourceGoodsID]++
	}
	items := make([]GoodsItem, 0, len(goodsList))
	for _, goods := range goodsList {
		categoryName := ""
		if goods.CategoryID != nil {
			if names, ok := categoryNames[goods.SiteID]; ok {
				categoryName = names[*goods.CategoryID]
			}
		}
		sourceURL := ""
		if site, ok := siteByID[goods.SiteID]; ok {
			sourceURL = s.deriveUpstreamURL(site, &goods)
		}
		item := buildGoodsItem(goods, siteNames[goods.SiteID], categoryName, sourceURL, boundCounts[goods.ID])
		items = append(items, item)
	}
	return items, total, nil
}

func (s *Service) suggestedPrice(sourcePrice decimal.Decimal, settings *domain.ImportSettings) decimal.Decimal {
	if settings == nil {
		return sourcePrice.Round(2)
	}
	multiplier := settings.PriceMultiplier
	if multiplier.IsZero() {
		multiplier = decimal.NewFromInt(1)
	}
	price := sourcePrice.Mul(multiplier)
	switch settings.PriceRounding {
	case domain.RoundingRoundTenth:
		price = price.Round(1)
	case domain.RoundingCeilInt:
		price = price.Ceil()
	default:
		price = price.Round(2)
	}
	if price.IsNegative() {
		price = decimal.Zero
	}
	return price.Round(2)
}

// descriptionToHTML 将纯文本描述转成保留段落与换行的安全 HTML。
func descriptionToHTML(text string) string {
	normalized := strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n")
	if normalized == "" {
		return ""
	}
	paragraphs := strings.Split(normalized, "\n\n")
	var builder strings.Builder
	for _, paragraph := range paragraphs {
		trimmed := strings.TrimSpace(paragraph)
		if trimmed == "" {
			continue
		}
		lines := strings.Split(trimmed, "\n")
		for i := range lines {
			lines[i] = html.EscapeString(lines[i])
		}
		builder.WriteString("<p>")
		builder.WriteString(strings.Join(lines, "<br>"))
		builder.WriteString("</p>")
	}
	return builder.String()
}

func (s *Service) refreshGoodsDetail(ctx context.Context, goods *domain.Goods, site *domain.Site) {
	now := s.now()
	token, err := s.decryptSiteToken(site)
	if err == nil {
		remote, apiErr := s.client.GetGoods(ctx, site.BaseURL, token, goods.ExternalGoodsID)
		if apiErr == nil && remote != nil {
			if remote.Name != "" && remote.Name != goods.Name {
				goods.PreviousName = goods.Name
				changedAt := now
				goods.TitleChangedAt = &changedAt
				goods.Name = remote.Name
			}
			goods.PriceAmount = money.FromDecimal(remote.Price)
			goods.Stock = remote.Stock
			goods.BuyLimit = remote.BuyLimit
			goods.WholesaleJSON = string(remote.WholesalePrices)
			goods.StockState = stateFromStock(remote.Stock)
			goods.LastError = ""
			seenAt := now
			goods.LastSeenAt = &seenAt
			goods.LastSyncedAt = &seenAt
			_ = s.repo.UpdateGoods(goods)
			s.syncBindingsForGoods(goods, now)
		} else if errors.Is(apiErr, contract.ErrUpstreamNotFound) {
			_ = s.repo.MarkGoodsOffShelf([]uint{goods.ID}, now, "上游已下架或移除")
			goods.Stock = 0
			goods.StockState = domain.StockStateOffShelf
			goods.LastError = "上游已下架或移除"
			goods.LastSyncedAt = &now
			s.syncBindingsForGoods(goods, now)
		}
	}
	description, descErr := s.client.FetchGoodsDescription(ctx, site.BaseURL, goods.SourcePath)
	if descErr == nil && strings.TrimSpace(description) != "" {
		goods.Description = strings.TrimSpace(description)
		detailAt := now
		goods.LastDetailAt = &detailAt
		_ = s.repo.UpdateGoods(goods)
	}
}

func (s *Service) syncBindingsForGoods(goods *domain.Goods, now time.Time) {
	bindings, err := s.repo.ListBindingsBySite(goods.SiteID)
	if err != nil {
		return
	}
	touched := make(map[uint]bool)
	for i := range bindings {
		binding := &bindings[i]
		if binding.SourceGoodsID != goods.ID {
			continue
		}
		binding.LastSourceState = goods.StockState
		binding.LastSourceStock = goods.Stock
		binding.LastError = goods.LastError
		checkedAt := now
		binding.LastCheckedAt = &checkedAt
		if err := s.repo.UpdateBinding(binding); err == nil && binding.Enabled {
			touched[binding.LocalSKUID] = true
		}
	}
	for skuID := range touched {
		_, _ = s.applySKUStock(skuID)
	}
}

// GetGoodsDetail 返回货源详情；refresh 为 true 时刷新接口快照与详情页描述。
func (s *Service) GetGoodsDetail(ctx context.Context, id uint, refresh bool) (*GoodsDetail, error) {
	goods, err := s.repo.GetGoods(id)
	if err != nil {
		return nil, err
	}
	if goods == nil {
		return nil, contract.ErrNotFound
	}
	site, err := s.repo.GetSite(goods.SiteID)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, contract.ErrNotFound
	}
	if refresh {
		s.refreshGoodsDetail(ctx, goods, site)
	}
	settings, err := s.repo.GetImportSettings()
	if err != nil {
		return nil, err
	}
	categories, _ := s.repo.ListCategoriesBySite(goods.SiteID)
	categoryName := ""
	for _, cat := range categories {
		if goods.CategoryID != nil && cat.ID == *goods.CategoryID {
			categoryName = cat.Name
			break
		}
	}
	allBindings, err := s.repo.ListBindings()
	boundCount := 0
	for _, binding := range allBindings {
		if binding.SourceGoodsID == goods.ID {
			boundCount++
		}
	}
	item := buildGoodsItem(*goods, site.Name, categoryName, s.deriveUpstreamURL(site, goods), boundCount)
	suggestedStock := 0
	if goods.StockState == domain.StockStateAvailable {
		suggestedStock = -1
	}
	return &GoodsDetail{
		GoodsItem:           item,
		Description:         goods.Description,
		DescriptionHTML:     descriptionToHTML(goods.Description),
		SuggestedPrice:      s.suggestedPrice(goods.PriceAmount.Decimal, settings),
		SuggestedStock:      suggestedStock,
		DefaultInactive:     settings.DefaultInactive,
		DefaultBindOnCreate: settings.DefaultBindOnCreate,
	}, nil
}
