package domain

import (
	"time"

	"github.com/dujiao-next/internal/shared/money"
	"github.com/shopspring/decimal"
)

// 货源快照与绑定状态。
const (
	StockStateAvailable  = "available"
	StockStateOutOfStock = "out_of_stock"
	StockStateOffShelf   = "off_shelf"
	StockStateError      = "error"

	RoundingNone       = "none"
	RoundingRoundTenth = "round_tenth"
	RoundingCeilInt    = "ceil_int"
)

// Site 是后台自行配置的货源站点，不对外暴露。
type Site struct {
	ID                uint       `gorm:"primarykey" json:"id"`
	Name              string     `gorm:"type:varchar(100);not null" json:"name"`
	BaseURL           string     `gorm:"type:varchar(500);not null" json:"base_url"`
	APIToken          string     `gorm:"type:text;not null" json:"-"`
	GoodsLinkTemplate string     `gorm:"type:varchar(200)" json:"goods_link_template"`
	IsActive          bool       `gorm:"not null;default:true" json:"is_active"`
	LastCheckAt       *time.Time `json:"last_check_at"`
	LastCheckOK       bool       `gorm:"not null;default:false" json:"last_check_ok"`
	LastCheckError    string     `gorm:"type:varchar(500)" json:"last_check_error"`
	LastGoodsCount    int        `gorm:"not null;default:0" json:"last_goods_count"`
	LastSyncedAt      *time.Time `json:"last_synced_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (Site) TableName() string { return "source_sites" }

// Category 是货源站点首页分类快照。
type Category struct {
	ID         uint      `gorm:"primarykey" json:"id"`
	SiteID     uint      `gorm:"not null;uniqueIndex:idx_source_category_site_external" json:"site_id"`
	ExternalID string    `gorm:"type:varchar(120);not null;uniqueIndex:idx_source_category_site_external" json:"external_id"`
	Name       string    `gorm:"type:varchar(200);not null" json:"name"`
	SortOrder  int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Category) TableName() string { return "source_categories" }

// Goods 是上游商品本地快照，名称与价格仅用于后台展示和带入。
type Goods struct {
	ID              uint         `gorm:"primarykey" json:"id"`
	SiteID          uint         `gorm:"not null;uniqueIndex:idx_source_goods_site_external;index" json:"site_id"`
	ExternalGoodsID string       `gorm:"type:varchar(100);not null;uniqueIndex:idx_source_goods_site_external" json:"external_goods_id"`
	Name            string       `gorm:"type:varchar(500);not null" json:"name"`
	PreviousName    string       `gorm:"type:varchar(500)" json:"previous_name"`
	TitleChangedAt  *time.Time   `json:"title_changed_at"`
	PriceAmount     money.Amount `gorm:"type:decimal(20,2);not null;default:0" json:"price_amount"`
	Stock           int          `gorm:"not null;default:0" json:"stock"`
	BuyLimit        int          `gorm:"not null;default:0" json:"buy_limit"`
	WholesaleJSON   string       `gorm:"type:text" json:"wholesale_prices"`
	StockState      string       `gorm:"type:varchar(20);not null;default:'out_of_stock';index" json:"stock_state"`
	Description     string       `gorm:"type:text" json:"description"`
	CategoryID      *uint        `gorm:"index" json:"category_id"`
	CategorySort    int          `gorm:"not null;default:0" json:"category_sort"`
	SourcePath      string       `gorm:"type:varchar(500)" json:"source_path"`
	SourceURL       string       `gorm:"type:varchar(1000)" json:"source_url"`
	LastError       string       `gorm:"type:varchar(500)" json:"last_error"`
	LastSeenAt      *time.Time   `json:"last_seen_at"`
	LastDetailAt    *time.Time   `json:"last_detail_at"`
	LastSyncedAt    *time.Time   `json:"last_synced_at"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

func (Goods) TableName() string { return "source_goods" }

// Binding 表示本地某个 SKU 与上游某个商品的绑定关系。
type Binding struct {
	ID              uint       `gorm:"primarykey" json:"id"`
	LocalProductID  uint       `gorm:"not null;index" json:"local_product_id"`
	LocalSKUID      uint       `gorm:"column:local_sku_id;not null;index;uniqueIndex:idx_source_binding_sku_goods" json:"local_sku_id"`
	SourceSiteID    uint       `gorm:"not null;index;uniqueIndex:idx_source_binding_sku_goods" json:"source_site_id"`
	SourceGoodsID   uint       `gorm:"not null;index" json:"source_goods_id"`
	ExternalGoodsID string     `gorm:"type:varchar(100);not null;uniqueIndex:idx_source_binding_sku_goods" json:"external_goods_id"`
	Enabled         bool       `gorm:"not null;default:true" json:"enabled"`
	LastSourceState string     `gorm:"type:varchar(20)" json:"last_source_state"`
	LastSourceStock int        `gorm:"not null;default:0" json:"last_source_stock"`
	LastCheckedAt   *time.Time `json:"last_checked_at"`
	LastError       string     `gorm:"type:varchar(500)" json:"last_error"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (Binding) TableName() string { return "source_bindings" }

// ImportSettings 是全局唯一的采集默认设置（ID 固定为 1）。
type ImportSettings struct {
	ID                  uint            `gorm:"primarykey" json:"id"`
	DefaultInactive     bool            `gorm:"not null;default:true" json:"default_inactive"`
	PriceMultiplier     decimal.Decimal `gorm:"type:decimal(10,4);not null;default:1.15" json:"price_multiplier"`
	PriceRounding       string          `gorm:"type:varchar(20);not null;default:'round_tenth'" json:"price_rounding"`
	DefaultBindOnCreate bool            `gorm:"not null;default:true" json:"default_bind_on_create"`
	AutoSyncEnabled     bool            `gorm:"not null;default:true" json:"auto_sync_enabled"`
	SyncIntervalMinutes int             `gorm:"not null;default:30" json:"sync_interval_minutes"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

func (ImportSettings) TableName() string { return "source_import_settings" }
