package domain

import (
	"strings"
	"time"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

// PayloadMaxPreviewLines 发货内容截断阈值（API 响应）
const PayloadMaxPreviewLines = 100

// PayloadMaxEmailLines 邮件内嵌发货内容的最大行数，超过则转为附件
const PayloadMaxEmailLines = 20

// ShouldAttachFulfillmentPayload 判断发货内容是否应以邮件附件形式发送
func ShouldAttachFulfillmentPayload(payload string) bool {
	if payload == "" {
		return false
	}
	return len(strings.Split(payload, "\n")) > PayloadMaxEmailLines
}

// Fulfillment 发货记录表
type Fulfillment struct {
	ID               uint         `gorm:"primarykey" json:"id"`                            // 主键
	OrderID          uint         `gorm:"uniqueIndex;not null" json:"order_id"`            // 订单ID
	Type             string       `gorm:"not null" json:"type"`                            // 发货类型（auto/manual）
	Status           string       `gorm:"not null" json:"status"`                          // 发货状态（pending/delivered）
	Payload          string       `gorm:"type:text" json:"payload"`                        // 发货内容
	PayloadLineCount int          `gorm:"-" json:"payload_line_count"`                     // 发货内容总行数（非持久化，API 返回时填充）
	CardsText        string       `gorm:"type:text" json:"cards_text"`                     // 后台原始卡密文本，仅后台接口返回
	CurrentVersion   int          `gorm:"not null;default:1" json:"current_version"`       // 当前版本号
	TemplateID       *uint        `gorm:"index" json:"template_id,omitempty"`              // 使用的模板ID快照
	TemplateVersion  int          `gorm:"not null;default:0" json:"template_version"`      // 模板版本快照
	TemplateName     string       `gorm:"type:varchar(120)" json:"template_name"`          // 模板名称快照
	TemplateFallback bool         `gorm:"not null;default:false" json:"template_fallback"` // 是否使用了兜底模板
	LogisticsJSON    jsonmap.JSON `gorm:"type:json" json:"delivery_data"`                  // 结构化发货信息
	DeliveredBy      *uint        `gorm:"index" json:"delivered_by,omitempty"`             // 发货管理员ID
	DeliveredAt      *time.Time   `gorm:"index" json:"delivered_at,omitempty"`             // 发货时间
	CreatedAt        time.Time    `gorm:"index" json:"created_at"`                         // 创建时间
	UpdatedAt        time.Time    `gorm:"index" json:"updated_at"`                         // 更新时间
	DeletedAt        *time.Time   `gorm:"index" json:"-"`                                  // 软删除时间
}

// TruncatePayload 计算 payload 行数并截断到 maxLines 行，用于 API 响应防止前端渲染崩溃。
func (f *Fulfillment) TruncatePayload(maxLines int) {
	if f == nil || f.Payload == "" {
		return
	}
	lines := strings.Split(f.Payload, "\n")
	f.PayloadLineCount = len(lines)
	if len(lines) > maxLines {
		f.Payload = strings.Join(lines[:maxLines], "\n")
	}
}

// TableName 指定表名
func (Fulfillment) TableName() string {
	return "fulfillments"
}

// FulfillmentRevision 发货内容版本快照。只供后台查看，买家接口不返回历史。
type FulfillmentRevision struct {
	ID              uint      `gorm:"primarykey" json:"id"`
	FulfillmentID   uint      `gorm:"not null;index" json:"fulfillment_id"`
	OrderID         uint      `gorm:"not null;index" json:"order_id"`
	Version         int       `gorm:"not null" json:"version"`
	Payload         string    `gorm:"type:text" json:"payload"`
	CardsText       string    `gorm:"type:text" json:"cards_text"`
	TemplateID      *uint     `gorm:"index" json:"template_id,omitempty"`
	TemplateVersion int       `gorm:"not null;default:0" json:"template_version"`
	TemplateName    string    `gorm:"type:varchar(120)" json:"template_name"`
	ChangeNote      string    `gorm:"type:varchar(255)" json:"change_note"`
	ChangedBy       *uint     `gorm:"index" json:"changed_by,omitempty"`
	CreatedAt       time.Time `gorm:"index" json:"created_at"`
}

func (FulfillmentRevision) TableName() string {
	return "fulfillment_revisions"
}
