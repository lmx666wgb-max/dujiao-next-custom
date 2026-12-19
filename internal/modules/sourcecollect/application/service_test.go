package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/shopspring/decimal"
)

type fakeRepo struct {
	sites       []domain.Site
	categories  []domain.Category
	goods       []domain.Goods
	bindings    []domain.Binding
	settings    *domain.ImportSettings
	nextID      uint
	createCalls int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{nextID: 1, settings: defaultImportSettings()}
}

func (r *fakeRepo) next() uint {
	id := r.nextID
	r.nextID++
	return id
}

func (r *fakeRepo) CreateSite(site *domain.Site) error {
	site.ID = r.next()
	r.sites = append(r.sites, *site)
	return nil
}
func (r *fakeRepo) UpdateSite(site *domain.Site) error {
	for i := range r.sites {
		if r.sites[i].ID == site.ID {
			r.sites[i] = *site
			return nil
		}
	}
	return contract.ErrNotFound
}
func (r *fakeRepo) GetSite(id uint) (*domain.Site, error) {
	for i := range r.sites {
		if r.sites[i].ID == id {
			copy := r.sites[i]
			return &copy, nil
		}
	}
	return nil, nil
}
func (r *fakeRepo) ListSites() ([]domain.Site, error) {
	return append([]domain.Site{}, r.sites...), nil
}

func (r *fakeRepo) ListCategoriesBySite(siteID uint) ([]domain.Category, error) {
	out := []domain.Category{}
	for _, c := range r.categories {
		if c.SiteID == siteID {
			out = append(out, c)
		}
	}
	return out, nil
}
func (r *fakeRepo) UpsertCategories(siteID uint, items []domain.Category) ([]domain.Category, error) {
	for _, item := range items {
		found := false
		for i := range r.categories {
			if r.categories[i].SiteID == siteID && r.categories[i].ExternalID == item.ExternalID {
				r.categories[i].Name = item.Name
				r.categories[i].SortOrder = item.SortOrder
				found = true
			}
		}
		if !found {
			item.ID = r.next()
			item.SiteID = siteID
			r.categories = append(r.categories, item)
		}
	}
	return r.ListCategoriesBySite(siteID)
}
func (r *fakeRepo) CreateGoods(goods *domain.Goods) error {
	goods.ID = r.next()
	r.goods = append(r.goods, *goods)
	r.createCalls++
	return nil
}
func (r *fakeRepo) UpdateGoods(goods *domain.Goods) error {
	for i := range r.goods {
		if r.goods[i].ID == goods.ID {
			r.goods[i] = *goods
			return nil
		}
	}
	return contract.ErrNotFound
}
func (r *fakeRepo) GetGoods(id uint) (*domain.Goods, error) {
	for i := range r.goods {
		if r.goods[i].ID == id {
			copy := r.goods[i]
			return &copy, nil
		}
	}
	return nil, nil
}
func (r *fakeRepo) GetGoodsBySiteExternal(siteID uint, externalID string) (*domain.Goods, error) {
	for i := range r.goods {
		if r.goods[i].SiteID == siteID && r.goods[i].ExternalGoodsID == externalID {
			copy := r.goods[i]
			return &copy, nil
		}
	}
	return nil, nil
}
func (r *fakeRepo) ListGoodsBySite(siteID uint) ([]domain.Goods, error) {
	out := []domain.Goods{}
	for _, g := range r.goods {
		if g.SiteID == siteID {
			out = append(out, g)
		}
	}
	return out, nil
}
func (r *fakeRepo) ListGoods(filter contract.GoodsFilter) ([]domain.Goods, int64, error) {
	out := []domain.Goods{}
	for _, g := range r.goods {
		if filter.SiteID != 0 && g.SiteID != filter.SiteID {
			continue
		}
		if filter.CategoryID != 0 && (g.CategoryID == nil || *g.CategoryID != filter.CategoryID) {
			continue
		}
		if filter.Search != "" && !strings.Contains(strings.ToLower(g.Name), strings.ToLower(filter.Search)) {
			continue
		}
		if filter.StockState != "" && g.StockState != filter.StockState {
			continue
		}
		out = append(out, g)
	}
	total := int64(len(out))
	page, size := filter.Page, filter.PageSize
	if page < 1 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	start := (page - 1) * size
	if start >= len(out) {
		return []domain.Goods{}, total, nil
	}
	end := start + size
	if end > len(out) {
		end = len(out)
	}
	return out[start:end], total, nil
}
func (r *fakeRepo) MarkGoodsOffShelf(ids []uint, now time.Time, reason string) error {
	for _, id := range ids {
		for i := range r.goods {
			if r.goods[i].ID == id {
				r.goods[i].Stock = 0
				r.goods[i].StockState = domain.StockStateOffShelf
				r.goods[i].LastError = reason
				r.goods[i].LastSyncedAt = &now
			}
		}
	}
	return nil
}
func (r *fakeRepo) CreateBindings(items []domain.Binding, replaceSKUIDs []uint) (int, error) {
	for _, skuID := range replaceSKUIDs {
		kept := r.bindings[:0]
		for _, b := range r.bindings {
			if b.LocalSKUID != skuID {
				kept = append(kept, b)
			}
		}
		r.bindings = kept
	}
	created := 0
	for _, item := range items {
		dup := false
		for _, b := range r.bindings {
			if b.LocalSKUID == item.LocalSKUID && b.SourceSiteID == item.SourceSiteID && b.ExternalGoodsID == item.ExternalGoodsID {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		item.ID = r.next()
		r.bindings = append(r.bindings, item)
		created++
	}
	return created, nil
}
func (r *fakeRepo) GetBinding(id uint) (*domain.Binding, error) {
	for i := range r.bindings {
		if r.bindings[i].ID == id {
			copy := r.bindings[i]
			return &copy, nil
		}
	}
	return nil, nil
}
func (r *fakeRepo) ListBindings() ([]domain.Binding, error) {
	return append([]domain.Binding{}, r.bindings...), nil
}
func (r *fakeRepo) ListBindingsBySKUs(skuIDs []uint) ([]domain.Binding, error) {
	set := map[uint]bool{}
	for _, id := range skuIDs {
		set[id] = true
	}
	out := []domain.Binding{}
	for _, b := range r.bindings {
		if set[b.LocalSKUID] {
			out = append(out, b)
		}
	}
	return out, nil
}
func (r *fakeRepo) ListBindingsBySite(siteID uint) ([]domain.Binding, error) {
	out := []domain.Binding{}
	for _, b := range r.bindings {
		if b.SourceSiteID == siteID {
			out = append(out, b)
		}
	}
	return out, nil
}
func (r *fakeRepo) UpdateBinding(binding *domain.Binding) error {
	for i := range r.bindings {
		if r.bindings[i].ID == binding.ID {
			r.bindings[i] = *binding
			return nil
		}
	}
	return contract.ErrNotFound
}
func (r *fakeRepo) DeleteBinding(id uint) error {
	for i := range r.bindings {
		if r.bindings[i].ID == id {
			r.bindings = append(r.bindings[:i], r.bindings[i+1:]...)
			return nil
		}
	}
	return contract.ErrNotFound
}
func (r *fakeRepo) GetImportSettings() (*domain.ImportSettings, error) {
	copy := *r.settings
	return &copy, nil
}
func (r *fakeRepo) SaveImportSettings(settings *domain.ImportSettings) error {
	copy := *settings
	r.settings = &copy
	return nil
}

type fakeClient struct {
	goods        []contract.RemoteGoods
	goodsErr     error
	accountErr   error
	home         *contract.HomepageSnapshot
	description  string
	titleByQuery map[string]string
	accountCalls int
	listCalls    int
}

func (c *fakeClient) Account(ctx context.Context, baseURL, token string) (*contract.AccountInfo, error) {
	c.accountCalls++
	if c.accountErr != nil {
		return nil, c.accountErr
	}
	return &contract.AccountInfo{Username: "tester", Email: "tester@example.com"}, nil
}
func (c *fakeClient) ListGoods(ctx context.Context, baseURL, token string) ([]contract.RemoteGoods, error) {
	c.listCalls++
	if c.goodsErr != nil {
		return nil, c.goodsErr
	}
	return c.goods, nil
}
func (c *fakeClient) GetGoods(ctx context.Context, baseURL, token, externalID string) (*contract.RemoteGoods, error) {
	for i := range c.goods {
		if c.goods[i].ID == externalID {
			copy := c.goods[i]
			return &copy, nil
		}
	}
	return nil, contract.ErrUpstreamNotFound
}
func (c *fakeClient) FetchHomepage(ctx context.Context, baseURL string) (*contract.HomepageSnapshot, error) {
	return c.home, nil
}
func (c *fakeClient) FetchGoodsDescription(ctx context.Context, baseURL, sourcePath string) (string, error) {
	return c.description, nil
}

type fakeCatalog struct {
	products     map[uint]*contract.LocalProduct
	stockUpdates []stockUpdate
	titleUpdates []titleUpdate
}

type stockUpdate struct {
	skuID uint
	stock int
}

type titleUpdate struct {
	productID uint
	locale    string
	title     string
}

func newFakeCatalog() *fakeCatalog {
	return &fakeCatalog{products: map[uint]*contract.LocalProduct{}}
}

func (c *fakeCatalog) addProduct(id uint, fulfillment string, skus ...contract.LocalSKU) {
	product := &contract.LocalProduct{
		ID:              id,
		TitleJSON:       map[string]interface{}{"zh-CN": "本地商品"},
		FulfillmentType: fulfillment,
		SKUs:            skus,
	}
	for i := range product.SKUs {
		product.SKUs[i].ProductID = id
	}
	c.products[id] = product
}
func (c *fakeCatalog) ListManualProducts() ([]contract.LocalProduct, error) {
	out := []contract.LocalProduct{}
	for _, p := range c.products {
		if p.FulfillmentType == "manual" {
			out = append(out, *p)
		}
	}
	return out, nil
}
func (c *fakeCatalog) GetProduct(productID uint) (*contract.LocalProduct, error) {
	p, ok := c.products[productID]
	if !ok {
		return nil, nil
	}
	copy := *p
	copy.SKUs = append([]contract.LocalSKU{}, p.SKUs...)
	return &copy, nil
}
func (c *fakeCatalog) GetSKU(skuID uint) (*contract.LocalSKU, *contract.LocalProduct, error) {
	for _, p := range c.products {
		for i := range p.SKUs {
			if p.SKUs[i].ID == skuID {
				skuCopy := p.SKUs[i]
				productCopy := *p
				productCopy.SKUs = append([]contract.LocalSKU{}, p.SKUs...)
				return &skuCopy, &productCopy, nil
			}
		}
	}
	return nil, nil, nil
}
func (c *fakeCatalog) UpdateSKULocalStock(skuID uint, stock int) (int, error) {
	c.stockUpdates = append(c.stockUpdates, stockUpdate{skuID: skuID, stock: stock})
	for _, p := range c.products {
		for i := range p.SKUs {
			if p.SKUs[i].ID == skuID {
				p.SKUs[i].ManualStockTotal = stock
				return stock, nil
			}
		}
	}
	return 0, contract.ErrNotFound
}
func (c *fakeCatalog) UpdateProductTitleLocale(productID uint, locale, title string) error {
	p, ok := c.products[productID]
	if !ok {
		return contract.ErrNotFound
	}
	if p.TitleJSON == nil {
		p.TitleJSON = map[string]interface{}{}
	}
	p.TitleJSON[locale] = title
	c.titleUpdates = append(c.titleUpdates, titleUpdate{productID: productID, locale: locale, title: title})
	return nil
}

func newTestService(repo *fakeRepo, client *fakeClient, catalog *fakeCatalog) *Service {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	return NewService(Options{
		Repo:      repo,
		Catalog:   catalog,
		Client:    client,
		AppSecret: "test-secret-key",
		Now:       func() time.Time { return now },
	})
}

func seedSite(t *testing.T, svc *Service, repo *fakeRepo) *SiteView {
	t.Helper()
	site, err := svc.CreateSite(SiteInput{Name: "站点 A", BaseURL: "https://source.example.com/", APIToken: "secret-token", GoodsLinkTemplate: "/buy/{id}"})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if !site.HasToken {
		t.Fatalf("expected has_token true")
	}
	if site.Site.APIToken == "" || site.Site.APIToken == "secret-token" {
		t.Fatalf("view should carry encrypted token only internally")
	}
	if repo.sites[0].APIToken == "secret-token" || repo.sites[0].APIToken == "" {
		t.Fatalf("token should be encrypted at rest, got %q", repo.sites[0].APIToken)
	}
	return site
}

func TestCreateSiteEncryptsTokenAndRejectsInvalidInput(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	svc := newTestService(repo, client, catalog)
	seedSite(t, svc, repo)
	if _, err := svc.CreateSite(SiteInput{Name: "x", BaseURL: "ftp://bad", APIToken: "t"}); !errors.Is(err, contract.ErrInvalid) {
		t.Fatalf("expected invalid base url, got %v", err)
	}
	if _, err := svc.CreateSite(SiteInput{Name: "x", BaseURL: "https://ok.example.com", APIToken: "  "}); !errors.Is(err, contract.ErrInvalid) {
		t.Fatalf("expected missing token invalid, got %v", err)
	}
	// 编辑站点 Token 留空保持原值
	encrypted := repo.sites[0].APIToken
	updated, err := svc.UpdateSite(repo.sites[0].ID, SiteInput{Name: "站点 A2", BaseURL: "https://source.example.com"})
	if err != nil {
		t.Fatalf("update site: %v", err)
	}
	if repo.sites[0].APIToken != encrypted {
		t.Fatalf("empty token update should keep stored token")
	}
	if updated.Name != "站点 A2" || !updated.HasToken {
		t.Fatalf("unexpected updated site: %+v", updated)
	}
}

func TestSyncSiteInventoryAggregationAndTitleChange(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	svc := newTestService(repo, client, catalog)
	site := seedSite(t, svc, repo)
	client.home = &contract.HomepageSnapshot{
		Categories:     []contract.HomeCategory{{ExternalID: "group-1", Name: "电子产品", SortOrder: 1}},
		GoodCategories: map[string]string{"101": "group-1", "102": "group-1", "103": "group-1"},
		GoodPaths:      map[string]string{"101": "/buy/101"},
	}
	client.goods = []contract.RemoteGoods{
		{ID: "101", Name: "上游商品A", Price: decimal.RequireFromString("2.99"), Stock: 5},
		{ID: "102", Name: "上游商品B", Price: decimal.RequireFromString("3.50"), Stock: 0},
		{ID: "103", Name: "上游商品C", Price: decimal.RequireFromString("4.00"), Stock: 8},
	}
	res, err := svc.SyncSite(context.Background(), site.ID)
	if err != nil {
		t.Fatalf("sync site: %v", err)
	}
	if res.GoodsCount != 3 || res.CategoryCount != 1 {
		t.Fatalf("unexpected sync result: %+v", res)
	}
	goodsA, _ := repo.GetGoodsBySiteExternal(site.ID, "101")
	goodsB, _ := repo.GetGoodsBySiteExternal(site.ID, "102")
	goodsC, _ := repo.GetGoodsBySiteExternal(site.ID, "103")
	if goodsA.CategoryID == nil || goodsA.SourceURL != "https://source.example.com/buy/101" {
		t.Fatalf("category or source url not mapped: %+v", goodsA)
	}

	// SKU1：有货 + 缺货 -> 有货则 -1
	// SKU2：全部缺货 -> 0
	// SKU3：有货 + 异常 -> 保留上次库存
	// SKU4：绑定暂停 -> 不动
	catalog.addProduct(1, "manual",
		contract.LocalSKU{ID: 11, ManualStockTotal: 3, IsActive: true},
		contract.LocalSKU{ID: 12, ManualStockTotal: 3, IsActive: true},
		contract.LocalSKU{ID: 13, ManualStockTotal: 7, IsActive: true},
		contract.LocalSKU{ID: 14, ManualStockTotal: 9, IsActive: true},
	)
	_, err = svc.CreateBinding(CreateBindingInput{LocalSKUID: 11, SourceGoodsID: goodsA.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 11, SourceGoodsID: goodsB.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 12, SourceGoodsID: goodsB.ID}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 13, SourceGoodsID: goodsA.ID}); err != nil {
		t.Fatal(err)
	}
	bindingErrGoods, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 13, SourceGoodsID: goodsC.ID})
	if err != nil {
		t.Fatal(err)
	}
	pausedBinding, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 14, SourceGoodsID: goodsA.ID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SetBindingEnabled(pausedBinding.ID, false); err != nil {
		t.Fatal(err)
	}
	// 模拟 SKU3 第二条绑定处于异常状态：本轮同步把 C 标记为缺货会改变结果，因此先将 C 从上游移除制造错误场景单独验证。
	if err := repo.UpdateBinding(&domain.Binding{ID: bindingErrGoods.ID, LocalProductID: 1, LocalSKUID: 13, SourceSiteID: site.ID, SourceGoodsID: goodsC.ID, ExternalGoodsID: "103", Enabled: true, LastSourceState: domain.StockStateError}); err != nil {
		t.Fatalf("seed binding error state: %v", err)
	}
	for i := range catalog.products[1].SKUs {
		catalog.products[1].SKUs[i].ManualStockTotal = 3
	}
	catalog.stockUpdates = nil
	// 上游 C 移除，B 缺货，A 改名且有货
	client.goods = []contract.RemoteGoods{
		{ID: "101", Name: "上游商品A-新", Price: decimal.RequireFromString("2.99"), Stock: 5},
		{ID: "102", Name: "上游商品B", Price: decimal.RequireFromString("3.50"), Stock: 0},
	}
	res, err = svc.SyncSite(context.Background(), site.ID)
	if err != nil {
		t.Fatalf("second sync: %v", err)
	}
	_ = res
	updates := map[uint]int{}
	for _, item := range catalog.stockUpdates {
		updates[item.skuID] = item.stock
	}
	if updates[11] != -1 {
		t.Fatalf("sku 11 should be -1 (has available), got %+v", updates)
	}
	if updates[12] != 0 {
		t.Fatalf("sku 12 should be 0 (all out of stock), got %+v", updates)
	}
	if _, touched := updates[14]; touched {
		t.Fatalf("paused-only sku 14 should not be changed, got %+v", updates)
	}
	if catalog.products[1].SKUs[3].ManualStockTotal != 3 {
		t.Fatalf("paused sku 14 value should remain 3, got %d", catalog.products[1].SKUs[3].ManualStockTotal)
	}
	// SKU13 仍有可售 A，应为 -1；若全部异常才保留。此处验证聚合优先有货
	if updates[13] != -1 {
		t.Fatalf("sku 13 has available source so should be -1, got %+v", updates)
	}
	// 商品 A 改名应记录 previous_name / title_changed，但不自动改本地标题
	latestA, _ := repo.GetGoods(goodsA.ID)
	if latestA.Name != "上游商品A-新" || latestA.PreviousName != "上游商品A" || latestA.TitleChangedAt == nil {
		t.Fatalf("rename metadata not recorded: %+v", latestA)
	}
	if len(catalog.titleUpdates) != 0 {
		t.Fatalf("sync must not auto update local title, got %+v", catalog.titleUpdates)
	}
	if _, err := svc.ApplyUpstreamTitle(bindingErrGoods.ID, "zh-TW"); err != nil {
		t.Fatalf("apply title: %v", err)
	}
	if len(catalog.titleUpdates) != 1 || catalog.titleUpdates[0].locale != "zh-TW" || catalog.titleUpdates[0].title != "上游商品C" {
		t.Fatalf("apply title should only update target locale with current upstream name: %+v", catalog.titleUpdates)
	}
}

func TestSyncSiteAbnormalCountAndFailurePreserveStock(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	svc := newTestService(repo, client, catalog)
	site := seedSite(t, svc, repo)
	catalog.addProduct(2, "manual", contract.LocalSKU{ID: 21, ManualStockTotal: 6, IsActive: true})

	// 首次建立 6 个商品快照
	for i := 0; i < 6; i++ {
		client.goods = append(client.goods, contract.RemoteGoods{
			ID: string(rune('a' + i)), Name: "商品", Price: decimal.NewFromInt(2), Stock: 4,
		})
	}
	if _, err := svc.SyncSite(context.Background(), site.ID); err != nil {
		t.Fatalf("initial sync: %v", err)
	}
	goodsList, _ := repo.ListGoodsBySite(site.ID)
	if _, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 21, SourceGoodsID: goodsList[0].ID}); err != nil {
		t.Fatal(err)
	}
	if catalog.products[2].SKUs[0].ManualStockTotal != -1 {
		t.Fatalf("available binding should set -1")
	}

	// 数量骤减到 1 个（< 一半）应放弃本轮，库存与商品状态不变
	client.goods = client.goods[:1]
	if _, err := svc.SyncSite(context.Background(), site.ID); !errors.Is(err, contract.ErrTooFewGoods) {
		t.Fatalf("expected ErrTooFewGoods, got %v", err)
	}
	if catalog.products[2].SKUs[0].ManualStockTotal != -1 {
		t.Fatalf("aborted sync must not change stock")
	}
	beforeState := goodsList[0].StockState
	afterGoods, _ := repo.GetGoods(goodsList[0].ID)
	if afterGoods.StockState != beforeState {
		t.Fatalf("aborted sync must not mutate goods state")
	}

	// 列表请求失败：绑定标记 error，库存保留 -1
	client.goodsErr = contract.ErrUpstreamFailed
	if _, err := svc.SyncSite(context.Background(), site.ID); !errors.Is(err, contract.ErrUpstreamFailed) {
		t.Fatalf("expected upstream failed, got %v", err)
	}
	if catalog.products[2].SKUs[0].ManualStockTotal != -1 {
		t.Fatalf("failed sync must preserve stock, got %d", catalog.products[2].SKUs[0].ManualStockTotal)
	}
	bindings, _ := repo.ListBindingsBySite(site.ID)
	if bindings[0].LastSourceState != domain.StockStateError || bindings[0].LastError == "" {
		t.Fatalf("failed sync should mark binding error: %+v", bindings[0])
	}
}

func TestBatchBindReplaceAndWrongFulfillment(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	svc := newTestService(repo, client, catalog)
	site := seedSite(t, svc, repo)
	client.goods = []contract.RemoteGoods{
		{ID: "1", Name: "上游1", Price: decimal.RequireFromString("1.00"), Stock: 2},
		{ID: "2", Name: "上游2", Price: decimal.RequireFromString("2.00"), Stock: 0},
	}
	if _, err := svc.SyncSite(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	goodsList, _ := repo.ListGoodsBySite(site.ID)
	catalog.addProduct(3, "manual", contract.LocalSKU{ID: 31, ManualStockTotal: 5, IsActive: true}, contract.LocalSKU{ID: 32, ManualStockTotal: 5, IsActive: true})
	catalog.addProduct(4, "auto", contract.LocalSKU{ID: 41, ManualStockTotal: 5, IsActive: true})

	if _, err := svc.BatchBind(BatchBindInput{LocalSKUIDs: []uint{31, 32}, SourceGoodsIDs: []uint{goodsList[0].ID, goodsList[1].ID}, Mode: "append"}); err != nil {
		t.Fatalf("append batch bind: %v", err)
	}
	if len(repo.bindings) != 4 {
		t.Fatalf("expected 4 bindings, got %d", len(repo.bindings))
	}
	// 全部有货+缺货混合，SKU 应为 -1
	if catalog.products[3].SKUs[0].ManualStockTotal != -1 || catalog.products[3].SKUs[1].ManualStockTotal != -1 {
		t.Fatalf("mixed available+out should be -1")
	}
	// replace 模式替换 SKU31 全部绑定为仅缺货商品
	if _, err := svc.BatchBind(BatchBindInput{LocalSKUIDs: []uint{31}, SourceGoodsIDs: []uint{goodsList[1].ID}, Mode: "replace"}); err != nil {
		t.Fatalf("replace batch bind: %v", err)
	}
	if catalog.products[3].SKUs[0].ManualStockTotal != 0 {
		t.Fatalf("replace with out-of-stock should set 0, got %d", catalog.products[3].SKUs[0].ManualStockTotal)
	}
	if _, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 41, SourceGoodsID: goodsList[0].ID}); !errors.Is(err, contract.ErrNotManualProduct) {
		t.Fatalf("expected ErrNotManualProduct, got %v", err)
	}
	// 非人工商品不应进入绑定列表
	list, err := svc.ListBindingProducts(BindFilter{Page: 1, PageSize: 20})
	if err != nil {
		t.Fatal(err)
	}
	if list.Total != 1 || list.Items[0].ProductID != 3 {
		t.Fatalf("binding products should only include manual products: %+v", list)
	}
	if _, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 31, SourceGoodsID: goodsList[1].ID}); !errors.Is(err, contract.ErrAlreadyBound) {
		t.Fatalf("expected ErrAlreadyBound, got %v", err)
	}
}

func TestUpstreamLinksAndOrderUtilities(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	svc := newTestService(repo, client, catalog)
	site := seedSite(t, svc, repo)
	client.goods = []contract.RemoteGoods{{ID: "609", Name: "会员", Price: decimal.RequireFromString("2.99"), Stock: 3}}
	if _, err := svc.SyncSite(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	goods, _ := repo.GetGoodsBySiteExternal(site.ID, "609")
	catalog.addProduct(5, "manual", contract.LocalSKU{ID: 51, ManualStockTotal: 1, IsActive: true})
	binding, err := svc.CreateBinding(CreateBindingInput{LocalSKUID: 51, SourceGoodsID: goods.ID})
	if err != nil {
		t.Fatal(err)
	}
	links, err := svc.ListUpstreamLinksBySKUs([]uint{51, 51, 999})
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 || len(links[0].Links) != 1 {
		t.Fatalf("unexpected links: %+v", links)
	}
	if links[0].Links[0].URL != "https://source.example.com/buy/609" || !links[0].Links[0].PriceAmount.Equal(decimal.RequireFromString("2.99")) {
		t.Fatalf("unexpected upstream link: %+v", links[0].Links[0])
	}
	if len(links[1].Links) != 0 {
		t.Fatalf("unbound sku should return empty links")
	}
	// 详情刷新：API 刷新 + 描述抓取
	client.description = "说明：提供 2~3 天会员账号 😊\n售出不退\n\n第二段"
	detail, err := svc.GetGoodsDetail(context.Background(), goods.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail.Description, "😊") || detail.SuggestedPrice.String() != "3.4" {
		t.Fatalf("detail description or suggested price unexpected: price=%s desc=%q", detail.SuggestedPrice, detail.Description)
	}
	if !strings.Contains(detail.DescriptionHTML, "<br>") || !strings.Contains(detail.DescriptionHTML, "😊") {
		t.Fatalf("description html should preserve newlines and emoji: %q", detail.DescriptionHTML)
	}
	_ = binding
}

func TestSettingsValidationAndReset(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	svc := newTestService(repo, client, catalog)
	saved, err := svc.UpdateImportSettings(SettingsInput{
		DefaultInactive:     false,
		PriceMultiplier:     decimal.RequireFromString("1.25234"),
		PriceRounding:       domain.RoundingCeilInt,
		DefaultBindOnCreate: false,
		AutoSyncEnabled:     true,
		SyncIntervalMinutes: 15,
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.PriceMultiplier.String() != "1.2523" || saved.PriceRounding != domain.RoundingCeilInt || saved.SyncIntervalMinutes != 15 {
		t.Fatalf("unexpected saved settings: %+v", saved)
	}
	if _, err := svc.UpdateImportSettings(SettingsInput{PriceMultiplier: decimal.Zero, PriceRounding: domain.RoundingNone, SyncIntervalMinutes: 10}); !errors.Is(err, contract.ErrInvalid) {
		t.Fatalf("zero multiplier should be invalid")
	}
	if _, err := svc.UpdateImportSettings(SettingsInput{PriceMultiplier: decimal.NewFromInt(1), PriceRounding: "bad", SyncIntervalMinutes: 10}); !errors.Is(err, contract.ErrInvalid) {
		t.Fatalf("bad rounding should be invalid")
	}
	if _, err := svc.UpdateImportSettings(SettingsInput{PriceMultiplier: decimal.NewFromInt(1), PriceRounding: domain.RoundingNone, SyncIntervalMinutes: 0}); !errors.Is(err, contract.ErrInvalid) {
		t.Fatalf("zero interval should be invalid")
	}
	reset, err := svc.ResetImportSettings()
	if err != nil {
		t.Fatal(err)
	}
	if reset.PriceMultiplier.String() != "1.15" || !reset.DefaultInactive || !reset.DefaultBindOnCreate || reset.SyncIntervalMinutes != 30 {
		t.Fatalf("unexpected reset settings: %+v", reset)
	}
}

func TestSyncDueSitesHonorsIntervalAndActiveFlag(t *testing.T) {
	repo, client, catalog := newFakeRepo(), &fakeClient{}, newFakeCatalog()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	svc := NewService(Options{Repo: repo, Catalog: catalog, Client: client, AppSecret: "s", Now: func() time.Time { return now }})
	site := seedSite(t, svc, repo)
	client.goods = []contract.RemoteGoods{{ID: "1", Name: "g", Price: decimal.NewFromInt(1), Stock: 1}}
	if err := svc.SyncDueSites(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.listCalls != 1 {
		t.Fatalf("expected first due sync, calls=%d", client.listCalls)
	}
	// 同周期内不再同步
	if err := svc.SyncDueSites(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.listCalls != 1 {
		t.Fatalf("sync should be throttled by interval, calls=%d", client.listCalls)
	}
	now = now.Add(31 * time.Minute)
	if err := svc.SyncDueSites(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.listCalls != 2 {
		t.Fatalf("expected sync after interval, calls=%d", client.listCalls)
	}
	// 关闭站点不参与定时同步
	now = now.Add(60 * time.Minute)
	off := false
	if _, err := svc.UpdateSite(site.ID, SiteInput{Name: site.Name, BaseURL: site.BaseURL, IsActive: &off}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SyncDueSites(context.Background()); err != nil {
		t.Fatal(err)
	}
	if client.listCalls != 2 {
		t.Fatalf("inactive site must not sync, calls=%d", client.listCalls)
	}
}

func TestSiteViewJSONHidesToken(t *testing.T) {
	view := SiteView{Site: domain.Site{ID: 1, Name: "A", APIToken: "encrypted"}, HasToken: true, GoodsCount: 2}
	raw, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "encrypted") || strings.Contains(string(raw), "api_token") {
		t.Fatalf("site json must not contain token: %s", raw)
	}
}
