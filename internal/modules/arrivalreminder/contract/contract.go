package contract

import (
	"context"
	"time"

	"github.com/dujiao-next/internal/modules/arrivalreminder/domain"
)

// ProductAvailability 是补货巡检需要的商品快照，只暴露邮件必需字段。
type ProductAvailability struct {
	ID      uint
	Slug    string
	Title   map[string]string
	Active  bool
	InStock bool
}

// Repository 持久化用户到货提醒订阅。
type Repository interface {
	UpsertActive(ctx context.Context, userID, productID uint, email, locale string) error
	Disable(ctx context.Context, userID, productID uint) error
	ListSubscribedProductIDs(ctx context.Context, userID uint, productIDs []uint) ([]uint, error)
	ListPending(ctx context.Context, checkedBefore time.Time, limit int) ([]domain.Reminder, error)
	MarkChecked(ctx context.Context, reminderID uint, checkedAt time.Time) error
	MarkNotified(ctx context.Context, reminderID uint, notifiedAt time.Time) error
}

// ProductReader 读取商品当前上架与库存状态。
type ProductReader interface {
	GetAvailability(ctx context.Context, productID uint) (ProductAvailability, error)
}

// EmailSender 复用系统 SMTP 配置发送纯文本邮件。
type EmailSender interface {
	SendCustomEmail(toEmail, subject, body string) error
}

// BrandReader 读取当前站点品牌，用于邮件标题和正文。
type BrandReader interface {
	GetBrand() (siteName, siteURL string, err error)
}
