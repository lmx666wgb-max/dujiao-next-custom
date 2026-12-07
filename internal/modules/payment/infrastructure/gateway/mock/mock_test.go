package mock

import (
	"strings"
	"testing"

	paymentcontract "github.com/dujiao-next/internal/modules/payment/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

func TestParseAndValidateConfig(t *testing.T) {
	cfg, err := ParseConfig(jsonmap.JSON{
		"public_base_url": "http://localhost:8080/",
		"secret":          " token ",
		"display_name":    "模拟支付",
	})
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if cfg.PublicBaseURL != "http://localhost:8080/" || cfg.Secret != "token" || cfg.DisplayName != "模拟支付" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	if err := ValidateConfig(cfg); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := ValidateConfig(&Config{PublicBaseURL: "ftp://example.com"}); err == nil {
		t.Fatal("ftp base url should be rejected")
	}
	if err := ValidateConfig(&Config{PublicBaseURL: "/relative"}); err == nil {
		t.Fatal("relative base url should be rejected")
	}
}

func TestCreatePaymentBuildsRelativeAndAbsoluteLinks(t *testing.T) {
	input := paymentcontract.GatewayCreateInput{
		PaymentID: 7,
		Amount:    money.FromDecimal(decimal.RequireFromString("9.90")),
		Currency:  "cny",
		ReturnURL: "/orders/DJ2026",
	}

	result, err := CreatePayment(&Config{Secret: "abc def"}, input)
	if err != nil {
		t.Fatalf("create relative: %v", err)
	}
	if result.RedirectURL != "/api/v1/payments/mock/7?token=abc+def" {
		t.Fatalf("unexpected relative url: %s", result.RedirectURL)
	}
	if result.ProviderRef != "MOCK-7" || result.DisplayChannelType != "mock" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if result.Payload["return_url"] != "/orders/DJ2026" {
		t.Fatalf("return_url missing: %+v", result.Payload)
	}

	result, err = CreatePayment(&Config{PublicBaseURL: "http://localhost:8080/"}, input)
	if err != nil {
		t.Fatalf("create absolute: %v", err)
	}
	if result.QRCodeURL != "http://localhost:8080/api/v1/payments/mock/7" {
		t.Fatalf("unexpected absolute url: %s", result.QRCodeURL)
	}
	if !strings.HasPrefix(result.RedirectURL, "http://localhost:8080/api/v1/payments/mock/7") {
		t.Fatalf("unexpected absolute redirect: %s", result.RedirectURL)
	}
}
