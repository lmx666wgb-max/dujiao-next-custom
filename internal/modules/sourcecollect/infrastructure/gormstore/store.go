package gormstore

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/shopspring/decimal"
)

// Store 是货源采集模块的 GORM 仓储实现。
type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	if db == nil {
		panic("sourcecollect gormstore: db is nil")
	}
	return &Store{db: db}
}

func (s *Store) CreateSite(site *domain.Site) error {
	return s.db.Create(site).Error
}

func (s *Store) UpdateSite(site *domain.Site) error {
	return s.db.Save(site).Error
}

func (s *Store) GetSite(id uint) (*domain.Site, error) {
	var site domain.Site
	if err := s.db.First(&site, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &site, nil
}

func (s *Store) ListSites() ([]domain.Site, error) {
	var sites []domain.Site
	if err := s.db.Order("id ASC").Find(&sites).Error; err != nil {
		return nil, err
	}
	return sites, nil
}

func (s *Store) ListCategoriesBySite(siteID uint) ([]domain.Category, error) {
	var items []domain.Category
	if err := s.db.Where("site_id = ?", siteID).Order("sort_order ASC, id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) UpsertCategories(siteID uint, items []domain.Category) ([]domain.Category, error) {
	if len(items) == 0 {
		return []domain.Category{}, nil
	}
	existing, err := s.ListCategoriesBySite(siteID)
	if err != nil {
		return nil, err
	}
	byExternal := make(map[string]*domain.Category, len(existing))
	for i := range existing {
		byExternal[existing[i].ExternalID] = &existing[i]
	}
	result := make([]domain.Category, 0, len(items))
	for _, item := range items {
		item.SiteID = siteID
		if current, ok := byExternal[item.ExternalID]; ok {
			current.Name = item.Name
			current.SortOrder = item.SortOrder
			if err := s.db.Save(current).Error; err != nil {
				return nil, err
			}
			result = append(result, *current)
			continue
		}
		created := item
		if err := s.db.Create(&created).Error; err != nil {
			return nil, err
		}
		byExternal[created.ExternalID] = &created
		result = append(result, created)
	}
	return result, nil
}

func (s *Store) CreateGoods(goods *domain.Goods) error {
	return s.db.Create(goods).Error
}

func (s *Store) UpdateGoods(goods *domain.Goods) error {
	return s.db.Save(goods).Error
}

func (s *Store) GetGoods(id uint) (*domain.Goods, error) {
	var goods domain.Goods
	if err := s.db.First(&goods, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &goods, nil
}

func (s *Store) GetGoodsBySiteExternal(siteID uint, externalID string) (*domain.Goods, error) {
	var goods domain.Goods
	if err := s.db.Where("site_id = ? AND external_goods_id = ?", siteID, externalID).First(&goods).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &goods, nil
}

func (s *Store) ListGoodsBySite(siteID uint) ([]domain.Goods, error) {
	var items []domain.Goods
	if err := s.db.Where("site_id = ?", siteID).Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) ListGoods(filter contract.GoodsFilter) ([]domain.Goods, int64, error) {
	query := s.db.Model(&domain.Goods{})
	if filter.SiteID > 0 {
		query = query.Where("site_id = ?", filter.SiteID)
	}
	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if keyword := strings.TrimSpace(filter.Search); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("name LIKE ? OR external_goods_id LIKE ?", like, like)
	}
	if state := strings.TrimSpace(filter.StockState); state != "" {
		query = query.Where("stock_state = ?", state)
	}
	if filter.TitleChanged != nil {
		if *filter.TitleChanged {
			query = query.Where("title_changed_at IS NOT NULL")
		} else {
			query = query.Where("title_changed_at IS NULL")
		}
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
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
	var items []domain.Goods
	if err := query.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *Store) MarkGoodsOffShelf(ids []uint, now time.Time, reason string) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.Model(&domain.Goods{}).Where("id IN ?", ids).Updates(map[string]interface{}{
		"stock":          0,
		"stock_state":    domain.StockStateOffShelf,
		"last_error":     reason,
		"last_synced_at": now,
		"updated_at":     now,
	}).Error
}

func (s *Store) CreateBindings(items []domain.Binding, replaceSKUIDs []uint) (int, error) {
	if len(items) == 0 {
		return 0, nil
	}
	created := 0
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if len(replaceSKUIDs) > 0 {
			if err := tx.Where("local_sku_id IN ?", replaceSKUIDs).Delete(&domain.Binding{}).Error; err != nil {
				return err
			}
		}
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&items)
		if result.Error != nil {
			return result.Error
		}
		created = int(result.RowsAffected)
		return nil
	})
	return created, err
}

func (s *Store) GetBinding(id uint) (*domain.Binding, error) {
	var binding domain.Binding
	if err := s.db.First(&binding, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &binding, nil
}

func (s *Store) ListBindings() ([]domain.Binding, error) {
	var items []domain.Binding
	if err := s.db.Order("local_product_id ASC, local_sku_id ASC, id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) ListBindingsBySKUs(skuIDs []uint) ([]domain.Binding, error) {
	if len(skuIDs) == 0 {
		return []domain.Binding{}, nil
	}
	var items []domain.Binding
	if err := s.db.Where("local_sku_id IN ?", skuIDs).Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) ListBindingsBySite(siteID uint) ([]domain.Binding, error) {
	var items []domain.Binding
	if err := s.db.Where("source_site_id = ?", siteID).Order("id ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) UpdateBinding(binding *domain.Binding) error {
	return s.db.Save(binding).Error
}

func (s *Store) DeleteBinding(id uint) error {
	return s.db.Delete(&domain.Binding{}, id).Error
}

func defaultSettings() *domain.ImportSettings {
	return &domain.ImportSettings{
		ID:                  1,
		DefaultInactive:     true,
		PriceMultiplier:     decimal.RequireFromString("1.15"),
		PriceRounding:       domain.RoundingRoundTenth,
		DefaultBindOnCreate: true,
		AutoSyncEnabled:     true,
		SyncIntervalMinutes: 30,
	}
}

func (s *Store) GetImportSettings() (*domain.ImportSettings, error) {
	var settings domain.ImportSettings
	err := s.db.First(&settings, 1).Error
	if err == nil {
		return &settings, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	created := defaultSettings()
	if err := s.db.Create(created).Error; err != nil {
		return nil, err
	}
	return created, nil
}

func (s *Store) SaveImportSettings(settings *domain.ImportSettings) error {
	settings.ID = 1
	return s.db.Save(settings).Error
}
