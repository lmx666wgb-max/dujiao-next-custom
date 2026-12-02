package guestquery

import (
	"errors"

	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
)

var ErrDisabled = errors.New("guest order query disabled")

// SettingProvider 读取游客查单配置。
type SettingProvider interface {
	GetGuestOrderQuerySetting() (settingsstorefront.GuestOrderQuerySetting, error)
}

// Gate 只负责游客查单总开关。
type Gate struct {
	settings SettingProvider
}

func NewGate(settings SettingProvider) *Gate {
	return &Gate{settings: settings}
}

// Check 校验游客查单是否开启；读取失败时 fail closed。
func (g *Gate) Check() error {
	if g == nil || g.settings == nil {
		return ErrDisabled
	}
	setting, err := g.settings.GetGuestOrderQuerySetting()
	if err != nil || !setting.Enabled {
		return ErrDisabled
	}
	return nil
}
