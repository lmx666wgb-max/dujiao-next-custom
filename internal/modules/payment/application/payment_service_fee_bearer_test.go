package application

import (
	"errors"
	"testing"

	"github.com/dujiao-next/internal/constants"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
)

func TestEffectivePaymentChannelFeeBearerDefaultsMerchant(t *testing.T) {
	tests := []struct {
		name    string
		channel *paymentdomain.PaymentChannel
		want    string
	}{
		{name: "nil", channel: nil, want: constants.PaymentFeeBearerMerchant},
		{name: "empty", channel: &paymentdomain.PaymentChannel{}, want: constants.PaymentFeeBearerMerchant},
		{name: "merchant", channel: &paymentdomain.PaymentChannel{FeeBearer: constants.PaymentFeeBearerMerchant}, want: constants.PaymentFeeBearerMerchant},
		{name: "customer", channel: &paymentdomain.PaymentChannel{FeeBearer: constants.PaymentFeeBearerCustomer}, want: constants.PaymentFeeBearerCustomer},
		{name: "case and spaces", channel: &paymentdomain.PaymentChannel{FeeBearer: " CUSTOMER "}, want: constants.PaymentFeeBearerCustomer},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := effectivePaymentChannelFeeBearer(tt.channel); got != tt.want {
				t.Fatalf("effective fee bearer want %s got %s", tt.want, got)
			}
		})
	}
}

func TestValidateChannelFeeBearer(t *testing.T) {
	svc := &PaymentService{}
	for _, value := range []string{"", constants.PaymentFeeBearerMerchant, constants.PaymentFeeBearerCustomer} {
		channel := &paymentdomain.PaymentChannel{
			ProviderType: constants.PaymentProviderWallet,
			FeeBearer:    value,
		}
		if err := svc.ValidateChannel(channel); err != nil {
			t.Fatalf("fee bearer %q should be valid: %v", value, err)
		}
	}
	err := svc.ValidateChannel(&paymentdomain.PaymentChannel{
		ProviderType: constants.PaymentProviderWallet,
		FeeBearer:    "invalid",
	})
	if !errors.Is(err, ErrPaymentChannelConfigInvalid) {
		t.Fatalf("invalid fee bearer want %v got %v", ErrPaymentChannelConfigInvalid, err)
	}
}
