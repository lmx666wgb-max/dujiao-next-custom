package application

import (
	"strings"
	"testing"
	"time"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

func TestBuildTemplateVariablesIncludesOrderSnapshot(t *testing.T) {
	svc := New(Options{SettingService: settingsapp.NewService(nil)})
	order := &orderdomain.Order{
		OrderNo:     "DJ-TPL-001",
		Status:      "delivered",
		TotalAmount: money.FromDecimal(decimal.NewFromInt(88)),
		Currency:    "CNY",
		GuestEmail:  "buyer@example.com",
		Items: []orderdomain.OrderItem{{
			TitleJSON: jsonmap.JSON{"zh-CN": "示例商品"},
		}},
	}
	variables := svc.buildTemplateVariables(order, "CARD-1\nCARD-2", nil, time.Date(2026, 12, 7, 10, 30, 0, 0, time.Local))
	for key, want := range map[string]string{
		"order_no":     "DJ-TPL-001",
		"status":       "delivered",
		"amount":       "88.00",
		"currency":     "CNY",
		"cards":        "CARD-1\nCARD-2",
		"product_name": "示例商品",
	} {
		if variables[key] != want {
			t.Fatalf("variable %s = %q, want %q", key, variables[key], want)
		}
	}
	if !strings.Contains(variables["delivery_time"], "2026-12-07 10:30") {
		t.Fatalf("unexpected delivery_time: %q", variables["delivery_time"])
	}
}

func TestRenderTemplateContentKeepsLegacySemantics(t *testing.T) {
	rendered, unknown := RenderTemplateContent("  {{order_no}} / {{missing}}  ", map[string]string{"order_no": "DJ001"})
	if rendered != "DJ001 /" {
		t.Fatalf("unexpected rendered result: %q", rendered)
	}
	if len(unknown) != 1 || unknown[0] != "missing" {
		t.Fatalf("unexpected unknown: %v", unknown)
	}
}
