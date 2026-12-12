package application

import (
	"strings"

	"github.com/dujiao-next/internal/constants"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
)

// effectivePaymentChannelFeeBearer 返回渠道实际生效的手续费承担方。
// 旧数据或空值按商户承担处理，避免历史渠道因为缺少字段而改变金额。
func effectivePaymentChannelFeeBearer(channel *paymentdomain.PaymentChannel) string {
	if channel == nil {
		return constants.PaymentFeeBearerMerchant
	}
	switch strings.ToLower(strings.TrimSpace(channel.FeeBearer)) {
	case constants.PaymentFeeBearerCustomer:
		return constants.PaymentFeeBearerCustomer
	default:
		return constants.PaymentFeeBearerMerchant
	}
}

func paymentChannelChargesCustomerFee(channel *paymentdomain.PaymentChannel) bool {
	return effectivePaymentChannelFeeBearer(channel) == constants.PaymentFeeBearerCustomer
}
