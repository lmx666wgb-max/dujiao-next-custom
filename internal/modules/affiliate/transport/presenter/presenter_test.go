package presenter

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

func TestProfileOmitsSensitiveFields(t *testing.T) {
	profile := &affiliatedomain.Profile{
		ID:            1,
		UserID:        99,
		AffiliateCode: "AFF-001",
		Status:        "active",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	resp := NewProfile(profile)
	data, _ := json.Marshal(resp)
	jsonStr := string(data)

	if strings.Contains(jsonStr, `"user_id"`) {
		t.Error("user_id should not appear")
	}
	if strings.Contains(jsonStr, `"updated_at"`) {
		t.Error("updated_at should not appear")
	}
	if resp.AffiliateCode != "AFF-001" {
		t.Errorf("expected code AFF-001, got %s", resp.AffiliateCode)
	}
}

func TestCommissionOmitsSensitiveFields(t *testing.T) {
	commission := &affiliatedomain.Commission{
		ID:                 1,
		AffiliateProfileID: 5,
		OrderID:            10,
		Order:              affiliatedomain.OrderReference{ID: 10, OrderNo: "DJ202612020001"},
		CommissionType:     "order",
		BaseAmount:         newMoney("100.00"),
		RatePercent:        newMoney("10.00"),
		CommissionAmount:   newMoney("10.00"),
		Status:             "available",
		InvalidReason:      "订单退款",
		CreatedAt:          time.Now(),
	}

	resp := NewCommission(commission)
	data, _ := json.Marshal(resp)
	jsonStr := string(data)

	if strings.Contains(jsonStr, `"affiliate_profile_id"`) {
		t.Error("affiliate_profile_id should not appear")
	}

	requiredFields := []string{"order_id", "order_no", "base_amount", "rate_percent", "invalid_reason"}
	for _, field := range requiredFields {
		if !strings.Contains(jsonStr, `"`+field+`"`) {
			t.Errorf("field %q should appear for reconciliation", field)
		}
	}

	if !strings.Contains(jsonStr, `"commission_amount"`) {
		t.Error("commission_amount should appear")
	}
}

func TestWithdrawOmitsSensitiveFields(t *testing.T) {
	processedAt := time.Now()
	withdraw := &affiliatedomain.WithdrawRequest{
		ID:                 1,
		AffiliateProfileID: 5,
		Amount:             newMoney("50.00"),
		Channel:            "alipay",
		Account:            "user@alipay.com",
		Status:             "rejected",
		RejectReason:       "账号信息不完整",
		ProcessedBy:        ptrUint(3),
		ProcessedAt:        &processedAt,
		CreatedAt:          time.Now(),
	}

	resp := NewWithdraw(withdraw)
	data, _ := json.Marshal(resp)
	jsonStr := string(data)

	if strings.Contains(jsonStr, `"affiliate_profile_id"`) {
		t.Error("affiliate_profile_id should not appear")
	}
	if strings.Contains(jsonStr, `"processed_by"`) {
		t.Error("processed_by should not appear")
	}
	if !strings.Contains(jsonStr, `"channel"`) {
		t.Error("channel should appear")
	}
	if !strings.Contains(jsonStr, `"reject_reason"`) {
		t.Error("reject_reason should appear")
	}
	if !strings.Contains(jsonStr, `"processed_at"`) {
		t.Error("processed_at should appear")
	}
}

func TestWithdrawHidesMarketRateAndMarkup(t *testing.T) {
	withdraw := &affiliatedomain.WithdrawRequest{
		ID:            1,
		Amount:        newMoney("2.00"),
		Channel:       "usdt_trc20",
		Status:        "pending",
		MarketRate:    decimal.RequireFromString("6.66"),
		MarkupRate:    decimal.RequireFromString("0.06"),
		EffectiveRate: decimal.RequireFromString("7.0596"),
		CreatedAt:     time.Now(),
	}

	resp := NewWithdraw(withdraw)
	data, _ := json.Marshal(resp)
	jsonStr := string(data)

	if strings.Contains(jsonStr, `"market_rate"`) || strings.Contains(jsonStr, `"markup_rate"`) {
		t.Fatalf("market rate or markup leaked: %s", jsonStr)
	}
	if !strings.Contains(jsonStr, `"effective_rate"`) {
		t.Fatalf("effective_rate should appear: %s", jsonStr)
	}
}

func ptrUint(v uint) *uint {
	return &v
}

func newMoney(raw string) money.Amount {
	return money.FromDecimal(decimal.RequireFromString(raw))
}
