package paymentbootstrap

import (
	"errors"
	"fmt"
	"time"

	"github.com/dujiao-next/internal/constants"
	paymentapp "github.com/dujiao-next/internal/modules/payment/application"
	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	orderapp "github.com/dujiao-next/internal/modules/order/application"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	usercontract "github.com/dujiao-next/internal/modules/identity/user/contract"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	paymenttransport "github.com/dujiao-next/internal/modules/payment/transport/http"
	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	walletcontract "github.com/dujiao-next/internal/modules/wallet/contract"
)

type storefrontFeatureFlagsAdapter struct {
	settings *settingsapp.Service
}

func (a storefrontFeatureFlagsAdapter) GuestOrderBalancePayEnabled() bool {
	if a.settings == nil {
		return true
	}
	// Prism-only 开关对 classic / vault / atelier 不生效。
	if a.settings.GetStorefrontTemplate() != constants.StorefrontTemplatePrism {
		return true
	}
	return a.settings.GetStorefrontFeatureFlags().GuestOrderBalancePay
}

type guestOrderLookupAdapter struct {
	orders *orderapp.OrderService
}

func (a guestOrderLookupAdapter) GetOrderByGuestOrderNoForTenant(tenant reseller.TenantContext, orderNo, email, password string) (*orderdomain.Order, error) {
	order, err := a.orders.GetGuestOrderByOrderNoForPaymentForTenant(tenant, orderNo, email, password)
	return order, mapTransportError(err)
}

func (a guestOrderLookupAdapter) GetOrderByGuestForTenant(tenant reseller.TenantContext, orderID uint, email, password string) (*orderdomain.Order, error) {
	order, err := a.orders.GetGuestOrderForPaymentForTenant(tenant, orderID, email, password)
	return order, mapTransportError(err)
}

type userLookupAdapter struct {
	users usercontract.Store
}

func (a userLookupAdapter) GetByID(id uint) (*userdomain.User, error) {
	if a.users == nil {
		return nil, nil
	}
	return a.users.GetByID(id)
}

type userOrderLookupAdapter struct {
	orders *orderapp.OrderService
}

func (a userOrderLookupAdapter) GetOrderByUserOrderNoForTenant(tenant reseller.TenantContext, orderNo string, userID uint) (*orderdomain.Order, error) {
	order, err := a.orders.GetOrderByUserOrderNoForTenant(tenant, orderNo, userID)
	return order, mapTransportError(err)
}

func (a userOrderLookupAdapter) GetOrderByUserForTenant(tenant reseller.TenantContext, orderID, userID uint) (*orderdomain.Order, error) {
	order, err := a.orders.GetOrderByUserForTenant(tenant, orderID, userID)
	return order, mapTransportError(err)
}

func (a userOrderLookupAdapter) GetOrderByUserOrderNoForTenantWithEmail(tenant reseller.TenantContext, orderNo string, userID uint, email string) (*orderdomain.Order, error) {
	order, err := a.orders.GetOrderByUserOrderNoForTenantWithEmail(tenant, orderNo, userID, email)
	return order, mapTransportError(err)
}

func (a userOrderLookupAdapter) GetOrderByUserForTenantWithEmail(tenant reseller.TenantContext, orderID, userID uint, email string) (*orderdomain.Order, error) {
	order, err := a.orders.GetOrderByUserForTenantWithEmail(tenant, orderID, userID, email)
	return order, mapTransportError(err)
}

type pendingLookupAdapter struct {
	payments paymentcontract.Store
}

func (a pendingLookupAdapter) GetLatestPendingByOrder(orderID uint, now time.Time) (*paymentdomain.Payment, error) {
	return a.payments.GetLatestPendingByOrder(orderID, now)
}

type writerAdapter struct {
	payments *paymentapp.PaymentService
}

func (a writerAdapter) CreatePayment(input paymenttransport.CreatePaymentInput) (*paymenttransport.CreatePaymentResult, error) {
	result, err := a.payments.CreatePayment(paymentapp.CreatePaymentInput{
		OrderID:       input.OrderID,
		ChannelID:     input.ChannelID,
		UseBalance:    input.UseBalance,
		PayerUserID:   input.PayerUserID,
		ClientIP:      input.ClientIP,
		Context:       input.Context,
		RequestScheme: input.RequestScheme,
	})
	if err != nil {
		return nil, mapTransportError(err)
	}
	if result == nil {
		return nil, nil
	}
	return &paymenttransport.CreatePaymentResult{
		Payment:          result.Payment,
		Channel:          result.Channel,
		OrderPaid:        result.OrderPaid,
		WalletPaidAmount: result.WalletPaidAmount,
		OnlinePayAmount:  result.OnlinePayAmount,
	}, nil
}

func (a writerAdapter) GetPayment(id uint) (*paymentdomain.Payment, error) {
	payment, err := a.payments.GetPayment(id)
	return payment, mapTransportError(err)
}

func (a writerAdapter) CapturePayment(input paymenttransport.CapturePaymentInput) (*paymentdomain.Payment, error) {
	payment, err := a.payments.CapturePayment(paymentapp.CapturePaymentInput{
		PaymentID: input.PaymentID,
		Context:   input.Context,
	})
	return payment, mapTransportError(err)
}

func mapTransportError(err error) error {
	if err == nil {
		return nil
	}
	for _, mapping := range []struct {
		source error
		target error
	}{
		{orderapp.ErrOrderNotFound, paymenttransport.ErrOrderNotFound},
		{orderapp.ErrGuestOrderNotFound, paymenttransport.ErrGuestOrderNotFound},
		{orderapp.ErrGuestPasswordRequired, paymenttransport.ErrGuestPasswordRequired},
		{orderapp.ErrOrderStatusInvalid, paymenttransport.ErrOrderStatusInvalid},
		{paymentapp.ErrPaymentInvalid, paymenttransport.ErrPaymentInvalid},
		{paymentapp.ErrPaymentNotFound, paymenttransport.ErrPaymentNotFound},
		{paymentapp.ErrPaymentChannelNotFound, paymenttransport.ErrPaymentChannelNotFound},
		{paymentapp.ErrPaymentChannelInactive, paymenttransport.ErrPaymentChannelInactive},
		{paymentapp.ErrPaymentProviderNotSupported, paymenttransport.ErrPaymentProviderNotSupported},
		{paymentapp.ErrPaymentChannelConfigInvalid, paymenttransport.ErrPaymentChannelConfigInvalid},
		{paymentapp.ErrPaymentGatewayRequestFailed, paymenttransport.ErrPaymentGatewayRequestFailed},
		{paymentapp.ErrPaymentGatewayResponseInvalid, paymenttransport.ErrPaymentGatewayResponseInvalid},
		{paymentapp.ErrPaymentCurrencyMismatch, paymenttransport.ErrPaymentCurrencyMismatch},
		{walletcontract.ErrNotSupportedForGuest, paymenttransport.ErrWalletNotSupportedForGuest},
		{paymentapp.ErrPaymentChannelNotAllowedForProduct, paymenttransport.ErrPaymentChannelNotAllowedForProduct},
		{paymentapp.ErrPaymentChannelNotAllowedForRecharge, paymenttransport.ErrPaymentChannelNotAllowedForRecharge},
		{walletcontract.ErrOnlyPaymentRequired, paymenttransport.ErrWalletOnlyPaymentRequired},
		{paymentapp.ErrPaymentStatusInvalid, paymenttransport.ErrPaymentStatusInvalid},
		{paymentapp.ErrPaymentAmountMismatch, paymenttransport.ErrPaymentAmountMismatch},
		{orderapp.ErrCardSecretInsufficient, paymenttransport.ErrCardSecretInsufficient},
		{orderapp.ErrManualStockInsufficient, paymenttransport.ErrManualStockInsufficient},
		{paymentapp.ErrPaymentUnderpaidCredited, paymenttransport.ErrPaymentUnderpaidCredited},
		{paymentapp.ErrPaymentCanceledOrderUnderpaid, paymenttransport.ErrPaymentCanceledOrderUnderpaid},
	} {
		if errors.Is(err, mapping.source) {
			return fmt.Errorf("%w: %v", mapping.target, err)
		}
	}
	return err
}
