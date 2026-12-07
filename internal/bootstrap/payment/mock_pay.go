package paymentbootstrap

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	ordercontract "github.com/dujiao-next/internal/modules/order/contract"
	paymentapp "github.com/dujiao-next/internal/modules/payment/application"
	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	paymenthttp "github.com/dujiao-next/internal/modules/payment/transport/http"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// mockPayServiceAdapter 把支付应用服务适配成 mock 收银台端口。
type mockPayServiceAdapter struct {
	payments *paymentapp.PaymentService
	channels paymentcontract.ChannelStore
	orders   ordercontract.Store
}

func (a mockPayServiceAdapter) GetMockPayment(paymentID uint) (*paymenthttp.MockPayView, error) {
	payment, err := a.payments.GetPayment(paymentID)
	if err != nil {
		if errors.Is(err, paymentapp.ErrPaymentNotFound) {
			return nil, paymenthttp.ErrMockPayNotFound
		}
		return nil, err
	}
	if payment == nil || !strings.EqualFold(strings.TrimSpace(payment.ProviderType), constants.PaymentProviderMock) {
		return nil, paymenthttp.ErrMockPayNotFound
	}
	channel, err := a.channels.GetByID(payment.ChannelID)
	if err != nil {
		return nil, err
	}
	if channel == nil ||
		!strings.EqualFold(strings.TrimSpace(channel.ProviderType), constants.PaymentProviderMock) ||
		!strings.EqualFold(strings.TrimSpace(channel.ChannelType), constants.PaymentChannelTypeMock) {
		return nil, paymenthttp.ErrMockPayNotFound
	}

	orderNo := ""
	if payment.OrderID != 0 {
		order, orderErr := a.orders.GetByID(payment.OrderID)
		if orderErr != nil {
			return nil, orderErr
		}
		if order != nil {
			orderNo = order.OrderNo
		}
	}
	returnURL := ""
	if payment.ProviderPayload != nil {
		if value, ok := payment.ProviderPayload["return_url"]; ok && value != nil {
			returnURL = strings.TrimSpace(fmt.Sprint(value))
		}
	}
	return &paymenthttp.MockPayView{
		Payment:   payment,
		Channel:   channel,
		OrderNo:   orderNo,
		ReturnURL: returnURL,
	}, nil
}

func (a mockPayServiceAdapter) ConfirmMockPayment(paymentID uint) (*paymenthttp.MockPayView, error) {
	view, err := a.GetMockPayment(paymentID)
	if err != nil {
		return nil, err
	}
	if view.Payment.Status != constants.PaymentStatusInitiated &&
		view.Payment.Status != constants.PaymentStatusPending {
		return view, nil
	}
	now := time.Now()
	if _, err := a.payments.HandleCallback(paymentapp.PaymentCallbackInput{
		PaymentID:   view.Payment.ID,
		OrderNo:     view.OrderNo,
		ChannelID:   view.Payment.ChannelID,
		Status:      constants.PaymentStatusSuccess,
		ProviderRef: view.Payment.ProviderRef,
		Amount:      view.Payment.Amount,
		Currency:    view.Payment.Currency,
		PaidAt:      &now,
		Payload: jsonmap.JSON{
			"mock":         true,
			"confirmed_at": now.Format(time.RFC3339),
		},
	}); err != nil {
		return nil, err
	}
	return a.GetMockPayment(paymentID)
}
