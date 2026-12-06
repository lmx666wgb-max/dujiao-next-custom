package settingshttp

import (
	"errors"
	"fmt"
	"strings"

	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/platform/http/ginutil"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/templatevars"

	"github.com/gin-gonic/gin"
)

// TemplateVariableSettingService 是自定义模板变量端口。
type TemplateVariableSettingService interface {
	GetTemplateCustomVariables() ([]templatevars.CustomVariable, error)
	CreateTemplateCustomVariable(input settingsapp.TemplateVariableInput) (templatevars.CustomVariable, error)
	UpdateTemplateCustomVariable(originalKey string, input settingsapp.TemplateVariableInput) (templatevars.CustomVariable, error)
	DeleteTemplateCustomVariable(key string) error
	GetOrderEmailTemplateSetting() (settingsmessaging.OrderEmailTemplateSetting, error)
}

// DeliveryTemplateReferenceReader 提供交付模板引用检查所需的只读列表。
type DeliveryTemplateReferenceReader interface {
	ListTemplates() ([]fulfillmentdomain.DeliveryTemplate, error)
}

// TemplateVariableHandler 管理模板变量与样例预览。
type TemplateVariableHandler struct {
	settings TemplateVariableSettingService
	delivery DeliveryTemplateReferenceReader
}

func NewTemplateVariableHandler(settings TemplateVariableSettingService, delivery DeliveryTemplateReferenceReader) *TemplateVariableHandler {
	if settings == nil {
		panic("settings template-variable handler: settings is nil")
	}
	return &TemplateVariableHandler{settings: settings, delivery: delivery}
}

// GetTemplateVariables 返回系统变量元数据与自定义变量。
func (h *TemplateVariableHandler) GetTemplateVariables(c *gin.Context) {
	custom, err := h.settings.GetTemplateCustomVariables()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	response.Success(c, gin.H{
		"system": templatevars.SystemVariables(),
		"custom": custom,
	})
}

// CreateTemplateVariable 新增自定义变量。
func (h *TemplateVariableHandler) CreateTemplateVariable(c *gin.Context) {
	var req settingsapp.TemplateVariableInput
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if templatevars.IsSystemKey(req.Key) {
		ginutil.RespondError(c, response.CodeBadRequest, "error.variable_key_reserved", nil)
		return
	}
	created, err := h.settings.CreateTemplateCustomVariable(req)
	if err != nil {
		h.respondVariableError(c, err)
		return
	}
	response.Success(c, created)
}

// UpdateTemplateVariable 更新自定义变量；被引用时不允许改 key。
func (h *TemplateVariableHandler) UpdateTemplateVariable(c *gin.Context) {
	originalKey := strings.TrimSpace(c.Param("key"))
	if templatevars.IsSystemKey(originalKey) {
		ginutil.RespondError(c, response.CodeBadRequest, "error.system_variable_readonly", nil)
		return
	}
	var req settingsapp.TemplateVariableInput
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	if templatevars.IsSystemKey(req.Key) {
		ginutil.RespondError(c, response.CodeBadRequest, "error.variable_key_reserved", nil)
		return
	}
	nextKey := strings.TrimSpace(req.Key)
	if nextKey != "" && nextKey != originalKey {
		locations := h.findReferences(originalKey)
		if len(locations) > 0 {
			response.Error(c, response.CodeBadRequest, inUseMessage(originalKey, locations))
			return
		}
	}
	updated, err := h.settings.UpdateTemplateCustomVariable(originalKey, req)
	if err != nil {
		h.respondVariableError(c, err)
		return
	}
	response.Success(c, updated)
}

// DeleteTemplateVariable 删除自定义变量；被引用时阻断并列出位置。
func (h *TemplateVariableHandler) DeleteTemplateVariable(c *gin.Context) {
	key := strings.TrimSpace(c.Param("key"))
	if templatevars.IsSystemKey(key) {
		ginutil.RespondError(c, response.CodeBadRequest, "error.system_variable_readonly", nil)
		return
	}
	locations := h.findReferences(key)
	if len(locations) > 0 {
		response.Error(c, response.CodeBadRequest, inUseMessage(key, locations))
		return
	}
	if err := h.settings.DeleteTemplateCustomVariable(key); err != nil {
		h.respondVariableError(c, err)
		return
	}
	response.Success(c, gin.H{"deleted": true})
}

// TemplateVariablePreviewRequest 样例预览请求。
type TemplateVariablePreviewRequest struct {
	Scope   string `json:"scope"`
	Subject string `json:"subject"`
	Content string `json:"content"`
}

// PreviewTemplateVariables 使用系统示例值与自定义变量值渲染模板。
func (h *TemplateVariableHandler) PreviewTemplateVariables(c *gin.Context) {
	var req TemplateVariablePreviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}
	scope := strings.TrimSpace(req.Scope)
	if scope != templatevars.ScopeOrderEmail && scope != templatevars.ScopeDelivery {
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", nil)
		return
	}
	custom, err := h.settings.GetTemplateCustomVariables()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	system := make(map[string]string, len(templatevars.SystemVariablesForScope(scope)))
	for _, item := range templatevars.SystemVariablesForScope(scope) {
		system[item.Key] = item.Sample
	}
	options := templatevars.Options{TrimTemplate: true, TrimResult: true, EscapeCustomHTML: true, NewlineToBR: true}
	subject, subjectUnknown := templatevars.Render(req.Subject, system, custom, options)
	body, bodyUnknown := templatevars.Render(req.Content, system, custom, options)
	unknown := append(subjectUnknown, bodyUnknown...)
	response.Success(c, gin.H{
		"subject":  subject,
		"body":     body,
		"warnings": uniqueStrings(unknown),
	})
}

func (h *TemplateVariableHandler) respondVariableError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, settingsapp.ErrTemplateVariableNotFound):
		ginutil.RespondError(c, response.CodeNotFound, "error.variable_not_found", nil)
	case errors.Is(err, settingsapp.ErrTemplateVariableReserved):
		ginutil.RespondError(c, response.CodeBadRequest, "error.variable_key_reserved", nil)
	case errors.Is(err, settingsapp.ErrTemplateVariableExists):
		ginutil.RespondError(c, response.CodeBadRequest, "error.variable_key_exists", nil)
	case errors.Is(err, settingsapp.ErrTemplateVariableInvalid):
		ginutil.RespondError(c, response.CodeBadRequest, "error.variable_invalid", err)
	default:
		ginutil.RespondError(c, response.CodeInternal, "error.settings_save_failed", err)
	}
}

func (h *TemplateVariableHandler) findReferences(key string) []string {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil
	}
	locations := make([]string, 0)
	if setting, err := h.settings.GetOrderEmailTemplateSetting(); err == nil {
		scenes := []struct {
			name string
			data settingsmessaging.OrderEmailSceneTemplate
		}{
			{"默认", setting.Templates.Default},
			{"已支付", setting.Templates.Paid},
			{"已交付（无内容）", setting.Templates.Delivered},
			{"已交付（含内容）", setting.Templates.DeliveredWithContent},
			{"已退款", setting.Templates.Refunded},
			{"部分退款", setting.Templates.PartiallyRefunded},
		}
		for _, scene := range scenes {
			for _, locale := range []struct {
				name string
				data settingsmessaging.OrderEmailLocalizedTemplate
			}{
				{"简体中文", scene.data.ZHCN},
				{"繁体中文", scene.data.ZHTW},
				{"English", scene.data.ENUS},
			} {
				if templatevars.ContainsKey(locale.data.Subject, key) {
					locations = append(locations, fmt.Sprintf("订单邮件模板·%s·%s·主题", scene.name, locale.name))
				}
				if templatevars.ContainsKey(locale.data.Body, key) {
					locations = append(locations, fmt.Sprintf("订单邮件模板·%s·%s·正文", scene.name, locale.name))
				}
			}
		}
	}
	if h.delivery != nil {
		if templates, err := h.delivery.ListTemplates(); err == nil {
			for _, item := range templates {
				if templatevars.ContainsKey(item.Content, key) {
					locations = append(locations, fmt.Sprintf("交付模板「%s」", item.Name))
				}
			}
		}
	}
	return locations
}

func inUseMessage(key string, locations []string) string {
	limit := len(locations)
	if limit > 5 {
		limit = 5
	}
	text := fmt.Sprintf("变量 {{%s}} 仍被引用，无法删除或改 key：%s", key, strings.Join(locations[:limit], "；"))
	if len(locations) > limit {
		text += fmt.Sprintf(" 等 %d 处", len(locations))
	}
	return text + "。请先删除模板中的引用。"
}

func uniqueStrings(items []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}
