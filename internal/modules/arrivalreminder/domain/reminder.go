package domain

import "time"

const (
	ReminderStatusActive   = "active"
	ReminderStatusNotified = "notified"
	ReminderStatusCanceled = "canceled"
)

// Reminder 是一条用户对指定商品的到货提醒订阅。
// 同一用户 + 商品唯一，补货邮件成功发送一次后即转为 notified。
type Reminder struct {
	ID            uint       `gorm:"primarykey" json:"id"`
	UserID        uint       `gorm:"not null;uniqueIndex:idx_product_arrival_user_product" json:"user_id"`
	ProductID     uint       `gorm:"not null;uniqueIndex:idx_product_arrival_user_product;index" json:"product_id"`
	Email         string     `gorm:"size:255;not null" json:"-"`
	Locale        string     `gorm:"size:16;not null;default:'zh-CN'" json:"locale"`
	Status        string     `gorm:"size:20;not null;default:'active';index" json:"status"`
	NotifiedAt    *time.Time `json:"notified_at,omitempty"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (Reminder) TableName() string {
	return "product_arrival_reminders"
}
