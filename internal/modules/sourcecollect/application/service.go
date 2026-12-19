package application

import (
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/dujiao-next/internal/crypto"
	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/shopspring/decimal"
)

// Options 是货源采集应用的装配依赖。
type Options struct {
	Repo      contract.Repository
	Catalog   contract.CatalogPort
	Client    contract.SourceClient
	AppSecret string
	Now       func() time.Time
}

// Service 编排货源站点、采集设置、绑定与库存同步。
type Service struct {
	repo       contract.Repository
	catalog    contract.CatalogPort
	client     contract.SourceClient
	encryptKey []byte
	now        func() time.Time
}

func NewService(options Options) *Service {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		repo:       options.Repo,
		catalog:    options.Catalog,
		client:     options.Client,
		encryptKey: crypto.DeriveKey(options.AppSecret),
		now:        now,
	}
}

// SiteInput 是创建或更新站点的输入。
type SiteInput struct {
	Name              string `json:"name"`
	BaseURL           string `json:"base_url"`
	APIToken          string `json:"api_token"`
	GoodsLinkTemplate string `json:"goods_link_template"`
	IsActive          *bool  `json:"is_active"`
}

// SiteTestInput 是连接测试输入；编辑旧站点时可省略 Token。
type SiteTestInput struct {
	ID       uint   `json:"id"`
	BaseURL  string `json:"base_url"`
	APIToken string `json:"api_token"`
}

// SiteView 是后台站点列表展示结构。
type SiteView struct {
	domain.Site
	HasToken   bool `json:"has_token"`
	GoodsCount int  `json:"goods_count"`
}

// SiteTestResult 是连接测试结果。
type SiteTestResult struct {
	OK       bool   `json:"ok"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Message  string `json:"message"`
}

// SyncResult 是一次站点同步的统计。
type SyncResult struct {
	SiteID         uint `json:"site_id"`
	GoodsCount     int  `json:"goods_count"`
	CategoryCount  int  `json:"category_count"`
	BindingsSynced int  `json:"bindings_synced"`
	SKUsUpdated    int  `json:"skus_updated"`
}

// GoodsItem 是货源选品列表项。
type GoodsItem struct {
	ID              uint            `json:"id"`
	SiteID          uint            `json:"site_id"`
	SiteName        string          `json:"site_name"`
	ExternalGoodsID string          `json:"external_goods_id"`
	Name            string          `json:"name"`
	PreviousName    string          `json:"previous_name,omitempty"`
	TitleChanged    bool            `json:"title_changed"`
	PriceAmount     decimal.Decimal `json:"price_amount"`
	Stock           int             `json:"stock"`
	BuyLimit        int             `json:"buy_limit"`
	WholesalePrices interface{}     `json:"wholesale_prices"`
	StockState      string          `json:"stock_state"`
	CategoryID      *uint           `json:"category_id"`
	CategoryName    string          `json:"category_name"`
	SourceURL       string          `json:"source_url"`
	LastSeenAt      *time.Time      `json:"last_seen_at"`
	LastSyncedAt    *time.Time      `json:"last_synced_at"`
	LastError       string          `json:"last_error"`
	BoundCount      int             `json:"bound_count"`
}

// GoodsDetail 是货源详情与带入新建商品的预填数据。
type GoodsDetail struct {
	GoodsItem
	Description         string          `json:"description"`
	DescriptionHTML     string          `json:"description_html"`
	SuggestedPrice      decimal.Decimal `json:"suggested_price"`
	SuggestedStock      int             `json:"suggested_stock"`
	DefaultInactive     bool            `json:"default_inactive"`
	DefaultBindOnCreate bool            `json:"default_bind_on_create"`
}

// CategoryView 是货源分类及商品数量。
type CategoryView struct {
	ID         uint   `json:"id"`
	SiteID     uint   `json:"site_id"`
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
	GoodsCount int64  `json:"goods_count"`
}

// SettingsInput 是采集默认设置更新输入。
type SettingsInput struct {
	DefaultInactive     bool            `json:"default_inactive"`
	PriceMultiplier     decimal.Decimal `json:"price_multiplier"`
	PriceRounding       string          `json:"price_rounding"`
	DefaultBindOnCreate bool            `json:"default_bind_on_create"`
	AutoSyncEnabled     bool            `json:"auto_sync_enabled"`
	SyncIntervalMinutes int             `json:"sync_interval_minutes"`
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", contract.ErrInvalid
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.User != nil {
		return "", contract.ErrInvalid
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/"), nil
}

func normalizeLinkTemplate(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if strings.Contains(trimmed, "://") {
		return trimmed
	}
	if !strings.HasPrefix(trimmed, "/") {
		trimmed = "/" + trimmed
	}
	if len(trimmed) > 200 {
		trimmed = trimmed[:200]
	}
	return trimmed
}

func normalizeGoodsPath(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if parsed, err := url.Parse(trimmed); err == nil && parsed.Path != "" {
		return parsed.Path
	}
	if !strings.HasPrefix(trimmed, "/") {
		return "/" + trimmed
	}
	return trimmed
}

func (s *Service) deriveUpstreamURL(site *domain.Site, goods *domain.Goods) string {
	if site == nil || goods == nil {
		return ""
	}
	build := func(path string) string {
		if path == "" {
			return ""
		}
		if parsed, err := url.Parse(path); err == nil && parsed.IsAbs() {
			if parsed.Scheme == "http" || parsed.Scheme == "https" {
				return parsed.String()
			}
			return ""
		}
		base, err := url.Parse(strings.TrimRight(site.BaseURL, "/"))
		if err != nil {
			return ""
		}
		ref, err := url.Parse(path)
		if err != nil {
			return ""
		}
		return base.ResolveReference(ref).String()
	}
	if template := strings.TrimSpace(site.GoodsLinkTemplate); template != "" {
		if strings.Contains(template, "://") {
			replaced := strings.ReplaceAll(template, "{id}", url.PathEscape(goods.ExternalGoodsID))
			if parsed, err := url.Parse(replaced); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") {
				return parsed.String()
			}
		} else {
			if built := build(strings.ReplaceAll(template, "{id}", url.PathEscape(goods.ExternalGoodsID))); built != "" {
				return built
			}
		}
	}
	if goods.SourcePath != "" {
		if built := build(goods.SourcePath); built != "" {
			return built
		}
	}
	if parsed, err := url.Parse(goods.SourceURL); err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") {
		return parsed.String()
	}
	if goods.ExternalGoodsID != "" {
		return build("/buy/" + url.PathEscape(goods.ExternalGoodsID))
	}
	return ""
}

func (s *Service) decryptSiteToken(site *domain.Site) (string, error) {
	if site == nil {
		return "", contract.ErrNotFound
	}
	if strings.TrimSpace(site.APIToken) == "" {
		return "", contract.ErrUpstreamAuth
	}
	token, err := crypto.Decrypt(s.encryptKey, site.APIToken)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *Service) encryptSiteToken(token string) (string, error) {
	return crypto.Encrypt(s.encryptKey, strings.TrimSpace(token))
}

func (s *Service) toSiteView(site domain.Site) SiteView {
	goods, _ := s.repo.ListGoodsBySite(site.ID)
	return SiteView{
		Site:       site,
		HasToken:   strings.TrimSpace(site.APIToken) != "",
		GoodsCount: len(goods),
	}
}

func stateFromStock(stock int) string {
	if stock > 0 {
		return domain.StockStateAvailable
	}
	return domain.StockStateOutOfStock
}

// isNotFound 返回是否为未找到错误。
func isNotFound(err error) bool {
	return errors.Is(err, contract.ErrNotFound)
}
