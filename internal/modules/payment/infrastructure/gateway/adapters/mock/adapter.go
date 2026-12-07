package mockadapter

import (
	"context"
	"fmt"
	"strings"

	"github.com/dujiao-next/internal/constants"
	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	"github.com/dujiao-next/internal/modules/payment/infrastructure/gateway/mock"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// mockAdapter 是本地模拟支付网关的 GatewayProvider 实现。
type mockAdapter struct{}

// NewMockAdapter 实例化 mock adapter。
func NewMockAdapter() paymentcontract.GatewayProvider { return &mockAdapter{} }

var _ paymentcontract.GatewayProvider = (*mockAdapter)(nil)

// Type 返回 provider 标识。
func (a *mockAdapter) Type() string {
	return constants.PaymentProviderMock + ":"
}

// ValidateConfig 校验 mock 渠道配置。
func (a *mockAdapter) ValidateConfig(raw jsonmap.JSON, channelType string) error {
	if channelType != "" && channelType != constants.PaymentChannelTypeMock {
		return fmt.Errorf("%w: mock channel_type %s", paymentcontract.ErrGatewayUnsupportedChannel, channelType)
	}
	cfg, err := mock.ParseConfig(raw)
	if err != nil {
		return fmt.Errorf("%w: %v", paymentcontract.ErrGatewayConfigInvalid, err)
	}
	if err := mock.ValidateConfig(cfg); err != nil {
		return err
	}
	return nil
}

// CreatePayment 生成 mock 收银台链接。
func (a *mockAdapter) CreatePayment(ctx context.Context, raw jsonmap.JSON, input paymentcontract.GatewayCreateInput) (*paymentcontract.GatewayCreateResult, error) {
	if input.ChannelType != "" && !strings.EqualFold(strings.TrimSpace(input.ChannelType), constants.PaymentChannelTypeMock) {
		return nil, fmt.Errorf("%w: mock channel_type %s", paymentcontract.ErrGatewayUnsupportedChannel, input.ChannelType)
	}
	cfg, err := mock.ParseConfig(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", paymentcontract.ErrGatewayConfigInvalid, err)
	}
	if err := mock.ValidateConfig(cfg); err != nil {
		return nil, err
	}
	return mock.CreatePayment(cfg, input)
}
