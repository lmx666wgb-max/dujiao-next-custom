package domain

import (
	"time"

	admindomain "github.com/dujiao-next/internal/modules/identity/admin/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// WithdrawRelatedOrder 是提现审核时需要展示的关联订单退款信息。
// 不属于持久化字段，由后台列表按需填充。
type WithdrawRelatedOrder struct {
	OrderID             uint         `json:"order_id"`
	OrderNo             string       `json:"order_no"`
	OrderStatus         string       `json:"order_status"`
	RefundedAmount      money.Amount `json:"refunded_amount"`
	CommissionAmount    money.Amount `json:"commission_amount"`
	PendingRefundAmount money.Amount `json:"pending_refund_amount"`
}

// WithdrawRequest 推广返利提现申请
type WithdrawRequest struct {
	ID                 uint            `gorm:"primarykey" json:"id"`                                // 主键
	AffiliateProfileID uint            `gorm:"not null;index" json:"affiliate_profile_id"`          // 推广用户ID
	Amount             money.Amount    `gorm:"type:decimal(20,2);not null;default:0" json:"amount"` // 申请金额
	Channel            string          `gorm:"type:varchar(50);not null" json:"channel"`            // 提现渠道
	Account            string          `gorm:"type:varchar(255);not null" json:"account"`           // 提现账号
	GrossAmount        money.Amount    `gorm:"type:decimal(20,2);not null;default:0" json:"gross_amount"`
	GrossCurrency      string          `gorm:"type:varchar(16)" json:"gross_currency,omitempty"`
	FeeMode            string          `gorm:"type:varchar(16)" json:"fee_mode,omitempty"`
	FeeRate            decimal.Decimal `gorm:"type:decimal(10,4);not null;default:0" json:"fee_rate"`
	FeeAmount          money.Amount    `gorm:"type:decimal(20,2);not null;default:0" json:"fee_amount"`
	FeeCurrency        string          `gorm:"type:varchar(16)" json:"fee_currency,omitempty"`
	NetAmount          money.Amount    `gorm:"type:decimal(20,2);not null;default:0" json:"net_amount"`
	NetCurrency        string          `gorm:"type:varchar(16)" json:"net_currency,omitempty"`
	DebitAmount        money.Amount    `gorm:"type:decimal(20,2);not null;default:0" json:"debit_amount"`
	DebitCurrency      string          `gorm:"type:varchar(16)" json:"debit_currency,omitempty"`
	MarketRate         decimal.Decimal `gorm:"type:decimal(20,8);not null;default:0" json:"market_rate"`
	MarkupRate         decimal.Decimal `gorm:"type:decimal(10,4);not null;default:0" json:"markup_rate"`
	EffectiveRate      decimal.Decimal `gorm:"type:decimal(20,8);not null;default:0" json:"effective_rate"`
	RateSource         string          `gorm:"type:varchar(32)" json:"rate_source,omitempty"`
	RateFetchedAt      *time.Time      `gorm:"index" json:"rate_fetched_at,omitempty"`
	Network            string          `gorm:"type:varchar(16)" json:"network,omitempty"`
	PayoutTxID         string          `gorm:"column:payout_txid;type:varchar(128);index" json:"payout_txid,omitempty"`
	PayoutReference    string          `gorm:"type:varchar(128)" json:"payout_reference,omitempty"`
	Status             string          `gorm:"type:varchar(32);not null;index" json:"status"` // 提现状态
	RejectReason       string          `gorm:"type:varchar(255)" json:"reject_reason"`        // 拒绝原因
	ProcessedBy        *uint           `gorm:"index" json:"processed_by,omitempty"`           // 审核管理员ID
	ProcessedAt        *time.Time      `gorm:"index" json:"processed_at,omitempty"`           // 审核时间
	CreatedAt          time.Time       `gorm:"index" json:"created_at"`                       // 创建时间
	UpdatedAt          time.Time       `gorm:"index" json:"updated_at"`                       // 更新时间
	DeletedAt          *time.Time      `gorm:"index" json:"-"`                                // 软删除时间

	AffiliateProfile Profile            `gorm:"foreignKey:AffiliateProfileID" json:"affiliate_profile,omitempty"` // 推广用户
	Processor        *admindomain.Admin `gorm:"foreignKey:ProcessedBy" json:"processor,omitempty"`                // 审核管理员

	// 后台审核辅助字段，不持久化。
	HasRefundedOrders        bool                   `gorm:"-" json:"has_refunded_orders"`
	RefundedCommissionAmount money.Amount           `gorm:"-" json:"refunded_commission_amount"`
	RelatedOrders            []WithdrawRelatedOrder `gorm:"-" json:"related_orders,omitempty"`
}

// TableName 指定表名
func (WithdrawRequest) TableName() string {
	return "affiliate_withdraw_requests"
}
