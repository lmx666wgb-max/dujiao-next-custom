package application

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/dujiao-next/internal/logger"
	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/jsonslice"
	"github.com/dujiao-next/internal/shared/templatevars"
)

var templateTokenPattern = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_]+)\s*\}\}`)

// TemplateInput 模板创建/更新输入。
type TemplateInput struct {
	ID            uint
	Name          string
	ScopeType     string
	ScopeIDs      []uint
	DeliveryTypes []string
	Content       string
	IsDefault     bool
	Enabled       bool
	AdminID       uint
}

// TemplateListInput 模板列表筛选。
type TemplateListInput struct {
	Page     int
	PageSize int
	Search   string
	Enabled  *bool
}

// TemplatePreviewInput 模板预览输入。
type TemplatePreviewInput struct {
	TemplateID   uint
	Content      string
	OrderID      uint
	CardsText    string
	DeliveryData jsonmap.JSON
	Payload      string
}

// TemplatePreviewResult 模板预览结果。
type TemplatePreviewResult struct {
	Content   string                              `json:"content"`
	Warnings  []string                            `json:"warnings"`
	Template  *fulfillmentdomain.DeliveryTemplate `json:"template"`
	Variables map[string]string                   `json:"variables"`
}

// ListTemplates 返回后台模板列表。
func (s *Service) ListTemplates(input TemplateListInput) ([]fulfillmentdomain.DeliveryTemplate, int64, error) {
	all, err := s.fulfillmentRepo.ListTemplates()
	if err != nil {
		return nil, 0, err
	}
	search := strings.ToLower(strings.TrimSpace(input.Search))
	filtered := make([]fulfillmentdomain.DeliveryTemplate, 0, len(all))
	for _, item := range all {
		if input.Enabled != nil && item.Enabled != *input.Enabled {
			continue
		}
		if search != "" && !strings.Contains(strings.ToLower(item.Name), search) && !strings.Contains(strings.ToLower(item.Content), search) {
			continue
		}
		filtered = append(filtered, item)
	}
	total := int64(len(filtered))
	page := input.Page
	if page < 1 {
		page = 1
	}
	pageSize := input.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= len(filtered) {
		return []fulfillmentdomain.DeliveryTemplate{}, total, nil
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return filtered[start:end], total, nil
}

// GetTemplate 获取模板。
func (s *Service) GetTemplate(id uint) (*fulfillmentdomain.DeliveryTemplate, error) {
	if id == 0 {
		return nil, ErrTemplateInvalid
	}
	template, err := s.fulfillmentRepo.GetTemplateByID(id)
	if err != nil {
		return nil, err
	}
	if template == nil {
		return nil, ErrTemplateNotFound
	}
	return template, nil
}

// CreateTemplate 创建模板。
func (s *Service) CreateTemplate(input TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error) {
	template, err := buildTemplate(input)
	if err != nil {
		return nil, err
	}
	if template.IsDefault {
		if err := s.fulfillmentRepo.ClearDefaultTemplates(); err != nil {
			return nil, err
		}
	}
	if err := s.fulfillmentRepo.CreateTemplate(template); err != nil {
		return nil, err
	}
	return template, nil
}

// UpdateTemplate 更新模板；每次保存版本号 +1。
func (s *Service) UpdateTemplate(input TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error) {
	existing, err := s.GetTemplate(input.ID)
	if err != nil {
		return nil, err
	}
	template, err := buildTemplate(input)
	if err != nil {
		return nil, err
	}
	template.ID = existing.ID
	template.CreatedAt = existing.CreatedAt
	template.CreatedBy = existing.CreatedBy
	template.Version = existing.Version + 1
	if template.IsDefault {
		if err := s.fulfillmentRepo.ClearDefaultTemplates(); err != nil {
			return nil, err
		}
	}
	if err := s.fulfillmentRepo.UpdateTemplate(template); err != nil {
		return nil, err
	}
	return template, nil
}

// DeleteTemplate 删除模板；历史交付保留快照。
func (s *Service) DeleteTemplate(id uint) error {
	if id == 0 {
		return ErrTemplateInvalid
	}
	if _, err := s.GetTemplate(id); err != nil {
		return err
	}
	return s.fulfillmentRepo.DeleteTemplate(id)
}

// PreviewTemplate 用订单数据渲染模板，不落库。
func (s *Service) PreviewTemplate(input TemplatePreviewInput) (*TemplatePreviewResult, error) {
	order, err := s.orderStore.GetByID(input.OrderID)
	if err != nil {
		return nil, ErrOrderFetchFailed
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}
	template, err := s.resolvePreviewTemplate(input)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	variables := s.buildTemplateVariables(order, strings.TrimSpace(input.CardsText), normalizeManualDeliveryData(input.DeliveryData), now)
	content, warnings := s.renderTemplateContent(template.Content, variables)
	if strings.TrimSpace(content) == "" {
		return nil, ErrTemplateInvalid
	}
	return &TemplatePreviewResult{
		Content:   content,
		Warnings:  warnings,
		Template:  template,
		Variables: s.mergeTemplateVariablesForPreview(variables),
	}, nil
}

func (s *Service) resolvePreviewTemplate(input TemplatePreviewInput) (*fulfillmentdomain.DeliveryTemplate, error) {
	if input.TemplateID > 0 {
		return s.GetTemplate(input.TemplateID)
	}
	content := strings.TrimSpace(input.Content)
	if content == "" {
		return nil, ErrTemplateInvalid
	}
	return &fulfillmentdomain.DeliveryTemplate{Content: content}, nil
}

// BuildTemplateVariables 暴露给后台表单做变量提示。
func (s *Service) BuildTemplateVariables(order *orderdomain.Order, cardsText string, deliveryData jsonmap.JSON) map[string]string {
	return s.buildTemplateVariables(order, cardsText, deliveryData, time.Now())
}

func buildTemplate(input TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" || len([]rune(name)) > 120 {
		return nil, ErrTemplateInvalid
	}
	scopeType := strings.TrimSpace(input.ScopeType)
	if scopeType == "" {
		scopeType = fulfillmentdomain.TemplateScopeAll
	}
	switch scopeType {
	case fulfillmentdomain.TemplateScopeAll, fulfillmentdomain.TemplateScopeCategory, fulfillmentdomain.TemplateScopeProduct:
	default:
		return nil, ErrTemplateInvalid
	}
	scopeIDs := uniqueUintList(input.ScopeIDs)
	if scopeType != fulfillmentdomain.TemplateScopeAll && len(scopeIDs) == 0 {
		return nil, ErrTemplateInvalid
	}
	if scopeType == fulfillmentdomain.TemplateScopeAll {
		scopeIDs = nil
	}
	deliveryTypes := normalizeDeliveryTypes(input.DeliveryTypes)
	if len(deliveryTypes) == 0 {
		return nil, ErrTemplateInvalid
	}
	content := strings.TrimSpace(input.Content)
	if content == "" {
		return nil, ErrTemplateInvalid
	}
	isDefault := input.IsDefault
	if isDefault && scopeType != fulfillmentdomain.TemplateScopeAll {
		return nil, ErrTemplateInvalid
	}
	now := time.Now()
	return &fulfillmentdomain.DeliveryTemplate{
		Name:          name,
		ScopeType:     scopeType,
		ScopeIDs:      jsonslice.Uints(scopeIDs),
		DeliveryTypes: jsonslice.Strings(deliveryTypes),
		Content:       content,
		IsDefault:     isDefault,
		Enabled:       input.Enabled,
		Version:       1,
		CreatedBy:     input.AdminID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func normalizeDeliveryTypes(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.ToLower(strings.TrimSpace(raw))
		switch value {
		case "auto", "manual", "upstream":
		default:
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func uniqueUintList(values []uint) []uint {
	seen := map[uint]struct{}{}
	result := make([]uint, 0, len(values))
	for _, value := range values {
		if value == 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

// ResolveTemplate 按商品 > 分类 > 全店默认匹配模板。
func (s *Service) ResolveTemplate(order *orderdomain.Order, deliveryType string) *fulfillmentdomain.DeliveryTemplate {
	if order == nil {
		return nil
	}
	templates, err := s.fulfillmentRepo.ListTemplates()
	if err != nil {
		return nil
	}
	productIDs := orderProductIDs(order)
	categoryIDs := s.orderCategoryIDs(productIDs)
	bestScore := -1
	var best *fulfillmentdomain.DeliveryTemplate
	for i := range templates {
		item := &templates[i]
		if !item.Enabled || !item.HasDeliveryType(deliveryType) {
			continue
		}
		score := 0
		switch item.ScopeType {
		case fulfillmentdomain.TemplateScopeProduct:
			for _, id := range productIDs {
				if item.HasScopeID(id) {
					score = 300
					break
				}
			}
		case fulfillmentdomain.TemplateScopeCategory:
			for _, id := range categoryIDs {
				if item.HasScopeID(id) {
					score = 200
					break
				}
			}
		case fulfillmentdomain.TemplateScopeAll:
			score = 100
		}
		if score == 0 {
			continue
		}
		if item.IsDefault {
			score += 10
		}
		if score > bestScore || (score == bestScore && best != nil && item.UpdatedAt.After(best.UpdatedAt)) {
			bestScore = score
			best = item
		}
	}
	return best
}

func (s *Service) orderCategoryIDs(productIDs []uint) []uint {
	if s.productStore == nil || len(productIDs) == 0 {
		return nil
	}
	products, err := s.productStore.ListByIDs(productIDs)
	if err != nil {
		return nil
	}
	seen := map[uint]struct{}{}
	result := make([]uint, 0, len(products))
	for _, item := range products {
		if item.CategoryID == 0 {
			continue
		}
		if _, ok := seen[item.CategoryID]; ok {
			continue
		}
		seen[item.CategoryID] = struct{}{}
		result = append(result, item.CategoryID)
	}
	return result
}

func orderProductIDs(order *orderdomain.Order) []uint {
	if order == nil {
		return nil
	}
	seen := map[uint]struct{}{}
	result := make([]uint, 0, len(order.Items))
	for _, item := range order.Items {
		if item.ProductID == 0 {
			continue
		}
		if _, ok := seen[item.ProductID]; ok {
			continue
		}
		seen[item.ProductID] = struct{}{}
		result = append(result, item.ProductID)
	}
	return result
}

func (s *Service) buildTemplateVariables(order *orderdomain.Order, cardsText string, deliveryData jsonmap.JSON, now time.Time) map[string]string {
	variables := map[string]string{}
	if order != nil {
		variables["order_no"] = order.OrderNo
		variables["status"] = strings.TrimSpace(order.Status)
		variables["amount"] = order.TotalAmount.String()
		variables["currency"] = strings.TrimSpace(order.Currency)
		variables["delivery_time"] = now.Format("2006-01-02 15:04")
		variables["product_name"] = orderProductName(order)
		variables["buyer_email"] = s.orderBuyerEmail(order)
		brand, _ := s.settingService.GetSiteBrand()
		variables["shop_name"] = brand.SiteName
		variables["site_name"] = brand.SiteName
		variables["site_url"] = brand.SiteURL
		if brand.SiteURL != "" {
			orderPath := "/orders/" + order.OrderNo
			if order.UserID == 0 {
				orderPath = "/guest/orders/" + order.OrderNo
			}
			variables["order_url"] = strings.TrimRight(brand.SiteURL, "/") + orderPath
		}
	}
	variables["cards"] = cardsText
	variables["card_count"] = fmt.Sprintf("%d", countCardLines(cardsText))
	if note, ok := deliveryData["note"].(string); ok {
		variables["note"] = strings.TrimSpace(note)
	}
	for key, raw := range deliveryData {
		if key == "note" || key == "entries" {
			continue
		}
		value := strings.TrimSpace(toStringValue(raw))
		if value != "" {
			variables[key] = value
		}
	}
	return variables
}

func (s *Service) orderBuyerEmail(order *orderdomain.Order) string {
	if order == nil {
		return ""
	}
	if strings.TrimSpace(order.GuestEmail) != "" {
		return strings.TrimSpace(order.GuestEmail)
	}
	if order.UserID == 0 || s.userStore == nil {
		return ""
	}
	user, err := s.userStore.GetByID(order.UserID)
	if err != nil || user == nil {
		return ""
	}
	return strings.TrimSpace(user.Email)
}

func orderProductName(order *orderdomain.Order) string {
	if order == nil {
		return ""
	}
	names := make([]string, 0, len(order.Items))
	seen := map[string]struct{}{}
	for _, item := range order.Items {
		name := localizedTitle(item.TitleJSON, order.GuestLocale)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	if len(names) > 3 {
		names = append(names[:3], "等")
	}
	return strings.Join(names, "、")
}

func localizedTitle(value jsonmap.JSON, locale string) string {
	if len(value) == 0 {
		return ""
	}
	keys := []string{strings.TrimSpace(locale), "zh-CN", "zh-TW", "en-US", "en"}
	for _, key := range keys {
		if key == "" {
			continue
		}
		if text, ok := value[key].(string); ok && strings.TrimSpace(text) != "" {
			return strings.TrimSpace(text)
		}
	}
	for _, raw := range value {
		if text, ok := raw.(string); ok && strings.TrimSpace(text) != "" {
			return strings.TrimSpace(text)
		}
	}
	return ""
}

func countCardLines(cardsText string) int {
	count := 0
	for _, line := range strings.Split(cardsText, "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count
}

// CustomTemplateVariableKeys 返回全局自定义变量 key，供后台未知变量提示排除。
func (s *Service) CustomTemplateVariableKeys() []string {
	variables := s.templateCustomVariables()
	keys := make([]string, 0, len(variables))
	for _, item := range variables {
		keys = append(keys, item.Key)
	}
	return keys
}

// templateCustomVariables 读取全局自定义变量；读取失败时降级为空，不阻断交付。
func (s *Service) templateCustomVariables() []templatevars.CustomVariable {
	if s == nil || s.settingService == nil {
		return nil
	}
	variables, err := s.settingService.GetTemplateCustomVariables()
	if err != nil {
		logger.Warnw("fulfillment_template_custom_variables_load_failed", "error", err)
		return nil
	}
	return variables
}

func (s *Service) renderTemplateContent(content string, variables map[string]string) (string, []string) {
	return templatevars.Render(content, variables, s.templateCustomVariables(), templatevars.Options{
		TrimTemplate:     false,
		TrimResult:       true,
		EscapeCustomHTML: true,
		NewlineToBR:      true,
	})
}

func (s *Service) mergeTemplateVariablesForPreview(variables map[string]string) map[string]string {
	result := make(map[string]string, len(variables))
	for key, value := range variables {
		result[key] = value
	}
	for _, item := range s.templateCustomVariables() {
		result[item.Key] = item.Value
	}
	return result
}

// RenderTemplateContent 保留包级入口，供测试或外部只读调用；实际模板渲染走 Service 以合并自定义变量。
func RenderTemplateContent(content string, variables map[string]string) (string, []string) {
	return templatevars.Render(content, variables, nil, templatevars.Options{
		TrimTemplate: false,
		TrimResult:   true,
	})
}
