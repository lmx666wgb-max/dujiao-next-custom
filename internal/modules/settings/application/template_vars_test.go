package settingsapp

import (
	"errors"
	"testing"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestTemplateCustomVariableCRUD(t *testing.T) {
	repo := newMockSettingRepo()
	repo.store[constants.SettingKeyTemplateCustomVars] = jsonmap.JSON{"variables": []interface{}{}}
	svc := NewService(repo)

	created, err := svc.CreateTemplateCustomVariable(TemplateVariableInput{Label: "客服微信", Value: "miaomiao-service"})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if created.Key != "custom_1" || created.Label != "客服微信" {
		t.Fatalf("unexpected created variable: %+v", created)
	}

	updated, err := svc.UpdateTemplateCustomVariable(created.Key, TemplateVariableInput{
		Key: "custom_support", Label: "客服微信（新）", Value: "v2",
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Key != "custom_support" || updated.Value != "v2" {
		t.Fatalf("unexpected updated variable: %+v", updated)
	}

	list, err := svc.GetTemplateCustomVariables()
	if err != nil || len(list) != 1 {
		t.Fatalf("unexpected list: %+v err=%v", list, err)
	}
	if list[0].CreatedAt == "" || list[0].UpdatedAt == "" {
		t.Fatalf("timestamps should be set: %+v", list[0])
	}

	if err := svc.DeleteTemplateCustomVariable("custom_support"); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	list, _ = svc.GetTemplateCustomVariables()
	if len(list) != 0 {
		t.Fatalf("expected empty after delete, got %+v", list)
	}
	if err := svc.DeleteTemplateCustomVariable("custom_support"); !errors.Is(err, ErrTemplateVariableNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestTemplateCustomVariableRejectsSystemAndDuplicate(t *testing.T) {
	repo := newMockSettingRepo()
	repo.store[constants.SettingKeyTemplateCustomVars] = jsonmap.JSON{"variables": []interface{}{}}
	svc := NewService(repo)

	if _, err := svc.CreateTemplateCustomVariable(TemplateVariableInput{Key: "order_no", Label: "x"}); !errors.Is(err, ErrTemplateVariableReserved) {
		t.Fatalf("expected reserved error, got %v", err)
	}
	if _, err := svc.CreateTemplateCustomVariable(TemplateVariableInput{Key: "custom_x", Label: "x"}); err != nil {
		t.Fatalf("create custom_x failed: %v", err)
	}
	if _, err := svc.CreateTemplateCustomVariable(TemplateVariableInput{Key: "custom_x", Label: "y"}); !errors.Is(err, ErrTemplateVariableExists) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
	if _, err := svc.CreateTemplateCustomVariable(TemplateVariableInput{Key: "custom_y", Label: ""}); !errors.Is(err, ErrTemplateVariableInvalid) {
		t.Fatalf("expected invalid label error, got %v", err)
	}
}
