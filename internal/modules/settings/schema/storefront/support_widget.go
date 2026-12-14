package settingsstorefront

import (
	"fmt"
	"strings"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

// 客服入口锚点。手机端只使用 bottom-right / bottom-left。
const (
	SupportAnchorBottomRight = "bottom-right"
	SupportAnchorBottomLeft  = "bottom-left"
	SupportAnchorTopRight    = "top-right"
	SupportAnchorTopLeft     = "top-left"
	SupportAnchorRightCenter = "right-center"
)

const (
	supportMinOffset = 0
	supportMaxOffset = 200
)

// SupportWidgetSide 单端（电脑 / 手机）的入口配置。
type SupportWidgetSide struct {
	Enabled bool   `json:"enabled"`
	Anchor  string `json:"anchor"`
	OffsetX int    `json:"offset_x"`
	OffsetY int    `json:"offset_y"`
}

// SupportWidgetConfig 前台客服入口的位置与显隐。
type SupportWidgetConfig struct {
	Desktop SupportWidgetSide `json:"desktop"`
	Mobile  SupportWidgetSide `json:"mobile"`
}

// DefaultSupportWidgetConfig 默认值与改造前的前台表现完全一致。
func DefaultSupportWidgetConfig() SupportWidgetConfig {
	return SupportWidgetConfig{
		Desktop: SupportWidgetSide{
			Enabled: true,
			Anchor:  SupportAnchorBottomRight,
			OffsetX: 24,
			OffsetY: 24,
		},
		Mobile: SupportWidgetSide{
			Enabled: true,
			Anchor:  SupportAnchorBottomRight,
			OffsetX: 14,
			OffsetY: 90,
		},
	}
}

// DefaultSupportWidgetConfigMap 供公共配置直接输出。
func DefaultSupportWidgetConfigMap() map[string]interface{} {
	return SupportWidgetConfigToMap(DefaultSupportWidgetConfig())
}

// SupportWidgetConfigToMap 结构体转设置 JSON。
func SupportWidgetConfigToMap(config SupportWidgetConfig) map[string]interface{} {
	return map[string]interface{}{
		"desktop": supportSideToMap(config.Desktop),
		"mobile":  supportSideToMap(config.Mobile),
	}
}

func supportSideToMap(side SupportWidgetSide) map[string]interface{} {
	return map[string]interface{}{
		"enabled":  side.Enabled,
		"anchor":   side.Anchor,
		"offset_x": side.OffsetX,
		"offset_y": side.OffsetY,
	}
}

// DecodeSupportWidgetConfig 解码设置；缺键回退默认值，非法值就近归位。
func DecodeSupportWidgetConfig(raw interface{}) SupportWidgetConfig {
	config := DefaultSupportWidgetConfig()
	value := supportValueMap(raw)
	if value == nil {
		return config
	}
	config.Desktop = decodeSupportSide(value["desktop"], config.Desktop, false)
	config.Mobile = decodeSupportSide(value["mobile"], config.Mobile, true)
	return config
}

func decodeSupportSide(raw interface{}, fallback SupportWidgetSide, mobile bool) SupportWidgetSide {
	value := supportValueMap(raw)
	if value == nil {
		return fallback
	}
	side := fallback
	if enabled, ok := value["enabled"].(bool); ok {
		side.Enabled = enabled
	}
	if anchor, ok := value["anchor"].(string); ok {
		candidate := strings.TrimSpace(strings.ToLower(anchor))
		if isSupportAnchorValid(candidate, mobile) {
			side.Anchor = candidate
		}
	}
	side.OffsetX = supportOffset(value["offset_x"], fallback.OffsetX)
	side.OffsetY = supportOffset(value["offset_y"], fallback.OffsetY)
	return side
}

func supportOffset(raw interface{}, fallback int) int {
	switch value := raw.(type) {
	case float64:
		return clampSupportOffset(int(value))
	case int:
		return clampSupportOffset(value)
	case int64:
		return clampSupportOffset(int(value))
	case nil:
		return fallback
	default:
		return fallback
	}
}

func clampSupportOffset(value int) int {
	if value < supportMinOffset {
		return supportMinOffset
	}
	if value > supportMaxOffset {
		return supportMaxOffset
	}
	return value
}

func isSupportAnchorValid(anchor string, mobile bool) bool {
	switch anchor {
	case SupportAnchorBottomRight, SupportAnchorBottomLeft:
		return true
	case SupportAnchorTopRight, SupportAnchorTopLeft, SupportAnchorRightCenter:
		return !mobile
	default:
		return false
	}
}

// NormalizeSupportWidgetConfigJSON Registry 写入策略：补齐缺失键并校正非法值。
func NormalizeSupportWidgetConfigJSON(value jsonmap.JSON) jsonmap.JSON {
	config := DecodeSupportWidgetConfig(map[string]interface{}(value))
	return jsonmap.JSON(SupportWidgetConfigToMap(config))
}

// NormalizeSupportWidgetConfigAny 公共配置读取归一化，兼容 map / jsonmap.JSON / nil。
func NormalizeSupportWidgetConfigAny(raw interface{}) map[string]interface{} {
	return SupportWidgetConfigToMap(DecodeSupportWidgetConfig(raw))
}

// ValidateSupportWidgetConfigJSON 校验归一化结果的锚点与偏移。
func ValidateSupportWidgetConfigJSON(value jsonmap.JSON) error {
	config := DecodeSupportWidgetConfig(map[string]interface{}(value))
	if !isSupportAnchorValid(config.Desktop.Anchor, false) {
		return fmt.Errorf("support widget: invalid desktop anchor %q", config.Desktop.Anchor)
	}
	if !isSupportAnchorValid(config.Mobile.Anchor, true) {
		return fmt.Errorf("support widget: invalid mobile anchor %q", config.Mobile.Anchor)
	}
	for name, side := range map[string]SupportWidgetSide{"desktop": config.Desktop, "mobile": config.Mobile} {
		if side.OffsetX < supportMinOffset || side.OffsetX > supportMaxOffset {
			return fmt.Errorf("support widget: %s offset_x out of range", name)
		}
		if side.OffsetY < supportMinOffset || side.OffsetY > supportMaxOffset {
			return fmt.Errorf("support widget: %s offset_y out of range", name)
		}
	}
	return nil
}

func supportValueMap(raw interface{}) map[string]interface{} {
	switch value := raw.(type) {
	case nil:
		return nil
	case map[string]interface{}:
		return value
	case jsonmap.JSON:
		return map[string]interface{}(value)
	default:
		return nil
	}
}