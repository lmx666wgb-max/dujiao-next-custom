package contract

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/shopspring/decimal"
)

var (
	ErrNotFound          = errors.New("source collect: not found")
	ErrInvalid           = errors.New("source collect: invalid input")
	ErrAlreadyBound      = errors.New("source collect: already bound")
	ErrNotManualProduct  = errors.New("source collect: local product is not manual fulfillment")
	ErrTooFewGoods       = errors.New("source collect: goods count dropped abnormally")
	ErrUpstreamAuth      = errors.New("source collect: upstream authorization failed")
	ErrUpstreamNotFound  = errors.New("source collect: upstream goods not found")
	ErrUpstreamRateLimit = errors.New("source collect: upstream rate limited")
	ErrUpstreamFailed    = errors.New("source collect: upstream request failed")
)

// AccountInfo 是上游连接测试返回的基础账户信息。
type AccountInfo struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Balance  string `json:"balance"`
}

// RemoteGoods 是上游接口返回的商品结构。
type RemoteGoods struct {
	ID              string          `json:"id"`
	Name            string          `json:"name"`
	Price           decimal.Decimal `json:"price"`
	Stock           int             `json:"stock"`
	BuyLimit        int             `json:"buy_limit"`
	WholesalePrices json.RawMessage `json:"wholesale_prices"`
}

// HomeCategory 是从站点首页解析出的分类。
type HomeCategory struct {
	ExternalID string
	Name       string
	SortOrder  int
}

// HomepageSnapshot 是站点首页解析出的分类与商品归属。
type HomepageSnapshot struct {
	Categories     []HomeCategory
	GoodCategories map[string]string // external goods id -> category external id
	GoodPaths      map[string]string // external goods id -> /buy/xxx path
}

// SourceClient 负责访问管理员配置的上游站点。
type SourceClient interface {
	Account(ctx context.Context, baseURL, token string) (*AccountInfo, error)
	ListGoods(ctx context.Context, baseURL, token string) ([]RemoteGoods, error)
	GetGoods(ctx context.Context, baseURL, token, externalID string) (*RemoteGoods, error)
	FetchHomepage(ctx context.Context, baseURL string) (*HomepageSnapshot, error)
	FetchGoodsDescription(ctx context.Context, baseURL, sourcePath string) (string, error)
}

// GoodsFilter 是货源选品的查询条件。
type GoodsFilter struct {
	SiteID       uint
	CategoryID   uint
	Search       string
	StockState   string
	TitleChanged *bool
	Page         int
	PageSize     int
}

// LocalSKU 是目录模块对货源模块暴露的 SKU 快照。
type LocalSKU struct {
	ID               uint
	ProductID        uint
	SKUCode          string
	SpecValues       map[string]interface{}
	PriceAmount      decimal.Decimal
	ManualStockTotal int
	IsActive         bool
	SortOrder        int
}

// LocalProduct 是目录模块对货源模块暴露的手动发货商品快照。
type LocalProduct struct {
	ID               uint
	TitleJSON        map[string]interface{}
	CategoryName     string
	IsActive         bool
	FulfillmentType  string
	ManualStockTotal int
	UpdatedAt        time.Time
	SKUs             []LocalSKU
}

// CatalogPort 提供本地手动发货商品读取、标题更新与库存直写能力。
type CatalogPort interface {
	ListManualProducts() ([]LocalProduct, error)
	GetProduct(productID uint) (*LocalProduct, error)
	GetSKU(skuID uint) (*LocalSKU, *LocalProduct, error)
	UpdateSKULocalStock(skuID uint, stock int) (int, error)
	UpdateProductTitleLocale(productID uint, locale, title string) error
}

// Repository 是货源模块持久化端口。
type Repository interface {
	// 站点
	CreateSite(site *domain.Site) error
	UpdateSite(site *domain.Site) error
	GetSite(id uint) (*domain.Site, error)
	ListSites() ([]domain.Site, error)

	// 分类
	ListCategoriesBySite(siteID uint) ([]domain.Category, error)
	UpsertCategories(siteID uint, items []domain.Category) ([]domain.Category, error)

	// 商品快照
	CreateGoods(goods *domain.Goods) error
	UpdateGoods(goods *domain.Goods) error
	GetGoods(id uint) (*domain.Goods, error)
	GetGoodsBySiteExternal(siteID uint, externalID string) (*domain.Goods, error)
	ListGoodsBySite(siteID uint) ([]domain.Goods, error)
	ListGoods(filter GoodsFilter) ([]domain.Goods, int64, error)
	MarkGoodsOffShelf(ids []uint, now time.Time, reason string) error

	// 绑定
	CreateBindings(items []domain.Binding, replaceSKUIDs []uint) (int, error)
	GetBinding(id uint) (*domain.Binding, error)
	ListBindings() ([]domain.Binding, error)
	ListBindingsBySKUs(skuIDs []uint) ([]domain.Binding, error)
	ListBindingsBySite(siteID uint) ([]domain.Binding, error)
	UpdateBinding(binding *domain.Binding) error
	DeleteBinding(id uint) error

	// 采集默认设置
	GetImportSettings() (*domain.ImportSettings, error)
	SaveImportSettings(settings *domain.ImportSettings) error
}
