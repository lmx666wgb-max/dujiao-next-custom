package templatevars

import (
	"strings"
	"testing"
)

func TestSystemRegistryScopes(t *testing.T) {
	orderKeys := SystemKeysForScope(ScopeOrderEmail)
	deliveryKeys := SystemKeysForScope(ScopeDelivery)
	if !contains(orderKeys, "instructions") {
		t.Fatalf("order email scope missing instructions: %v", orderKeys)
	}
	if contains(orderKeys, "cards") {
		t.Fatalf("order email scope should not expose delivery-only cards")
	}
	if !contains(deliveryKeys, "cards") || !contains(deliveryKeys, "status") {
		t.Fatalf("delivery scope missing expected keys: %v", deliveryKeys)
	}
	for _, item := range SystemVariables() {
		if !item.System || item.Editable || item.Deletable {
			t.Fatalf("system variable flags invalid: %+v", item)
		}
	}
}

func TestRenderSystemAndCustom(t *testing.T) {
	content := "订单 {{ order_no }} / {{customer}} / {{missing}}"
	custom := []CustomVariable{{Key: "customer", Label: "客服微信", Value: "a&b\nc"}}
	rendered, unknown := Render(content, map[string]string{"order_no": "DJ001"}, custom, Options{
		TrimTemplate:     true,
		TrimResult:       true,
		EscapeCustomHTML: true,
		NewlineToBR:      true,
	})
	if rendered != "订单 DJ001 / a&amp;b<br>c /" {
		t.Fatalf("unexpected rendered content: %q", rendered)
	}
	if len(unknown) != 1 || unknown[0] != "missing" {
		t.Fatalf("unexpected unknown keys: %v", unknown)
	}
}

func TestRenderDoesNotRescanValues(t *testing.T) {
	custom := []CustomVariable{{Key: "v", Label: "v", Value: "{{order_no}}"}}
	rendered, _ := Render("{{v}}", map[string]string{"order_no": "DJ001"}, custom, Options{})
	if rendered != "{{order_no}}" {
		t.Fatalf("expected single-pass render, got %q", rendered)
	}
}

func TestNormalizeCustomVariable(t *testing.T) {
	existing := []CustomVariable{{Key: "custom_1", Label: "旧", Value: "x"}}
	next, err := NormalizeCustomVariable(CustomVariable{Label: "客服", Value: "abc"}, existing, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if next.Key != "custom_2" {
		t.Fatalf("expected generated custom_2, got %s", next.Key)
	}
	if _, err := NormalizeCustomVariable(CustomVariable{Key: "order_no", Label: "x"}, existing, ""); err == nil {
		t.Fatal("expected system key rejection")
	}
	if _, err := NormalizeCustomVariable(CustomVariable{Key: "Bad-Key", Label: "x"}, existing, ""); err == nil {
		t.Fatal("expected invalid key rejection")
	}
	if _, err := NormalizeCustomVariable(CustomVariable{Key: "custom_1", Label: "x"}, existing, ""); err == nil {
		t.Fatal("expected duplicate key rejection")
	}
	if _, err := NormalizeCustomVariable(CustomVariable{Key: "custom_1", Label: "x"}, existing, "custom_1"); err != nil {
		t.Fatalf("editing same key should pass: %v", err)
	}
}

func TestExtractAndUnknownKeys(t *testing.T) {
	content := "{{a}} {{ b }} {{a}} {{c}}"
	keys := ExtractKeys(content)
	if strings.Join(keys, ",") != "a,b,c" {
		t.Fatalf("unexpected keys: %v", keys)
	}
	unknown := UnknownKeys(content, []string{"a", "b"})
	if len(unknown) != 1 || unknown[0] != "c" {
		t.Fatalf("unexpected unknown: %v", unknown)
	}
	if !ContainsKey("{{ instructions }}", "instructions") {
		t.Fatal("ContainsKey should tolerate spaces")
	}
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}
