package settingsmessaging

import (
	"fmt"
	"strings"

	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/templatevars"
)

const templateCustomVarsField = "variables"

// DecodeTemplateCustomVariables 解析全局自定义模板变量；坏数据逐项跳过。
func DecodeTemplateCustomVariables(raw jsonmap.JSON) []templatevars.CustomVariable {
	if raw == nil {
		return []templatevars.CustomVariable{}
	}
	items, ok := raw[templateCustomVarsField].([]interface{})
	if !ok {
		if typed, ok := raw[templateCustomVarsField].([]map[string]interface{}); ok {
			items = make([]interface{}, 0, len(typed))
			for _, item := range typed {
				items = append(items, item)
			}
		} else {
			return []templatevars.CustomVariable{}
		}
	}
	result := make([]templatevars.CustomVariable, 0, len(items))
	for _, item := range items {
		row, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		variable := templatevars.CustomVariable{
			Key:       strings.TrimSpace(readStringValue(row["key"])),
			Label:     strings.TrimSpace(readStringValue(row["label"])),
			Value:     readStringValue(row["value"]),
			CreatedAt: strings.TrimSpace(readStringValue(row["created_at"])),
			UpdatedAt: strings.TrimSpace(readStringValue(row["updated_at"])),
		}
		if variable.Key == "" || variable.Label == "" {
			continue
		}
		result = append(result, variable)
	}
	return result
}

// EncodeTemplateCustomVariables 序列化全局自定义模板变量。
func EncodeTemplateCustomVariables(variables []templatevars.CustomVariable) jsonmap.JSON {
	items := make([]interface{}, 0, len(variables))
	for _, item := range variables {
		items = append(items, map[string]interface{}{
			"key":        item.Key,
			"label":      item.Label,
			"value":      item.Value,
			"created_at": item.CreatedAt,
			"updated_at": item.UpdatedAt,
		})
	}
	return jsonmap.JSON{templateCustomVarsField: items}
}

func readStringValue(value interface{}) string {
	switch typed := value.(type) {
	case string:
		return typed
	case nil:
		return ""
	default:
		return fmt.Sprintf("%v", typed)
	}
}
