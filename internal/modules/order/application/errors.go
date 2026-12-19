package application

import (
	"errors"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
	productdomain "github.com/dujiao-next/internal/modules/catalog/product/domain"
	promotioncontract "github.com/dujiao-next/internal/modules/promotion/contract"
	resellercontract "github.com/dujiao-next/internal/modules/reseller/contract"
)

var (
	ErrInvalidEmail               = errors.New("invalid email")
	ErrEmailDomainNotAllowed      = errors.New("email domain not allowed")
	ErrInvalidOrderItem           = productdomain.ErrPurchaseQuantityInvalid
	ErrInvalidOrderAmount         = errors.New("invalid order amount")
	ErrOrderCurrencyMismatch      = errors.New("order currency mismatch")
	ErrOrderNotFound              = resellercontract.ErrOrderNotFound
	ErrOrderCreateFailed          = errors.New("order create failed")
	ErrOrderFetchFailed           = errors.New("order fetch failed")
	ErrProductNotAvailable        = errors.New("product not available")
	ErrProductPurchaseNotAllowed  = errors.New("product purchase not allowed")
	ErrProductMaxPurchaseExceeded = productdomain.ErrMaxPurchaseExceeded
	ErrProductMinPurchaseNotMet   = productdomain.ErrMinPurchaseNotMet
	ErrProductPriceInvalid        = productcontract.ErrProductPriceInvalid
	ErrProductSKURequired         = errors.New("product sku required")
	ErrProductSKUInvalid          = productcontract.ErrProductSKUInvalid
	ErrFulfillmentInvalid         = productcontract.ErrFulfillmentInvalid
	ErrOrderStatusInvalid         = errors.New("order status invalid")
	ErrOrderRefundExpired         = errors.New("order refund expired")
	ErrOrderCancelNotAllowed      = errors.New("order cancel not allowed")
	ErrOrderUpdateFailed          = errors.New("order update failed")
	ErrGuestOrderNotFound         = errors.New("guest order not found")
	ErrGuestEmailRequired         = errors.New("guest email required")
	ErrGuestPasswordRequired      = errors.New("guest password required")
	ErrGuestPasswordTooShort      = errors.New("guest password too short")
	ErrAffiliateLoginRequired     = errors.New("affiliate attribution requires login")
	ErrRefundRecordCreateFailed   = errors.New("refund record create failed")
	ErrCardSecretInsufficient     = errors.New("card secret insufficient")
	ErrManualStockInsufficient    = errors.New("manual stock insufficient")
	ErrQueueUnavailable           = errors.New("queue unavailable")
	ErrResellerProductNotListed   = productcontract.ErrResellerProductNotListed
	ErrResellerCouponNotAllowed   = errors.New("reseller coupon not allowed")
	ErrResellerPriceBelowBase     = resellercontract.ErrPriceBelowBase
	ErrResellerMarkupExceeded     = resellercontract.ErrMarkupExceeded
	ErrResellerPricingModeInvalid = resellercontract.ErrPricingModeInvalid
	ErrLoginRequiredForDiscount   = errors.New("login required for discount")
	ErrActivityLimitExceeded      = errors.New("activity limit exceeded")
	ErrActivitySoldOut            = errors.New("activity sold out")
	ErrPromotionStackNotAllowed   = errors.New("promotion coupon stack not allowed")
)

// ActivityQuotaError 在活动限购/名额错误上补充触发订单项，便于前端定位并调整数量。
type ActivityQuotaError struct {
	*promotioncontract.QuotaError
	ProductID uint
	SKUID     uint
}

func (e *ActivityQuotaError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.QuotaError
}
