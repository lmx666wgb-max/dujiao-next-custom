package domain

import (
	"strings"
	"time"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
)

// NormalizeCode 归一化外部输入的推广码，并限制为持久化字段允许的长度。
func NormalizeCode(raw string) string {
	code := strings.TrimSpace(raw)
	if code == "" {
		return ""
	}
	if len(code) > 32 {
		return code[:32]
	}
	return code
}

// Profile 推广返利用户档案
type Profile struct {
	ID            uint   `gorm:"primarykey" json:"id"`                              // 主键
	UserID        uint   `gorm:"not null;uniqueIndex" json:"user_id"`               // 用户ID
	AffiliateCode string `gorm:"type:varchar(32);not null;uniqueIndex" json:"code"` // 联盟短ID
	Status        string `gorm:"type:varchar(20);not null;index" json:"status"`     // 状态
	// 提现风控：连续提交非整数金额达到 3 次后禁用提现，合法整数请求或管理员解封后清零。
	WithdrawRiskStrikes int        `gorm:"not null;default:0" json:"withdraw_risk_strikes"`
	WithdrawDisabled    bool       `gorm:"not null;default:false;index" json:"withdraw_disabled"`
	WithdrawDisabledAt  *time.Time `json:"withdraw_disabled_at,omitempty"`
	CreatedAt           time.Time  `gorm:"index" json:"created_at"` // 创建时间
	UpdatedAt           time.Time  `gorm:"index" json:"updated_at"` // 更新时间
	DeletedAt           *time.Time `gorm:"index" json:"-"`          // 软删除时间

	User userdomain.User `gorm:"foreignKey:UserID" json:"user,omitempty"` // 用户信息
}

// TableName 指定表名
func (Profile) TableName() string {
	return "affiliate_profiles"
}

// WithdrawRiskEvent 提现金额风控事件，保留用户原始提交值便于后台追溯。
type WithdrawRiskEvent struct {
	ID                 uint      `gorm:"primarykey" json:"id"`
	AffiliateProfileID uint      `gorm:"not null;index" json:"affiliate_profile_id"`
	UserID             uint      `gorm:"not null;index" json:"user_id"`
	RawAmount          string    `gorm:"type:varchar(64);not null" json:"raw_amount"`
	StrikeNo           int       `gorm:"not null" json:"strike_no"`
	Disabled           bool      `gorm:"not null;default:false" json:"disabled"`
	Reason             string    `gorm:"type:varchar(64);not null" json:"reason"`
	CreatedAt          time.Time `gorm:"index" json:"created_at"`
}

// TableName 指定表名
func (WithdrawRiskEvent) TableName() string {
	return "affiliate_withdraw_risk_events"
}
