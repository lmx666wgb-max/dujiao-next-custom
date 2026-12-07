package container

import (
	"github.com/dujiao-next/internal/constants"
	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// mockPaymentChannelSecret 是本地模拟收银台的默认访问令牌。
// 它只用于 debug 模式，作用是避免误点他人订单的 mock 链接。
const mockPaymentChannelSecret = "local-mock-secret"

// ensureMockPaymentChannel 在 debug 模式确保存在一个可用的模拟支付渠道。
// release 模式不会调用此方法，也不会注册 mock provider。
func (c *Container) ensureMockPaymentChannel() error {
	if c == nil || c.PaymentChannelStore == nil {
		return nil
	}
	channels, _, err := c.PaymentChannelStore.List(paymentcontract.ChannelListFilter{
		Page:         1,
		PageSize:     1,
		ProviderType: constants.PaymentProviderMock,
	})
	if err != nil {
		return err
	}
	if len(channels) > 0 {
		return nil
	}
	channel := &paymentdomain.PaymentChannel{
		Name:            "模拟在线支付（本地）",
		ProviderType:    constants.PaymentProviderMock,
		ChannelType:     constants.PaymentChannelTypeMock,
		InteractionMode: constants.PaymentInteractionRedirect,
		ConfigJSON: jsonmap.JSON{
			"secret":       mockPaymentChannelSecret,
			"display_name": "模拟在线支付",
		},
		IsActive:  true,
		SortOrder: 900,
	}
	return c.PaymentChannelStore.Create(channel)
}
