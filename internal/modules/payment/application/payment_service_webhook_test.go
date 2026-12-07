package application

import (
	"errors"
	"testing"

	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/dujiao-next/internal/constants"

	"github.com/shopspring/decimal"
)

func TestSupportsBlindWebhookCandidateMatching(t *testing.T) {
	cases := []struct {
		channelType string
		want        bool
	}{
		{constants.PaymentChannelTypeWechat, true},
		{constants.PaymentChannelTypeStripe, true},
		{constants.PaymentChannelTypePaypal, false},
		{constants.PaymentChannelTypeAlipay, false},
		{"", false},
		{"  WECHAT  ", true},
	}
	for _, tc := range cases {
		if got := supportsBlindWebhookCandidateMatching(tc.channelType); got != tc.want {
			t.Fatalf("channelType=%q: got %v, want %v", tc.channelType, got, tc.want)
		}
	}
}

// TestHandleWechatWebhookFallbackNoCandidate 验证 channel_id 为 0 且没有任何 active wechat
// channel 时,wechat webhook 返回 ErrPaymentChannelNotFound(而非 ErrPaymentInvalid);
// 这是相对 67bbc47 重构后回归行为(硬性拒绝 channel_id==0)的关键修复。
func TestHandleWechatWebhookFallbackNoCandidate(t *testing.T) {
	svc, _ := setupPaymentServiceWalletTest(t)

	_, _, err := svc.HandleWechatWebhook(WebhookCallbackInput{
		ChannelID: 0,
		Body:      []byte(`{"resource":{}}`),
		Headers:   map[string]string{},
	})
	if !errors.Is(err, ErrPaymentChannelNotFound) {
		t.Fatalf("expected ErrPaymentChannelNotFound for empty wechat candidate list, got: %v", err)
	}
}

// TestHandlePaypalWebhookRequiresChannelID 验证 paypal webhook 必须带 channel_id,
// 不具备盲匹配能力;channel_id==0 直接走 ErrPaymentInvalid。
func TestHandlePaypalWebhookRequiresChannelID(t *testing.T) {
	svc, _ := setupPaymentServiceWalletTest(t)

	_, _, err := svc.HandlePaypalWebhook(WebhookCallbackInput{
		ChannelID: 0,
		Body:      []byte(`{}`),
		Headers:   map[string]string{},
	})
	if !errors.Is(err, ErrPaymentInvalid) {
		t.Fatalf("expected ErrPaymentInvalid for paypal without channel_id, got: %v", err)
	}
}

func TestAllocateChildPaidAmountsFullWallet(t *testing.T) {
	children := []orderdomain.Order{
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("9.80"))},
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("9.70"))},
	}
	allocations := allocateChildPaidAmounts(children, decimal.RequireFromString("19.50"), decimal.RequireFromString("19.50"))
	if got := allocations[0].Wallet.StringFixed(2); got != "9.80" {
		t.Fatalf("child 1 wallet = %s, want 9.80", got)
	}
	if got := allocations[0].Online.StringFixed(2); got != "0.00" {
		t.Fatalf("child 1 online = %s, want 0.00", got)
	}
	if got := allocations[1].Wallet.StringFixed(2); got != "9.70" {
		t.Fatalf("child 2 wallet = %s, want 9.70", got)
	}
	if got := allocations[1].Online.StringFixed(2); got != "0.00" {
		t.Fatalf("child 2 online = %s, want 0.00", got)
	}
}

func TestAllocateChildPaidAmountsFullOnline(t *testing.T) {
	children := []orderdomain.Order{
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("9.80"))},
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("9.70"))},
	}
	allocations := allocateChildPaidAmounts(children, decimal.RequireFromString("19.50"), decimal.Zero)
	for idx, allocation := range allocations {
		if !allocation.Wallet.IsZero() {
			t.Fatalf("child %d wallet = %s, want 0.00", idx+1, allocation.Wallet)
		}
	}
	if got := allocations[0].Online.StringFixed(2); got != "9.80" {
		t.Fatalf("child 1 online = %s, want 9.80", got)
	}
	if got := allocations[1].Online.StringFixed(2); got != "9.70" {
		t.Fatalf("child 2 online = %s, want 9.70", got)
	}
}

func TestAllocateChildPaidAmountsPartialWalletKeepsSum(t *testing.T) {
	children := []orderdomain.Order{
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("9.80"))},
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("9.70"))},
	}
	allocations := allocateChildPaidAmounts(children, decimal.RequireFromString("19.50"), decimal.RequireFromString("5.00"))
	walletSum := decimal.Zero
	childTotalSum := decimal.Zero
	for idx, allocation := range allocations {
		walletSum = walletSum.Add(allocation.Wallet)
		childTotalSum = childTotalSum.Add(allocation.Wallet).Add(allocation.Online)
		if got := allocation.Wallet.Add(allocation.Online).StringFixed(2); got != children[idx].TotalAmount.StringFixed(2) {
			t.Fatalf("child %d paid total = %s, want %s", idx+1, got, children[idx].TotalAmount.StringFixed(2))
		}
	}
	if got := walletSum.StringFixed(2); got != "5.00" {
		t.Fatalf("wallet sum = %s, want 5.00", got)
	}
	if got := childTotalSum.StringFixed(2); got != "19.50" {
		t.Fatalf("child total sum = %s, want 19.50", got)
	}
}

func TestAllocateChildPaidAmountsRoundingDifferenceGoesToLastChild(t *testing.T) {
	children := []orderdomain.Order{
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("3.33"))},
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("3.33"))},
		{TotalAmount: money.FromDecimal(decimal.RequireFromString("3.34"))},
	}
	allocations := allocateChildPaidAmounts(children, decimal.RequireFromString("10.00"), decimal.RequireFromString("2.00"))
	walletSum := decimal.Zero
	for _, allocation := range allocations {
		walletSum = walletSum.Add(allocation.Wallet)
	}
	if got := walletSum.StringFixed(2); got != "2.00" {
		t.Fatalf("wallet sum = %s, want 2.00", got)
	}
	if got := allocations[2].Wallet.Add(allocations[2].Online).StringFixed(2); got != "3.34" {
		t.Fatalf("last child paid total = %s, want 3.34", got)
	}
}
