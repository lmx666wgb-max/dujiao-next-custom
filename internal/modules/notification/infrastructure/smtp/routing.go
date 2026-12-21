package smtp

import (
	"errors"
	"net/mail"
	"strings"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/logger"
	notificationcontract "github.com/dujiao-next/internal/modules/notification/contract"
	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/shared/mailbrand"
	"github.com/dujiao-next/internal/telegramidentity"
)

const (
	RouteReasonSingleChannel   = "single_channel"
	RouteReasonDomainMatch     = "domain_match"
	RouteReasonUnknownDefault  = "unknown_default"
	RouteReasonRoutingDisabled = "routing_disabled"
	RouteReasonResendSwitch    = "resend_switch"
	RouteReasonForcedChannel   = "forced_channel"
)

type sendOptions struct {
	PreferBackup bool
}

type emailAttachment struct {
	Name    string
	Content string
}

// SendResult 描述一次邮件发送的路由结果。
type SendResult struct {
	RecipientDomain   string   `json:"recipient_domain"`
	Channel           string   `json:"channel"`
	PrimaryChannel    string   `json:"primary_channel"`
	MatchedDomain     string   `json:"matched_domain"`
	Reason            string   `json:"reason"`
	FailoverUsed      bool     `json:"failover_used"`
	AttemptedChannels []string `json:"attempted_channels"`
}

type routeDecision struct {
	primary         string
	primaryCfg      config.SMTPChannelConfig
	backup          string
	backupCfg       config.SMTPChannelConfig
	recipientDomain string
	matchedDomain   string
	reason          string
}

func normalizeSendMode(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case settingsmessaging.SMTPChannelDomestic:
		return settingsmessaging.SMTPChannelDomestic
	case settingsmessaging.SMTPChannelOverseas:
		return settingsmessaging.SMTPChannelOverseas
	default:
		return ""
	}
}

func hasChannelData(channel config.SMTPChannelConfig) bool {
	return channel.Enabled ||
		strings.TrimSpace(channel.Host) != "" ||
		strings.TrimSpace(channel.Username) != "" ||
		strings.TrimSpace(channel.From) != ""
}

func normalizeRuntimeEmailConfig(cfg config.EmailConfig) config.EmailConfig {
	if hasChannelData(cfg.Channels.Domestic) || hasChannelData(cfg.Channels.Overseas) {
		return cfg
	}
	migrated := settingsmessaging.DefaultSMTPSetting(cfg)
	return settingsmessaging.SMTPSettingToConfig(migrated)
}

func isSMTPChannelReady(channel config.SMTPChannelConfig) bool {
	return channel.Enabled &&
		strings.TrimSpace(channel.Host) != "" &&
		strings.TrimSpace(channel.From) != "" &&
		channel.Port > 0 && channel.Port <= 65535
}

func isSMTPChannelComplete(channel config.SMTPChannelConfig) bool {
	return strings.TrimSpace(channel.Host) != "" &&
		strings.TrimSpace(channel.From) != "" &&
		channel.Port > 0 && channel.Port <= 65535
}

func channelBySettingName(cfg config.EmailConfig, name string) config.SMTPChannelConfig {
	if settingsmessaging.NormalizeSMTPChannelName(name) == settingsmessaging.SMTPChannelOverseas {
		return cfg.Channels.Overseas
	}
	return cfg.Channels.Domestic
}

func oppositeSMTPChannel(name string) string {
	if settingsmessaging.NormalizeSMTPChannelName(name) == settingsmessaging.SMTPChannelOverseas {
		return settingsmessaging.SMTPChannelDomestic
	}
	return settingsmessaging.SMTPChannelOverseas
}

func resolveSMTPRoute(cfg config.EmailConfig, toEmail string, opts sendOptions) (routeDecision, error) {
	if !cfg.Enabled {
		return routeDecision{}, notificationcontract.ErrEmailServiceDisabled
	}

	domesticReady := isSMTPChannelReady(cfg.Channels.Domestic)
	overseasReady := isSMTPChannelReady(cfg.Channels.Overseas)
	switch {
	case !domesticReady && !overseasReady:
		return routeDecision{}, notificationcontract.ErrEmailNotConfigured
	}

	parsed, err := mail.ParseAddress(strings.TrimSpace(toEmail))
	if err != nil || strings.TrimSpace(parsed.Address) == "" {
		return routeDecision{}, notificationcontract.ErrInvalidEmail
	}
	recipientDomain := settingsmessaging.ExtractEmailDomain(parsed.Address)
	if recipientDomain == "" {
		return routeDecision{}, notificationcontract.ErrInvalidEmail
	}

	decision := routeDecision{recipientDomain: recipientDomain}

	if domesticReady && !overseasReady {
		decision.primary = settingsmessaging.SMTPChannelDomestic
		decision.primaryCfg = cfg.Channels.Domestic
		decision.reason = RouteReasonSingleChannel
		return decision, nil
	}
	if !domesticReady && overseasReady {
		decision.primary = settingsmessaging.SMTPChannelOverseas
		decision.primaryCfg = cfg.Channels.Overseas
		decision.reason = RouteReasonSingleChannel
		return decision, nil
	}

	defaultChannel := settingsmessaging.NormalizeSMTPChannelName(cfg.Routing.DefaultChannel)
	primary := defaultChannel
	reason := RouteReasonRoutingDisabled
	if cfg.Routing.Enabled {
		matchedChannel, matchedDomain := settingsmessaging.ClassifySMTPDomain(
			recipientDomain,
			cfg.Routing.DomesticDomains,
			cfg.Routing.OverseasDomains,
		)
		if matchedChannel != "" {
			primary = matchedChannel
			decision.matchedDomain = matchedDomain
			reason = RouteReasonDomainMatch
		} else {
			primary = defaultChannel
			reason = RouteReasonUnknownDefault
		}
	}

	if opts.PreferBackup && cfg.VerifyCodeRetry.Enabled {
		backup := oppositeSMTPChannel(primary)
		decision.matchedDomain = matchedDomainForSwitch(decision.matchedDomain, cfg, recipientDomain)
		primary = backup
		reason = RouteReasonResendSwitch
	}

	backup := oppositeSMTPChannel(primary)
	decision.primary = primary
	decision.primaryCfg = channelBySettingName(cfg, primary)
	decision.backup = backup
	decision.backupCfg = channelBySettingName(cfg, backup)
	decision.reason = reason
	return decision, nil
}

func matchedDomainForSwitch(current string, cfg config.EmailConfig, recipientDomain string) string {
	if current != "" {
		return current
	}
	if cfg.Routing.Enabled {
		_, matched := settingsmessaging.ClassifySMTPDomain(recipientDomain, cfg.Routing.DomesticDomains, cfg.Routing.OverseasDomains)
		return matched
	}
	return ""
}

func (s *Service) dispatchChannel(toEmail string, parsedTo *mail.Address, channelName string, channel config.SMTPChannelConfig, subject, body string, attachment *emailAttachment, brand mailbrand.Brand) error {
	parsedFrom, err := mail.ParseAddress(strings.TrimSpace(channel.From))
	if err != nil || strings.TrimSpace(parsedFrom.Address) == "" {
		return notificationcontract.ErrEmailNotConfigured
	}
	fromName := strings.TrimSpace(brand.FromName)
	if fromName == "" {
		fromName = strings.TrimSpace(channel.FromName)
	}
	headerFrom := buildFromAddress(parsedFrom.Address, fromName)
	var msg string
	if attachment != nil {
		msg = buildEmailMessageWithAttachment(headerFrom, parsedTo.Address, subject, body, attachment.Name, attachment.Content, brand.ReplyTo)
	} else {
		msg = buildEmailMessage(headerFrom, parsedTo.Address, subject, body, brand.ReplyTo)
	}
	return s.deliver(channelName, channel, parsedFrom.Address, parsedTo.Address, []byte(msg))
}

func (s *Service) sendMessage(toEmail, subject, body string, attachment *emailAttachment, brand mailbrand.Brand, opts sendOptions) (SendResult, error) {
	if telegramidentity.IsPlaceholderEmail(toEmail) {
		return SendResult{}, nil
	}
	cfg := normalizeRuntimeEmailConfig(s.snapshotConfig())
	decision, err := resolveSMTPRoute(cfg, toEmail, opts)
	if err != nil {
		return SendResult{}, err
	}
	parsedTo, err := mail.ParseAddress(strings.TrimSpace(toEmail))
	if err != nil {
		return SendResult{}, notificationcontract.ErrInvalidEmail
	}

	result := SendResult{
		RecipientDomain:   decision.recipientDomain,
		Channel:           decision.primary,
		PrimaryChannel:    decision.primary,
		MatchedDomain:     decision.matchedDomain,
		Reason:            decision.reason,
		AttemptedChannels: []string{decision.primary},
	}

	primaryErr := s.dispatchChannel(toEmail, parsedTo, decision.primary, decision.primaryCfg, subject, body, attachment, brand)
	if primaryErr == nil {
		logSMTPEmailSent(toEmail, result)
		return result, nil
	}
	logSMTPEmailFailed(toEmail, decision.primary, decision.primaryCfg, primaryErr)

	if !canFailoverSMTP(cfg, decision, primaryErr) {
		return result, primaryErr
	}

	result.FailoverUsed = true
	result.AttemptedChannels = append(result.AttemptedChannels, decision.backup)
	backupErr := s.dispatchChannel(toEmail, parsedTo, decision.backup, decision.backupCfg, subject, body, attachment, brand)
	if backupErr == nil {
		result.Channel = decision.backup
		logSMTPEmailSent(toEmail, result)
		return result, nil
	}
	logSMTPEmailFailed(toEmail, decision.backup, decision.backupCfg, backupErr)
	result.Channel = decision.backup
	return result, errors.Join(primaryErr, backupErr)
}

func canFailoverSMTP(cfg config.EmailConfig, decision routeDecision, sendErr error) bool {
	if !cfg.VerifyCodeRetry.FailoverEnabled || decision.backup == "" {
		return false
	}
	if errors.Is(sendErr, notificationcontract.ErrEmailRecipientRejected) ||
		errors.Is(sendErr, notificationcontract.ErrInvalidEmail) ||
		errors.Is(sendErr, notificationcontract.ErrEmailServiceDisabled) ||
		errors.Is(sendErr, notificationcontract.ErrEmailNotConfigured) {
		return false
	}
	return true
}

func (s *Service) sendTextEmailForcedChannel(toEmail, subject, body, channelName string) (SendResult, error) {
	if telegramidentity.IsPlaceholderEmail(toEmail) {
		return SendResult{}, nil
	}
	cfg := normalizeRuntimeEmailConfig(s.snapshotConfig())
	if !cfg.Enabled {
		return SendResult{}, notificationcontract.ErrEmailServiceDisabled
	}
	channelName = settingsmessaging.NormalizeSMTPChannelName(channelName)
	channelCfg := channelBySettingName(cfg, channelName)
	if !isSMTPChannelComplete(channelCfg) {
		return SendResult{}, notificationcontract.ErrEmailNotConfigured
	}
	parsedTo, err := mail.ParseAddress(strings.TrimSpace(toEmail))
	if err != nil || strings.TrimSpace(parsedTo.Address) == "" {
		return SendResult{}, notificationcontract.ErrInvalidEmail
	}
	recipientDomain := settingsmessaging.ExtractEmailDomain(parsedTo.Address)
	if recipientDomain == "" {
		return SendResult{}, notificationcontract.ErrInvalidEmail
	}
	result := SendResult{
		RecipientDomain:   recipientDomain,
		Channel:           channelName,
		PrimaryChannel:    channelName,
		Reason:            RouteReasonForcedChannel,
		AttemptedChannels: []string{channelName},
	}
	sendErr := s.dispatchChannel(toEmail, parsedTo, channelName, channelCfg, subject, body, nil, mailbrand.Brand{})
	if sendErr != nil {
		logSMTPEmailFailed(toEmail, channelName, channelCfg, sendErr)
		return result, sendErr
	}
	logSMTPEmailSent(toEmail, result)
	return result, nil
}

func maskEmailForLog(email string) string {
	trimmed := strings.TrimSpace(email)
	if parsed, err := mail.ParseAddress(trimmed); err == nil {
		trimmed = parsed.Address
	}
	at := strings.LastIndex(trimmed, "@")
	if at <= 0 {
		return "***"
	}
	local, domain := trimmed[:at], trimmed[at+1:]
	prefix := local
	if len(prefix) > 2 {
		prefix = prefix[:2]
	}
	return prefix + "***@" + domain
}

func logSMTPEmailSent(toEmail string, result SendResult) {
	logger.Infow("smtp_email_sent",
		"channel", result.Channel,
		"primary_channel", result.PrimaryChannel,
		"recipient", maskEmailForLog(toEmail),
		"recipient_domain", result.RecipientDomain,
		"matched_domain", result.MatchedDomain,
		"reason", result.Reason,
		"failover_used", result.FailoverUsed,
	)
}

func logSMTPEmailFailed(toEmail, channelName string, channel config.SMTPChannelConfig, err error) {
	logger.Warnw("smtp_email_send_failed",
		"channel", channelName,
		"host", strings.TrimSpace(channel.Host),
		"recipient", maskEmailForLog(toEmail),
		"error", err,
	)
}