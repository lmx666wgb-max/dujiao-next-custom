package fulfillmenthttp

import (
	"errors"
	"strconv"
	"strings"

	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/gin-gonic/gin"
)

var (
	ErrFulfillmentExists   = errors.New("fulfillment exists")
	ErrFulfillmentNotFound = errors.New("fulfillment not found")
	ErrFulfillmentInvalid  = errors.New("fulfillment invalid")
	ErrOrderStatusInvalid  = errors.New("order status invalid")
	ErrOrderNotFound       = errors.New("order not found")
	ErrTemplateInvalid     = errors.New("delivery template invalid")
	ErrTemplateNotFound    = errors.New("delivery template not found")
)

// CreateManualInput 创建人工发货输入。
type CreateManualInput struct {
	OrderID      uint
	AdminID      uint
	Payload      string
	CardsText    string
	TemplateID   *uint
	DeliveryData jsonmap.JSON
	ChangeNote   string
}

// UpdateManualInput 修改人工发货输入。
type UpdateManualInput struct {
	OrderID      uint
	AdminID      uint
	Payload      string
	CardsText    string
	TemplateID   *uint
	DeliveryData jsonmap.JSON
	ChangeNote   string
}

// TemplateListInput 模板列表输入。
type TemplateListInput struct {
	Page     int
	PageSize int
	Search   string
	Enabled  *bool
}

// TemplateInput 模板创建/更新输入。
type TemplateInput struct {
	ID            uint
	Name          string
	ScopeType     string
	ScopeIDs      []uint
	DeliveryTypes []string
	Content       string
	IsDefault     bool
	Enabled       bool
	AdminID       uint
}

// TemplatePreviewInput 模板预览输入。
type TemplatePreviewInput struct {
	TemplateID   uint
	Content      string
	OrderID      uint
	CardsText    string
	DeliveryData jsonmap.JSON
	Payload      string
}

// TemplatePreviewResult 模板预览结果。
type TemplatePreviewResult struct {
	Content   string                              `json:"content"`
	Warnings  []string                            `json:"warnings"`
	Template  *fulfillmentdomain.DeliveryTemplate `json:"template"`
	Variables map[string]string                   `json:"variables"`
}

// ManualCreator 创建人工发货端口。
type ManualCreator interface {
	CreateManual(input CreateManualInput) (*fulfillmentdomain.Fulfillment, error)
}

// ManualService 管理端发货与模板服务端口。
type ManualService interface {
	ManualCreator
	UpdateManual(input UpdateManualInput) (*fulfillmentdomain.Fulfillment, error)
	ListRevisions(orderID uint) ([]fulfillmentdomain.FulfillmentRevision, error)
	ListTemplates(input TemplateListInput) ([]fulfillmentdomain.DeliveryTemplate, int64, error)
	GetTemplate(id uint) (*fulfillmentdomain.DeliveryTemplate, error)
	CreateTemplate(input TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error)
	UpdateTemplate(input TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error)
	DeleteTemplate(id uint) error
	PreviewTemplate(input TemplatePreviewInput) (*TemplatePreviewResult, error)
}

// AdminOrderReader 管理端订单读取端口（下载发货用）。
type AdminOrderReader interface {
	GetOrderForAdmin(orderID uint) (*orderdomain.Order, error)
}

// AdminHandler 处理后台发货相关 HTTP 请求。
type AdminHandler struct {
	service ManualService
	orders  AdminOrderReader
}

func NewAdminHandler(service ManualService, orders AdminOrderReader) *AdminHandler {
	if service == nil {
		panic("fulfillment admin handler: service is nil")
	}
	if orders == nil {
		panic("fulfillment admin handler: orders is nil")
	}
	return &AdminHandler{service: service, orders: orders}
}

// AdminCreateFulfillmentRequest 管理端录入发货请求。
type AdminCreateFulfillmentRequest struct {
	OrderID      uint         `json:"order_id" binding:"required"`
	Payload      string       `json:"payload"`
	CardsText    string       `json:"cards_text"`
	TemplateID   *uint        `json:"template_id"`
	DeliveryData jsonmap.JSON `json:"delivery_data"`
	ChangeNote   string       `json:"change_note"`
}

// AdminUpdateFulfillmentRequest 管理端修改发货请求。
type AdminUpdateFulfillmentRequest struct {
	Payload      string       `json:"payload"`
	CardsText    string       `json:"cards_text"`
	TemplateID   *uint        `json:"template_id"`
	DeliveryData jsonmap.JSON `json:"delivery_data"`
	ChangeNote   string       `json:"change_note"`
}

// AdminTemplateRequest 模板创建/更新请求。
type AdminTemplateRequest struct {
	Name          string   `json:"name"`
	ScopeType     string   `json:"scope_type"`
	ScopeIDs      []uint   `json:"scope_ids"`
	DeliveryTypes []string `json:"delivery_types"`
	Content       string   `json:"content"`
	IsDefault     bool     `json:"is_default"`
	Enabled       *bool    `json:"enabled"`
}

// AdminTemplatePreviewRequest 模板预览请求。
type AdminTemplatePreviewRequest struct {
	TemplateID   uint         `json:"template_id"`
	Content      string       `json:"content"`
	OrderID      uint         `json:"order_id" binding:"required"`
	CardsText    string       `json:"cards_text"`
	DeliveryData jsonmap.JSON `json:"delivery_data"`
	Payload      string       `json:"payload"`
}

// AdminTemplateResponse 模板列表响应，带未知变量提示。
type AdminTemplateResponse struct {
	fulfillmentdomain.DeliveryTemplate
	UnknownVariables []string `json:"unknown_variables"`
}

func (h *AdminHandler) AdminCreateFulfillment(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	var req AdminCreateFulfillmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	fulfillment, err := h.service.CreateManual(CreateManualInput{
		OrderID:      req.OrderID,
		AdminID:      adminID,
		Payload:      req.Payload,
		CardsText:    req.CardsText,
		TemplateID:   req.TemplateID,
		DeliveryData: req.DeliveryData,
		ChangeNote:   req.ChangeNote,
	})
	if err != nil {
		h.respondFulfillmentError(c, err, "error.fulfillment_create_failed")
		return
	}
	response.Success(c, fulfillment)
}

func (h *AdminHandler) AdminUpdateFulfillment(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}
	var req AdminUpdateFulfillmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	fulfillment, err := h.service.UpdateManual(UpdateManualInput{
		OrderID:      orderID,
		AdminID:      adminID,
		Payload:      req.Payload,
		CardsText:    req.CardsText,
		TemplateID:   req.TemplateID,
		DeliveryData: req.DeliveryData,
		ChangeNote:   req.ChangeNote,
	})
	if err != nil {
		h.respondFulfillmentError(c, err, "error.fulfillment_update_failed")
		return
	}
	response.Success(c, fulfillment)
}

func (h *AdminHandler) AdminListFulfillmentRevisions(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}
	rows, err := h.service.ListRevisions(orderID)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.fulfillment_fetch_failed", err)
		return
	}
	response.Success(c, gin.H{"items": rows})
}

func (h *AdminHandler) AdminListDeliveryTemplates(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	var enabled *bool
	if raw := strings.TrimSpace(c.Query("enabled")); raw != "" {
		value := raw == "true" || raw == "1"
		enabled = &value
	}
	rows, total, err := h.service.ListTemplates(TemplateListInput{
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
		Enabled:  enabled,
	})
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.delivery_template_fetch_failed", err)
		return
	}
	items := make([]AdminTemplateResponse, 0, len(rows))
	for i := range rows {
		items = append(items, h.toTemplateResponse(rows[i]))
	}
	response.Success(c, gin.H{"items": items, "total": total, "page": page, "page_size": pageSize})
}

func (h *AdminHandler) AdminGetDeliveryTemplate(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.delivery_template_invalid", nil)
		return
	}
	template, err := h.service.GetTemplate(id)
	if err != nil {
		h.respondTemplateError(c, err, "error.delivery_template_fetch_failed")
		return
	}
	response.Success(c, h.toTemplateResponse(*template))
}

func (h *AdminHandler) AdminCreateDeliveryTemplate(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	var req AdminTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	template, err := h.service.CreateTemplate(TemplateInput{
		Name:          req.Name,
		ScopeType:     req.ScopeType,
		ScopeIDs:      req.ScopeIDs,
		DeliveryTypes: req.DeliveryTypes,
		Content:       req.Content,
		IsDefault:     req.IsDefault,
		Enabled:       enabled,
		AdminID:       adminID,
	})
	if err != nil {
		h.respondTemplateError(c, err, "error.delivery_template_create_failed")
		return
	}
	response.Success(c, h.toTemplateResponse(*template))
}

func (h *AdminHandler) AdminUpdateDeliveryTemplate(c *gin.Context) {
	adminID, ok := ginutil.GetAdminID(c)
	if !ok {
		return
	}
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.delivery_template_invalid", nil)
		return
	}
	var req AdminTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	template, err := h.service.UpdateTemplate(TemplateInput{
		ID:            id,
		Name:          req.Name,
		ScopeType:     req.ScopeType,
		ScopeIDs:      req.ScopeIDs,
		DeliveryTypes: req.DeliveryTypes,
		Content:       req.Content,
		IsDefault:     req.IsDefault,
		Enabled:       enabled,
		AdminID:       adminID,
	})
	if err != nil {
		h.respondTemplateError(c, err, "error.delivery_template_update_failed")
		return
	}
	response.Success(c, h.toTemplateResponse(*template))
}

func (h *AdminHandler) AdminDeleteDeliveryTemplate(c *gin.Context) {
	id, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.delivery_template_invalid", nil)
		return
	}
	if err := h.service.DeleteTemplate(id); err != nil {
		h.respondTemplateError(c, err, "error.delivery_template_delete_failed")
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

func (h *AdminHandler) AdminPreviewDeliveryTemplate(c *gin.Context) {
	var req AdminTemplatePreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	result, err := h.service.PreviewTemplate(TemplatePreviewInput{
		TemplateID:   req.TemplateID,
		Content:      req.Content,
		OrderID:      req.OrderID,
		CardsText:    req.CardsText,
		DeliveryData: req.DeliveryData,
		Payload:      req.Payload,
	})
	if err != nil {
		h.respondTemplateError(c, err, "error.delivery_template_render_failed")
		return
	}
	response.Success(c, result)
}

func (h *AdminHandler) AdminDownloadFulfillment(c *gin.Context) {
	orderID, err := ginutil.ParseParamUint(c, "id")
	if err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}
	order, err := h.orders.GetOrderForAdmin(orderID)
	if err != nil || order == nil {
		ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
		return
	}
	payload := collectAdminFulfillmentPayload(order)
	if payload == "" {
		ginutil.RespondError(c, response.CodeNotFound, "error.fulfillment_not_found", nil)
		return
	}
	filename := "fulfillment-" + order.OrderNo + ".txt"
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
	c.Data(200, "text/plain; charset=utf-8", []byte(payload))
}

func (h *AdminHandler) toTemplateResponse(template fulfillmentdomain.DeliveryTemplate) AdminTemplateResponse {
	extra := []string{}
	if provider, ok := h.service.(interface{ CustomTemplateVariableKeys() []string }); ok {
		extra = provider.CustomTemplateVariableKeys()
	}
	return AdminTemplateResponse{
		DeliveryTemplate: template,
		UnknownVariables: fulfillmentdomain.UnknownTemplateVariablesWithKnown(template.Content, extra),
	}
}

func (h *AdminHandler) respondFulfillmentError(c *gin.Context, err error, fallbackKey string) {
	switch {
	case errors.Is(err, ErrFulfillmentExists):
		ginutil.RespondError(c, response.CodeBadRequest, "error.fulfillment_exists", nil)
	case errors.Is(err, ErrFulfillmentNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.fulfillment_not_found", nil)
	case errors.Is(err, ErrFulfillmentInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.fulfillment_invalid", nil)
	case errors.Is(err, ErrOrderStatusInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_status_invalid", nil)
	case errors.Is(err, ErrOrderNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
	case errors.Is(err, ErrTemplateNotFound):
		ginutil.RespondError(c, response.CodeBadRequest, "error.delivery_template_not_found", nil)
	case errors.Is(err, ErrTemplateInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.delivery_template_invalid", nil)
	default:
		ginutil.RespondError(c, response.CodeInternal, fallbackKey, err)
	}
}

func (h *AdminHandler) respondTemplateError(c *gin.Context, err error, fallbackKey string) {
	switch {
	case errors.Is(err, ErrTemplateInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.delivery_template_invalid", nil)
	case errors.Is(err, ErrTemplateNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.delivery_template_not_found", nil)
	case errors.Is(err, ErrOrderNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
	default:
		ginutil.RespondError(c, response.CodeInternal, fallbackKey, err)
	}
}

func collectAdminFulfillmentPayload(order *orderdomain.Order) string {
	if order.Fulfillment != nil && order.Fulfillment.Payload != "" {
		return order.Fulfillment.Payload
	}
	var parts []string
	for _, child := range order.Children {
		if child.Fulfillment != nil && child.Fulfillment.Payload != "" {
			parts = append(parts, child.Fulfillment.Payload)
		}
	}
	return strings.Join(parts, "\n")
}
