package settingsstorefront

import (
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/dujiao-next/internal/shared/jsonmap"
)

const (
	// SupportSessionTTLDefaultSeconds 是访客会话令牌的默认有效期。
	SupportSessionTTLDefaultSeconds = 300
	// SupportRequestTimeoutDefaultSeconds 是访问 Libredesk 的默认超时。
	SupportRequestTimeoutDefaultSeconds = 5

	SupportSessionTTLMinSeconds = 30
	SupportSessionTTLMaxSeconds = 3600

	SupportRequestTimeoutMinSeconds = 1
	SupportRequestTimeoutMaxSeconds = 60
)

// ErrSupportConnectionInvalid 表示客服连接配置未通过校验。
var ErrSupportConnectionInvalid = errors.New("support connection config invalid")

// SupportConnectionSetting 后台可配置的 Libredesk 连接参数。
// 默认所有字符串字段为空，由管理员在后台填写；InboxSecret 在落库前由应用层加密。
type SupportConnectionSetting struct {
	Enabled               bool   `json:"enabled"`
	LibredeskURL          string `json:"libredesk_url"`
	AdminURL              string `json:"admin_url"`
	InboxID               string `json:"inbox_id"`
	InboxSecret           string `json:"inbox_secret"`
	SessionTTLSeconds     int    `json:"session_ttl_seconds"`
	RequestTimeoutSeconds int    `json:"request_timeout_seconds"`
}

// SupportConnectionPatch 后台保存 / 测试连接时的部分更新补丁。
type SupportConnectionPatch struct {
	Enabled               *bool   `json:"enabled"`
	LibredeskURL          *string `json:"libredesk_url"`
	AdminURL              *string `json:"admin_url"`
	InboxID               *string `json:"inbox_id"`
	InboxSecret           *string `json:"inbox_secret"`
	SessionTTLSeconds     *int    `json:"session_ttl_seconds"`
	RequestTimeoutSeconds *int    `json:"request_timeout_seconds"`
}

// DefaultSupportConnectionSetting 返回空白的默认配置。
func DefaultSupportConnectionSetting() SupportConnectionSetting {
	return SupportConnectionSetting{
		SessionTTLSeconds:     SupportSessionTTLDefaultSeconds,
		RequestTimeoutSeconds: SupportRequestTimeoutDefaultSeconds,
	}
}

// NormalizeSupportConnectionSetting 归一化字符串与数值边界。
func NormalizeSupportConnectionSetting(setting SupportConnectionSetting) SupportConnectionSetting {
	setting.LibredeskURL = strings.TrimSpace(setting.LibredeskURL)
	setting.AdminURL = trimSupportAdminURL(setting.AdminURL)
	setting.InboxID = strings.TrimSpace(setting.InboxID)
	setting.InboxSecret = strings.TrimSpace(setting.InboxSecret)

	if setting.SessionTTLSeconds <= 0 {
		setting.SessionTTLSeconds = SupportSessionTTLDefaultSeconds
	} else if setting.SessionTTLSeconds < SupportSessionTTLMinSeconds {
		setting.SessionTTLSeconds = SupportSessionTTLMinSeconds
	} else if setting.SessionTTLSeconds > SupportSessionTTLMaxSeconds {
		setting.SessionTTLSeconds = SupportSessionTTLMaxSeconds
	}

	if setting.RequestTimeoutSeconds <= 0 {
		setting.RequestTimeoutSeconds = SupportRequestTimeoutDefaultSeconds
	} else if setting.RequestTimeoutSeconds < SupportRequestTimeoutMinSeconds {
		setting.RequestTimeoutSeconds = SupportRequestTimeoutMinSeconds
	} else if setting.RequestTimeoutSeconds > SupportRequestTimeoutMaxSeconds {
		setting.RequestTimeoutSeconds = SupportRequestTimeoutMaxSeconds
	}

	return setting
}

// SupportConnectionSettingToMap 结构体转设置 JSON。
func SupportConnectionSettingToMap(setting SupportConnectionSetting) map[string]interface{} {
	return map[string]interface{}{
		"enabled":                 setting.Enabled,
		"libredesk_url":           setting.LibredeskURL,
		"admin_url":               setting.AdminURL,
		"inbox_id":                setting.InboxID,
		"inbox_secret":            setting.InboxSecret,
		"session_ttl_seconds":     setting.SessionTTLSeconds,
		"request_timeout_seconds": setting.RequestTimeoutSeconds,
	}
}

// EncodeSupportConnectionSetting 编码为可持久化的 jsonmap。
func EncodeSupportConnectionSetting(setting SupportConnectionSetting) jsonmap.JSON {
	normalized := NormalizeSupportConnectionSetting(setting)
	return jsonmap.JSON(SupportConnectionSettingToMap(normalized))
}

// DecodeSupportConnectionSetting 从持久化 JSON 解码，缺失字段回退到默认空白值。
func DecodeSupportConnectionSetting(raw interface{}, fallback SupportConnectionSetting) SupportConnectionSetting {
	next := fallback
	value := supportValueMap(raw)
	if value == nil {
		return next
	}
	if enabled, ok := value["enabled"].(bool); ok {
		next.Enabled = enabled
	}
	if text, ok := value["libredesk_url"].(string); ok {
		next.LibredeskURL = text
	}
	if text, ok := value["admin_url"].(string); ok {
		next.AdminURL = text
	}
	if text, ok := value["inbox_id"].(string); ok {
		next.InboxID = text
	}
	if text, ok := value["inbox_secret"].(string); ok {
		next.InboxSecret = text
	}
	if parsed, ok := supportInt(value["session_ttl_seconds"]); ok {
		next.SessionTTLSeconds = parsed
	}
	if parsed, ok := supportInt(value["request_timeout_seconds"]); ok {
		next.RequestTimeoutSeconds = parsed
	}
	return NormalizeSupportConnectionSetting(next)
}

func supportInt(raw interface{}) (int, bool) {
	switch value := raw.(type) {
	case int:
		return value, true
	case int32:
		return int(value), true
	case int64:
		return int(value), true
	case float32:
		return int(value), true
	case float64:
		return int(value), true
	case nil:
		return 0, false
	default:
		return 0, false
	}
}

// NormalizeSupportConnectionSettingJSON Registry 写入策略：补齐缺失键并校正数值。
func NormalizeSupportConnectionSettingJSON(value jsonmap.JSON) jsonmap.JSON {
	setting := DecodeSupportConnectionSetting(value, DefaultSupportConnectionSetting())
	return EncodeSupportConnectionSetting(setting)
}

// ValidateSupportConnectionSettingJSON Registry 写入校验。
func ValidateSupportConnectionSettingJSON(value jsonmap.JSON) error {
	setting := DecodeSupportConnectionSetting(value, DefaultSupportConnectionSetting())
	return ValidateSupportConnectionSetting(setting)
}

// ValidateSupportConnectionSetting 校验配置合法性。启用时要求四项连接参数完整。
func ValidateSupportConnectionSetting(setting SupportConnectionSetting) error {
	normalized := NormalizeSupportConnectionSetting(setting)
	if normalized.LibredeskURL != "" {
		if err := validateSupportServerURL(normalized.LibredeskURL); err != nil {
			return fmt.Errorf("%w: %s", ErrSupportConnectionInvalid, err.Error())
		}
	}
	if normalized.AdminURL != "" {
		if err := validateSupportAdminURL(normalized.AdminURL); err != nil {
			return fmt.Errorf("%w: %s", ErrSupportConnectionInvalid, err.Error())
		}
	}
	if !normalized.Enabled {
		return nil
	}
	if normalized.LibredeskURL == "" {
		return fmt.Errorf("%w: 请填写客服系统地址（服务端访问）", ErrSupportConnectionInvalid)
	}
	if normalized.AdminURL == "" {
		return fmt.Errorf("%w: 请填写客服后台登录地址（浏览器访问）", ErrSupportConnectionInvalid)
	}
	if normalized.InboxID == "" {
		return fmt.Errorf("%w: 请填写收件箱 ID", ErrSupportConnectionInvalid)
	}
	if normalized.InboxSecret == "" {
		return fmt.Errorf("%w: 请填写收件箱密钥", ErrSupportConnectionInvalid)
	}
	return nil
}

// ValidateSupportConnectionForTest 校验「测试连接」所需参数（不要求启用开关已打开）。
func ValidateSupportConnectionForTest(setting SupportConnectionSetting) error {
	setting.Enabled = true
	return ValidateSupportConnectionSetting(setting)
}

// ApplySupportConnectionPatch 将补丁合并到当前配置；密钥留空表示保持原值。
func ApplySupportConnectionPatch(current SupportConnectionSetting, patch SupportConnectionPatch) SupportConnectionSetting {
	next := current
	if patch.Enabled != nil {
		next.Enabled = *patch.Enabled
	}
	if patch.LibredeskURL != nil {
		next.LibredeskURL = *patch.LibredeskURL
	}
	if patch.AdminURL != nil {
		next.AdminURL = *patch.AdminURL
	}
	if patch.InboxID != nil {
		next.InboxID = *patch.InboxID
	}
	if patch.SessionTTLSeconds != nil {
		next.SessionTTLSeconds = *patch.SessionTTLSeconds
	}
	if patch.RequestTimeoutSeconds != nil {
		next.RequestTimeoutSeconds = *patch.RequestTimeoutSeconds
	}
	if patch.InboxSecret != nil && strings.TrimSpace(*patch.InboxSecret) != "" {
		next.InboxSecret = *patch.InboxSecret
	}
	return NormalizeSupportConnectionSetting(next)
}

// MaskSupportConnectionSettingForAdmin 后台读取用的脱敏结构：不回传密钥明文。
func MaskSupportConnectionSettingForAdmin(setting SupportConnectionSetting) jsonmap.JSON {
	normalized := NormalizeSupportConnectionSetting(setting)
	return jsonmap.JSON{
		"enabled":                 normalized.Enabled,
		"libredesk_url":           normalized.LibredeskURL,
		"admin_url":               normalized.AdminURL,
		"inbox_id":                normalized.InboxID,
		"has_secret":              normalized.InboxSecret != "",
		"session_ttl_seconds":     normalized.SessionTTLSeconds,
		"request_timeout_seconds": normalized.RequestTimeoutSeconds,
	}
}

// SupportConnectionAvailable 判断前台客服入口是否应当显示。
// 仅需检查连接参数是否完整且已启用；不依赖后台登录地址是否可访问。
func SupportConnectionAvailable(setting SupportConnectionSetting) bool {
	normalized := NormalizeSupportConnectionSetting(setting)
	if !normalized.Enabled {
		return false
	}
	if normalized.LibredeskURL == "" || normalized.InboxID == "" || normalized.InboxSecret == "" {
		return false
	}
	return validateSupportServerURL(normalized.LibredeskURL) == nil
}

// SupportConnectionAvailableAny 公共配置读取时的可用状态判断。
func SupportConnectionAvailableAny(raw interface{}) bool {
	return SupportConnectionAvailable(DecodeSupportConnectionSetting(raw, DefaultSupportConnectionSetting()))
}

func validateSupportServerURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("客服系统地址必须是以 http:// 或 https:// 开头的有效地址")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("客服系统地址不能包含账号、查询参数或片段")
	}
	if u.Path != "" && u.Path != "/" {
		return errors.New("客服系统地址不能包含子路径")
	}
	return nil
}

func validateSupportAdminURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("客服后台登录地址必须是以 http:// 或 https:// 开头的有效地址")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return errors.New("客服后台登录地址不能包含账号、查询参数或片段")
	}
	return nil
}

// trimSupportAdminURL 去掉首尾空白与纯根路径末尾的 “/”，保留子路径原样。
func trimSupportAdminURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	u, err := url.Parse(trimmed)
	if err != nil {
		return trimmed
	}
	if u.Path == "/" {
		return strings.TrimRight(trimmed, "/")
	}
	return trimmed
}
