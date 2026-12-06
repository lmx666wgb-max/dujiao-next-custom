package settingsapp

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/templatevars"
)

var (
	ErrTemplateVariableNotFound = errors.New("template variable not found")
	ErrTemplateVariableInvalid  = errors.New("template variable invalid")
	ErrTemplateVariableExists   = errors.New("template variable key exists")
	ErrTemplateVariableReserved = errors.New("template variable key reserved")
)

// TemplateVariableInput 创建/更新自定义模板变量输入。
type TemplateVariableInput struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value string `json:"value"`
}

// GetTemplateCustomVariables 读取两个模板共用的自定义变量。
func (s *Service) GetTemplateCustomVariables() ([]templatevars.CustomVariable, error) {
	if s == nil {
		return []templatevars.CustomVariable{}, nil
	}
	value, err := s.GetByKey(constants.SettingKeyTemplateCustomVars)
	if err != nil {
		return nil, err
	}
	return settingsmessaging.DecodeTemplateCustomVariables(value), nil
}

// CreateTemplateCustomVariable 新增一个自定义变量。
func (s *Service) CreateTemplateCustomVariable(input TemplateVariableInput) (templatevars.CustomVariable, error) {
	current, err := s.GetTemplateCustomVariables()
	if err != nil {
		return templatevars.CustomVariable{}, err
	}
	next, err := templatevars.NormalizeCustomVariable(templatevars.CustomVariable{
		Key: input.Key, Label: input.Label, Value: input.Value,
	}, current, "")
	if err != nil {
		return templatevars.CustomVariable{}, mapTemplateVariableError(err)
	}
	now := time.Now().Format(time.RFC3339)
	next.CreatedAt = now
	next.UpdatedAt = now
	current = append(current, next)
	if err := s.saveTemplateCustomVariables(current); err != nil {
		return templatevars.CustomVariable{}, err
	}
	return next, nil
}

// UpdateTemplateCustomVariable 更新自定义变量；被模板引用的 key 不允许修改。
func (s *Service) UpdateTemplateCustomVariable(originalKey string, input TemplateVariableInput) (templatevars.CustomVariable, error) {
	current, err := s.GetTemplateCustomVariables()
	if err != nil {
		return templatevars.CustomVariable{}, err
	}
	originalKey = strings.TrimSpace(originalKey)
	index := -1
	for i := range current {
		if current[i].Key == originalKey {
			index = i
			break
		}
	}
	if index < 0 {
		return templatevars.CustomVariable{}, ErrTemplateVariableNotFound
	}
	next, err := templatevars.NormalizeCustomVariable(templatevars.CustomVariable{
		Key: input.Key, Label: input.Label, Value: input.Value,
	}, current, originalKey)
	if err != nil {
		return templatevars.CustomVariable{}, mapTemplateVariableError(err)
	}
	next.CreatedAt = current[index].CreatedAt
	next.UpdatedAt = time.Now().Format(time.RFC3339)
	current[index] = next
	if err := s.saveTemplateCustomVariables(current); err != nil {
		return templatevars.CustomVariable{}, err
	}
	return next, nil
}

// DeleteTemplateCustomVariable 删除自定义变量；引用检查由 HTTP 层调用方完成。
func (s *Service) DeleteTemplateCustomVariable(key string) error {
	current, err := s.GetTemplateCustomVariables()
	if err != nil {
		return err
	}
	key = strings.TrimSpace(key)
	next := make([]templatevars.CustomVariable, 0, len(current))
	found := false
	for _, item := range current {
		if item.Key == key {
			found = true
			continue
		}
		next = append(next, item)
	}
	if !found {
		return ErrTemplateVariableNotFound
	}
	return s.saveTemplateCustomVariables(next)
}

func (s *Service) saveTemplateCustomVariables(variables []templatevars.CustomVariable) error {
	if s == nil {
		return nil
	}
	_, err := s.Update(constants.SettingKeyTemplateCustomVars, map[string]interface{}(settingsmessaging.EncodeTemplateCustomVariables(variables)))
	return err
}

func mapTemplateVariableError(err error) error {
	message := strings.ToLower(strings.TrimSpace(err.Error()))
	switch {
	case strings.Contains(message, "reserved"):
		return ErrTemplateVariableReserved
	case strings.Contains(message, "exists"):
		return ErrTemplateVariableExists
	default:
		return fmt.Errorf("%w: %s", ErrTemplateVariableInvalid, err.Error())
	}
}
