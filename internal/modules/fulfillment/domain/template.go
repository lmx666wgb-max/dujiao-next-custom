package domain

import (
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dujiao-next/internal/shared/jsonslice"
)

var templateTokenPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

// KnownTemplateVariables 系统内置变量。
var KnownTemplateVariables = []string{
	"cards", "card_count", "product_name", "order_no", "buyer_email",
	"delivery_time", "shop_name", "order_url", "note",
}

// IsKnownTemplateVariable 判断变量是否由系统提供。
func IsKnownTemplateVariable(key string) bool {
	for _, item := range KnownTemplateVariables {
		if item == key {
			return true
		}
	}
	return false
}

// UnknownTemplateVariables 返回模板中系统不认识的变量名。
func UnknownTemplateVariables(content string) []string {
	result := make([]string, 0)
	seen := map[string]struct{}{}
	for _, match := range templateTokenPattern.FindAllStringSubmatch(content, -1) {
		if len(match) != 2 {
			continue
		}
		key := match[1]
		if IsKnownTemplateVariable(key) {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, key)
	}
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
