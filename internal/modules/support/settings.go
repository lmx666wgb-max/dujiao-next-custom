package support

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/crypto"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

const (
	supportSecretCipherPrefix = "enc:v1:"

	// SupportAPIPrefix 是访客组件访问 Libredesk 代理 API 的同源前缀。
	SupportAPIPrefix = "/support-api"
	// SupportMediaPrefix 是访客组件访问代理媒体文件的前缀。
	SupportMediaPrefix = "/support-media"
	// SupportWSPath 是访客组件连接代理 WebSocket 的路径。
	SupportWSPath = "/support-ws"
)

// SettingsStore 是客服连接配置所需的设置存储端口。
type SettingsStore interface {
	GetByKey(key string) (jsonmap.JSON, error)
	Update(key string, value map[string]interface{}) (jsonmap.JSON, error)
}

// ConfigStore 负责客服连接参数的持久化、密钥加解密与运行时动态读取。
type ConfigStore struct {
	settings SettingsStore
	encKey   []byte

	mu     sync.RWMutex
	cached *settingsstorefront.SupportConnectionSetting
}

// SupportConnectionTestResult 是「测试连接」的结构化结果。
type SupportConnectionTestResult struct {
	OK     bool   `json:"ok"`
	Code   string `json:"code,omitempty"`
	Detail string `json:"detail,omitempty"`
}

// NewConfigStore 创建动态客服配置存储。
func NewConfigStore(settings SettingsStore, appSecretKey string) *ConfigStore {
	return &ConfigStore{
		settings: settings,
		encKey:   crypto.DeriveKey(appSecretKey),
	}
}

// GetSetting 返回当前明文连接配置（优先读缓存）。
func (s *ConfigStore) GetSetting() (settingsstorefront.SupportConnectionSetting, error) {
	if s == nil {
		return settingsstorefront.DefaultSupportConnectionSetting(), nil
	}
	s.mu.RLock()
	if s.cached != nil {
		cached := *s.cached
		s.mu.RUnlock()
		return cached, nil
	}
	s.mu.RUnlock()

	setting, err := s.loadFromStore()
	if err != nil {
		return settingsstorefront.DefaultSupportConnectionSetting(), err
	}
	s.mu.Lock()
	s.cached = &setting
	s.mu.Unlock()
	return setting, nil
}

// Runtime 返回给 Service / 代理使用的运行时配置。
func (s *ConfigStore) Runtime() (Config, error) {
	setting, err := s.GetSetting()
	if err != nil {
		return Config{}, err
	}
	return Config{
		Enabled:        setting.Enabled,
		LibredeskURL:   setting.LibredeskURL,
		InboxID:        setting.InboxID,
		InboxSecret:    setting.InboxSecret,
		APIBase:        SupportAPIPrefix,
		WSPath:         SupportWSPath,
		SessionTTL:     time.Duration(setting.SessionTTLSeconds) * time.Second,
		RequestTimeout: time.Duration(setting.RequestTimeoutSeconds) * time.Second,
	}, nil
}

// ProxyTargetURL 校验当前运行时配置并返回可用于反向代理的 Libredesk 基础地址。
func (s *ConfigStore) ProxyTargetURL() (*url.URL, error) {
	if s == nil {
		return nil, ErrNotConfigured
	}
	cfg, err := s.Runtime()
	if err != nil {
		return nil, err
	}
	if err := validateRuntimeConfig(cfg, true); err != nil {
		return nil, err
	}
	base, err := normalizeBaseURL(cfg.LibredeskURL)
	if err != nil {
		return nil, err
	}
	return url.Parse(base)
}

// GetAdminView 返回后台展示用的脱敏配置。
func (s *ConfigStore) GetAdminView() (jsonmap.JSON, error) {
	setting, err := s.GetSetting()
	if err != nil {
		return nil, err
	}
	return settingsstorefront.MaskSupportConnectionSettingForAdmin(setting), nil
}

// Save 合并补丁、校验并加密保存，随后使运行时缓存失效。
func (s *ConfigStore) Save(patch settingsstorefront.SupportConnectionPatch) (jsonmap.JSON, error) {
	if s == nil || s.settings == nil {
		return nil, errors.New("support config store is not initialized")
	}
	current, err := s.loadFromStore()
	if err != nil {
		return nil, err
	}
	next := settingsstorefront.ApplySupportConnectionPatch(current, patch)
	next = settingsstorefront.NormalizeSupportConnectionSetting(next)
	if err := settingsstorefront.ValidateSupportConnectionSetting(next); err != nil {
		return nil, err
	}

	plainSecret := next.InboxSecret
	stored := next
	if plainSecret != "" {
		encrypted, encryptErr := crypto.Encrypt(s.encKey, plainSecret)
		if encryptErr != nil {
			return nil, fmt.Errorf("encrypt support inbox secret: %w", encryptErr)
		}
		stored.InboxSecret = supportSecretCipherPrefix + encrypted
	}
	if _, err := s.settings.Update(constants.SettingKeySupportConnectionConfig, map[string]interface{}(settingsstorefront.EncodeSupportConnectionSetting(stored))); err != nil {
		return nil, err
	}

	// 缓存明文，供下次运行时读取直接使用；密钥永不出现在接口响应中。
	next.InboxSecret = plainSecret
	s.mu.Lock()
	s.cached = &next
	s.mu.Unlock()
	return settingsstorefront.MaskSupportConnectionSettingForAdmin(next), nil
}

// Test 使用表单草稿（密钥留空时沿用已保存密钥）向 Libredesk 发起一次握手测试。
func (s *ConfigStore) Test(ctx context.Context, patch settingsstorefront.SupportConnectionPatch) SupportConnectionTestResult {
	if s == nil || s.settings == nil {
		return SupportConnectionTestResult{OK: false, Code: "invalid_config", Detail: "support config store is not initialized"}
	}
	current, err := s.loadFromStore()
	if err != nil {
		return SupportConnectionTestResult{OK: false, Code: "invalid_config", Detail: err.Error()}
	}
	next := settingsstorefront.ApplySupportConnectionPatch(current, patch)
	next = settingsstorefront.NormalizeSupportConnectionSetting(next)
	if err := settingsstorefront.ValidateSupportConnectionForTest(next); err != nil {
		return SupportConnectionTestResult{OK: false, Code: "invalid_config", Detail: err.Error()}
	}

	service := NewService(Config{
		Enabled:        true,
		LibredeskURL:   next.LibredeskURL,
		InboxID:        next.InboxID,
		InboxSecret:    next.InboxSecret,
		SessionTTL:     time.Duration(next.SessionTTLSeconds) * time.Second,
		RequestTimeout: time.Duration(next.RequestTimeoutSeconds) * time.Second,
	}, nil, nil)
	if err := service.TestConnection(ctx); err != nil {
		switch {
		case errors.Is(err, ErrUpstreamRejected):
			return SupportConnectionTestResult{OK: false, Code: "upstream_rejected", Detail: err.Error()}
		case errors.Is(err, ErrUpstreamUnavailable):
			return SupportConnectionTestResult{OK: false, Code: "upstream_unavailable", Detail: err.Error()}
		case errors.Is(err, ErrNotConfigured):
			return SupportConnectionTestResult{OK: false, Code: "invalid_config", Detail: err.Error()}
		default:
			return SupportConnectionTestResult{OK: false, Code: "unknown", Detail: err.Error()}
		}
	}
	return SupportConnectionTestResult{OK: true}
}

func (s *ConfigStore) loadFromStore() (settingsstorefront.SupportConnectionSetting, error) {
	if s.settings == nil {
		return settingsstorefront.DefaultSupportConnectionSetting(), nil
	}
	raw, err := s.settings.GetByKey(constants.SettingKeySupportConnectionConfig)
	if err != nil {
		return settingsstorefront.DefaultSupportConnectionSetting(), err
	}
	setting := settingsstorefront.DecodeSupportConnectionSetting(raw, settingsstorefront.DefaultSupportConnectionSetting())
	secret := strings.TrimSpace(setting.InboxSecret)
	if strings.HasPrefix(secret, supportSecretCipherPrefix) {
		plain, decryptErr := crypto.Decrypt(s.encKey, strings.TrimPrefix(secret, supportSecretCipherPrefix))
		if decryptErr != nil {
			return settingsstorefront.DefaultSupportConnectionSetting(), fmt.Errorf("decrypt support inbox secret: %w", decryptErr)
		}
		setting.InboxSecret = strings.TrimSpace(plain)
	}
	return settingsstorefront.NormalizeSupportConnectionSetting(setting), nil
}
