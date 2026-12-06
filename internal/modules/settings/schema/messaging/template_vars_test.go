package settingsmessaging

import (
	"testing"

	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/dujiao-next/internal/shared/templatevars"
)

func TestTemplateCustomVariablesRoundTrip(t *testing.T) {
	input := []templatevars.CustomVariable{
		{Key: "custom_1", Label: "客服微信", Value: "miaomiao-service", CreatedAt: "2026-12-06T10:00:00Z", UpdatedAt: "2026-12-06T10:00:00Z"},
	}
	encoded := EncodeTemplateCustomVariables(input)
	decoded := DecodeTemplateCustomVariables(encoded)
	if len(decoded) != 1 {
		t.Fatalf("expected 1 variable, got %d", len(decoded))
	}
	if decoded[0].Key != input[0].Key || decoded[0].Label != input[0].Label || decoded[0].Value != input[0].Value {
		t.Fatalf("round trip mismatch: %+v", decoded[0])
	}
}

func TestDecodeTemplateCustomVariablesToleratesBadData(t *testing.T) {
	raw := jsonmap.JSON{"variables": []interface{}{
		map[string]interface{}{"key": "custom_1", "label": "ok", "value": "v"},
		map[string]interface{}{"key": "", "label": "missing key"},
		"not-a-map",
	}}
	decoded := DecodeTemplateCustomVariables(raw)
	if len(decoded) != 1 || decoded[0].Key != "custom_1" {
		t.Fatalf("unexpected decoded data: %+v", decoded)
	}
	if got := DecodeTemplateCustomVariables(nil); len(got) != 0 {
		t.Fatalf("nil should decode to empty, got %+v", got)
	}
}
