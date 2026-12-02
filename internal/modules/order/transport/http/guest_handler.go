package orderhttp

import (
	"errors"
	"strings"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/modules/order/guestquery"

	orderpresenter "github.com/dujiao-next/internal/modules/order/transport/presenter"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

// GuestOrderQuery 游客订单只读端口。
type GuestOrderQuery interface {
	ListOrdersByGuestForTenant(tenant reseller.TenantContext, email, password string, page, pageSize int) ([]orderdomain.Order, int64, error)
	GetOrderByGuestOrderNoForTenant(tenant reseller.TenantContext, orderNo, email, password string) (*orderdomain.Order, error)
	GetAnyOrderByGuestOrderNoForTenant(tenant reseller.TenantContext, orderNo, email, password string) (*orderdomain.Order, error)
}

// GuestHandler 处理前台游客订单只读 HTTP。
type GuestHandler struct {
	orders   GuestOrderQuery
	payments PaymentChannelPolicy
	refunds  RefundRecordDirectory
	gate     *guestquery.Gate
}

func NewGuestHandler(orders GuestOrderQuery, payments PaymentChannelPolicy, refunds RefundRecordDirectory, gate *guestquery.Gate) *GuestHandler {
	if orders == nil {
		panic("order guest handler: orders is nil")
	}
	return &GuestHandler{orders: orders, payments: payments, refunds: refunds, gate: gate}
}

// requireGuestQuery 校验游客查单总开关与入口密码 token。
func (h *GuestHandler) requireGuestQuery(c *gin.Context) bool {
	if h.gate == nil {
		return true
	}
	err := h.gate.Check(tenantFromRequest(c), c.GetHeader("X-Guest-Query-Token"))
	switch {
	case err == nil:
		return true
	case errors.Is(err, guestquery.ErrDisabled):
		ginutil.RespondError(c, response.CodeForbidden, "error.guest_query_disabled", nil)
	default:
		ginutil.RespondError(c, response.CodeForbidden, "error.guest_query_locked", nil)
	}
	return false
}

// UnlockGuestQuery 校验站点级查询密码并签发短期 token。
func (h *GuestHandler) UnlockGuestQuery(c *gin.Context) {
	var req struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if h.gate == nil {
		ginutil.RespondError(c, response.CodeForbidden, "error.guest_query_disabled", nil)
		return
	}
	token, expiresAt, err := h.gate.Unlock(tenantFromRequest(c), strings.TrimSpace(req.Password))
	switch {
	case err == nil:
		response.Success(c, gin.H{
			"token":      token,
			"expires_at": expiresAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
		})
	case errors.Is(err, guestquery.ErrPasswordInvalid):
		ginutil.RespondError(c, response.CodeForbidden, "error.guest_query_password_invalid", nil)
	default:
		ginutil.RespondError(c, response.CodeForbidden, "error.guest_query_disabled", nil)
	}
}

// ListGuestOrders 获取游客订单列表
func (h *GuestHandler) ListGuestOrders(c *gin.Context) {
	if !h.requireGuestQuery(c) {
		return
	}
	email, password, ok := ginutil.GetGuestCredentials(c)
	orderNo := strings.TrimSpace(c.Query("order_no"))
	if !ok || email == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.guest_email_required", nil)
		return
	}
	if password == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.guest_password_required", nil)
		return
	}

	if orderNo != "" {
		order, err := h.orders.GetOrderByGuestOrderNoForTenant(tenantFromRequest(c), orderNo, email, password)
		if err != nil {
			if errors.Is(err, ErrGuestOrderNotFound) {
				pagination := response.Pagination{
					Page:      1,
					PageSize:  1,
					Total:     0,
					TotalPage: 1,
				}
				response.SuccessWithPage(c, []orderdomain.Order{}, pagination)
				return
			}
			ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
			return
		}
		pagination := response.Pagination{
			Page:      1,
			PageSize:  1,
			Total:     1,
			TotalPage: 1,
		}
		response.SuccessWithPage(c, orderpresenter.NewOrderSummaryList([]orderdomain.Order{*order}), pagination)
		return
	}

	// 游客查单固定只暴露最近 3 笔，忽略客户端传入的分页大小。
	page, pageSize := 1, 3

	orders, total, err := h.orders.ListOrdersByGuestForTenant(tenantFromRequest(c), email, password, page, pageSize)
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	pagination := response.BuildPagination(page, pageSize, total)
	response.SuccessWithPage(c, orderpresenter.NewOrderSummaryList(orders), pagination)
}

// GetGuestOrderByOrderNo 按订单号获取游客订单详情
func (h *GuestHandler) GetGuestOrderByOrderNo(c *gin.Context) {
	if !h.requireGuestQuery(c) {
		return
	}
	email, password, ok := ginutil.GetGuestCredentials(c)
	if !ok || email == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.guest_email_required", nil)
		return
	}
	if password == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.guest_password_required", nil)
		return
	}
	orderNo := strings.TrimSpace(c.Param("order_no"))
	if orderNo == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}
	order, err := h.orders.GetOrderByGuestOrderNoForTenant(tenantFromRequest(c), orderNo, email, password)
	if err != nil {
		if errors.Is(err, ErrGuestOrderNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.guest_order_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	orderDetail := orderpresenter.NewOrderDetailTruncated(order)
	enrichOrderWithAllowedChannels(h.payments, order, &orderDetail)
	enrichOrderWithRefundRecords(h.refunds, order, &orderDetail)
	response.Success(c, orderDetail)
}

// DownloadGuestFulfillment 下载订单交付内容（游客）
// 支持父订单或子订单的 order_no
func (h *GuestHandler) DownloadGuestFulfillment(c *gin.Context) {
	if !h.requireGuestQuery(c) {
		return
	}
	email, password, ok := ginutil.GetGuestCredentials(c)
	if !ok || email == "" || password == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.guest_email_required", nil)
		return
	}
	orderNo := strings.TrimSpace(c.Param("order_no"))
	if orderNo == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_item_invalid", nil)
		return
	}
	order, err := h.orders.GetAnyOrderByGuestOrderNoForTenant(tenantFromRequest(c), orderNo, email, password)
	if err != nil {
		if errors.Is(err, ErrGuestOrderNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.guest_order_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	if order == nil {
		ginutil.RespondError(c, response.CodeNotFound, "error.guest_order_not_found", nil)
		return
	}
	respondFulfillmentDownload(c, order)
}
