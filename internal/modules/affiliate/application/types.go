package application

import (
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"
	"github.com/dujiao-next/internal/modules/withdrawal"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// TrackClickInput 推广点击记录输入。
type TrackClickInput struct {
	AffiliateCode string
	VisitorKey    string
	LandingPath   string
	Referrer      string
	ClientIP      string
	UserAgent     string
}

// WithdrawApplyInput 提现申请输入。
type WithdrawApplyInput struct {
	Amount  decimal.Decimal
	Channel string
	Account string
}

// WithdrawRiskError 提现金额非整数时返回的计数结果。
type WithdrawRiskError struct {
	Strikes   int  `json:"strikes"`
	Remaining int  `json:"remaining"`
	Disabled  bool `json:"disabled"`
}

func (e *WithdrawRiskError) Error() string {
	return "affiliate withdraw amount must be an integer"
}

// WithdrawRiskDetail 后台返利用户提现风控详情。
type WithdrawRiskDetail struct {
	ProfileID           uint                                `json:"profile_id"`
	UserID              uint                                `json:"user_id"`
	WithdrawRiskStrikes int                                 `json:"withdraw_risk_strikes"`
	WithdrawDisabled    bool                                `json:"withdraw_disabled"`
	WithdrawDisabledAt  *time.Time                          `json:"withdraw_disabled_at,omitempty"`
	Events              []affiliatedomain.WithdrawRiskEvent `json:"events"`
}

// Dashboard 推广用户中心数据。
type Dashboard struct {
	Opened              bool                     `json:"opened"`
	Enabled             bool                     `json:"enabled"` // 全站推广返利总开关
	AffiliateCode       string                   `json:"affiliate_code"`
	Status              string                   `json:"status"` // 推广账号状态（active/disabled），停用后推广不再产生佣金
	PromotionPath       string                   `json:"promotion_path"`
	ClickCount          int64                    `json:"click_count"`
	ValidOrderCount     int64                    `json:"valid_order_count"`
	ConversionRate      float64                  `json:"conversion_rate"`
	PendingCommission   money.Amount             `json:"pending_commission"`
	AvailableCommission money.Amount             `json:"available_commission"`
	WithdrawnCommission money.Amount             `json:"withdrawn_commission"`
	WithdrawDisabled    bool                     `json:"withdraw_disabled"`
	WithdrawRiskStrikes int                      `json:"withdraw_risk_strikes"`
	MinWithdrawAmount   float64                  `json:"min_withdraw_amount"`
	WithdrawChannels    []string                 `json:"withdraw_channels"`
	WithdrawalPolicy    *withdrawal.PublicPolicy `json:"withdrawal_policy,omitempty"`
}

// SKURate 是单个规格对推广员生效的返利比例。
type SKURate struct {
	SKUID       uint         `json:"sku_id"`
	RatePercent money.Amount `json:"rate_percent"`
}

// ProductRates 是推广员查看某个商品时生效的返利比例（已按 SKU → 商品 → 全站解析）。
// 0 表示该商品/规格不参与返利。
type ProductRates struct {
	RatePercent money.Amount `json:"rate_percent"`
	SKUs        []SKURate    `json:"skus"`
}

// Stats 推广统计数据。
type Stats struct {
	ClickCount          int64
	ValidOrderCount     int64
	ConversionRate      float64
	PendingCommission   money.Amount
	AvailableCommission money.Amount
	WithdrawnCommission money.Amount
}

// AdminUserItem 后台推广用户列表项。
type AdminUserItem struct {
	Profile affiliatedomain.Profile `json:"profile"`
	Stats   Stats                   `json:"stats"`
}

// AdminOverview 后台推广概览。
type AdminOverview struct {
	TotalProfiles         int64        `json:"total_profiles"`
	ActiveProfiles        int64        `json:"active_profiles"`
	TotalCommission       money.Amount `json:"total_commission"`
	PendingCommission     money.Amount `json:"pending_commission"`
	AvailableCommission   money.Amount `json:"available_commission"`
	WithdrawnCommission   money.Amount `json:"withdrawn_commission"`
	PendingWithdrawAmount money.Amount `json:"pending_withdraw_amount"`
	PendingWithdrawCount  int64        `json:"pending_withdraw_count"`
	PaidWithdrawAmount    money.Amount `json:"paid_withdraw_amount"`
	PendingRefundAmount   money.Amount `json:"pending_refund_amount"`
	PendingRefundCount    int64        `json:"pending_refund_count"`
	ClickCount            int64        `json:"click_count"`
	ValidOrderCount       int64        `json:"valid_order_count"`
	ConversionRate        float64      `json:"conversion_rate"`
}

// AdminProfileListFilter 后台推广用户列表过滤。
type AdminProfileListFilter struct {
	Page     int
	PageSize int
	UserID   uint
	Status   string
	Code     string
	Keyword  string
}

// AdminCommissionListFilter 后台佣金列表过滤。
type AdminCommissionListFilter struct {
	Page               int
	PageSize           int
	AffiliateProfileID uint
	OrderNo            string
	Status             string
	Keyword            string
	CreatedFrom        *time.Time
	CreatedTo          *time.Time
}

// AdminWithdrawListFilter 后台提现列表过滤。
type AdminWithdrawListFilter struct {
	Page               int
	PageSize           int
	AffiliateProfileID uint
	Status             string
	Keyword            string
	CreatedFrom        *time.Time
	CreatedTo          *time.Time
}
