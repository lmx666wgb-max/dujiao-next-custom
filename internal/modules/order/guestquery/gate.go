package guestquery

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	reseller "github.com/dujiao-next/internal/modules/reseller/contract"
	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"

	"golang.org/x/crypto/bcrypt"
)

const (
	tokenPrefix = "gq1"
	tokenTTL    = 30 * time.Minute
)

var (
	ErrDisabled        = errors.New("guest order query disabled")
	ErrPasswordInvalid = errors.New("guest query password invalid")
	ErrTokenInvalid    = errors.New("guest query token invalid")
)

// SettingProvider 读取游客查单配置。
type SettingProvider interface {
	GetGuestOrderQuerySetting() (settingsstorefront.GuestOrderQuerySetting, error)
}

// Gate 负责游客查单开关、入口密码和短期 token。
type Gate struct {
	settings SettingProvider
	secret   []byte
	now      func() time.Time
}

func NewGate(settings SettingProvider, secret string) *Gate {
	return &Gate{
		settings: settings,
		secret:   []byte(strings.TrimSpace(secret)),
		now:      time.Now,
	}
}

// Setting 返回当前配置；读取失败时 fail closed。
func (g *Gate) Setting() (settingsstorefront.GuestOrderQuerySetting, error) {
	if g == nil || g.settings == nil {
		return settingsstorefront.GuestOrderQuerySetting{}, ErrDisabled
	}
	setting, err := g.settings.GetGuestOrderQuerySetting()
	if err != nil {
		return settingsstorefront.GuestOrderQuerySetting{}, ErrDisabled
	}
	return setting, nil
}

// Check 校验开关与入口密码 token。无密码时只校验开关。
func (g *Gate) Check(tenant reseller.TenantContext, token string) error {
	setting, err := g.Setting()
	if err != nil {
		return ErrDisabled
	}
	if !setting.Enabled {
		return ErrDisabled
	}
	if setting.PasswordHash == "" {
		return nil
	}
	if err := g.ValidateToken(setting, tenant, token); err != nil {
		return ErrTokenInvalid
	}
	return nil
}

// Unlock 校验入口密码并签发 token。
func (g *Gate) Unlock(tenant reseller.TenantContext, password string) (string, time.Time, error) {
	setting, err := g.Setting()
	if err != nil || !setting.Enabled {
		return "", time.Time{}, ErrDisabled
	}
	if setting.PasswordHash == "" {
		// 无密码时不需要 token，返回空 token 表示直接放行。
		return "", time.Time{}, nil
	}
	if bcrypt.CompareHashAndPassword([]byte(setting.PasswordHash), []byte(password)) != nil {
		return "", time.Time{}, ErrPasswordInvalid
	}
	now := g.now()
	expiresAt := now.Add(tokenTTL)
	payload := tokenPayload{
		Version:   setting.ConfigVersion,
		Tenant:    tenantKey(tenant),
		IssuedAt:  now.Unix(),
		ExpiresAt: expiresAt.Unix(),
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", time.Time{}, ErrTokenInvalid
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	signature := g.sign(encoded)
	return tokenPrefix + "." + encoded + "." + signature, expiresAt, nil
}

// ValidateToken 校验 token 的签名、租户、版本和有效期。
func (g *Gate) ValidateToken(setting settingsstorefront.GuestOrderQuerySetting, tenant reseller.TenantContext, token string) error {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 || parts[0] != tokenPrefix {
		return ErrTokenInvalid
	}
	expected := g.sign(parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return ErrTokenInvalid
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return ErrTokenInvalid
	}
	var payload tokenPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ErrTokenInvalid
	}
	if payload.Version != setting.ConfigVersion {
		return ErrTokenInvalid
	}
	if payload.Tenant != tenantKey(tenant) {
		return ErrTokenInvalid
	}
	if payload.ExpiresAt <= g.now().Unix() {
		return ErrTokenInvalid
	}
	return nil
}

func (g *Gate) sign(payload string) string {
	mac := hmac.New(sha256.New, g.secret)
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

func tenantKey(tenant reseller.TenantContext) string {
	if tenant.ResellerID != nil && *tenant.ResellerID > 0 && !tenant.Unavailable {
		return "reseller:" + strconv.FormatUint(uint64(*tenant.ResellerID), 10)
	}
	return "main"
}

type tokenPayload struct {
	Version   int    `json:"v"`
	Tenant    string `json:"tenant"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}
