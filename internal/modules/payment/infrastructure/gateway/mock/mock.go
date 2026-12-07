// Package mock 提供仅用于本地联调的模拟支付网关。
//
// 它不访问任何外部网络，只生成指向本机 mock 收银台的跳转链接；
// 收银台页面会走真实回调链路完成支付，因此可以验证订单状态、履约和通知。
package mock

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// Config 是 mock 支付渠道配置。
type Config struct {
	PublicBaseURL string `json:"public_base_url"` // 可选；为空时生成相对地址，由浏览器按当前站点解析
	Secret        string `json:"secret"`          // 可选；配置后访问 mock 收银台必须携带 token
	DisplayName   string `json:"display_name"`    // 可选；仅用于展示
}

// ParseConfig 解析 mock 配置。
func ParseConfig(raw jsonmap.JSON) (*Config, error) {
	if raw == nil {
		return &Config{}, nil
	}
	cfg := &Config{
		PublicBaseURL: stringValue(raw["public_base_url"]),
		Secret:        stringValue(raw["secret"]),
		DisplayName:   stringValue(raw["display_name"]),
	}
	return cfg, nil
}

func stringValue(value any) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}

// ValidateConfig 校验 mock 配置。
func ValidateConfig(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("%w: mock config is nil", paymentcontract.ErrGatewayConfigInvalid)
	}
	base := strings.TrimSpace(cfg.PublicBaseURL)
	if base == "" {
		return nil
	}
	parsed, err := url.ParseRequestURI(base)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%w: mock public_base_url must be an absolute http(s) URL", paymentcontract.ErrGatewayConfigInvalid)
	}
	return nil
}

// CreatePayment 生成 mock 收银台地址。
func CreatePayment(cfg *Config, input paymentcontract.GatewayCreateInput) (*paymentcontract.GatewayCreateResult, error) {
	if cfg == nil {
		return nil, fmt.Errorf("%w: mock config is nil", paymentcontract.ErrGatewayConfigInvalid)
	}
	if input.PaymentID == 0 {
		return nil, errors.New("mock payment id is required")
	}

	path := fmt.Sprintf("/api/v1/payments/mock/%d", input.PaymentID)
	base := strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/")
	payURL := path
	if base != "" {
		payURL = base + path
	}
	if secret := strings.TrimSpace(cfg.Secret); secret != "" {
		payURL += "?token=" + url.QueryEscape(secret)
	}

	payload := jsonmap.JSON{"mock": true}
	if returnURL := strings.TrimSpace(input.ReturnURL); returnURL != "" {
		payload["return_url"] = returnURL
	}

	return &paymentcontract.GatewayCreateResult{
		ProviderRef:        fmt.Sprintf("MOCK-%d", input.PaymentID),
		RedirectURL:        payURL,
		QRCodeURL:          payURL,
		Payload:            payload,
		DisplayChannelType: "mock",
		AmountSent:         input.Amount.Decimal.String(),
		CurrencySent:       strings.ToUpper(strings.TrimSpace(input.Currency)),
	}, nil
}
