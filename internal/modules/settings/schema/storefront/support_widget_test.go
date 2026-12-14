package settingsstorefront

import (
	"testing"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

func TestDefaultSupportWidgetConfig(t *testing.T) {
	got := DefaultSupportWidgetConfig()
	if !got.Desktop.Enabled || !got.Mobile.Enabled {
		t.Fatalf("expected both sides enabled by default")
	}
	if got.Desktop.Anchor != SupportAnchorBottomRight || got.Mobile.Anchor != SupportAnchorBottomRight {
		t.Fatalf("unexpected default anchors: %+v", got)
	}
	if got.Desktop.OffsetX != 24 || got.Desktop.OffsetY != 24 {
		t.Fatalf("unexpected desktop offsets: %+v", got.Desktop)
	}
	if got.Mobile.OffsetX != 14 || got.Mobile.OffsetY != 90 {
		t.Fatalf("unexpected mobile offsets: %+v", got.Mobile)
	}
}

func TestDecodeSupportWidgetConfigFallsBackOnInvalidValues(t *testing.T) {
	raw := map[string]interface{}{
		"desktop": map[string]interface{}{
			"enabled":  false,
			"anchor":   "middle",
			"offset_x": float64(999),
			"offset_y": float64(-8),
		},
		"mobile": map[string]interface{}{
			"anchor":   "right-center",
			"offset_x": float64(10),
		},
	}
	got := DecodeSupportWidgetConfig(raw)
	if got.Desktop.Enabled {
		t.Fatalf("expected desktop disabled")
	}
	if got.Desktop.Anchor != SupportAnchorBottomRight {
		t.Fatalf("invalid anchor should fall back, got %q", got.Desktop.Anchor)
	}
	if got.Desktop.OffsetX != supportMaxOffset || got.Desktop.OffsetY != supportMinOffset {
		t.Fatalf("offsets should clamp, got %+v", got.Desktop)
	}
	if got.Mobile.Anchor != SupportAnchorBottomRight {
		t.Fatalf("mobile does not support right-center, got %q", got.Mobile.Anchor)
	}
	if got.Mobile.OffsetX != 10 {
		t.Fatalf("valid mobile offset should survive, got %d", got.Mobile.OffsetX)
	}
	if got.Mobile.OffsetY != 90 {
		t.Fatalf("missing offset_y should keep default, got %d", got.Mobile.OffsetY)
	}
}

func TestNormalizeSupportWidgetConfigFillsMissingKeys(t *testing.T) {
	got := NormalizeSupportWidgetConfigJSON(jsonmap.JSON{
		"desktop": jsonmap.JSON{"anchor": "top-left"},
	})
	desktop, _ := got["desktop"].(map[string]interface{})
	mobile, _ := got["mobile"].(map[string]interface{})
	if desktop["anchor"] != SupportAnchorTopLeft || desktop["enabled"] != true {
		t.Fatalf("unexpected normalized desktop: %+v", desktop)
	}
	if mobile["anchor"] != SupportAnchorBottomRight {
		t.Fatalf("missing mobile should use default: %+v", mobile)
	}
}

func TestValidateSupportWidgetConfig(t *testing.T) {
	if err := ValidateSupportWidgetConfigJSON(jsonmap.JSON(DefaultSupportWidgetConfigMap())); err != nil {
		t.Fatalf("default config should pass: %v", err)
	}
	// 非法锚点走“就近归位”而不是拒绝写入，校验应在归一化后通过。
	invalid := jsonmap.JSON(DefaultSupportWidgetConfigMap())
	invalid["desktop"] = map[string]interface{}{
		"enabled":  true,
		"anchor":   "somewhere",
		"offset_x": 10,
		"offset_y": 10,
	}
	if err := ValidateSupportWidgetConfigJSON(invalid); err != nil {
		t.Fatalf("normalized invalid anchor should pass validation: %v", err)
	}
	if got := DecodeSupportWidgetConfig(map[string]interface{}(invalid)); got.Desktop.Anchor != SupportAnchorBottomRight {
		t.Fatalf("invalid anchor should fall back to default, got %q", got.Desktop.Anchor)
	}
}

func TestNormalizeSupportWidgetConfigAnyHandlesNilAndMap(t *testing.T) {
	fromNil := NormalizeSupportWidgetConfigAny(nil)
	if fromNil["desktop"] == nil || fromNil["mobile"] == nil {
		t.Fatalf("nil should produce full defaults: %+v", fromNil)
	}
	fromMap := NormalizeSupportWidgetConfigAny(map[string]interface{}{
		"mobile": map[string]interface{}{"enabled": false},
	})
	mobile, _ := fromMap["mobile"].(map[string]interface{})
	if mobile["enabled"] != false {
		t.Fatalf("map input should be honored: %+v", mobile)
	}
}