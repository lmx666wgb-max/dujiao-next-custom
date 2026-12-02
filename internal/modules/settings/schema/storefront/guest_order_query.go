package settingsstorefront

import (
	settingsvalue "github.com/dujiao-next/internal/modules/settings/schema/value"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

// GuestOrderQueryMaxOrders 是游客自查单固定返回的最近订单数。
const GuestOrderQueryMaxOrders = 3

// GuestOrderQuerySetting 描述游客订单查询入口的站点级开关。
type GuestOrderQuerySetting struct {
	Enabled       bool   `json:"enabled"`
	PasswordHash  string `json:"password_hash"`
	ConfigVersion int    `json:"config_version"`
}

// DefaultGuestOrderQuerySetting 返回新安装站点的默认值：关闭、无密码。
func DefaultGuestOrderQuerySetting() GuestOrderQuerySetting {
	return GuestOrderQuerySetting{
		Enabled:       false,
		PasswordHash:  "",
		ConfigVersion: 1,
	}
}

// NormalizeGuestOrderQuerySetting 补齐版本号，避免旧数据产生 0 版本。
func NormalizeGuestOrderQuerySetting(setting GuestOrderQuerySetting) GuestOrderQuerySetting {
	if setting.ConfigVersion < 1 {
		setting.ConfigVersion = 1
	}
	return setting
}

// DecodeGuestOrderQuerySetting 从持久化 JSON 解码，并对缺失字段使用 fallback。
func DecodeGuestOrderQuerySetting(raw jsonmap.JSON, fallback GuestOrderQuerySetting) GuestOrderQuerySetting {
	result := NormalizeGuestOrderQuerySetting(fallback)
	if raw == nil {
		return result
	}
	result.Enabled = settingsvalue.ReadBool(raw, "enabled", result.Enabled)
	if hash, ok := raw["password_hash"].(string); ok {
		result.PasswordHash = hash
	}
	if version, err := settingsvalue.ParseInt(raw["config_version"]); err == nil {
		result.ConfigVersion = version
	}
	return NormalizeGuestOrderQuerySetting(result)
}

// EncodeGuestOrderQuerySetting 把 typed setting 编码为稳定的持久化 JSON。
func EncodeGuestOrderQuerySetting(setting GuestOrderQuerySetting) jsonmap.JSON {
	normalized := NormalizeGuestOrderQuerySetting(setting)
	return jsonmap.JSON{
		"enabled":        normalized.Enabled,
		"password_hash":  normalized.PasswordHash,
		"config_version": normalized.ConfigVersion,
	}
}

// GuestOrderQueryPublicSetting 是公开配置出口，绝不包含密码摘要。
func GuestOrderQueryPublicSetting(setting GuestOrderQuerySetting) map[string]interface{} {
	normalized := NormalizeGuestOrderQuerySetting(setting)
	return map[string]interface{}{
		"enabled":           normalized.Enabled,
		"password_required": normalized.PasswordHash != "",
		"config_version":    normalized.ConfigVersion,
		"max_orders":        GuestOrderQueryMaxOrders,
	}
}
