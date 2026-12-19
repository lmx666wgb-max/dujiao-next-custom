package productwrite

import (
	"testing"

	productcontract "github.com/dujiao-next/internal/modules/catalog/product/contract"
)

func comboTestSchemaPayload() map[string]interface{} {
	return map[string]interface{}{
		"version": float64(1),
		"dimensions": []interface{}{
			map[string]interface{}{
				"key":   "d_color",
				"label": map[string]interface{}{"zh-CN": "颜色", "en-US": "Color"},
				"values": []interface{}{
					map[string]interface{}{"key": "v_black", "label": map[string]interface{}{"zh-CN": "黑色", "en-US": "Black"}},
					map[string]interface{}{"key": "v_white", "label": map[string]interface{}{"zh-CN": "白色", "en-US": "White"}},
				},
			},
			map[string]interface{}{
				"key":   "d_version",
				"label": map[string]interface{}{"zh-CN": "版本"},
				"values": []interface{}{
					map[string]interface{}{"key": "v_std", "label": map[string]interface{}{"zh-CN": "标准版"}},
					map[string]interface{}{"key": "v_long", "label": map[string]interface{}{"zh-CN": "长续航版"}},
				},
			},
		},
	}
}

func TestNormalizeComboSpecDimensionsAndSKU(t *testing.T) {
	schema, normalized, err := normalizeComboSpecDimensions(comboTestSchemaPayload())
	if err != nil {
		t.Fatalf("normalize schema failed: %v", err)
	}
	if len(schema.Dimensions) != 2 {
		t.Fatalf("expected 2 dimensions, got %d", len(schema.Dimensions))
	}
	if normalized["version"] != 1 {
		t.Fatalf("expected normalized version 1, got %v", normalized["version"])
	}

	specKey, keyValues, display, err := schema.normalizeSKU(ProductSKUInput{
		SpecKeyValuesJSON: map[string]interface{}{
			"d_color":   "v_black",
			"d_version": "v_std",
		},
	})
	if err != nil {
		t.Fatalf("normalize sku failed: %v", err)
	}
	if specKey != "d_color=v_black|d_version=v_std" {
		t.Fatalf("unexpected spec key: %s", specKey)
	}
	if keyValues["d_color"] != "v_black" || keyValues["d_version"] != "v_std" {
		t.Fatalf("unexpected key values: %#v", keyValues)
	}
	if display["zh-CN"] != "黑色 / 标准版" {
		t.Fatalf("unexpected zh-CN display: %v", display["zh-CN"])
	}
	// 缺失英文标签时回退中文，保持旧接口各语言均可用
	if display["en-US"] != "Black / 标准版" {
		t.Fatalf("unexpected en-US fallback display: %v", display["en-US"])
	}
}

func TestNormalizeComboSpecDimensionsRejectsInvalidPayload(t *testing.T) {
	if _, _, err := normalizeComboSpecDimensions(map[string]interface{}{}); err != nil {
		t.Fatalf("empty schema should mean flat mode: %v", err)
	}

	schema, _, err := normalizeComboSpecDimensions(comboTestSchemaPayload())
	if err != nil {
		t.Fatalf("normalize schema failed: %v", err)
	}
	if _, _, _, err := schema.normalizeSKU(ProductSKUInput{
		SpecKeyValuesJSON: map[string]interface{}{"d_color": "v_black"},
	}); err != productcontract.ErrProductSKUInvalid {
		t.Fatalf("expected missing dimension to be rejected, got %v", err)
	}
	if _, _, _, err := schema.normalizeSKU(ProductSKUInput{
		SpecKeyValuesJSON: map[string]interface{}{"d_color": "v_black", "d_version": "v_unknown"},
	}); err != productcontract.ErrProductSKUInvalid {
		t.Fatalf("expected unknown value to be rejected, got %v", err)
	}
}

func TestNormalizeComboSpecDimensionsCanonicalKeyIndependentOfDimensionOrder(t *testing.T) {
	payload := comboTestSchemaPayload()
	dims := payload["dimensions"].([]interface{})
	payload["dimensions"] = []interface{}{dims[1], dims[0]}
	schema, _, err := normalizeComboSpecDimensions(payload)
	if err != nil {
		t.Fatalf("normalize schema failed: %v", err)
	}
	specKey, _, display, err := schema.normalizeSKU(ProductSKUInput{
		SpecKeyValuesJSON: map[string]interface{}{"d_color": "v_white", "d_version": "v_long"},
	})
	if err != nil {
		t.Fatalf("normalize sku failed: %v", err)
	}
	if specKey != "d_color=v_white|d_version=v_long" {
		t.Fatalf("dimension order changed canonical key: %s", specKey)
	}
	if display["zh-CN"] != "长续航版 / 白色" {
		t.Fatalf("display should follow dimension order, got %v", display["zh-CN"])
	}
}