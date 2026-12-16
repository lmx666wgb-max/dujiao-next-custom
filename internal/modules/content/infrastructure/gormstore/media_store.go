package gormstore

import (
	"context"
	"errors"
	"github.com/dujiao-next/internal/persistence/gormutil"
	"strings"

	"github.com/dujiao-next/internal/modules/content/contract"
	"github.com/dujiao-next/internal/modules/content/domain"
	"gorm.io/gorm"
)

// MediaStore 使用 GORM 持久化素材元数据。
type MediaStore struct {
	db *gorm.DB
}

var _ contract.MediaStore = (*MediaStore)(nil)

// NewMediaStore 创建素材元数据持久化适配器。
func NewMediaStore(db *gorm.DB) *MediaStore {
	return &MediaStore{db: db}
}

func (s *MediaStore) List(ctx context.Context, query contract.MediaQuery) ([]domain.Media, int64, error) {
	items := make([]domain.Media, 0)
	db := withContext(s.db, ctx)
	statement := db.Model(&domain.Media{}).Where("deleted_at IS NULL")
	if query.Scene != "" {
		statement = statement.Where("scene = ?", query.Scene)
	}
	if search := strings.TrimSpace(query.Search); search != "" {
		like := "%" + search + "%"
		condition, argCount := gormutil.BuildLocalizedLikeCondition(db, []string{"name", "filename"}, nil)
		statement = statement.Where(condition, gormutil.RepeatLikeArgs(like, argCount)...)
	}

	var total int64
	if err := statement.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	statement = gormutil.ApplyPagination(statement, query.Page, query.PageSize)
	if err := statement.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *MediaStore) GetByID(ctx context.Context, id uint) (*domain.Media, error) {
	var media domain.Media
	if err := withContext(s.db, ctx).Where("deleted_at IS NULL").First(&media, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &media, nil
}

func (s *MediaStore) GetByPath(ctx context.Context, path string) (*domain.Media, error) {
	var media domain.Media
	if err := withContext(s.db, ctx).Where("path = ? AND deleted_at IS NULL", path).First(&media).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &media, nil
}

func (s *MediaStore) Create(ctx context.Context, media *domain.Media) error {
	return withContext(s.db, ctx).Create(media).Error
}

func (s *MediaStore) Update(ctx context.Context, media *domain.Media) error {
	return withContext(s.db, ctx).Save(media).Error
}

func (s *MediaStore) Delete(ctx context.Context, id uint) error {
	return withContext(s.db, ctx).Model(&domain.Media{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", s.db.NowFunc()).Error
}

// FindByContentHash 按内容 SHA-256 查找仍在素材库中的图片。
func (s *MediaStore) FindByContentHash(ctx context.Context, hash string) (*domain.Media, error) {
	if strings.TrimSpace(hash) == "" {
		return nil, nil
	}
	var media domain.Media
	if err := withContext(s.db, ctx).Where("content_hash = ? AND deleted_at IS NULL", hash).Order("id ASC").First(&media).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &media, nil
}

// ListAllPaths 返回所有素材路径，包含已经移出素材库（软删除）的记录：
// 仅移出素材库会保留磁盘文件，孤儿清理必须把它们继续视为“有主”。
func (s *MediaStore) ListAllPaths(ctx context.Context) ([]string, error) {
	var paths []string
	if err := s.db.WithContext(ctx).Unscoped().Model(&domain.Media{}).Where("path <> ''").Pluck("path", &paths).Error; err != nil {
		return nil, err
	}
	return paths, nil
}

// FindReferences 按路径字符串在商品、Banner、文章、分类、支付渠道、分销站点和站点设置中检查引用。
// 图片路径较小概率出现在自由文本中，这里采用保守的包含匹配（宁可多提示，也不直接删掉在用的图）。
func (s *MediaStore) FindReferences(ctx context.Context, path string) (contract.MediaUsageSummary, error) {
	summary := contract.MediaUsageSummary{Items: make([]contract.MediaUsageItem, 0)}
	path = strings.TrimSpace(path)
	if path == "" {
		return summary, nil
	}
	like := "%" + path + "%"
	db := s.db.WithContext(ctx)

	type refRule struct {
		key      string
		table    string
		where    string
		args     []interface{}
		withSoft bool
	}
	rules := []refRule{
		{key: "product", table: "products", where: "images LIKE ?", args: []interface{}{like}, withSoft: true},
		{key: "banner", table: "banners", where: "(image LIKE ? OR mobile_image LIKE ?)", args: []interface{}{like, like}, withSoft: true},
		{key: "post", table: "posts", where: "(thumbnail LIKE ? OR content_json LIKE ?)", args: []interface{}{like, like}, withSoft: true},
		{key: "category", table: "categories", where: "icon LIKE ?", args: []interface{}{like}, withSoft: true},
		{key: "payment_channel", table: "payment_channels", where: "icon LIKE ?", args: []interface{}{like}, withSoft: true},
		{
			key:   "reseller_site",
			table: "reseller_site_configs",
			where: "(logo LIKE ? OR favicon LIKE ? OR announcement_json LIKE ? OR support_json LIKE ? OR footer_links_json LIKE ? OR nav_config_json LIKE ? OR theme_json LIKE ?)",
			args:  []interface{}{like, like, like, like, like, like, like},
			withSoft: true,
		},
	}
	for _, rule := range rules {
		if !db.Migrator().HasTable(rule.table) {
			continue
		}
		query := db.Table(rule.table).Where(rule.where, rule.args...)
		if rule.withSoft && db.Migrator().HasColumn(rule.table, "deleted_at") {
			query = query.Where("deleted_at IS NULL")
		}
		var count int64
		if err := query.Count(&count).Error; err != nil {
			return summary, err
		}
		if count > 0 {
			summary.Items = append(summary.Items, contract.MediaUsageItem{Type: rule.key, Count: int(count)})
			summary.Total += int(count)
		}
	}
	// 站点设置品牌图标保存在 settings.site_config.brand.site_icon / site_logo。
	if db.Migrator().HasTable("settings") && db.Migrator().HasColumn("settings", "value_json") {
		var count int64
		if err := db.Table("settings").Where("key = ? AND value_json LIKE ?", "site_config", like).Count(&count).Error; err != nil {
			return summary, err
		}
		if count > 0 {
			summary.Items = append(summary.Items, contract.MediaUsageItem{Type: "site_config", Count: int(count)})
			summary.Total += int(count)
		}
	}
	return summary, nil
}
