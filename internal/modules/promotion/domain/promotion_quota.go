package domain

import "time"

const (
	PromotionUsageStatusLocked   = "locked"
	PromotionUsageStatusConsumed = "consumed"
	PromotionUsageStatusReleased = "released"
)

// PromotionOrderUsage 活动价占用/消耗明细。待支付订单占用名额，取消或超时释放，支付成功后计入消耗。
type PromotionOrderUsage struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	PromotionID uint      `gorm:"not null;index:idx_promo_usage_user_day,priority:1;index:idx_promo_usage_order;index:idx_promo_usage_item;index:idx_promo_usage_status,priority:1" json:"promotion_id"`
	UserID      uint      `gorm:"not null;index:idx_promo_usage_user_day,priority:2;index" json:"user_id"`
	OrderID     uint      `gorm:"not null;index:idx_promo_usage_order,priority:2" json:"order_id"`
	OrderItemID uint      `gorm:"not null;index:idx_promo_usage_item,priority:2" json:"order_item_id"`
	Quantity    int       `gorm:"not null;default:0" json:"quantity"`
	StatDate    string    `gorm:"type:varchar(10);not null;index:idx_promo_usage_user_day,priority:3" json:"stat_date"`
	Status      string    `gorm:"type:varchar(16);not null;index:idx_promo_usage_status,priority:2" json:"status"`
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (PromotionOrderUsage) TableName() string { return "promotion_order_usages" }

// PromotionUserCounter 用户活动价累计用量计数器，period_key 为 daily:YYYY-MM-DD 或 total。
type PromotionUserCounter struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	PromotionID uint      `gorm:"not null;uniqueIndex:idx_promo_user_counter_key,priority:1" json:"promotion_id"`
	UserID      uint      `gorm:"not null;uniqueIndex:idx_promo_user_counter_key,priority:2" json:"user_id"`
	PeriodKey   string    `gorm:"type:varchar(32);not null;uniqueIndex:idx_promo_user_counter_key,priority:3" json:"period_key"`
	Quantity    int       `gorm:"not null;default:0" json:"quantity"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (PromotionUserCounter) TableName() string { return "promotion_user_counters" }

// ActivityLocation 活动统计时区，每日限购按北京时间 0 点重置。
var ActivityLocation = time.FixedZone("Asia/Shanghai", 8*60*60)

// StatDate 返回活动统计日期 YYYY-MM-DD（北京时间）。
func StatDate(now time.Time) string {
	return now.In(ActivityLocation).Format("2006-01-02")
}

// DailyPeriodKey 返回每日计数器 key。
func DailyPeriodKey(statDate string) string { return "daily:" + statDate }

// TotalPeriodKey 返回累计计数器 key。
func TotalPeriodKey() string { return "total" }
