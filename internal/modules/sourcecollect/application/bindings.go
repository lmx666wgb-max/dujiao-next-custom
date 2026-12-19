package application

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

// 绑定聚合展示状态。
const (
	ViewStateNone       = "none"
	ViewStatePaused     = "paused"
	ViewStateAvailable  = "available"
	ViewStateOutOfStock = "out_of_stock"
	ViewStateError      = "error"
)

// BindFilter 是货源绑定页筛选条件。
type BindFilter struct {
	Search       string
	SiteID       uint
	Status       string
	TitleChanged bool
	Page         int
	PageSize     int
}

// BindingView 是单个上游绑定的展示结构。
type BindingView struct {
	ID              uint            `json:"id"`
	LocalSKUID      uint            `json:"local_sku_id"`
	SourceSiteID    uint            `json:"source_site_id"`
	SiteName        string          `json:"site_name"`
	SourceGoodsID   uint            `json:"source_goods_id"`
	ExternalGoodsID string          `json:"external_goods_id"`
	SourceTitle     string          `json:"source_title"`
	PreviousName    string          `json:"previous_name,omitempty"`
	TitleChanged    bool            `json:"title_changed"`
	PriceAmount     decimal.Decimal `json:"price_amount"`
	SourceStock     int             `json:"source_stock"`
	StockState      string          `json:"stock_state"`
	Enabled         bool            `json:"enabled"`
	LastCheckedAt   *time.Time      `json:"last_checked_at"`
	LastError       string          `json:"last_error"`
	UpstreamURL     string          `json:"upstream_url"`
}

// SKUBindingView 是某个本地 SKU 及其全部绑定。
type SKUBindingView struct {
	LocalSKUID       uint                   `json:"local_sku_id"`
	SKUCode          string                 `json:"sku_code"`
	SpecValues       map[string]interface{} `json:"spec_values"`
	PriceAmount      decimal.Decimal        `json:"price_amount"`
	ManualStockTotal int                    `json:"manual_stock_total"`
	IsActive         bool                   `json:"is_active"`
	State            string                 `json:"state"`
	BoundCount       int                    `json:"bound_count"`
	EnabledCount     int                    `json:"enabled_count"`
	LastCheckedAt    *time.Time             `json:"last_checked_at"`
	Bindings         []BindingView          `json:"bindings"`
}

// BindingProductView 是绑定管理页的商品行（含 SKU）。
type BindingProductView struct {
	ProductID    uint             `json:"product_id"`
	ProductTitle string           `json:"product_title"`
	CategoryName string           `json:"category_name"`
	IsActive     bool             `json:"is_active"`
	SKUCount     int              `json:"sku_count"`
	BoundSKUs    int              `json:"bound_sku_count"`
	BindingCount int              `json:"binding_count"`
	State        string           `json:"state"`
	TitleChanged bool             `json:"title_changed"`
	LastChecked  *time.Time       `json:"last_checked_at"`
	SKUs         []SKUBindingView `json:"skus"`
}

// BindingProductListResult 是绑定管理分页结果。
type BindingProductListResult struct {
	Items []BindingProductView `json:"items"`
	Total int                  `json:"total"`
}

// CreateBindingInput 是单条绑定输入。
type CreateBindingInput struct {
	LocalSKUID    uint `json:"local_sku_id"`
	SourceGoodsID uint `json:"source_goods_id"`
}

// BatchBindInput 是批量绑定输入。
type BatchBindInput struct {
	LocalSKUIDs    []uint `json:"local_sku_ids"`
	SourceGoodsIDs []uint `json:"source_goods_ids"`
	Mode           string `json:"mode"`
}

// BatchBindResult 是批量绑定结果。
type BatchBindResult struct {
	Created  int `json:"created"`
	SKUCount int `json:"sku_count"`
}

// UpstreamLink 是订单页面展示的上游链接与价格。
type UpstreamLink struct {
	URL         string          `json:"url"`
	PriceAmount decimal.Decimal `json:"price_amount"`
}

// SKUUpstreamLinks 是按 SKU 分组的上游链接。
type SKUUpstreamLinks struct {
	SKUID uint           `json:"sku_id"`
	Links []UpstreamLink `json:"links"`
}

func localizedProductTitle(values map[string]interface{}) string {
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

func aggregateBindingState(bindings []BindingView) string {
	if len(bindings) == 0 {
		return ViewStateNone
	}
	enabled := 0
	hasAvailable := false
	hasOut := false
	hasUncertain := false
	for _, binding := range bindings {
		if !binding.Enabled {
			continue
		}
		enabled++
		switch binding.StockState {
		case domain.StockStateAvailable:
			hasAvailable = true
		case domain.StockStateOutOfStock, domain.StockStateOffShelf:
			hasOut = true
		default:
			hasUncertain = true
		}
	}
	if enabled == 0 {
		return ViewStatePaused
	}
	if hasAvailable {
		return ViewStateAvailable
	}
	if hasUncertain {
		return ViewStateError
	}
	if hasOut {
		return ViewStateOutOfStock
	}
	return ViewStateError
}

func maxCheckedAt(current *time.Time, candidate *time.Time) *time.Time {
	if candidate == nil {
		return current
	}
	if current == nil || candidate.After(*current) {
		t := *candidate
		return &t
	}
	return current
}

func (s *Service) loadGoodsMap() (map[uint]*domain.Goods, error) {
	sites, err := s.repo.ListSites()
	if err != nil {
		return nil, err
	}
	result := make(map[uint]*domain.Goods)
	for _, site := range sites {
		goodsList, listErr := s.repo.ListGoodsBySite(site.ID)
		if listErr != nil {
			return nil, listErr
		}
		for i := range goodsList {
			item := goodsList[i]
			result[item.ID] = &item
		}
	}
	return result, nil
}

func (s *Service) buildBindingView(binding domain.Binding, siteName string, goods *domain.Goods) BindingView {
	view := BindingView{
		ID:              binding.ID,
		LocalSKUID:      binding.LocalSKUID,
		SourceSiteID:    binding.SourceSiteID,
		SiteName:        siteName,
		SourceGoodsID:   binding.SourceGoodsID,
		ExternalGoodsID: binding.ExternalGoodsID,
		StockState:      binding.LastSourceState,
		Enabled:         binding.Enabled,
		LastCheckedAt:   binding.LastCheckedAt,
		LastError:       binding.LastError,
	}
	if goods != nil {
		view.SourceTitle = goods.Name
		view.PreviousName = goods.PreviousName
		view.TitleChanged = goods.TitleChangedAt != nil
		view.PriceAmount = goods.PriceAmount.Decimal
		view.SourceStock = goods.Stock
		site, _ := s.repo.GetSite(binding.SourceSiteID)
		view.UpstreamURL = s.deriveUpstreamURL(site, goods)
	}
	return view
}

func (s *Service) buildBindingProductView(product contract.LocalProduct, bindings []domain.Binding, goodsMap map[uint]*domain.Goods, siteNames map[uint]string) BindingProductView {
	bySKU := make(map[uint][]domain.Binding)
	for _, binding := range bindings {
		bySKU[binding.LocalSKUID] = append(bySKU[binding.LocalSKUID], binding)
	}
	skuViews := make([]SKUBindingView, 0, len(product.SKUs))
	allBindings := make([]BindingView, 0)
	boundSKUs := 0
	lastChecked := (*time.Time)(nil)
	for _, sku := range product.SKUs {
		skuBindings := bySKU[sku.ID]
		views := make([]BindingView, 0, len(skuBindings))
		enabledCount := 0
		skuLastChecked := (*time.Time)(nil)
		for _, binding := range skuBindings {
			view := s.buildBindingView(binding, siteNames[binding.SourceSiteID], goodsMap[binding.SourceGoodsID])
			views = append(views, view)
			allBindings = append(allBindings, view)
			if binding.Enabled {
				enabledCount++
			}
			skuLastChecked = maxCheckedAt(skuLastChecked, binding.LastCheckedAt)
		}
		lastChecked = maxCheckedAt(lastChecked, skuLastChecked)
		if len(views) > 0 {
			boundSKUs++
		}
		skuViews = append(skuViews, SKUBindingView{
			LocalSKUID:       sku.ID,
			SKUCode:          sku.SKUCode,
			SpecValues:       sku.SpecValues,
			PriceAmount:      sku.PriceAmount,
			ManualStockTotal: sku.ManualStockTotal,
			IsActive:         sku.IsActive,
			State:            aggregateBindingState(views),
			BoundCount:       len(views),
			EnabledCount:     enabledCount,
			LastCheckedAt:    skuLastChecked,
			Bindings:         views,
		})
	}
	titleChanged := false
	for _, binding := range allBindings {
		if binding.TitleChanged {
			titleChanged = true
			break
		}
	}
	return BindingProductView{
		ProductID:    product.ID,
		ProductTitle: localizedProductTitle(product.TitleJSON),
		CategoryName: product.CategoryName,
		IsActive:     product.IsActive,
		SKUCount:     len(product.SKUs),
		BoundSKUs:    boundSKUs,
		BindingCount: len(allBindings),
		State:        aggregateBindingState(allBindings),
		TitleChanged: titleChanged,
		LastChecked:  lastChecked,
		SKUs:         skuViews,
	}
}

func (s *Service) loadBindingContext() (map[uint]*domain.Goods, map[uint]string, []domain.Binding, []contract.LocalProduct, error) {
	goodsMap, err := s.loadGoodsMap()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	siteNames, err := s.buildSiteMap()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	bindings, err := s.repo.ListBindings()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	products, err := s.catalog.ListManualProducts()
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return goodsMap, siteNames, bindings, products, nil
}

func bindingMatchesSearch(view BindingProductView, keyword string) bool {
	if keyword == "" {
		return true
	}
	if strings.Contains(strings.ToLower(view.ProductTitle), keyword) || strings.Contains(strings.ToLower(view.CategoryName), keyword) {
		return true
	}
	for _, sku := range view.SKUs {
		if strings.Contains(strings.ToLower(sku.SKUCode), keyword) {
			return true
		}
		if raw, err := json.Marshal(sku.SpecValues); err == nil && strings.Contains(strings.ToLower(string(raw)), keyword) {
			return true
		}
		for _, binding := range sku.Bindings {
			if strings.Contains(strings.ToLower(binding.SourceTitle), keyword) ||
				strings.Contains(strings.ToLower(binding.ExternalGoodsID), keyword) {
				return true
			}
		}
	}
	return false
}

func productHasSite(view BindingProductView, siteID uint) bool {
	if siteID == 0 {
		return true
	}
	for _, sku := range view.SKUs {
		for _, binding := range sku.Bindings {
			if binding.SourceSiteID == siteID {
				return true
			}
		}
	}
	return false
}

func productMatchesStatus(view BindingProductView, status string) bool {
	switch status {
	case "":
		return true
	case "all":
		return true
	case ViewStateNone:
		return view.BindingCount == 0
	case "unbound":
		return view.BindingCount == 0
	case "bound":
		return view.BindingCount > 0
	case ViewStateAvailable, ViewStateOutOfStock, ViewStateError, ViewStatePaused:
		return view.State == status
	default:
		return true
	}
}

// ListBindingProducts 返回按本地商品与 SKU 分组的绑定管理列表。
func (s *Service) ListBindingProducts(filter BindFilter) (*BindingProductListResult, error) {
	goodsMap, siteNames, bindings, products, err := s.loadBindingContext()
	if err != nil {
		return nil, err
	}
	byProduct := make(map[uint][]domain.Binding)
	for _, binding := range bindings {
		byProduct[binding.LocalProductID] = append(byProduct[binding.LocalProductID], binding)
	}
	keyword := strings.ToLower(strings.TrimSpace(filter.Search))
	views := make([]BindingProductView, 0, len(products))
	for _, product := range products {
		view := s.buildBindingProductView(product, byProduct[product.ID], goodsMap, siteNames)
		if !bindingMatchesSearch(view, keyword) {
			continue
		}
		if !productHasSite(view, filter.SiteID) {
			continue
		}
		if !productMatchesStatus(view, filter.Status) {
			continue
		}
		if filter.TitleChanged && !view.TitleChanged {
			continue
		}
		views = append(views, view)
	}
	sort.SliceStable(views, func(i, j int) bool {
		if views[i].BindingCount == 0 && views[j].BindingCount > 0 {
			return false
		}
		if views[j].BindingCount == 0 && views[i].BindingCount > 0 {
			return true
		}
		return views[i].ProductID > views[j].ProductID
	})
	total := len(views)
	page, pageSize := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	start := (page - 1) * pageSize
	if start >= total {
		return &BindingProductListResult{Items: []BindingProductView{}, Total: total}, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return &BindingProductListResult{Items: views[start:end], Total: total}, nil
}

// GetProductBindingView 返回单个本地商品的绑定概览。
func (s *Service) GetProductBindingView(productID uint) (*BindingProductView, error) {
	product, err := s.catalog.GetProduct(productID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, contract.ErrNotFound
	}
	goodsMap, err := s.loadGoodsMap()
	if err != nil {
		return nil, err
	}
	siteNames, err := s.buildSiteMap()
	if err != nil {
		return nil, err
	}
	bindings, err := s.repo.ListBindings()
	if err != nil {
		return nil, err
	}
	filtered := make([]domain.Binding, 0)
	for _, binding := range bindings {
		if binding.LocalProductID == productID {
			filtered = append(filtered, binding)
		}
	}
	view := s.buildBindingProductView(*product, filtered, goodsMap, siteNames)
	return &view, nil
}

func (s *Service) validateManualSKU(skuID uint) (*contract.LocalSKU, *contract.LocalProduct, error) {
	sku, product, err := s.catalog.GetSKU(skuID)
	if err != nil {
		return nil, nil, err
	}
	if sku == nil || product == nil {
		return nil, nil, contract.ErrNotFound
	}
	fulfillment := strings.TrimSpace(product.FulfillmentType)
	if fulfillment != "" && fulfillment != constants.FulfillmentTypeManual {
		return nil, nil, contract.ErrNotManualProduct
	}
	return sku, product, nil
}

func (s *Service) newBinding(skuID, productID uint, goods *domain.Goods, now time.Time) domain.Binding {
	checkedAt := now
	return domain.Binding{
		LocalProductID:  productID,
		LocalSKUID:      skuID,
		SourceSiteID:    goods.SiteID,
		SourceGoodsID:   goods.ID,
		ExternalGoodsID: goods.ExternalGoodsID,
		Enabled:         true,
		LastSourceState: goods.StockState,
		LastSourceStock: goods.Stock,
		LastCheckedAt:   &checkedAt,
		LastError:       goods.LastError,
	}
}

// CreateBinding 为单个本地 SKU 绑定一个上游商品。
func (s *Service) CreateBinding(input CreateBindingInput) (*domain.Binding, error) {
	if input.LocalSKUID == 0 || input.SourceGoodsID == 0 {
		return nil, contract.ErrInvalid
	}
	sku, product, err := s.validateManualSKU(input.LocalSKUID)
	if err != nil {
		return nil, err
	}
	goods, err := s.repo.GetGoods(input.SourceGoodsID)
	if err != nil {
		return nil, err
	}
	if goods == nil {
		return nil, contract.ErrNotFound
	}
	now := s.now()
	binding := s.newBinding(sku.ID, product.ID, goods, now)
	created, err := s.repo.CreateBindings([]domain.Binding{binding}, nil)
	if err != nil {
		return nil, err
	}
	if created == 0 {
		return nil, contract.ErrAlreadyBound
	}
	if _, err := s.applySKUStock(sku.ID); err != nil {
		return nil, err
	}
	all, _ := s.repo.ListBindingsBySKUs([]uint{sku.ID})
	for i := range all {
		if all[i].SourceGoodsID == goods.ID {
			return &all[i], nil
		}
	}
	return &binding, nil
}

// BatchBind 为多个本地 SKU 批量追加或替换上游商品绑定。
func (s *Service) BatchBind(input BatchBindInput) (*BatchBindResult, error) {
	if len(input.LocalSKUIDs) == 0 || len(input.SourceGoodsIDs) == 0 {
		return nil, contract.ErrInvalid
	}
	mode := strings.ToLower(strings.TrimSpace(input.Mode))
	if mode == "" {
		mode = "append"
	}
	if mode != "append" && mode != "replace" {
		return nil, contract.ErrInvalid
	}
	skuSeen := make(map[uint]bool)
	skuIDs := make([]uint, 0, len(input.LocalSKUIDs))
	skuProducts := make(map[uint]uint)
	for _, skuID := range input.LocalSKUIDs {
		if skuID == 0 || skuSeen[skuID] {
			continue
		}
		sku, product, err := s.validateManualSKU(skuID)
		if err != nil {
			return nil, err
		}
		skuSeen[skuID] = true
		skuIDs = append(skuIDs, sku.ID)
		skuProducts[sku.ID] = product.ID
	}
	if len(skuIDs) == 0 {
		return nil, contract.ErrInvalid
	}
	goodsSeen := make(map[uint]bool)
	goodsList := make([]*domain.Goods, 0, len(input.SourceGoodsIDs))
	for _, goodsID := range input.SourceGoodsIDs {
		if goodsID == 0 || goodsSeen[goodsID] {
			continue
		}
		goods, err := s.repo.GetGoods(goodsID)
		if err != nil {
			return nil, err
		}
		if goods == nil {
			return nil, contract.ErrNotFound
		}
		goodsSeen[goodsID] = true
		goodsList = append(goodsList, goods)
	}
	if len(goodsList) == 0 {
		return nil, contract.ErrInvalid
	}
	now := s.now()
	items := make([]domain.Binding, 0, len(skuIDs)*len(goodsList))
	for _, skuID := range skuIDs {
		productID := skuProducts[skuID]
		for _, goods := range goodsList {
			items = append(items, s.newBinding(skuID, productID, goods, now))
		}
	}
	var replace []uint
	if mode == "replace" {
		replace = skuIDs
	}
	created, err := s.repo.CreateBindings(items, replace)
	if err != nil {
		return nil, err
	}
	for _, skuID := range skuIDs {
		if _, applyErr := s.applySKUStock(skuID); applyErr != nil {
			return nil, applyErr
		}
	}
	return &BatchBindResult{Created: created, SKUCount: len(skuIDs)}, nil
}

// SetBindingEnabled 暂停或启用一条绑定并立即重算该 SKU 库存。
func (s *Service) SetBindingEnabled(id uint, enabled bool) (*domain.Binding, error) {
	binding, err := s.repo.GetBinding(id)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return nil, contract.ErrNotFound
	}
	binding.Enabled = enabled
	if err := s.repo.UpdateBinding(binding); err != nil {
		return nil, err
	}
	if _, err := s.applySKUStock(binding.LocalSKUID); err != nil {
		return nil, err
	}
	return binding, nil
}

// SetSKUBindingsEnabled 暂停或启用某个 SKU 的全部绑定。
func (s *Service) SetSKUBindingsEnabled(skuID uint, enabled bool) error {
	sku, _, err := s.catalog.GetSKU(skuID)
	if err != nil {
		return err
	}
	if sku == nil {
		return contract.ErrNotFound
	}
	bindings, err := s.repo.ListBindingsBySKUs([]uint{skuID})
	if err != nil {
		return err
	}
	for i := range bindings {
		bindings[i].Enabled = enabled
		if updateErr := s.repo.UpdateBinding(&bindings[i]); updateErr != nil {
			return updateErr
		}
	}
	_, err = s.applySKUStock(skuID)
	return err
}

// DeleteBinding 解绑一条上游绑定；库存保持解绑时的值。
func (s *Service) DeleteBinding(id uint) error {
	binding, err := s.repo.GetBinding(id)
	if err != nil {
		return err
	}
	if binding == nil {
		return contract.ErrNotFound
	}
	return s.repo.DeleteBinding(id)
}

func applyRemoteToGoods(goods *domain.Goods, remote *contract.RemoteGoods, now time.Time) {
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
}

// SyncSKUBindings 立即同步某个本地 SKU 的全部绑定。
func (s *Service) SyncSKUBindings(ctx context.Context, skuID uint) error {
	sku, _, err := s.catalog.GetSKU(skuID)
	if err != nil {
		return err
	}
	if sku == nil {
		return contract.ErrNotFound
	}
	bindings, err := s.repo.ListBindingsBySKUs([]uint{skuID})
	if err != nil {
		return err
	}
	for _, binding := range bindings {
		if _, syncErr := s.SyncBinding(ctx, binding.ID); syncErr != nil {
			return syncErr
		}
	}
	return nil
}

// SyncBinding 立即同步一条绑定对应的上游商品与本地库存。
func (s *Service) SyncBinding(ctx context.Context, id uint) (*domain.Binding, error) {
	binding, err := s.repo.GetBinding(id)
	if err != nil {
		return nil, err
	}
	if binding == nil {
		return nil, contract.ErrNotFound
	}
	site, err := s.repo.GetSite(binding.SourceSiteID)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, contract.ErrNotFound
	}
	goods, err := s.repo.GetGoods(binding.SourceGoodsID)
	if err != nil {
		return nil, err
	}
	if goods == nil {
		return nil, contract.ErrNotFound
	}
	now := s.now()
	token, err := s.decryptSiteToken(site)
	if err != nil {
		return nil, err
	}
	checkedAt := now
	remote, apiErr := s.client.GetGoods(ctx, site.BaseURL, token, goods.ExternalGoodsID)
	if apiErr == nil && remote != nil {
		applyRemoteToGoods(goods, remote, now)
		if err := s.repo.UpdateGoods(goods); err != nil {
			return nil, err
		}
		binding.LastSourceState = goods.StockState
		binding.LastSourceStock = goods.Stock
		binding.LastError = ""
		binding.LastCheckedAt = &checkedAt
		if err := s.repo.UpdateBinding(binding); err != nil {
			return nil, err
		}
		if binding.Enabled {
			_, _ = s.applySKUStock(binding.LocalSKUID)
		}
		return binding, nil
	}
	if errors.Is(apiErr, contract.ErrUpstreamNotFound) {
		reason := "上游已下架或移除"
		_ = s.repo.MarkGoodsOffShelf([]uint{goods.ID}, now, reason)
		goods.Stock = 0
		goods.StockState = domain.StockStateOffShelf
		goods.LastError = reason
		goods.LastSyncedAt = &now
		binding.LastSourceState = domain.StockStateOffShelf
		binding.LastSourceStock = 0
		binding.LastError = reason
		binding.LastCheckedAt = &checkedAt
		if err := s.repo.UpdateBinding(binding); err != nil {
			return nil, err
		}
		if binding.Enabled {
			_, _ = s.applySKUStock(binding.LocalSKUID)
		}
		return binding, nil
	}
	binding.LastSourceState = domain.StockStateError
	binding.LastError = truncateText(apiErr.Error(), 480)
	binding.LastCheckedAt = &checkedAt
	if err := s.repo.UpdateBinding(binding); err != nil {
		return nil, err
	}
	if apiErr == nil {
		apiErr = contract.ErrUpstreamFailed
	}
	return binding, apiErr
}

// SyncProductBindings 同步某个本地商品涉及的全部站点，返回合并后的统计。
func (s *Service) SyncProductBindings(ctx context.Context, productID uint) (*SyncResult, error) {
	product, err := s.catalog.GetProduct(productID)
	if err != nil {
		return nil, err
	}
	if product == nil {
		return nil, contract.ErrNotFound
	}
	bindings, err := s.repo.ListBindings()
	if err != nil {
		return nil, err
	}
	sites := make(map[uint]bool)
	for _, binding := range bindings {
		if binding.LocalProductID == productID {
			sites[binding.SourceSiteID] = true
		}
	}
	result := &SyncResult{SiteID: 0}
	for siteID := range sites {
		siteResult, syncErr := s.SyncSite(ctx, siteID)
		if syncErr != nil {
			return result, syncErr
		}
		result.GoodsCount += siteResult.GoodsCount
		result.CategoryCount += siteResult.CategoryCount
		result.BindingsSynced += siteResult.BindingsSynced
		result.SKUsUpdated += siteResult.SKUsUpdated
	}
	return result, nil
}

// ApplyUpstreamTitle 将上游当前标题写入本地商品指定语言，不改其他语言。
func (s *Service) ApplyUpstreamTitle(bindingID uint, locale string) (string, error) {
	binding, err := s.repo.GetBinding(bindingID)
	if err != nil {
		return "", err
	}
	if binding == nil {
		return "", contract.ErrNotFound
	}
	goods, err := s.repo.GetGoods(binding.SourceGoodsID)
	if err != nil {
		return "", err
	}
	if goods == nil {
		return "", contract.ErrNotFound
	}
	if strings.TrimSpace(locale) == "" {
		locale = "zh-CN"
	}
	if err := s.catalog.UpdateProductTitleLocale(binding.LocalProductID, locale, goods.Name); err != nil {
		return "", err
	}
	goods.TitleChangedAt = nil
	goods.PreviousName = ""
	if err := s.repo.UpdateGoods(goods); err != nil {
		return "", err
	}
	return goods.Name, nil
}

// ListUpstreamLinksBySKUs 返回订单页面所需的上游链接与价格，按 SKU 分组。
func (s *Service) ListUpstreamLinksBySKUs(skuIDs []uint) ([]SKUUpstreamLinks, error) {
	seen := make(map[uint]bool)
	unique := make([]uint, 0, len(skuIDs))
	for _, id := range skuIDs {
		if id == 0 || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return []SKUUpstreamLinks{}, nil
	}
	bindings, err := s.repo.ListBindingsBySKUs(unique)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(bindings, func(i, j int) bool { return bindings[i].ID < bindings[j].ID })
	goodsCache := make(map[uint]*domain.Goods)
	siteCache := make(map[uint]*domain.Site)
	grouped := make(map[uint][]UpstreamLink)
	for _, binding := range bindings {
		if binding.LocalProductID == 0 {
			continue
		}
		goods, ok := goodsCache[binding.SourceGoodsID]
		if !ok {
			loaded, loadErr := s.repo.GetGoods(binding.SourceGoodsID)
			if loadErr != nil {
				return nil, loadErr
			}
			goods = loaded
			goodsCache[binding.SourceGoodsID] = goods
		}
		if goods == nil {
			continue
		}
		site, ok := siteCache[binding.SourceSiteID]
		if !ok {
			loaded, loadErr := s.repo.GetSite(binding.SourceSiteID)
			if loadErr != nil {
				return nil, loadErr
			}
			site = loaded
			siteCache[binding.SourceSiteID] = site
		}
		link := s.deriveUpstreamURL(site, goods)
		if link == "" {
			continue
		}
		grouped[binding.LocalSKUID] = append(grouped[binding.LocalSKUID], UpstreamLink{
			URL:         link,
			PriceAmount: goods.PriceAmount.Decimal,
		})
	}
	result := make([]SKUUpstreamLinks, 0, len(unique))
	for _, skuID := range unique {
		links := grouped[skuID]
		if links == nil {
			links = []UpstreamLink{}
		}
		result = append(result, SKUUpstreamLinks{SKUID: skuID, Links: links})
	}
	return result, nil
}
