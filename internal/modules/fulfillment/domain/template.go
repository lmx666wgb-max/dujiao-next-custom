package domain

import (
	"sort"
	"strings"
	"time"

	"github.com/dujiao-next/internal/shared/jsonslice"
	"github.com/dujiao-next/internal/shared/templatevars"
)

// KnownTemplateVariables 系统内置变量。
var KnownTemplateVariables = templatevars.SystemKeysForScope(templatevars.ScopeDelivery)

// IsKnownTemplateVariable 判断变量是否由系统提供。
func IsKnownTemplateVariable(key string) bool {
	return templatevars.IsSystemKey(key)
}

// UnknownTemplateVariables 返回模板中系统不认识的变量名。
func UnknownTemplateVariables(content string) []string {
	return UnknownTemplateVariablesWithKnown(content, nil)
}

// UnknownTemplateVariablesWithKnown 返回模板中不在系统变量和 extra 内的变量名。
func UnknownTemplateVariablesWithKnown(content string, extra []string) []string {
	known := make([]string, 0, len(KnownTemplateVariables)+len(extra))
	known = append(known, KnownTemplateVariables...)
	known = append(known, extra...)
	result := templatevars.UnknownKeys(content, known)
	sort.Strings(result)
	return result
}

// 模板适用范围。
const (
	TemplateScopeAll      = "all"
	TemplateScopeCategory = "category"
	TemplateScopeProduct  = "product"
)

// DeliveryTemplate 交付内容模板。
type DeliveryTemplate struct {
	ID            uint              `gorm:"primarykey" json:"id"`
	Name          string            `gorm:"type:varchar(120);not null" json:"name"`
	ScopeType     string            `gorm:"type:varchar(20);not null;default:'all';index" json:"scope_type"`
	ScopeIDs      jsonslice.Uints   `gorm:"type:json" json:"scope_ids"`
	DeliveryTypes jsonslice.Strings `gorm:"type:json" json:"delivery_types"`
	Content       string            `gorm:"type:text;not null" json:"content"`
	IsDefault     bool              `gorm:"not null;default:false;index" json:"is_default"`
	Enabled       bool              `gorm:"not null;default:true;index" json:"enabled"`
	Version       int               `gorm:"not null;default:1" json:"version"`
	CreatedBy     uint              `gorm:"index;not null;default:0" json:"created_by"`
	CreatedAt     time.Time         `gorm:"index" json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	DeletedAt     *time.Time        `gorm:"index" json:"-"`
}

func (DeliveryTemplate) TableName() string {
	return "delivery_templates"
}

// HasDeliveryType 判断模板是否适用于指定交付类型。
func (t *DeliveryTemplate) HasDeliveryType(deliveryType string) bool {
	if t == nil {
		return false
	}
	for _, item := range t.DeliveryTypes {
		if strings.EqualFold(strings.TrimSpace(item), strings.TrimSpace(deliveryType)) {
			return true
		}
	}
	return false
}

// HasScopeID 判断模板是否覆盖指定商品/分类。
func (t *DeliveryTemplate) HasScopeID(id uint) bool {
	if t == nil || id == 0 {
		return false
	}
	for _, item := range t.ScopeIDs {
		if item == id {
			return true
		}
	}
	return false
}
