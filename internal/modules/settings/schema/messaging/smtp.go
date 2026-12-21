package settingsmessaging

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/dujiao-next/internal/config"
	settingsvalue "github.com/dujiao-next/internal/modules/settings/schema/value"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

var ErrSMTPConfigInvalid = errors.New("smtp config invalid")

const (
	SMTPChannelDomestic = "domestic"
	SMTPChannelOverseas = "overseas"
)

// SMTPVerifyCodeSetting SMTP 验证码相关配置。
type SMTPVerifyCodeSetting struct {
	ExpireMinutes       int `json:"expire_minutes"`
	SendIntervalSeconds int `json:"send_interval_seconds"`
	MaxAttempts         int `json:"max_attempts"`
	Length              int `json:"length"`
}

// SMTPChannelSetting 单个发信通道配置。
type SMTPChannelSetting struct {
	Enabled  bool   `json:"enabled"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	From     string `json:"from"`
	FromName string `json:"from_name"`
	UseTLS   bool   `json:"use_tls"`
	UseSSL   bool   `json:"use_ssl"`
}

// SMTPChannelsSetting 国内/海外双通道配置。
type SMTPChannelsSetting struct {
	Domestic SMTPChannelSetting `json:"domestic"`
	Overseas SMTPChannelSetting `json:"overseas"`
}

// SMTPRoutingSetting 按收件人邮箱后缀分流配置。
type SMTPRoutingSetting struct {
	Enabled         bool     `json:"enabled"`
	DefaultChannel  string   `json:"default_channel"`
	DomesticDomains []string `json:"domestic_domains"`
	OverseasDomains []string `json:"overseas_domains"`
}

// SMTPVerifyCodeRetrySetting 验证码重发切换与发送失败兜底配置。
type SMTPVerifyCodeRetrySetting struct {
	Enabled         bool `json:"enabled"`
	SwitchOnAttempt int  `json:"switch_on_attempt"`
	FailoverEnabled bool `json:"failover_enabled"`
}

// SMTPLegacyMigrationInfo 旧版单通道配置迁移提示。
type SMTPLegacyMigrationInfo struct {
	Migrated     bool   `json:"migrated"`
	SenderDomain string `json:"sender_domain"`
	TargetChannel string `json:"target_channel"`
	Unrecognized bool   `json:"unrecognized"`
}

// SMTPSetting SMTP 配置实体。
type SMTPSetting struct {
	Enabled                  bool                        `json:"enabled"`
	Channels                 SMTPChannelsSetting         `json:"channels"`
	Routing                  SMTPRoutingSetting          `json:"routing"`
	VerifyCodeRetry          SMTPVerifyCodeRetrySetting  `json:"verify_code_retry"`
	OrderNotificationEnabled bool                        `json:"order_notification_enabled"`
	VerifyCode               SMTPVerifyCodeSetting       `json:"verify_code"`

	// 以下字段仅用于兼容旧代码/旧测试读取主通道视图，不再写入持久化结构。
	Host     string `json:"-"`
	Port     int    `json:"-"`
	Username string `json:"-"`
	Password string `json:"-"`
	From     string `json:"-"`
	FromName string `json:"-"`
	UseTLS   bool   `json:"-"`
	UseSSL   bool   `json:"-"`

	// LegacyMigration 仅当本次读取由旧版单通道配置即时迁移而来时非空，不落库。
	LegacyMigration *SMTPLegacyMigrationInfo `json:"-"`
}

// SMTPVerifyCodePatch SMTP 验证码配置补丁。
type SMTPVerifyCodePatch struct {
	ExpireMinutes       *int `json:"expire_minutes"`
	SendIntervalSeconds *int `json:"send_interval_seconds"`
	MaxAttempts         *int `json:"max_attempts"`
	Length              *int `json:"length"`
}

// SMTPChannelPatch 单个通道补丁。
type SMTPChannelPatch struct {
	Enabled  *bool   `json:"enabled"`
	Host     *string `json:"host"`
	Port     *int    `json:"port"`
	Username *string `json:"username"`
	Password *string `json:"password"`
	From     *string `json:"from"`
	FromName *string `json:"from_name"`
	UseTLS   *bool   `json:"use_tls"`
	UseSSL   *bool   `json:"use_ssl"`
}

// SMTPChannelsPatch 双通道补丁。
type SMTPChannelsPatch struct {
	Domestic *SMTPChannelPatch `json:"domestic"`
	Overseas *SMTPChannelPatch `json:"overseas"`
}

// SMTPRoutingPatch 分流规则补丁。
type SMTPRoutingPatch struct {
	Enabled         *bool     `json:"enabled"`
	DefaultChannel  *string   `json:"default_channel"`
	DomesticDomains *[]string `json:"domestic_domains"`
	OverseasDomains *[]string `json:"overseas_domains"`
}

// SMTPVerifyCodeRetryPatch 重发切换配置补丁。
type SMTPVerifyCodeRetryPatch struct {
	Enabled         *bool `json:"enabled"`
	SwitchOnAttempt *int  `json:"switch_on_attempt"`
	FailoverEnabled *bool `json:"failover_enabled"`
}

// SMTPSettingPatch SMTP 配置补丁（支持部分更新，并兼容旧版单通道字段）。
type SMTPSettingPatch struct {
	Enabled                  *bool                         `json:"enabled"`
	Channels                 *SMTPChannelsPatch            `json:"channels"`
	Routing                  *SMTPRoutingPatch             `json:"routing"`
	VerifyCodeRetry          *SMTPVerifyCodeRetryPatch     `json:"verify_code_retry"`
	OrderNotificationEnabled *bool                         `json:"order_notification_enabled"`
	VerifyCode               *SMTPVerifyCodePatch          `json:"verify_code"`

	// 旧版单通道补丁字段（保留兼容；新前端只使用 v2 结构）。
	Host     *string `json:"host"`
	Port     *int    `json:"port"`
	Username *string `json:"username"`
	Password *string `json:"password"`
	From     *string `json:"from"`
	FromName *string `json:"from_name"`
	UseTLS   *bool   `json:"use_tls"`
	UseSSL   *bool   `json:"use_ssl"`
}

// DefaultDomesticSMTPDomains 内置国内邮箱后缀。
func DefaultDomesticSMTPDomains() []string {
	return []string{
		"qq.com", "foxmail.com", "vip.qq.com",
		"163.com", "126.com", "vip.163.com", "vip.126.com", "yeah.net", "188.com",
		"139.com", "189.cn",
		"sina.com", "sina.cn", "sohu.com", "21cn.com",
	}
}

// DefaultOverseasSMTPDomains 内置海外邮箱后缀。
func DefaultOverseasSMTPDomains() []string {
	return []string{
		"gmail.com", "googlemail.com",
		"outlook.com", "hotmail.com", "live.com", "msn.com",
		"icloud.com", "me.com", "mac.com",
		"yahoo.com", "yahoo.co.jp", "ymail.com",
		"proton.me", "protonmail.com",
		"aol.com", "gmx.com", "mail.com", "zoho.com", "yandex.com", "fastmail.com",
	}
}

// NormalizeSMTPChannelName 归一化通道名，未知值回落到国内通道。
func NormalizeSMTPChannelName(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case SMTPChannelOverseas:
		return SMTPChannelOverseas
	default:
		return SMTPChannelDomestic
	}
}

// SMTPChannelLabel 返回通道显示名。
func SMTPChannelLabel(channel string) string {
	if NormalizeSMTPChannelName(channel) == SMTPChannelOverseas {
		return "海外通道"
	}
	return "国内通道"
}

// SMTPChannelConfigured 判断通道是否已填写完整的发信必填项。
func SMTPChannelConfigured(channel SMTPChannelSetting) bool {
	return strings.TrimSpace(channel.Host) != "" &&
		strings.TrimSpace(channel.From) != "" &&
		channel.Port > 0 && channel.Port <= 65535
}

// IsSMTPChannelActive 判断通道是否已启用且配置完整。
func IsSMTPChannelActive(channel SMTPChannelSetting) bool {
	return channel.Enabled && SMTPChannelConfigured(channel)
}

// NormalizeDomainRule 归一化单个邮箱后缀规则。
func NormalizeDomainRule(raw string) string {
	domain := strings.ToLower(strings.TrimSpace(raw))
	domain = strings.TrimPrefix(domain, "@")
	domain = strings.TrimSuffix(domain, ".")
	return domain
}

// ValidateDomainRule 校验邮箱后缀格式。
func ValidateDomainRule(domain string) error {
	if domain == "" {
		return fmt.Errorf("%w: 邮箱后缀不能为空", ErrSMTPConfigInvalid)
	}
	if len(domain) > 253 {
		return fmt.Errorf("%w: 邮箱后缀过长: %s", ErrSMTPConfigInvalid, domain)
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return fmt.Errorf("%w: 邮箱后缀格式无效: %s", ErrSMTPConfigInvalid, domain)
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 {
			return fmt.Errorf("%w: 邮箱后缀格式无效: %s", ErrSMTPConfigInvalid, domain)
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return fmt.Errorf("%w: 邮箱后缀格式无效: %s", ErrSMTPConfigInvalid, domain)
		}
		for _, r := range label {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
				continue
			}
			return fmt.Errorf("%w: 邮箱后缀格式无效: %s", ErrSMTPConfigInvalid, domain)
		}
	}
	return nil
}

// ExtractEmailDomain 从邮箱地址中提取归一化域名。
func ExtractEmailDomain(email string) string {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return ""
	}
	addr := trimmed
	if parsed, err := mail.ParseAddress(trimmed); err == nil {
		addr = parsed.Address
	}
	at := strings.LastIndex(addr, "@")
	if at < 0 || at == len(addr)-1 {
		return ""
	}
	return NormalizeDomainRule(addr[at+1:])
}

// ExtractSenderDomain 从发件邮箱（为空时回退用户名）中提取域名。
func ExtractSenderDomain(from, username string) string {
	if domain := ExtractEmailDomain(from); domain != "" {
		return domain
	}
	return ExtractEmailDomain(username)
}

// ClassifySMTPDomain 根据规则清单归类收件人域名，返回通道与命中的后缀规则。
// 精确匹配优先，其次按最长后缀匹配；notqq.com 不会误命中 qq.com。
func ClassifySMTPDomain(domain string, domesticDomains, overseasDomains []string) (channel, matched string) {
	normalized := NormalizeDomainRule(domain)
	if normalized == "" {
		return "", ""
	}
	bestLength := -1
	for _, rule := range domesticDomains {
		normalizedRule := NormalizeDomainRule(rule)
		if normalizedRule == "" {
			continue
		}
		if normalized == normalizedRule || strings.HasSuffix(normalized, "."+normalizedRule) {
			if len(normalizedRule) > bestLength {
				bestLength = len(normalizedRule)
				channel = SMTPChannelDomestic
				matched = normalizedRule
			}
		}
	}
	for _, rule := range overseasDomains {
		normalizedRule := NormalizeDomainRule(rule)
		if normalizedRule == "" {
			continue
		}
		if normalized == normalizedRule || strings.HasSuffix(normalized, "."+normalizedRule) {
			if len(normalizedRule) > bestLength {
				bestLength = len(normalizedRule)
				channel = SMTPChannelOverseas
				matched = normalizedRule
			}
		}
	}
	return channel, matched
}

// DefaultSMTPSetting 根据静态配置生成默认 SMTP 设置。
func DefaultSMTPSetting(cfg config.EmailConfig) SMTPSetting {
	setting := SMTPSetting{
		Enabled:                  cfg.Enabled,
		OrderNotificationEnabled: true,
		Routing: SMTPRoutingSetting{
			Enabled:         true,
			DefaultChannel:  SMTPChannelDomestic,
			DomesticDomains: DefaultDomesticSMTPDomains(),
			OverseasDomains: DefaultOverseasSMTPDomains(),
		},
		VerifyCodeRetry: SMTPVerifyCodeRetrySetting{
			Enabled:         true,
			SwitchOnAttempt: 3,
			FailoverEnabled: true,
		},
		VerifyCode: SMTPVerifyCodeSetting{
			ExpireMinutes:       cfg.VerifyCode.ExpireMinutes,
			SendIntervalSeconds: cfg.VerifyCode.SendIntervalSeconds,
			MaxAttempts:         cfg.VerifyCode.MaxAttempts,
			Length:              cfg.VerifyCode.Length,
		},
	}

	if hasChannelConfigData(cfg.Channels.Domestic) || hasChannelConfigData(cfg.Channels.Overseas) {
		setting.Channels = SMTPChannelsSetting{
			Domestic: channelConfigToSetting(cfg.Channels.Domestic),
			Overseas: channelConfigToSetting(cfg.Channels.Overseas),
		}
		setting.Routing.Enabled = cfg.Routing.Enabled
		if strings.TrimSpace(cfg.Routing.DefaultChannel) != "" {
			setting.Routing.DefaultChannel = cfg.Routing.DefaultChannel
		}
		if cfg.Routing.DomesticDomains != nil || cfg.Routing.OverseasDomains != nil {
			setting.Routing.DomesticDomains = append([]string(nil), cfg.Routing.DomesticDomains...)
			setting.Routing.OverseasDomains = append([]string(nil), cfg.Routing.OverseasDomains...)
		}
		setting.VerifyCodeRetry = SMTPVerifyCodeRetrySetting{
			Enabled:         cfg.VerifyCodeRetry.Enabled,
			SwitchOnAttempt: cfg.VerifyCodeRetry.SwitchOnAttempt,
			FailoverEnabled: cfg.VerifyCodeRetry.FailoverEnabled,
		}
		return NormalizeSMTPSetting(setting)
	}

	legacyChannel := SMTPChannelSetting{
		Enabled:  cfg.Enabled,
		Host:     strings.TrimSpace(cfg.Host),
		Port:     cfg.Port,
		Username: strings.TrimSpace(cfg.Username),
		Password: strings.TrimSpace(cfg.Password),
		From:     strings.TrimSpace(cfg.From),
		FromName: strings.TrimSpace(cfg.FromName),
		UseTLS:   cfg.UseTLS,
		UseSSL:   cfg.UseSSL,
	}
	legacyChannel = normalizeSMTPChannelSetting(legacyChannel)
	if legacyChannel.Enabled || SMTPChannelConfigured(legacyChannel) {
		legacyChannel.Enabled = cfg.Enabled || SMTPChannelConfigured(legacyChannel)
		domain := ExtractSenderDomain(legacyChannel.From, legacyChannel.Username)
		targetChannel, matched := ClassifySMTPDomain(domain, setting.Routing.DomesticDomains, setting.Routing.OverseasDomains)
		unrecognized := domain == "" || matched == ""
		if matched == "" || targetChannel == "" {
			targetChannel = SMTPChannelDomestic
		}
		if targetChannel == SMTPChannelOverseas {
			setting.Channels.Overseas = legacyChannel
		} else {
			setting.Channels.Domestic = legacyChannel
		}
		setting.LegacyMigration = &SMTPLegacyMigrationInfo{
			Migrated:      true,
			SenderDomain:  domain,
			TargetChannel: targetChannel,
			Unrecognized:  unrecognized,
		}
	}

	return NormalizeSMTPSetting(setting)
}

func hasChannelConfigData(channel config.SMTPChannelConfig) bool {
	return channel.Enabled ||
		strings.TrimSpace(channel.Host) != "" ||
		strings.TrimSpace(channel.Username) != "" ||
		strings.TrimSpace(channel.From) != ""
}

func settingChannelHasData(channel SMTPChannelSetting) bool {
	return channel.Enabled ||
		strings.TrimSpace(channel.Host) != "" ||
		strings.TrimSpace(channel.Username) != "" ||
		strings.TrimSpace(channel.From) != ""
}

func channelConfigToSetting(channel config.SMTPChannelConfig) SMTPChannelSetting {
	return SMTPChannelSetting{
		Enabled:  channel.Enabled,
		Host:     channel.Host,
		Port:     channel.Port,
		Username: channel.Username,
		Password: channel.Password,
		From:     channel.From,
		FromName: channel.FromName,
		UseTLS:   channel.UseTLS,
		UseSSL:   channel.UseSSL,
	}
}

func settingToChannelConfig(channel SMTPChannelSetting) config.SMTPChannelConfig {
	return config.SMTPChannelConfig{
		Enabled:  channel.Enabled,
		Host:     channel.Host,
		Port:     channel.Port,
		Username: channel.Username,
		Password: channel.Password,
		From:     channel.From,
		FromName: channel.FromName,
		UseTLS:   channel.UseTLS,
		UseSSL:   channel.UseSSL,
	}
}

func normalizeSMTPChannelSetting(channel SMTPChannelSetting) SMTPChannelSetting {
	channel.Host = strings.TrimSpace(channel.Host)
	channel.Username = strings.TrimSpace(channel.Username)
	channel.Password = strings.TrimSpace(channel.Password)
	channel.From = strings.TrimSpace(channel.From)
	if parsed, err := mail.ParseAddress(channel.From); err == nil {
		channel.From = parsed.Address
	}
	channel.FromName = strings.TrimSpace(channel.FromName)
	if channel.Port <= 0 {
		channel.Port = 587
	}
	return channel
}

func normalizeDomainList(items []string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		domain := NormalizeDomainRule(item)
		if domain == "" {
			continue
		}
		if _, exists := seen[domain]; exists {
			continue
		}
		seen[domain] = struct{}{}
		result = append(result, domain)
	}
	return result
}

func primaryChannelForLegacyView(channels SMTPChannelsSetting) SMTPChannelSetting {
	if IsSMTPChannelActive(channels.Domestic) {
		return channels.Domestic
	}
	if IsSMTPChannelActive(channels.Overseas) {
		return channels.Overseas
	}
	if SMTPChannelConfigured(channels.Domestic) {
		return channels.Domestic
	}
	if SMTPChannelConfigured(channels.Overseas) {
		return channels.Overseas
	}
	return channels.Domestic
}

func syncLegacyView(setting *SMTPSetting) {
	primary := primaryChannelForLegacyView(setting.Channels)
	setting.Host = primary.Host
	setting.Port = primary.Port
	setting.Username = primary.Username
	setting.Password = primary.Password
	setting.From = primary.From
	setting.FromName = primary.FromName
	setting.UseTLS = primary.UseTLS
	setting.UseSSL = primary.UseSSL
}

// NormalizeSMTPSetting 归一化 SMTP 配置并补齐默认值。
func NormalizeSMTPSetting(setting SMTPSetting) SMTPSetting {
	setting.Host = strings.TrimSpace(setting.Host)
	setting.Username = strings.TrimSpace(setting.Username)
	setting.Password = strings.TrimSpace(setting.Password)
	setting.From = strings.TrimSpace(setting.From)
	setting.FromName = strings.TrimSpace(setting.FromName)
	if setting.Port <= 0 {
		setting.Port = 587
	}

	setting.Channels.Domestic = normalizeSMTPChannelSetting(setting.Channels.Domestic)
	setting.Channels.Overseas = normalizeSMTPChannelSetting(setting.Channels.Overseas)
	setting.Routing.DefaultChannel = NormalizeSMTPChannelName(setting.Routing.DefaultChannel)
	setting.Routing.DomesticDomains = normalizeDomainList(setting.Routing.DomesticDomains)
	setting.Routing.OverseasDomains = normalizeDomainList(setting.Routing.OverseasDomains)

	// 兼容直接构造的旧版单通道结构：未显式提供 channels 时，把顶层旧字段迁入对应通道。
	if !settingChannelHasData(setting.Channels.Domestic) && !settingChannelHasData(setting.Channels.Overseas) &&
		(setting.Host != "" || setting.From != "" || setting.Username != "") {
		legacyChannel := normalizeSMTPChannelSetting(SMTPChannelSetting{
			Enabled:  setting.Enabled,
			Host:     setting.Host,
			Port:     setting.Port,
			Username: setting.Username,
			Password: setting.Password,
			From:     setting.From,
			FromName: setting.FromName,
			UseTLS:   setting.UseTLS,
			UseSSL:   setting.UseSSL,
		})
		domesticRules := setting.Routing.DomesticDomains
		overseasRules := setting.Routing.OverseasDomains
		if len(domesticRules) == 0 && len(overseasRules) == 0 {
			domesticRules = DefaultDomesticSMTPDomains()
			overseasRules = DefaultOverseasSMTPDomains()
		}
		targetChannel, _ := ClassifySMTPDomain(ExtractSenderDomain(legacyChannel.From, legacyChannel.Username), domesticRules, overseasRules)
		legacyChannel.Enabled = setting.Enabled || SMTPChannelConfigured(legacyChannel)
		if targetChannel == SMTPChannelOverseas {
			setting.Channels.Overseas = legacyChannel
		} else {
			setting.Channels.Domestic = legacyChannel
		}
	}

	if setting.VerifyCodeRetry.SwitchOnAttempt < 2 || setting.VerifyCodeRetry.SwitchOnAttempt > 5 {
		setting.VerifyCodeRetry.SwitchOnAttempt = 3
	}

	if setting.VerifyCode.ExpireMinutes <= 0 {
		setting.VerifyCode.ExpireMinutes = 10
	}
	if setting.VerifyCode.SendIntervalSeconds <= 0 {
		setting.VerifyCode.SendIntervalSeconds = 60
	}
	if setting.VerifyCode.MaxAttempts <= 0 {
		setting.VerifyCode.MaxAttempts = 5
	}
	if setting.VerifyCode.Length < 4 || setting.VerifyCode.Length > 10 {
		setting.VerifyCode.Length = 6
	}

	syncLegacyView(&setting)
	return setting
}

func validateSMTPChannel(channel SMTPChannelSetting, label string, requireComplete bool) error {
	if channel.Port <= 0 || channel.Port > 65535 {
		return fmt.Errorf("%w: %s端口必须在 1-65535", ErrSMTPConfigInvalid, label)
	}
	if channel.UseTLS && channel.UseSSL {
		return fmt.Errorf("%w: %s的 STARTTLS 与 SSL 不能同时开启", ErrSMTPConfigInvalid, label)
	}
	if !requireComplete {
		return nil
	}
	if strings.TrimSpace(channel.Host) == "" {
		return fmt.Errorf("%w: %s的 SMTP 主机不能为空", ErrSMTPConfigInvalid, label)
	}
	if strings.TrimSpace(channel.From) == "" {
		return fmt.Errorf("%w: %s的发件人邮箱不能为空", ErrSMTPConfigInvalid, label)
	}
	if _, err := mail.ParseAddress(channel.From); err != nil {
		return fmt.Errorf("%w: %s的发件人邮箱格式无效", ErrSMTPConfigInvalid, label)
	}
	return nil
}

// ValidateSMTPSetting 校验 SMTP 配置合法性。
func ValidateSMTPSetting(setting SMTPSetting) error {
	if setting.VerifyCode.Length < 4 || setting.VerifyCode.Length > 10 {
		return fmt.Errorf("%w: 验证码长度需在 4-10 之间", ErrSMTPConfigInvalid)
	}
	if setting.VerifyCode.ExpireMinutes <= 0 {
		return fmt.Errorf("%w: 验证码过期时间必须大于 0", ErrSMTPConfigInvalid)
	}
	if setting.VerifyCode.SendIntervalSeconds <= 0 {
		return fmt.Errorf("%w: 验证码发送间隔必须大于 0", ErrSMTPConfigInvalid)
	}
	if setting.VerifyCode.MaxAttempts <= 0 {
		return fmt.Errorf("%w: 验证码尝试次数必须大于 0", ErrSMTPConfigInvalid)
	}
	if setting.VerifyCodeRetry.SwitchOnAttempt < 2 || setting.VerifyCodeRetry.SwitchOnAttempt > 5 {
		return fmt.Errorf("%w: 验证码重发切换次数需在 2-5 之间", ErrSMTPConfigInvalid)
	}
	if setting.UseTLS && setting.UseSSL {
		return fmt.Errorf("%w: STARTTLS 与 SSL 不能同时开启", ErrSMTPConfigInvalid)
	}
	if err := validateSMTPChannel(setting.Channels.Domestic, "国内通道", setting.Enabled && setting.Channels.Domestic.Enabled); err != nil {
		return err
	}
	if err := validateSMTPChannel(setting.Channels.Overseas, "海外通道", setting.Enabled && setting.Channels.Overseas.Enabled); err != nil {
		return err
	}

	if err := validateDomainRules(setting.Routing); err != nil {
		return err
	}

	if !setting.Enabled {
		return nil
	}
	if !setting.Channels.Domestic.Enabled && !setting.Channels.Overseas.Enabled {
		return fmt.Errorf("%w: 启用邮件发送时至少需要启用一个发送通道", ErrSMTPConfigInvalid)
	}
	return nil
}

func validateDomainRules(routing SMTPRoutingSetting) error {
	seen := make(map[string]string, len(routing.DomesticDomains)+len(routing.OverseasDomains))
	for _, domain := range routing.DomesticDomains {
		if err := ValidateDomainRule(domain); err != nil {
			return err
		}
		if previous, exists := seen[domain]; exists && previous != SMTPChannelDomestic {
			return fmt.Errorf("%w: 邮箱后缀 %s 不能同时出现在国内和海外规则中", ErrSMTPConfigInvalid, domain)
		}
		seen[domain] = SMTPChannelDomestic
	}
	for _, domain := range routing.OverseasDomains {
		if err := ValidateDomainRule(domain); err != nil {
			return err
		}
		if previous, exists := seen[domain]; exists && previous != SMTPChannelOverseas {
			return fmt.Errorf("%w: 邮箱后缀 %s 不能同时出现在国内和海外规则中", ErrSMTPConfigInvalid, domain)
		}
		seen[domain] = SMTPChannelOverseas
	}
	return nil
}

// SMTPSettingToConfig 将 SMTP 设置转换为运行时配置。
func SMTPSettingToConfig(setting SMTPSetting) config.EmailConfig {
	normalized := NormalizeSMTPSetting(setting)
	primary := primaryChannelForLegacyView(normalized.Channels)
	return config.EmailConfig{
		Enabled:  normalized.Enabled,
		Host:     primary.Host,
		Port:     primary.Port,
		Username: primary.Username,
		Password: primary.Password,
		From:     primary.From,
		FromName: primary.FromName,
		UseTLS:   primary.UseTLS,
		UseSSL:   primary.UseSSL,
		VerifyCode: config.VerifyCodeConfig{
			ExpireMinutes:       normalized.VerifyCode.ExpireMinutes,
			SendIntervalSeconds: normalized.VerifyCode.SendIntervalSeconds,
			MaxAttempts:         normalized.VerifyCode.MaxAttempts,
			Length:              normalized.VerifyCode.Length,
		},
		Channels: config.EmailChannelsConfig{
			Domestic: settingToChannelConfig(normalized.Channels.Domestic),
			Overseas: settingToChannelConfig(normalized.Channels.Overseas),
		},
		Routing: config.SMTPRoutingConfig{
			Enabled:         normalized.Routing.Enabled,
			DefaultChannel:  normalized.Routing.DefaultChannel,
			DomesticDomains: append([]string(nil), normalized.Routing.DomesticDomains...),
			OverseasDomains: append([]string(nil), normalized.Routing.OverseasDomains...),
		},
		VerifyCodeRetry: config.VerifyCodeRetryConfig{
			Enabled:         normalized.VerifyCodeRetry.Enabled,
			SwitchOnAttempt: normalized.VerifyCodeRetry.SwitchOnAttempt,
			FailoverEnabled: normalized.VerifyCodeRetry.FailoverEnabled,
		},
	}
}

func encodeSMTPChannel(channel SMTPChannelSetting) map[string]interface{} {
	return map[string]interface{}{
		"enabled":   channel.Enabled,
		"host":      channel.Host,
		"port":      channel.Port,
		"username":  channel.Username,
		"password":  channel.Password,
		"from":      channel.From,
		"from_name": channel.FromName,
		"use_tls":   channel.UseTLS,
		"use_ssl":   channel.UseSSL,
	}
}

func maskSMTPChannel(channel SMTPChannelSetting) map[string]interface{} {
	return map[string]interface{}{
		"enabled":      channel.Enabled,
		"host":         channel.Host,
		"port":         channel.Port,
		"username":     channel.Username,
		"password":     "",
		"has_password": channel.Password != "",
		"from":         channel.From,
		"from_name":    channel.FromName,
		"use_tls":      channel.UseTLS,
		"use_ssl":      channel.UseSSL,
	}
}

// EncodeSMTPSetting 将 SMTP 设置编码为 settings 表结构。
func EncodeSMTPSetting(setting SMTPSetting) jsonmap.JSON {
	normalized := NormalizeSMTPSetting(setting)
	return jsonmap.JSON{
		"enabled":                    normalized.Enabled,
		"order_notification_enabled": normalized.OrderNotificationEnabled,
		"channels": map[string]interface{}{
			"domestic": encodeSMTPChannel(normalized.Channels.Domestic),
			"overseas": encodeSMTPChannel(normalized.Channels.Overseas),
		},
		"routing": map[string]interface{}{
			"enabled":          normalized.Routing.Enabled,
			"default_channel":  normalized.Routing.DefaultChannel,
			"domestic_domains": normalized.Routing.DomesticDomains,
			"overseas_domains": normalized.Routing.OverseasDomains,
		},
		"verify_code_retry": map[string]interface{}{
			"enabled":           normalized.VerifyCodeRetry.Enabled,
			"switch_on_attempt": normalized.VerifyCodeRetry.SwitchOnAttempt,
			"failover_enabled":  normalized.VerifyCodeRetry.FailoverEnabled,
		},
		"verify_code": map[string]interface{}{
			"expire_minutes":        normalized.VerifyCode.ExpireMinutes,
			"send_interval_seconds": normalized.VerifyCode.SendIntervalSeconds,
			"max_attempts":          normalized.VerifyCode.MaxAttempts,
			"length":                normalized.VerifyCode.Length,
		},
	}
}

// MaskSMTPSettingForAdmin 返回脱敏后的 SMTP 设置。
func MaskSMTPSettingForAdmin(setting SMTPSetting) jsonmap.JSON {
	normalized := NormalizeSMTPSetting(setting)
	masked := jsonmap.JSON{
		"enabled":                    normalized.Enabled,
		"order_notification_enabled": normalized.OrderNotificationEnabled,
		"channels": map[string]interface{}{
			"domestic": maskSMTPChannel(normalized.Channels.Domestic),
			"overseas": maskSMTPChannel(normalized.Channels.Overseas),
		},
		"routing": map[string]interface{}{
			"enabled":          normalized.Routing.Enabled,
			"default_channel":  normalized.Routing.DefaultChannel,
			"domestic_domains": normalized.Routing.DomesticDomains,
			"overseas_domains": normalized.Routing.OverseasDomains,
		},
		"verify_code_retry": map[string]interface{}{
			"enabled":           normalized.VerifyCodeRetry.Enabled,
			"switch_on_attempt": normalized.VerifyCodeRetry.SwitchOnAttempt,
			"failover_enabled":  normalized.VerifyCodeRetry.FailoverEnabled,
		},
		"verify_code": map[string]interface{}{
			"expire_minutes":        normalized.VerifyCode.ExpireMinutes,
			"send_interval_seconds": normalized.VerifyCode.SendIntervalSeconds,
			"max_attempts":          normalized.VerifyCode.MaxAttempts,
			"length":                normalized.VerifyCode.Length,
		},
		"default_domains": map[string]interface{}{
			"domestic_domains": DefaultDomesticSMTPDomains(),
			"overseas_domains": DefaultOverseasSMTPDomains(),
		},
	}
	if normalized.LegacyMigration != nil {
		masked["legacy_migration"] = map[string]interface{}{
			"migrated":       normalized.LegacyMigration.Migrated,
			"sender_domain":  normalized.LegacyMigration.SenderDomain,
			"target_channel": normalized.LegacyMigration.TargetChannel,
			"unrecognized":   normalized.LegacyMigration.Unrecognized,
		}
	}
	return masked
}

func readBool(source map[string]interface{}, key string, fallback bool) bool {
	return settingsvalue.ReadBool(source, key, fallback)
}

func readInt(source map[string]interface{}, key string, fallback int) int {
	return settingsvalue.ReadInt(source, key, fallback)
}

func readOptionalString(source map[string]interface{}, key string, fallback string) string {
	value, exists := source[key]
	if !exists {
		return fallback
	}
	text, ok := value.(string)
	if !ok {
		return fallback
	}
	return strings.TrimSpace(text)
}

func decodeSMTPChannel(raw interface{}) SMTPChannelSetting {
	channelMap := settingsvalue.ToStringAnyMap(raw)
	if channelMap == nil {
		return SMTPChannelSetting{}
	}
	return SMTPChannelSetting{
		Enabled:  readBool(channelMap, "enabled", false),
		Host:     readOptionalString(channelMap, "host", ""),
		Port:     readInt(channelMap, "port", 587),
		Username: readOptionalString(channelMap, "username", ""),
		Password: readOptionalString(channelMap, "password", ""),
		From:     readOptionalString(channelMap, "from", ""),
		FromName: readOptionalString(channelMap, "from_name", ""),
		UseTLS:   readBool(channelMap, "use_tls", false),
		UseSSL:   readBool(channelMap, "use_ssl", false),
	}
}

func decodeSMTPVerifyCode(raw interface{}, fallback SMTPVerifyCodeSetting) SMTPVerifyCodeSetting {
	verifyMap := settingsvalue.ToStringAnyMap(raw)
	if verifyMap == nil {
		return fallback
	}
	return SMTPVerifyCodeSetting{
		ExpireMinutes:       readInt(verifyMap, "expire_minutes", fallback.ExpireMinutes),
		SendIntervalSeconds: readInt(verifyMap, "send_interval_seconds", fallback.SendIntervalSeconds),
		MaxAttempts:         readInt(verifyMap, "max_attempts", fallback.MaxAttempts),
		Length:              readInt(verifyMap, "length", fallback.Length),
	}
}

func decodeSMTPRouting(raw interface{}, fallback SMTPRoutingSetting) SMTPRoutingSetting {
	routingMap := settingsvalue.ToStringAnyMap(raw)
	if routingMap == nil {
		return fallback
	}
	next := fallback
	next.Enabled = readBool(routingMap, "enabled", fallback.Enabled)
	next.DefaultChannel = readOptionalString(routingMap, "default_channel", fallback.DefaultChannel)
	if _, exists := routingMap["domestic_domains"]; exists {
		next.DomesticDomains = settingsvalue.ReadStringList(routingMap, "domestic_domains", nil)
	}
	if _, exists := routingMap["overseas_domains"]; exists {
		next.OverseasDomains = settingsvalue.ReadStringList(routingMap, "overseas_domains", nil)
	}
	return next
}

func decodeSMTPVerifyCodeRetry(raw interface{}, fallback SMTPVerifyCodeRetrySetting) SMTPVerifyCodeRetrySetting {
	retryMap := settingsvalue.ToStringAnyMap(raw)
	if retryMap == nil {
		return fallback
	}
	return SMTPVerifyCodeRetrySetting{
		Enabled:         readBool(retryMap, "enabled", fallback.Enabled),
		SwitchOnAttempt: readInt(retryMap, "switch_on_attempt", fallback.SwitchOnAttempt),
		FailoverEnabled: readBool(retryMap, "failover_enabled", fallback.FailoverEnabled),
	}
}

func decodeLegacySMTPSetting(raw jsonmap.JSON, fallback SMTPSetting) SMTPSetting {
	legacyChannel := SMTPChannelSetting{
		Enabled:  readBool(raw, "enabled", fallback.Enabled),
		Host:     readOptionalString(raw, "host", fallback.Host),
		Port:     readInt(raw, "port", fallback.Port),
		Username: readOptionalString(raw, "username", fallback.Username),
		Password: readOptionalString(raw, "password", fallback.Password),
		From:     readOptionalString(raw, "from", fallback.From),
		FromName: readOptionalString(raw, "from_name", fallback.FromName),
		UseTLS:   readBool(raw, "use_tls", fallback.UseTLS),
		UseSSL:   readBool(raw, "use_ssl", fallback.UseSSL),
	}
	legacyChannel = normalizeSMTPChannelSetting(legacyChannel)
	masterEnabled := readBool(raw, "enabled", fallback.Enabled)
	orderNotification := readBool(raw, "order_notification_enabled", fallback.OrderNotificationEnabled)
	verifyCode := decodeSMTPVerifyCode(raw["verify_code"], fallback.VerifyCode)

	next := fallback
	next.Enabled = masterEnabled
	next.OrderNotificationEnabled = orderNotification
	next.VerifyCode = verifyCode
	next.Channels = SMTPChannelsSetting{}
	next.Routing = SMTPRoutingSetting{
		Enabled:         true,
		DefaultChannel:  SMTPChannelDomestic,
		DomesticDomains: DefaultDomesticSMTPDomains(),
		OverseasDomains: DefaultOverseasSMTPDomains(),
	}
	next.VerifyCodeRetry = SMTPVerifyCodeRetrySetting{
		Enabled:         true,
		SwitchOnAttempt: 3,
		FailoverEnabled: true,
	}
	next.LegacyMigration = nil

	if !legacyChannel.Enabled && !SMTPChannelConfigured(legacyChannel) && legacyChannel.Host == "" && legacyChannel.From == "" && legacyChannel.Username == "" {
		return NormalizeSMTPSetting(next)
	}

	domain := ExtractSenderDomain(legacyChannel.From, legacyChannel.Username)
	targetChannel, matched := ClassifySMTPDomain(domain, next.Routing.DomesticDomains, next.Routing.OverseasDomains)
	unrecognized := domain == "" || matched == ""
	if matched == "" || targetChannel == "" {
		targetChannel = SMTPChannelDomestic
	}
	legacyChannel.Enabled = masterEnabled || SMTPChannelConfigured(legacyChannel)
	if targetChannel == SMTPChannelOverseas {
		next.Channels.Overseas = legacyChannel
	} else {
		next.Channels.Domestic = legacyChannel
	}
	next.LegacyMigration = &SMTPLegacyMigrationInfo{
		Migrated:      true,
		SenderDomain:  domain,
		TargetChannel: targetChannel,
		Unrecognized:  unrecognized,
	}
	return NormalizeSMTPSetting(next)
}

// DecodeSMTPSetting 从持久化 JSON 解码，并对缺失字段使用 fallback。
// 未包含 channels 的旧版单通道配置会按发件邮箱后缀自动迁入对应通道。
func DecodeSMTPSetting(raw jsonmap.JSON, fallback SMTPSetting) SMTPSetting {
	if raw == nil {
		return NormalizeSMTPSetting(fallback)
	}
	channelsRaw, hasChannels := raw["channels"]
	if !hasChannels {
		return decodeLegacySMTPSetting(raw, fallback)
	}
	channelsMap := settingsvalue.ToStringAnyMap(channelsRaw)
	next := SMTPSetting{
		Enabled:                  readBool(raw, "enabled", fallback.Enabled),
		OrderNotificationEnabled: readBool(raw, "order_notification_enabled", fallback.OrderNotificationEnabled),
		Routing:                  decodeSMTPRouting(raw["routing"], fallback.Routing),
		VerifyCodeRetry:          decodeSMTPVerifyCodeRetry(raw["verify_code_retry"], fallback.VerifyCodeRetry),
		VerifyCode:               decodeSMTPVerifyCode(raw["verify_code"], fallback.VerifyCode),
		Channels:                 SMTPChannelsSetting{},
	}
	if channelsMap != nil {
		next.Channels.Domestic = decodeSMTPChannel(channelsMap["domestic"])
		next.Channels.Overseas = decodeSMTPChannel(channelsMap["overseas"])
	}
	return NormalizeSMTPSetting(next)
}

func applySMTPChannelPatch(current SMTPChannelSetting, patch *SMTPChannelPatch) SMTPChannelSetting {
	if patch == nil {
		return current
	}
	next := current
	if patch.Enabled != nil {
		next.Enabled = *patch.Enabled
	}
	if patch.Host != nil {
		next.Host = strings.TrimSpace(*patch.Host)
	}
	if patch.Port != nil {
		next.Port = *patch.Port
	}
	if patch.Username != nil {
		next.Username = strings.TrimSpace(*patch.Username)
	}
	if patch.Password != nil {
		password := strings.TrimSpace(*patch.Password)
		if password != "" {
			next.Password = password
		}
	}
	if patch.From != nil {
		next.From = strings.TrimSpace(*patch.From)
	}
	if patch.FromName != nil {
		next.FromName = strings.TrimSpace(*patch.FromName)
	}
	if patch.UseTLS != nil {
		next.UseTLS = *patch.UseTLS
	}
	if patch.UseSSL != nil {
		next.UseSSL = *patch.UseSSL
	}
	return next
}

func legacyPatchTargetChannel(channels SMTPChannelsSetting) string {
	if IsSMTPChannelActive(channels.Domestic) || SMTPChannelConfigured(channels.Domestic) {
		return SMTPChannelDomestic
	}
	if IsSMTPChannelActive(channels.Overseas) || SMTPChannelConfigured(channels.Overseas) {
		return SMTPChannelOverseas
	}
	return SMTPChannelDomestic
}

// ApplySMTPSettingPatch 把补丁应用到当前 SMTP 配置并完成校验。
func ApplySMTPSettingPatch(current SMTPSetting, patch SMTPSettingPatch) (SMTPSetting, error) {
	next := current
	next.LegacyMigration = nil

	if patch.Enabled != nil {
		next.Enabled = *patch.Enabled
	}
	if patch.OrderNotificationEnabled != nil {
		next.OrderNotificationEnabled = *patch.OrderNotificationEnabled
	}
	if patch.Channels != nil {
		next.Channels.Domestic = applySMTPChannelPatch(next.Channels.Domestic, patch.Channels.Domestic)
		next.Channels.Overseas = applySMTPChannelPatch(next.Channels.Overseas, patch.Channels.Overseas)
	}
	if patch.Routing != nil {
		if patch.Routing.Enabled != nil {
			next.Routing.Enabled = *patch.Routing.Enabled
		}
		if patch.Routing.DefaultChannel != nil {
			next.Routing.DefaultChannel = *patch.Routing.DefaultChannel
		}
		if patch.Routing.DomesticDomains != nil {
			next.Routing.DomesticDomains = append([]string(nil), (*patch.Routing.DomesticDomains)...)
		}
		if patch.Routing.OverseasDomains != nil {
			next.Routing.OverseasDomains = append([]string(nil), (*patch.Routing.OverseasDomains)...)
		}
	}
	if patch.VerifyCodeRetry != nil {
		if patch.VerifyCodeRetry.Enabled != nil {
			next.VerifyCodeRetry.Enabled = *patch.VerifyCodeRetry.Enabled
		}
		if patch.VerifyCodeRetry.SwitchOnAttempt != nil {
			next.VerifyCodeRetry.SwitchOnAttempt = *patch.VerifyCodeRetry.SwitchOnAttempt
		}
		if patch.VerifyCodeRetry.FailoverEnabled != nil {
			next.VerifyCodeRetry.FailoverEnabled = *patch.VerifyCodeRetry.FailoverEnabled
		}
	}
	if patch.VerifyCode != nil {
		if patch.VerifyCode.ExpireMinutes != nil {
			next.VerifyCode.ExpireMinutes = *patch.VerifyCode.ExpireMinutes
		}
		if patch.VerifyCode.SendIntervalSeconds != nil {
			next.VerifyCode.SendIntervalSeconds = *patch.VerifyCode.SendIntervalSeconds
		}
		if patch.VerifyCode.MaxAttempts != nil {
			next.VerifyCode.MaxAttempts = *patch.VerifyCode.MaxAttempts
		}
		if patch.VerifyCode.Length != nil {
			next.VerifyCode.Length = *patch.VerifyCode.Length
		}
	}

	// 兼容旧版单通道补丁：应用到当前主通道。
	legacyPatch := SMTPChannelPatch{
		Host: patch.Host, Port: patch.Port, Username: patch.Username, Password: patch.Password,
		From: patch.From, FromName: patch.FromName, UseTLS: patch.UseTLS, UseSSL: patch.UseSSL,
	}
	if patch.Host != nil || patch.Port != nil || patch.Username != nil || patch.Password != nil ||
		patch.From != nil || patch.FromName != nil || patch.UseTLS != nil || patch.UseSSL != nil {
		if legacyPatchTargetChannel(next.Channels) == SMTPChannelOverseas {
			next.Channels.Overseas = applySMTPChannelPatch(next.Channels.Overseas, &legacyPatch)
		} else {
			next.Channels.Domestic = applySMTPChannelPatch(next.Channels.Domestic, &legacyPatch)
		}
	}

	normalized := NormalizeSMTPSetting(next)
	if err := ValidateSMTPSetting(normalized); err != nil {
		return SMTPSetting{}, err
	}
	return normalized, nil
}