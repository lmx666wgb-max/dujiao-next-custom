package contract

import (
	"time"

	promotiondomain "github.com/dujiao-next/internal/modules/promotion/domain"
)

// ListFilter 定义管理端活动价列表的查询条件。
type ListFilter struct {
	ID         uint
	Name       string
	ScopeRefID uint
	IsActive   *bool
	Page       int
	PageSize   int
}

// UsageListFilter 使用记录查询条件。
type UsageListFilter struct {
	PromotionID uint
	UserID      uint
	OrderID     uint
	Status      string
	DateFrom    string
	DateTo      string
	Page        int
	PageSize    int
}

// QuotaReserveInput 下单占用活动名额的输入。
type QuotaReserveInput struct {
	PromotionID       uint
	UserID            uint
	OrderID           uint
	OrderItemID       uint
	Quantity          int
	StatDate          string
	PerOrderLimit     int
	DailyLimit        int
	PerUserTotalLimit int
	TotalQuota        int
	Now               time.Time
}

// Repository 定义 Promotion 领域所需的持久化能力。
type Repository interface {
	GetByID(id uint) (*promotiondomain.Promotion, error)
	GetActiveByProduct(productID uint, now time.Time) (*promotiondomain.Promotion, error)
	GetAllActiveByProduct(productID uint, now time.Time) ([]promotiondomain.Promotion, error)
	Create(promotion *promotiondomain.Promotion) error
	Update(promotion *promotiondomain.Promotion) error
	Delete(id uint) error
	List(filter ListFilter) ([]promotiondomain.Promotion, int64, error)

	// ReserveQuota 在事务内校验限购/总名额并占用，并发安全。
	ReserveQuota(input QuotaReserveInput) error
	// ConsumeByOrder 支付成功后将待支付占用转为已消耗（幂等）。
	ConsumeByOrder(orderID uint, now time.Time) error
	// ReleaseByOrder 取消/超时后释放占用与用户计数器（幂等）。
	ReleaseByOrder(orderID uint, now time.Time) error
	// GetUserCounter 查询用户某活动在指定周期内的占用+消耗数量。
	GetUserCounter(promotionID, userID uint, periodKey string) (int, error)
	// ListUsages 查询活动使用记录。
	ListUsages(filter UsageListFilter) ([]promotiondomain.PromotionOrderUsage, int64, error)
	// CountUsages 当前活动已占用数量（未释放）。
	CountUsages(promotionID uint) (int64, error)
}
