package paymenthttp

import (
	"errors"
	"strings"
	"time"

	paymentpresenter "github.com/dujiao-next/internal/modules/payment/transport/presenter"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"

	"github.com/dujiao-next/internal/constants"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

var (
	ErrOrderNotFound         = errors.New("order not found")
	ErrGuestOrderNotFound    = errors.New("guest order not found")
	ErrGuestPasswordRequired = errors.New("guest password required")
)

// UserLookup 用户资料查询端口，用于判断邮箱是否已验证。
type UserLookup interface {
	GetByID(uint) (*userdomain.User, error)
}

// GuestOrderLookup 游客订单查询端口。
type GuestOrderLookup interface {
	GetOrderByGuestOrderNoForTenant(tenant reseller.TenantContext, orderNo, email, password string) (*orderdomain.Order, error)
	GetOrderByGuestForTenant(tenant reseller.TenantContext, orderID uint, email, password string) (*orderdomain.Order, error)
}

// UserOrderLookup 用户订单查询端口。
type UserOrderLookup interface {
	GetOrderByUserOrderNoForTenant(tenant reseller.TenantContext, orderNo string, userID uint) (*orderdomain.Order, error)
	GetOrderByUserForTenant(tenant reseller.TenantContext, orderID, userID uint) (*orderdomain.Order, error)
	GetOrderByUserOrderNoForTenantWithEmail(tenant reseller.TenantContext, orderNo string, userID uint, email string) (*orderdomain.Order, error)
	GetOrderByUserForTenantWithEmail(tenant reseller.TenantContext, orderID, userID uint, email string) (*orderdomain.Order, error)
}

// PendingPaymentLookup 待支付记录查询端口。
type PendingPaymentLookup interface {
	GetLatestPendingByOrder(orderID uint, now time.Time) (*paymentdomain.Payment, error)
}

// LatestGuestPaymentQuery 游客最新待支付查询参数。
type LatestGuestPaymentQuery struct {
	OrderNo   string `form:"order_no" binding:"required"`
	PaymentID uint   `form:"payment_id"`
}

// LatestPaymentQuery 用户最新待支付查询参数。
type LatestPaymentQuery struct {
	OrderNo   string `form:"order_no" binding:"required"`
	PaymentID uint   `form:"payment_id"`
}

// LatestHandler 处理前台最新待支付查询 HTTP。
type LatestHandler struct {
	guestOrders GuestOrderLookup
	userOrders  UserOrderLookup
	users       UserLookup
	payments    PendingPaymentLookup
}

func NewLatestHandler(guestOrders GuestOrderLookup, userOrders UserOrderLookup, users UserLookup, payments PendingPaymentLookup) *LatestHandler {
	if guestOrders == nil || userOrders == nil || payments == nil {
		panic("payment latest handler: required dependency is nil")
	}
	return &LatestHandler{guestOrders: guestOrders, userOrders: userOrders, users: users, payments: payments}
}

func verifiedUserEmail(users UserLookup, userID uint) string {
	if users == nil || userID == 0 {
		return ""
	}
	user, err := users.GetByID(userID)
	if err != nil || user == nil || user.EmailVerifiedAt == nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(user.Email))
}

func tenantFromRequest(c *gin.Context) reseller.TenantContext {
	return reseller.TenantOrMain(c.Request.Context())
}

// GetGuestLatestPayment 获取游客最新待支付记录
func (h *LatestHandler) GetGuestLatestPayment(c *gin.Context) {
	var query LatestGuestPaymentQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	email, password, ok := ginutil.GetGuestCredentials(c)
	if !ok || email == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.guest_email_required", nil)
		return
	}

	order, err := h.guestOrders.GetOrderByGuestOrderNoForTenant(tenantFromRequest(c), query.OrderNo, email, password)
	if err != nil {
		if errors.Is(err, ErrGuestOrderNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.guest_order_not_found", nil)
			return
		}
		if errors.Is(err, ErrGuestPasswordRequired) {
			ginutil.RespondError(c, response.CodeBadRequest, "error.guest_password_required", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	h.respondLatestPayment(c, order, query.PaymentID)
}

// GetLatestPayment 获取用户最新待支付记录
func (h *LatestHandler) GetLatestPayment(c *gin.Context) {
	uid, ok := ginutil.GetUserID(c)
	if !ok {
		return
	}

	var query LatestPaymentQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}

	order, err := h.userOrders.GetOrderByUserOrderNoForTenantWithEmail(tenantFromRequest(c), query.OrderNo, uid, verifiedUserEmail(h.users, uid))
	if err != nil {
		if errors.Is(err, ErrOrderNotFound) {
			ginutil.RespondError(c, response.CodeNotFound, "error.order_not_found", nil)
			return
		}
		ginutil.RespondError(c, response.CodeInternal, "error.order_fetch_failed", err)
		return
	}
	h.respondLatestPayment(c, order, query.PaymentID)
}

func (h *LatestHandler) respondLatestPayment(c *gin.Context, order *orderdomain.Order, requestedPaymentID uint) {
	if order.ParentID != nil {
		ginutil.RespondError(c, response.CodeBadRequest, "error.payment_invalid", nil)
		return
	}
	if order.Status != constants.OrderStatusPendingPayment {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_status_invalid", nil)
		return
	}
	if order.ExpiresAt != nil && !order.ExpiresAt.After(time.Now()) {
		ginutil.RespondError(c, response.CodeBadRequest, "error.order_status_invalid", nil)
		return
	}

	payment, err := h.payments.GetLatestPendingByOrder(order.ID, time.Now())
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.payment_fetch_failed", err)
		return
	}
	if requestedPaymentID > 0 && (payment == nil || payment.ID != requestedPaymentID) {
		status := "superseded"
		if payment == nil {
			status = "inactive"
		}
		response.Success(c, paymentpresenter.NewInactiveLatestPaymentResp(order.OrderNo, requestedPaymentID, status))
		return
	}
	if payment == nil {
		ginutil.RespondError(c, response.CodeNotFound, "error.payment_not_found", nil)
		return
	}

	response.Success(c, paymentpresenter.NewLatestPaymentResp(payment, order.OrderNo))
}
