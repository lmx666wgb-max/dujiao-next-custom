package application

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/dujiao-next/internal/shared/money"
)

func truncateText(raw string, max int) string {
	raw = strings.TrimSpace(raw)
	if max <= 0 || utf8.RuneCountInString(raw) <= max {
		return raw
	}
	runes := []rune(raw)
	return string(runes[:max])
}

// ListSites 返回站点列表，不包含 Token 明文。
func (s *Service) ListSites() ([]SiteView, error) {
	sites, err := s.repo.ListSites()
	if err != nil {
		return nil, err
	}
	result := make([]SiteView, 0, len(sites))
	for _, site := range sites {
		result = append(result, s.toSiteView(site))
	}
	return result, nil
}

// CreateSite 创建货源站点。
func (s *Service) CreateSite(input SiteInput) (*SiteView, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return nil, contract.ErrInvalid
	}
	baseURL, err := normalizeBaseURL(input.BaseURL)
	if err != nil {
		return nil, err
	}
	token := strings.TrimSpace(input.APIToken)
	if token == "" {
		return nil, contract.ErrInvalid
	}
	encrypted, err := s.encryptSiteToken(token)
	if err != nil {
		return nil, err
	}
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}
	site := &domain.Site{
		Name:              name,
		BaseURL:           baseURL,
		APIToken:          encrypted,
		GoodsLinkTemplate: normalizeLinkTemplate(input.GoodsLinkTemplate),
		IsActive:          active,
	}
	if err := s.repo.CreateSite(site); err != nil {
		return nil, err
	}
	view := s.toSiteView(*site)
	return &view, nil
}

// UpdateSite 更新货源站点，Token 留空表示保持原值。
func (s *Service) UpdateSite(id uint, input SiteInput) (*SiteView, error) {
	site, err := s.repo.GetSite(id)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, contract.ErrNotFound
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 100 {
		return nil, contract.ErrInvalid
	}
	baseURL, err := normalizeBaseURL(input.BaseURL)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(input.APIToken) != "" {
		encrypted, encErr := s.encryptSiteToken(input.APIToken)
		if encErr != nil {
			return nil, encErr
		}
		site.APIToken = encrypted
	}
	if input.IsActive != nil {
		site.IsActive = *input.IsActive
	}
	site.Name = name
	site.BaseURL = baseURL
	site.GoodsLinkTemplate = normalizeLinkTemplate(input.GoodsLinkTemplate)
	site.LastCheckOK = false
	site.LastCheckError = ""
	if err := s.repo.UpdateSite(site); err != nil {
		return nil, err
	}
	view := s.toSiteView(*site)
	return &view, nil
}

// TestSiteDraft 在保存前测试站点地址与 Token；Token 为空时可复用已保存站点凭据。
func (s *Service) TestSiteDraft(ctx context.Context, input SiteTestInput) (*SiteTestResult, error) {
	baseURL, err := normalizeBaseURL(input.BaseURL)
	if err != nil {
		return nil, err
	}
	token := strings.TrimSpace(input.APIToken)
	if token == "" && input.ID > 0 {
		site, getErr := s.repo.GetSite(input.ID)
		if getErr != nil {
			return nil, getErr
		}
		if site == nil {
			return nil, contract.ErrNotFound
		}
		token, err = s.decryptSiteToken(site)
		if err != nil {
			return nil, err
		}
	}
	if token == "" {
		return nil, contract.ErrInvalid
	}
	info, err := s.client.Account(ctx, baseURL, token)
	if err != nil {
		return nil, err
	}
	return &SiteTestResult{
		OK:       true,
		Username: info.Username,
		Email:    info.Email,
		Message:  "连接正常",
	}, nil
}

// TestSite 测试已保存站点连接并记录检查时间与结果。
func (s *Service) TestSite(ctx context.Context, id uint) (*SiteTestResult, error) {
	site, err := s.repo.GetSite(id)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, contract.ErrNotFound
	}
	now := s.now()
	token, err := s.decryptSiteToken(site)
	if err == nil {
		var info *contract.AccountInfo
		info, err = s.client.Account(ctx, site.BaseURL, token)
		if err == nil {
			site.LastCheckAt = &now
			site.LastCheckOK = true
			site.LastCheckError = ""
			_ = s.repo.UpdateSite(site)
			return &SiteTestResult{OK: true, Username: info.Username, Email: info.Email, Message: "连接正常"}, nil
		}
	}
	site.LastCheckAt = &now
	site.LastCheckOK = false
	site.LastCheckError = truncateText(err.Error(), 480)
	_ = s.repo.UpdateSite(site)
	return nil, err
}

// markSiteSyncFailure 记录同步失败并标记该站点绑定为异常，库存保持不变。
func (s *Service) markSiteSyncFailure(site *domain.Site, now time.Time, err error) {
	if site == nil {
		return
	}
	errText := truncateText(err.Error(), 480)
	site.LastCheckAt = &now
	site.LastCheckOK = false
	site.LastCheckError = errText
	site.LastSyncedAt = &now
	_ = s.repo.UpdateSite(site)
	bindings, listErr := s.repo.ListBindingsBySite(site.ID)
	if listErr != nil {
		return
	}
	for i := range bindings {
		binding := &bindings[i]
		binding.LastSourceState = domain.StockStateError
		binding.LastError = errText
		checkedAt := now
		binding.LastCheckedAt = &checkedAt
		_ = s.repo.UpdateBinding(binding)
	}
}

// SyncSite 拉取站点商品列表与首页分类，更新快照并按绑定聚合规则直写本地库存。
func (s *Service) SyncSite(ctx context.Context, id uint) (*SyncResult, error) {
	site, err := s.repo.GetSite(id)
	if err != nil {
		return nil, err
	}
	if site == nil {
		return nil, contract.ErrNotFound
	}
	token, err := s.decryptSiteToken(site)
	if err != nil {
		return nil, err
	}
	now := s.now()
	remoteGoods, err := s.client.ListGoods(ctx, site.BaseURL, token)
	if err != nil {
		s.markSiteSyncFailure(site, now, err)
		return nil, err
	}
	existingGoods, err := s.repo.ListGoodsBySite(site.ID)
	if err != nil {
		return nil, err
	}
	previousCount := site.LastGoodsCount
	if len(existingGoods) > previousCount {
		previousCount = len(existingGoods)
	}
	if previousCount > 0 && (len(remoteGoods) == 0 || (previousCount >= 5 && len(remoteGoods) < previousCount/2)) {
		return nil, fmt.Errorf("%w: got %d, previous %d", contract.ErrTooFewGoods, len(remoteGoods), previousCount)
	}

	var homepage *contract.HomepageSnapshot
	if snapshot, homeErr := s.client.FetchHomepage(ctx, site.BaseURL); homeErr == nil {
		homepage = snapshot
	}
	categoryIDByExternal := make(map[string]uint)
	if homepage != nil && len(homepage.Categories) > 0 {
		categories := make([]domain.Category, 0, len(homepage.Categories))
		for _, cat := range homepage.Categories {
			categories = append(categories, domain.Category{
				ExternalID: cat.ExternalID,
				Name:       cat.Name,
				SortOrder:  cat.SortOrder,
			})
		}
		saved, upsertErr := s.repo.UpsertCategories(site.ID, categories)
		if upsertErr != nil {
			return nil, upsertErr
		}
		for _, cat := range saved {
			categoryIDByExternal[cat.ExternalID] = cat.ID
		}
	}

	existingByExternal := make(map[string]*domain.Goods, len(existingGoods))
	for i := range existingGoods {
		existingByExternal[existingGoods[i].ExternalGoodsID] = &existingGoods[i]
	}
	seen := make(map[string]bool, len(remoteGoods))
	for _, remote := range remoteGoods {
		if remote.ID == "" {
			continue
		}
		current := existingByExternal[remote.ID]
		isNew := current == nil
		if isNew {
			current = &domain.Goods{
				SiteID:          site.ID,
				ExternalGoodsID: remote.ID,
				SourcePath:      "/buy/" + remote.ID,
			}
		}
		if isNew {
			current.Name = remote.Name
		} else if remote.Name != "" && remote.Name != current.Name {
			current.PreviousName = current.Name
			changedAt := now
			current.TitleChangedAt = &changedAt
			current.Name = remote.Name
		}
		if homepage != nil {
			if extCategory, ok := homepage.GoodCategories[remote.ID]; ok {
				if categoryID, exists := categoryIDByExternal[extCategory]; exists {
					cid := categoryID
					current.CategoryID = &cid
				}
			}
			if path, ok := homepage.GoodPaths[remote.ID]; ok && strings.TrimSpace(path) != "" {
				current.SourcePath = normalizeGoodsPath(path)
			}
		}
		if strings.TrimSpace(current.SourcePath) == "" {
			current.SourcePath = "/buy/" + remote.ID
		}
		if homepage != nil && len(homepage.Categories) > 0 {
			if extCategory, ok := homepage.GoodCategories[remote.ID]; ok {
				for idx, cat := range homepage.Categories {
					if cat.ExternalID == extCategory {
						current.CategorySort = idx + 1
						break
					}
				}
			}
		}
		current.SourceURL = strings.TrimRight(site.BaseURL, "/") + current.SourcePath
		current.PriceAmount = money.FromDecimal(remote.Price)
		current.Stock = remote.Stock
		current.BuyLimit = remote.BuyLimit
		current.WholesaleJSON = string(remote.WholesalePrices)
		current.StockState = stateFromStock(remote.Stock)
		current.LastError = ""
		seenAt := now
		current.LastSeenAt = &seenAt
		current.LastSyncedAt = &seenAt
		if isNew {
			if createErr := s.repo.CreateGoods(current); createErr != nil {
				return nil, createErr
			}
		} else if updateErr := s.repo.UpdateGoods(current); updateErr != nil {
			return nil, updateErr
		}
		seen[remote.ID] = true
	}

	missingIDs := make([]uint, 0)
	for i := range existingGoods {
		if !seen[existingGoods[i].ExternalGoodsID] {
			missingIDs = append(missingIDs, existingGoods[i].ID)
		}
	}
	if len(missingIDs) > 0 {
		if err := s.repo.MarkGoodsOffShelf(missingIDs, now, "上游已下架或移除"); err != nil {
			return nil, err
		}
	}

	allGoods, err := s.repo.ListGoodsBySite(site.ID)
	if err != nil {
		return nil, err
	}
	goodsByID := make(map[uint]*domain.Goods, len(allGoods))
	for i := range allGoods {
		goodsByID[allGoods[i].ID] = &allGoods[i]
	}
	bindings, err := s.repo.ListBindingsBySite(site.ID)
	if err != nil {
		return nil, err
	}
	touchedSKUs := make(map[uint]bool)
	bindingsSynced := 0
	for i := range bindings {
		binding := &bindings[i]
		if goods, ok := goodsByID[binding.SourceGoodsID]; ok {
			binding.LastSourceState = goods.StockState
			binding.LastSourceStock = goods.Stock
			binding.LastError = goods.LastError
		} else {
			binding.LastSourceState = domain.StockStateOffShelf
			binding.LastSourceStock = 0
			binding.LastError = "上游商品不存在"
		}
		checkedAt := now
		binding.LastCheckedAt = &checkedAt
		if err := s.repo.UpdateBinding(binding); err != nil {
			return nil, err
		}
		bindingsSynced++
		if binding.Enabled {
			touchedSKUs[binding.LocalSKUID] = true
		}
	}

	updatedSKUs := 0
	for skuID := range touchedSKUs {
		changed, applyErr := s.applySKUStock(skuID)
		if applyErr != nil {
			return nil, applyErr
		}
		if changed {
			updatedSKUs++
		}
	}

	site.LastSyncedAt = &now
	site.LastGoodsCount = len(remoteGoods)
	site.LastCheckAt = &now
	site.LastCheckOK = true
	site.LastCheckError = ""
	if err := s.repo.UpdateSite(site); err != nil {
		return nil, err
	}
	categories, _ := s.repo.ListCategoriesBySite(site.ID)
	return &SyncResult{
		SiteID:         site.ID,
		GoodsCount:     len(remoteGoods),
		CategoryCount:  len(categories),
		BindingsSynced: bindingsSynced,
		SKUsUpdated:    updatedSKUs,
	}, nil
}

// SyncDueSites 按采集默认设置的周期检查并同步到期站点。
func (s *Service) SyncDueSites(ctx context.Context) error {
	settings, err := s.repo.GetImportSettings()
	if err != nil {
		return err
	}
	if settings == nil || !settings.AutoSyncEnabled {
		return nil
	}
	interval := settings.SyncIntervalMinutes
	if interval < 1 {
		interval = 30
	}
	sites, err := s.repo.ListSites()
	if err != nil {
		return err
	}
	now := s.now()
	for i := range sites {
		site := &sites[i]
		if !site.IsActive {
			continue
		}
		if site.LastSyncedAt != nil && now.Sub(*site.LastSyncedAt) < time.Duration(interval)*time.Minute {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		_, _ = s.SyncSite(ctx, site.ID)
	}
	return nil
}

// applySKUStock 按绑定状态聚合计算并直写本地 SKU 库存。
func (s *Service) applySKUStock(skuID uint) (bool, error) {
	bindings, err := s.repo.ListBindingsBySKUs([]uint{skuID})
	if err != nil {
		return false, err
	}
	enabled := make([]domain.Binding, 0, len(bindings))
	for _, binding := range bindings {
		if binding.Enabled {
			enabled = append(enabled, binding)
		}
	}
	if len(enabled) == 0 {
		return false, nil
	}
	hasAvailable := false
	hasUncertain := false
	hasOut := false
	for _, binding := range enabled {
		switch binding.LastSourceState {
		case domain.StockStateAvailable:
			hasAvailable = true
		case domain.StockStateOutOfStock, domain.StockStateOffShelf:
			hasOut = true
		default:
			hasUncertain = true
		}
	}
	if hasAvailable {
		target := -1
		sku, _, getErr := s.catalog.GetSKU(skuID)
		if getErr != nil || sku == nil {
			return false, getErr
		}
		if sku.ManualStockTotal == target {
			return false, nil
		}
		if _, updateErr := s.catalog.UpdateSKULocalStock(skuID, target); updateErr != nil {
			return false, updateErr
		}
		return true, nil
	}
	if hasUncertain {
		return false, nil
	}
	if !hasOut {
		return false, nil
	}
	sku, _, getErr := s.catalog.GetSKU(skuID)
	if getErr != nil || sku == nil {
		return false, getErr
	}
	if sku.ManualStockTotal == 0 {
		return false, nil
	}
	if _, updateErr := s.catalog.UpdateSKULocalStock(skuID, 0); updateErr != nil {
		return false, updateErr
	}
	return true, nil
}
