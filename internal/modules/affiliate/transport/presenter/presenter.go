package presenter

import (
	"strings"
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// Profile 推广用户资料响应
type Profile struct {
	ID            uint      `json:"id"`
	AffiliateCode string    `json:"code"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

// NewProfile 从 affiliatedomain.Profile 构造响应
func NewProfile(p *affiliatedomain.Profile) Profile {
	return Profile{
		ID:            p.ID,
		AffiliateCode: p.AffiliateCode,
		Status:        p.Status,
		CreatedAt:     p.CreatedAt,
	}
	// 排除：UserID、User、UpdatedAt
}

// Commission 佣金记录响应
type Commission struct {
	ID                uint         `json:"id"`
	OrderID           uint         `json:"order_id"`
	OrderNo           string       `json:"order_no"`
	CommissionType    string       `json:"commission_type"`
	BaseAmount        money.Amount `json:"base_amount"`
	RatePercent       money.Amount `json:"rate_percent"`
	CommissionAmount  money.Amount `json:"commission_amount"`
	Status            string       `json:"status"`
	ConfirmAt         *time.Time   `json:"confirm_at,omitempty"`
	AvailableAt       *time.Time   `json:"available_at,omitempty"`
	WithdrawRequestID *uint        `json:"withdraw_request_id,omitempty"`
	InvalidReason     string       `json:"invalid_reason,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
}

// NewCommission 从 affiliatedomain.Commission 构造响应
func NewCommission(c *affiliatedomain.Commission) Commission {
	return Commission{
		ID:                c.ID,
		OrderID:           c.OrderID,
		OrderNo:           c.Order.OrderNo,
		CommissionType:    c.CommissionType,
		BaseAmount:        c.BaseAmount,
		RatePercent:       c.RatePercent,
		CommissionAmount:  c.CommissionAmount,
		Status:            c.Status,
		ConfirmAt:         c.ConfirmAt,
		AvailableAt:       c.AvailableAt,
		WithdrawRequestID: c.WithdrawRequestID,
		InvalidReason:     c.InvalidReason,
		CreatedAt:         c.CreatedAt,
	}
	// 排除：AffiliateProfileID、OrderItemID、UpdatedAt、关联 Order/AffiliateProfile/WithdrawRequest
}

// NewCommissionList 批量转换佣金列表
func NewCommissionList(commissions []affiliatedomain.Commission) []Commission {
	result := make([]Commission, 0, len(commissions))
	for i := range commissions {
		result = append(result, NewCommission(&commissions[i]))
	}
	return result
}

// Withdraw 提现记录响应
type Withdraw struct {
	ID              uint            `json:"id"`
	Amount          money.Amount    `json:"amount"`
	Channel         string          `json:"channel"`
	Account         string          `json:"account"`
	Status          string          `json:"status"`
	RejectReason    string          `json:"reject_reason,omitempty"`
	GrossAmount     money.Amount    `json:"gross_amount"`
	GrossCurrency   string          `json:"gross_currency"`
	FeeMode         string          `json:"fee_mode"`
	FeeRate         decimal.Decimal `json:"fee_rate"`
	FeeAmount       money.Amount    `json:"fee_amount"`
	FeeCurrency     string          `json:"fee_currency"`
	NetAmount       money.Amount    `json:"net_amount"`
	NetCurrency     string          `json:"net_currency"`
	DebitAmount     money.Amount    `json:"debit_amount"`
	DebitCurrency   string          `json:"debit_currency"`
	MarketRate      decimal.Decimal `json:"-"`
	MarkupRate      decimal.Decimal `json:"-"`
	EffectiveRate   decimal.Decimal `json:"effective_rate"`
	RateSource      string          `json:"rate_source,omitempty"`
	RateFetchedAt   *time.Time      `json:"rate_fetched_at,omitempty"`
	Network         string          `json:"network,omitempty"`
	PayoutTxID      string          `json:"payout_txid,omitempty"`
	PayoutReference string          `json:"payout_reference,omitempty"`
	ProcessedAt     *time.Time      `json:"processed_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// NewWithdraw 从 affiliatedomain.WithdrawRequest 构造响应
func NewWithdraw(w *affiliatedomain.WithdrawRequest) Withdraw {
	if w == nil {
		return Withdraw{}
	}
	gross := w.GrossAmount
	if gross.IsZero() {
		gross = w.Amount
	}
	net := w.NetAmount
	if net.IsZero() {
		net = w.Amount
	}
	debit := w.DebitAmount
	if debit.IsZero() {
		debit = w.Amount
	}
	grossCurrency := w.GrossCurrency
	if grossCurrency == "" {
		grossCurrency = legacyWithdrawCurrency(w.Channel)
	}
	feeCurrency := w.FeeCurrency
	if feeCurrency == "" {
		feeCurrency = legacyWithdrawCurrency(w.Channel)
	}
	netCurrency := w.NetCurrency
	if netCurrency == "" {
		netCurrency = legacyWithdrawCurrency(w.Channel)
	}
	debitCurrency := w.DebitCurrency
	if debitCurrency == "" {
		debitCurrency = legacyWithdrawCurrency(w.Channel)
	}
	return Withdraw{
		ID:              w.ID,
		Amount:          w.Amount,
		Channel:         w.Channel,
		Account:         w.Account,
		Status:          w.Status,
		RejectReason:    w.RejectReason,
		GrossAmount:     gross,
		GrossCurrency:   grossCurrency,
		FeeMode:         w.FeeMode,
		FeeRate:         w.FeeRate,
		FeeAmount:       w.FeeAmount,
		FeeCurrency:     feeCurrency,
		NetAmount:       net,
		NetCurrency:     netCurrency,
		DebitAmount:     debit,
		DebitCurrency:   debitCurrency,
		MarketRate:      w.MarketRate,
		MarkupRate:      w.MarkupRate,
		EffectiveRate:   w.EffectiveRate,
		RateSource:      w.RateSource,
		RateFetchedAt:   w.RateFetchedAt,
		Network:         w.Network,
		PayoutTxID:      w.PayoutTxID,
		PayoutReference: w.PayoutReference,
		ProcessedAt:     w.ProcessedAt,
		CreatedAt:       w.CreatedAt,
	}
	// 排除：AffiliateProfileID、ProcessedBy、UpdatedAt、关联
}

// legacyWithdrawCurrency 兼容改造前的渠道值，避免旧 USDT 申请在前端显示成 CNY。
func legacyWithdrawCurrency(channel string) string {
	switch strings.ToLower(strings.TrimSpace(channel)) {
	case "usdt", "trc20", "usdt-trc20", "usdt_trc20":
		return "USDT"
	default:
		return "CNY"
	}
}

// NewWithdrawList 批量转换提现列表
func NewWithdrawList(withdraws []affiliatedomain.WithdrawRequest) []Withdraw {
	result := make([]Withdraw, 0, len(withdraws))
	for i := range withdraws {
		result = append(result, NewWithdraw(&withdraws[i]))
	}
	return result
}
