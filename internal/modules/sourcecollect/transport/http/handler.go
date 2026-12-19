package http

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/dujiao-next/internal/modules/sourcecollect/application"
	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
)

// Handler 处理后台货源采集接口。
type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	if service == nil {
		panic("sourcecollect http handler: service is nil")
	}
	return &Handler{service: service}
}

func respondError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, contract.ErrNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.source_not_found", nil)
	case errors.Is(err, contract.ErrInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.source_invalid", nil)
	case errors.Is(err, contract.ErrAlreadyBound):
		ginutil.RespondError(c, response.CodeBadRequest, "error.source_already_bound", nil)
	case errors.Is(err, contract.ErrNotManualProduct):
		ginutil.RespondError(c, response.CodeBadRequest, "error.source_not_manual", nil)
	case errors.Is(err, contract.ErrTooFewGoods):
		ginutil.RespondError(c, response.CodeBadRequest, "error.source_sync_abnormal", nil)
	case errors.Is(err, contract.ErrUpstreamAuth):
		ginutil.RespondError(c, response.CodeBadRequest, "error.source_upstream_auth", nil)
	case errors.Is(err, contract.ErrUpstreamNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.source_upstream_not_found", nil)
	case errors.Is(err, contract.ErrUpstreamRateLimit):
		ginutil.RespondError(c, response.CodeTooManyRequests, "error.source_upstream_rate_limit", err)
	case errors.Is(err, contract.ErrUpstreamFailed):
		ginutil.RespondError(c, response.CodeBadRequest, "error.source_upstream_failed", err)
	default:
		ginutil.RespondError(c, response.CodeInternal, "error.source_internal", err)
	}
}

func parseQueryUint(c *gin.Context, key string) (uint, error) {
	return ginutil.ParseQueryUint(c.Query(key), false)
}

// ListSites 获取货源站点列表。
func (h *Handler) ListSites(c *gin.Context) {
	items, err := h.service.ListSites()
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, items)
}

// CreateSite 新增货源站点。
func (h *Handler) CreateSite(c *gin.Context) {
	var input application.SiteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	site, err := h.service.CreateSite(input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, site)
}

// UpdateSite 更新货源站点。
func (h *Handler) UpdateSite(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	var input application.SiteInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	site, err := h.service.UpdateSite(id, input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, site)
}

// TestSiteDraft 测试尚未保存的站点配置。
func (h *Handler) TestSiteDraft(c *gin.Context) {
	var input application.SiteTestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.TestSiteDraft(c.Request.Context(), input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// TestSite 测试已保存站点连接。
func (h *Handler) TestSite(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.TestSite(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// SyncSite 立即同步站点商品与绑定库存。
func (h *Handler) SyncSite(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.SyncSite(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// ListCategories 获取货源分类与商品数量。
func (h *Handler) ListCategories(c *gin.Context) {
	siteID, err := parseQueryUint(c, "site_id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	result, err := h.service.ListCategories(siteID)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// ListGoods 获取货源选品列表。
func (h *Handler) ListGoods(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	siteID, err := parseQueryUint(c, "site_id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	categoryID, err := parseQueryUint(c, "category_id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	titleChanged, err := ginutil.ParseQueryBoolPtr(c, "title_changed")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	items, total, err := h.service.ListGoods(contract.GoodsFilter{
		SiteID:       siteID,
		CategoryID:   categoryID,
		Search:       strings.TrimSpace(c.Query("search")),
		StockState:   strings.TrimSpace(c.Query("stock_state")),
		TitleChanged: titleChanged,
		Page:         page,
		PageSize:     pageSize,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	response.SuccessWithPage(c, items, response.BuildPagination(page, pageSize, total))
}

// GetGoods 获取货源详情与带入新建商品的预填字段。
func (h *Handler) GetGoods(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	refresh, _ := ginutil.ParseQueryBool(c, "refresh")
	result, err := h.service.GetGoodsDetail(c.Request.Context(), id, refresh)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// GetImportSettings 获取采集默认设置。
func (h *Handler) GetImportSettings(c *gin.Context) {
	result, err := h.service.GetImportSettings()
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// UpdateImportSettings 保存采集默认设置。
func (h *Handler) UpdateImportSettings(c *gin.Context) {
	var input application.SettingsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.UpdateImportSettings(input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// ResetImportSettings 恢复默认采集设置。
func (h *Handler) ResetImportSettings(c *gin.Context) {
	result, err := h.service.ResetImportSettings()
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// ListBindingProducts 获取绑定管理列表。
func (h *Handler) ListBindingProducts(c *gin.Context) {
	page, pageSize := ginutil.ParsePagination(c)
	siteID, err := parseQueryUint(c, "site_id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	titleChanged, _ := ginutil.ParseQueryBool(c, "title_changed")
	result, err := h.service.ListBindingProducts(application.BindFilter{
		Search:       strings.TrimSpace(c.Query("search")),
		SiteID:       siteID,
		Status:       strings.TrimSpace(c.Query("status")),
		TitleChanged: titleChanged,
		Page:         page,
		PageSize:     pageSize,
	})
	if err != nil {
		respondError(c, err)
		return
	}
	response.SuccessWithPage(c, result.Items, response.BuildPagination(page, pageSize, int64(result.Total)))
}

// GetProductBindingView 获取单个本地商品的货源绑定概览。
func (h *Handler) GetProductBindingView(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.GetProductBindingView(id)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

// CreateBinding 新增单条绑定。
func (h *Handler) CreateBinding(c *gin.Context) {
	var input application.CreateBindingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	binding, err := h.service.CreateBinding(input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, binding)
}

// BatchBind 批量绑定上游商品。
func (h *Handler) BatchBind(c *gin.Context) {
	var input application.BatchBindInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.BatchBind(input)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

type enabledInput struct {
	Enabled bool `json:"enabled"`
}

// SetBindingEnabled 暂停或启用单条绑定。
func (h *Handler) SetBindingEnabled(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	var input enabledInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	binding, err := h.service.SetBindingEnabled(id, input.Enabled)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, binding)
}

// SetSKUBindingsEnabled 暂停或启用某个 SKU 的全部绑定。
func (h *Handler) SetSKUBindingsEnabled(c *gin.Context) {
	skuID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	var input enabledInput
	if err := c.ShouldBindJSON(&input); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if err := h.service.SetSKUBindingsEnabled(skuID, input.Enabled); err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, gin.H{"updated": true})
}

// DeleteBinding 解绑单条绑定。
func (h *Handler) DeleteBinding(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if err := h.service.DeleteBinding(id); err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// SyncBinding 立即同步单条绑定。
func (h *Handler) SyncBinding(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	binding, err := h.service.SyncBinding(c.Request.Context(), id)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, binding)
}

// SyncSKU 立即同步某个 SKU 的全部绑定。
func (h *Handler) SyncSKU(c *gin.Context) {
	skuID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if err := h.service.SyncSKUBindings(c.Request.Context(), skuID); err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, gin.H{"synced": true})
}

// SyncProduct 立即同步某个本地商品的全部绑定。
func (h *Handler) SyncProduct(c *gin.Context) {
	productID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.SyncProductBindings(c.Request.Context(), productID)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, result)
}

type applyTitleInput struct {
	Locale string `json:"locale"`
}

// ApplyUpstreamTitle 采用上游名称更新本地当前语言标题。
func (h *Handler) ApplyUpstreamTitle(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	var input applyTitleInput
	_ = c.ShouldBindJSON(&input)
	title, err := h.service.ApplyUpstreamTitle(id, input.Locale)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, gin.H{"title": title})
}

// ListUpstreamLinks 按 SKU 返回订单页面所需的上游链接与价格。
func (h *Handler) ListUpstreamLinks(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("sku_ids"))
	skuIDs := make([]uint, 0)
	if raw != "" {
		for _, part := range strings.Split(raw, ",") {
			parsed, err := strconv.ParseUint(strings.TrimSpace(part), 10, 64)
			if err != nil || parsed == 0 {
				continue
			}
			skuIDs = append(skuIDs, uint(parsed))
		}
	}
	items, err := h.service.ListUpstreamLinksBySKUs(skuIDs)
	if err != nil {
		respondError(c, err)
		return
	}
	response.Success(c, items)
}
