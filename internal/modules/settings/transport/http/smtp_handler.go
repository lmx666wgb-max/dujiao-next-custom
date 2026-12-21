package settingshttp

import (
	"errors"
	"strings"
	"time"

	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"

	settingsmessaging "github.com/dujiao-next/internal/modules/settings/schema/messaging"
	"github.com/dujiao-next/internal/platform/http/response"

	"github.com/gin-gonic/gin"
)

var (
	ErrSMTPTestInvalidEmail         = errors.New("invalid email")
	ErrSMTPTestRecipientRejected    = errors.New("email recipient rejected")
	ErrSMTPTestServiceDisabled      = errors.New("email service disabled")
	ErrSMTPTestServiceNotConfigured = errors.New("email service not configured")
)

// SMTPTestResult 测试发送结果及命中的路由信息。
type SMTPTestResult struct {
	Sent              bool     `json:"sent"`
	RecipientDomain   string   `json:"recipient_domain"`
	Channel           string   `json:"channel"`
	PrimaryChannel    string   `json:"primary_channel"`
	MatchedDomain     string   `json:"matched_domain"`
	Reason            string   `json:"reason"`
	FailoverUsed      bool     `json:"failover_used"`
	AttemptedChannels []string `json:"attempted_channels"`
	DurationMS        int64    `json:"duration_ms"`
}

// SMTPAdminService 是后台 SMTP 设置端口。
type SMTPAdminService interface {
	GetSMTPSetting() (settingsmessaging.SMTPSetting, error)
	PatchSMTPSetting(patch settingsmessaging.SMTPSettingPatch) (settingsmessaging.SMTPSetting, error)
	ApplyRuntime(setting settingsmessaging.SMTPSetting)
	SendTest(setting settingsmessaging.SMTPSetting, toEmail, subject, body, mode string) (SMTPTestResult, error)
}

// SMTPHandler 处理后台 SMTP 设置请求。
type SMTPHandler struct {
	smtp SMTPAdminService
}

func NewSMTPHandler(smtp SMTPAdminService) *SMTPHandler {
	if smtp == nil {
		panic("settings smtp handler: smtp is nil")
	}
	return &SMTPHandler{smtp: smtp}
}

type smtpTestSendRequest struct {
	ToEmail string `json:"to_email" binding:"required"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Mode    string `json:"mode"`
}

// GetSMTP 获取 SMTP 配置（脱敏）。
func (h *SMTPHandler) GetSMTP(c *gin.Context) {
	setting, err := h.smtp.GetSMTPSetting()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}
	response.Success(c, settingsmessaging.MaskSMTPSettingForAdmin(setting))
}

// UpdateSMTP 更新 SMTP 配置。
func (h *SMTPHandler) UpdateSMTP(c *gin.Context) {
	var req settingsmessaging.SMTPSettingPatch
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	setting, err := h.smtp.PatchSMTPSetting(req)
	if err != nil {
		switch {
		case errors.Is(err, settingsmessaging.ErrSMTPConfigInvalid):
			msg := strings.TrimPrefix(err.Error(), settingsmessaging.ErrSMTPConfigInvalid.Error()+": ")
			ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, msg, nil)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.settings_save_failed", err)
		}
		return
	}

	h.smtp.ApplyRuntime(setting)
	response.Success(c, settingsmessaging.MaskSMTPSettingForAdmin(setting))
}

// TestSMTP 测试 SMTP 配置发送。
func (h *SMTPHandler) TestSMTP(c *gin.Context) {
	var req smtpTestSendRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		ginutil.RespondBindError(c, err)
		return
	}

	toEmail := strings.TrimSpace(req.ToEmail)
	if toEmail == "" {
		ginutil.RespondError(c, response.CodeBadRequest, "error.email_invalid", nil)
		return
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	switch mode {
	case "", "auto", settingsmessaging.SMTPChannelDomestic, settingsmessaging.SMTPChannelOverseas:
	default:
		ginutil.RespondErrorWithMsg(c, response.CodeBadRequest, "invalid test mode", nil)
		return
	}

	startedAt := time.Now()
	setting, err := h.smtp.GetSMTPSetting()
	if err != nil {
		ginutil.RespondError(c, response.CodeInternal, "error.settings_fetch_failed", err)
		return
	}

	result, err := h.smtp.SendTest(setting, toEmail, req.Subject, req.Body, mode)
	if err != nil {
		switch {
		case errors.Is(err, ErrSMTPTestInvalidEmail):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_invalid", nil)
		case errors.Is(err, ErrSMTPTestRecipientRejected):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_recipient_not_found", nil)
		case errors.Is(err, ErrSMTPTestServiceDisabled),
			errors.Is(err, ErrSMTPTestServiceNotConfigured):
			ginutil.RespondError(c, response.CodeBadRequest, "error.email_service_not_configured", err)
		default:
			ginutil.RespondError(c, response.CodeInternal, "error.send_verify_code_failed", err)
		}
		return
	}

	result.Sent = true
	result.DurationMS = time.Since(startedAt).Milliseconds()
	response.Success(c, result)
}
