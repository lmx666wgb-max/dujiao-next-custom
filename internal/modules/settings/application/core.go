package settingsapp

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	settingscontract "github.com/dujiao-next/internal/modules/settings/contract"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"golang.org/x/crypto/bcrypt"
)

// Service 是站点设置的核心用例入口：读写、Registry 归一化与声明式副作用。
type Service struct {
	repo                  settingscontract.Store
	registry              Registry
	defaultOrderConfig    config.OrderConfig
	hasDefaultOrderConfig bool
}

// UpdateResult 包含持久化后的设置值及其声明式外部影响。
type UpdateResult struct {
	Value   jsonmap.JSON
	Effects []Effect
}

// HasEffect 判断设置更新是否声明了指定外部影响。
func (result UpdateResult) HasEffect(effect Effect) bool {
	for _, candidate := range result.Effects {
		if candidate == effect {
			return true
		}
	}
	return false
}

// NewService 创建设置服务。可选的订单配置仅在数据库尚未覆盖设置时使用。
func NewService(repo settingscontract.Store, defaultOrderConfig ...config.OrderConfig) *Service {
	service := &Service{
		repo:     repo,
		registry: defaultSettingRegistry,
	}
	if len(defaultOrderConfig) > 0 {
		service.defaultOrderConfig = defaultOrderConfig[0]
		service.hasDefaultOrderConfig = true
	}
	return service
}

// GetByKey 获取设置原始 JSON；不存在时返回 nil。
func (s *Service) GetByKey(key string) (jsonmap.JSON, error) {
	if s == nil || s.repo == nil {
		return nil, nil
	}
	value, found, err := s.repo.GetByKey(key)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, nil
	}
	return value, nil
}

// Update 设置值。
func (s *Service) Update(key string, value map[string]interface{}) (jsonmap.JSON, error) {
	result, err := s.UpdateWithEffects(key, value)
	if err != nil {
		return nil, err
	}
	return result.Value, nil
}

// UpdateWithEffects 设置值并返回成功写入后需要处理的声明式外部影响。
func (s *Service) UpdateWithEffects(key string, value map[string]interface{}) (UpdateResult, error) {
	if s == nil || s.repo == nil {
		return UpdateResult{}, nil
	}
	normalized := s.registry.Normalize(key, jsonmap.JSON(value))
	if err := s.registry.Validate(key, normalized); err != nil {
		return UpdateResult{}, err
	}

	stored, err := s.repo.Upsert(key, normalized)
	if err != nil {
		return UpdateResult{}, err
	}
	return UpdateResult{
		Value:   stored,
		Effects: s.registry.Effects(key),
	}, nil
}

var (
	ErrGuestOrderQueryInvalid         = errors.New("guest order query setting invalid")
	ErrGuestOrderQueryVersionConflict = errors.New("guest order query config version conflict")
)

// GuestOrderQueryPatch 是后台更新游客查单配置的局部补丁。
type GuestOrderQueryPatch struct {
	Enabled         *bool  `json:"enabled"`
	PasswordAction  string `json:"password_action"`
	Password        string `json:"password"`
	ExpectedVersion *int   `json:"expected_version"`
}

// GetGuestOrderQuerySetting 读取游客查单设置；不存在时返回新站默认值。
func (s *Service) GetGuestOrderQuerySetting() (settingsstorefront.GuestOrderQuerySetting, error) {
	if s == nil {
		return settingsstorefront.DefaultGuestOrderQuerySetting(), nil
	}
	raw, err := s.GetByKey(constants.SettingKeyGuestOrderQueryConfig)
	if err != nil {
		return settingsstorefront.GuestOrderQuerySetting{}, err
	}
	return settingsstorefront.DecodeGuestOrderQuerySetting(raw, settingsstorefront.DefaultGuestOrderQuerySetting()), nil
}

// EnsureGuestOrderQuerySetting 只在配置缺失时写入一次默认值。
// existingSite=true 用于升级站点，保持开启；false 用于新安装/空库站点，默认关闭。
func (s *Service) EnsureGuestOrderQuerySetting(existingSite bool) error {
	if s == nil || s.repo == nil {
		return nil
	}
	raw, found, err := s.repo.GetByKey(constants.SettingKeyGuestOrderQueryConfig)
	if err != nil {
		return err
	}
	if found && raw != nil {
		return nil
	}
	setting := settingsstorefront.DefaultGuestOrderQuerySetting()
	setting.Enabled = existingSite
	_, err = s.repo.Upsert(constants.SettingKeyGuestOrderQueryConfig, settingsstorefront.EncodeGuestOrderQuerySetting(setting))
	return err
}

// PatchGuestOrderQuerySetting 校验并保存游客查单配置。
// 关闭时保留密码；开关或密码实际变化时版本号递增，旧解锁 token 立即失效。
func (s *Service) PatchGuestOrderQuerySetting(patch GuestOrderQueryPatch) (settingsstorefront.GuestOrderQuerySetting, error) {
	current, err := s.GetGuestOrderQuerySetting()
	if err != nil {
		return settingsstorefront.GuestOrderQuerySetting{}, err
	}
	if patch.ExpectedVersion != nil && *patch.ExpectedVersion > 0 && *patch.ExpectedVersion != current.ConfigVersion {
		return settingsstorefront.GuestOrderQuerySetting{}, ErrGuestOrderQueryVersionConflict
	}

	next := current
	changed := false
	if patch.Enabled != nil && *patch.Enabled != current.Enabled {
		next.Enabled = *patch.Enabled
		changed = true
	}

	action := strings.ToLower(strings.TrimSpace(patch.PasswordAction))
	switch action {
	case "", "keep":
	case "set":
		password := strings.TrimSpace(patch.Password)
		if err := validateGuestQueryPassword(password); err != nil {
			return settingsstorefront.GuestOrderQuerySetting{}, err
		}
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if hashErr != nil {
			return settingsstorefront.GuestOrderQuerySetting{}, hashErr
		}
		next.PasswordHash = string(hash)
		changed = true
	case "clear":
		if next.PasswordHash != "" {
			next.PasswordHash = ""
			changed = true
		}
	default:
		return settingsstorefront.GuestOrderQuerySetting{}, ErrGuestOrderQueryInvalid
	}

	if changed {
		next.ConfigVersion = current.ConfigVersion + 1
		if next.ConfigVersion < 1 {
			next.ConfigVersion = 1
		}
		next = settingsstorefront.NormalizeGuestOrderQuerySetting(next)
		if _, err := s.UpdateWithEffects(constants.SettingKeyGuestOrderQueryConfig, jsonmap.JSON(settingsstorefront.EncodeGuestOrderQuerySetting(next))); err != nil {
			return settingsstorefront.GuestOrderQuerySetting{}, err
		}
	}
	return next, nil
}

func validateGuestQueryPassword(password string) error {
	if password == "" {
		return ErrGuestOrderQueryInvalid
	}
	if utf8.RuneCountInString(password) < 6 || utf8.RuneCountInString(password) > 64 {
		return ErrGuestOrderQueryInvalid
	}
	if len([]byte(password)) > 72 {
		return ErrGuestOrderQueryInvalid
	}
	return nil
}

// GetGuestOrderQueryPublicSetting 返回公开配置，不包含密码摘要。
func (s *Service) GetGuestOrderQueryPublicSetting() (map[string]interface{}, error) {
	setting, err := s.GetGuestOrderQuerySetting()
	if err != nil {
		return nil, err
	}
	return settingsstorefront.GuestOrderQueryPublicSetting(setting), nil
}
