// Package templatevars 提供订单邮件模板与交付模板共用的变量注册表、校验和渲染器。
package templatevars

import (
	"fmt"
	"html"
	"regexp"
	"sort"
	"strings"

	"github.com/dujiao-next/internal/logger"
)

// 变量适用范围。
const (
	ScopeOrderEmail = "orderEmail"
	ScopeDelivery   = "delivery"
	ScopeBoth       = "both"
)

// SystemVariable 描述一个只读系统变量。
type SystemVariable struct {
	Key         string `json:"key"`
	LabelZh     string `json:"label_zh"`
	AppliesTo   string `json:"applies_to"`
	Sample      string `json:"sample"`
	Description string `json:"description"`
	System      bool   `json:"system"`
	Editable    bool   `json:"editable"`
	Deletable   bool   `json:"deletable"`
}

// CustomVariable 是可编辑、可删除的自定义变量，两个模板共用。
type CustomVariable struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Value     string `json:"value"`
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

var systemVariables = []SystemVariable{
	{Key: "order_no", LabelZh: "订单号", AppliesTo: ScopeBoth, Sample: "DJ202612060001", Description: "订单编号", System: true},
	{Key: "status", LabelZh: "订单状态", AppliesTo: ScopeBoth, Sample: "已支付", Description: "订单当前状态（订单邮件中按语言翻译）", System: true},
	{Key: "amount", LabelZh: "订单金额", AppliesTo: ScopeBoth, Sample: "99.00", Description: "订单总金额，不含币种符号", System: true},
	{Key: "currency", LabelZh: "币种", AppliesTo: ScopeBoth, Sample: "CNY", Description: "订单币种代码", System: true},
	{Key: "refund_amount", LabelZh: "退款金额", AppliesTo: ScopeOrderEmail, Sample: "99.00", Description: "仅已退款、部分退款场景有值", System: true},
	{Key: "refund_reason", LabelZh: "退款原因", AppliesTo: ScopeOrderEmail, Sample: "用户申请退款", Description: "仅已退款、部分退款场景有值", System: true},
	{Key: "fulfillment_info", LabelZh: "交付内容", AppliesTo: ScopeOrderEmail, Sample: "卡密：ABC-123", Description: "仅已交付（含内容）场景有值；内容过大时改为附件", System: true},
	{Key: "instructions", LabelZh: "使用说明", AppliesTo: ScopeOrderEmail, Sample: "请在 24 小时内完成兑换", Description: "仅已交付场景有值，已转为纯文本", System: true},
	{Key: "cards", LabelZh: "卡密列表", AppliesTo: ScopeDelivery, Sample: "CARD-0001\nCARD-0002", Description: "每行一条卡密", System: true},
	{Key: "card_count", LabelZh: "卡密数量", AppliesTo: ScopeDelivery, Sample: "2", Description: "卡密行数", System: true},
	{Key: "product_name", LabelZh: "商品名称", AppliesTo: ScopeBoth, Sample: "示例商品", Description: "订单中的商品名称", System: true},
	{Key: "buyer_email", LabelZh: "买家邮箱", AppliesTo: ScopeBoth, Sample: "buyer@example.com", Description: "接收通知的邮箱", System: true},
	{Key: "delivery_time", LabelZh: "交付时间", AppliesTo: ScopeBoth, Sample: "2026-12-06 12:00", Description: "交付完成时间", System: true},
	{Key: "shop_name", LabelZh: "店铺名称", AppliesTo: ScopeBoth, Sample: "喵喵小店", Description: "站点名称", System: true},
	{Key: "site_name", LabelZh: "站点名称", AppliesTo: ScopeBoth, Sample: "喵喵小店", Description: "站点名称", System: true},
	{Key: "site_url", LabelZh: "站点地址", AppliesTo: ScopeBoth, Sample: "https://example.com", Description: "站点根地址", System: true},
	{Key: "order_url", LabelZh: "订单链接", AppliesTo: ScopeBoth, Sample: "https://example.com/orders/DJ202612060001", Description: "买家查看订单的链接", System: true},
	{Key: "note", LabelZh: "备注", AppliesTo: ScopeDelivery, Sample: "请妥善保管", Description: "人工交付时填写的备注", System: true},
}

var customKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)

var tokenPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

// SystemVariables 返回系统变量副本。
func SystemVariables() []SystemVariable {
	result := make([]SystemVariable, len(systemVariables))
	copy(result, systemVariables)
	return result
}

// SystemVariablesForScope 返回指定模板可用的系统变量。
func SystemVariablesForScope(scope string) []SystemVariable {
	scope = strings.TrimSpace(scope)
	result := make([]SystemVariable, 0, len(systemVariables))
	for _, item := range systemVariables {
		if scope == "" || item.AppliesTo == ScopeBoth || item.AppliesTo == scope {
			result = append(result, item)
		}
	}
	return result
}

// SystemKeys 返回所有系统变量 key。
func SystemKeys() []string {
	return keysOf(SystemVariables())
}

// SystemKeysForScope 返回指定模板可用的系统变量 key。
func SystemKeysForScope(scope string) []string {
	return keysOf(SystemVariablesForScope(scope))
}

func keysOf(items []SystemVariable) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.Key)
	}
	return result
}

// IsSystemKey 判断 key 是否被系统占用（不区分适用范围，避免自定义变量覆盖）。
func IsSystemKey(key string) bool {
	key = strings.TrimSpace(key)
	for _, item := range systemVariables {
		if item.Key == key {
			return true
		}
	}
	return false
}

// ValidateCustomKey 校验自定义 key 的格式与系统冲突。
func ValidateCustomKey(key string) error {
	key = strings.TrimSpace(key)
	if !customKeyPattern.MatchString(key) {
		return fmt.Errorf("invalid custom variable key")
	}
	if IsSystemKey(key) {
		return fmt.Errorf("custom variable key reserved")
	}
	return nil
}

// NextCustomKey 生成下一个 custom_N。
func NextCustomKey(existing []CustomVariable) string {
	max := 0
	for _, item := range existing {
		var index int
		if _, err := fmt.Sscanf(item.Key, "custom_%d", &index); err == nil && index > max {
			max = index
		}
	}
	return fmt.Sprintf("custom_%d", max+1)
}

// NormalizeCustomVariable 归一化并校验一个自定义变量。
func NormalizeCustomVariable(input CustomVariable, existing []CustomVariable, originalKey string) (CustomVariable, error) {
	key := strings.TrimSpace(input.Key)
	if key == "" {
		key = NextCustomKey(existing)
	}
	if err := ValidateCustomKey(key); err != nil {
		return CustomVariable{}, err
	}
	label := strings.TrimSpace(input.Label)
	if label == "" {
		return CustomVariable{}, fmt.Errorf("custom variable label required")
	}
	if len([]rune(label)) > 60 {
		return CustomVariable{}, fmt.Errorf("custom variable label too long")
	}
	value := strings.TrimSpace(input.Value)
	if len([]rune(value)) > 2000 {
		return CustomVariable{}, fmt.Errorf("custom variable value too long")
	}
	originalKey = strings.TrimSpace(originalKey)
	for _, item := range existing {
		if item.Key == originalKey && originalKey != "" {
			continue
		}
		if item.Key == key {
			return CustomVariable{}, fmt.Errorf("custom variable key exists")
		}
	}
	return CustomVariable{Key: key, Label: label, Value: value}, nil
}

// ExtractKeys 提取模板中出现过的变量 key，保持首次出现顺序。
func ExtractKeys(content string) []string {
	result := make([]string, 0)
	seen := map[string]struct{}{}
	for _, match := range tokenPattern.FindAllStringSubmatch(content, -1) {
		if len(match) != 2 {
			continue
		}
		key := strings.TrimSpace(match[1])
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, key)
	}
	return result
}

// ContainsKey 判断模板是否引用了指定变量（允许 {{ key }} 空格）。
func ContainsKey(content, key string) bool {
	for _, item := range ExtractKeys(content) {
		if item == key {
			return true
		}
	}
	return false
}

// UnknownKeys 返回模板中不在 known 集合内的变量，按首次出现排序。
func UnknownKeys(content string, known []string) []string {
	knownSet := make(map[string]struct{}, len(known))
	for _, key := range known {
		knownSet[key] = struct{}{}
	}
	result := make([]string, 0)
	for _, key := range ExtractKeys(content) {
		if _, ok := knownSet[key]; !ok {
			result = append(result, key)
		}
	}
	sort.Strings(result)
	return result
}

// Options 控制渲染语义。
type Options struct {
	TrimTemplate     bool
	TrimResult       bool
	EscapeCustomHTML bool
	NewlineToBR      bool
}

// Render 单次扫描替换 {{key}}；系统变量保持原语义，自定义变量默认 HTML 转义。
func Render(content string, system map[string]string, custom []CustomVariable, options Options) (string, []string) {
	if options.TrimTemplate {
		content = strings.TrimSpace(content)
	}
	customValues := make(map[string]string, len(custom))
	for _, item := range custom {
		customValues[item.Key] = item.Value
	}
	unknown := make([]string, 0)
	seenUnknown := map[string]struct{}{}
	rendered := tokenPattern.ReplaceAllStringFunc(content, func(token string) string {
		match := tokenPattern.FindStringSubmatch(token)
		if len(match) != 2 {
			return ""
		}
		key := strings.TrimSpace(match[1])
		if value, ok := system[key]; ok {
			return value
		}
		if value, ok := customValues[key]; ok {
			if options.EscapeCustomHTML {
				value = html.EscapeString(value)
			}
			if options.NewlineToBR {
				value = strings.ReplaceAll(value, "\r\n", "\n")
				value = strings.ReplaceAll(value, "\n", "<br>")
			}
			return value
		}
		if _, seen := seenUnknown[key]; !seen {
			seenUnknown[key] = struct{}{}
			unknown = append(unknown, key)
		}
		return ""
	})
	if len(unknown) > 0 {
		logger.Warnw("template_render_unknown_variables", "keys", strings.Join(unknown, ","))
	}
	if options.TrimResult {
		rendered = strings.TrimSpace(rendered)
	}
	return rendered, unknown
}
