package smtp

import (
	"fmt"

	"github.com/dujiao-next/internal/shared/templatevars"
)

// renderTemplate 渲染 {{variable}} 模板，保持既有邮件渲染语义。
func renderTemplate(tmpl string, variables map[string]interface{}) string {
	system := make(map[string]string, len(variables))
	for key, value := range variables {
		system[key] = fmt.Sprintf("%v", value)
	}
	rendered, _ := templatevars.Render(tmpl, system, nil, templatevars.Options{
		TrimTemplate: true,
		TrimResult:   false,
	})
	return rendered
}

// renderTemplateWithCustom 渲染系统变量与全局自定义变量。
func renderTemplateWithCustom(tmpl string, variables map[string]interface{}, custom []templatevars.CustomVariable) string {
	system := make(map[string]string, len(variables))
	for key, value := range variables {
		system[key] = fmt.Sprintf("%v", value)
	}
	rendered, _ := templatevars.Render(tmpl, system, custom, templatevars.Options{
		TrimTemplate:     true,
		TrimResult:       false,
		EscapeCustomHTML: true,
		NewlineToBR:      true,
	})
	return rendered
}
