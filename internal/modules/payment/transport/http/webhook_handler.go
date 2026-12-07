package paymenthttp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	ginutil "github.com/dujiao-next/internal/platform/http/ginutil"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/platform/http/response"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/gin-gonic/gin"
)

const maxWebhookBodyBytes = 1 << 20

// WebhookCallbackInput webhook 回调输入。
type WebhookCallbackInput struct {
	ChannelID uint
	Headers   map[string]string
	Body      []byte
	Context   context.Context
}

// PaymentWebhookService webhook 处理端口。
type PaymentWebhookService interface {
	HandlePaypalWebhook(input WebhookCallbackInput) (*paymentdomain.Payment, string, error)
	HandleStripeWebhook(input WebhookCallbackInput) (*paymentdomain.Payment, string, error)
	HandleDujiaoPayWebhook(input WebhookCallbackInput) (*paymentdomain.Payment, string, error)
}

// ExceptionAlerter 支付异常告警入队端口。
type ExceptionAlerter interface {
	EnqueuePaymentExceptionAlert(method, path, clientIP string, data jsonmap.JSON) error
}

// PaypalWebhookQuery PayPal webhook 查询参数。
type PaypalWebhookQuery struct {
	ChannelID uint `form:"channel_id" binding:"required"`
}

// StripeWebhookQuery Stripe webhook 查询参数。
type StripeWebhookQuery struct {
	ChannelID uint `form:"channel_id"`
}

// DujiaoPayWebhookQuery DujiaoPay webhook 查询参数。
type DujiaoPayWebhookQuery struct {
	ChannelID uint `form:"channel_id"`
}

// WebhookHandler 处理支付 webhook HTTP。
type WebhookHandler struct {
	webhooks PaymentWebhookService
	alerts   ExceptionAlerter
}

func NewWebhookHandler(webhooks PaymentWebhookService, alerts ExceptionAlerter) *WebhookHandler {
	if webhooks == nil {
		panic("payment webhook handler: webhooks is nil")
	}
	return &WebhookHandler{webhooks: webhooks, alerts: alerts}
}

// PaypalWebhook PayPal webhook 回调。
func (h *WebhookHandler) PaypalWebhook(c *gin.Context) {
	log := ginutil.RequestLog(c)
	var query PaypalWebhookQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		log.Warnw("paypal_webhook_query_invalid", "error", err)
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	body, err := readWebhookBody(c)
	if err != nil {
		log.Warnw("paypal_webhook_body_read_failed", "channel_id", query.ChannelID, "error", err)
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	log.Infow("paypal_webhook_received",
		"channel_id", query.ChannelID,
		"client_ip", c.ClientIP(),
		"body_size", len(body),
		"paypal_transmission_id", strings.TrimSpace(c.GetHeader("Paypal-Transmission-Id")),
		"paypal_transmission_time", strings.TrimSpace(c.GetHeader("Paypal-Transmission-Time")),
		"paypal_auth_algo", strings.TrimSpace(c.GetHeader("Paypal-Auth-Algo")),
	)
	payment, eventType, err := h.webhooks.HandlePaypalWebhook(WebhookCallbackInput{
		ChannelID: query.ChannelID,
		Headers:   collectRequestHeaders(c),
		Body:      body,
		Context:   c.Request.Context(),
	})
	if err != nil {
		log.Warnw("paypal_webhook_handle_failed",
			"channel_id", query.ChannelID,
			"event_type", eventType,
			"error", err,
		)
		h.enqueuePaymentExceptionAlert(c, jsonmap.JSON{
			"alert_type":  "paypal_webhook_handle_failed",
			"alert_level": "error",
			"message":     strings.TrimSpace(err.Error()),
			"provider":    constants.PaymentChannelTypePaypal,
		})
		respondPaymentCallbackError(c, err)
		return
	}
	respondWebhookSuccess(c, log, "paypal_webhook", query.ChannelID, eventType, payment)
}

// StripeWebhook Stripe webhook 回调。
func (h *WebhookHandler) StripeWebhook(c *gin.Context) {
	log := ginutil.RequestLog(c)
	var query StripeWebhookQuery
	_ = c.ShouldBindQuery(&query)

	body, err := readWebhookBody(c)
	if err != nil {
		log.Warnw("stripe_webhook_body_read_failed", "channel_id", query.ChannelID, "error", err)
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	log.Infow("stripe_webhook_received",
		"channel_id", query.ChannelID,
		"client_ip", c.ClientIP(),
		"body_size", len(body),
	)

	payment, eventType, err := h.webhooks.HandleStripeWebhook(WebhookCallbackInput{
		ChannelID: query.ChannelID,
		Headers:   collectRequestHeaders(c),
		Body:      body,
		Context:   c.Request.Context(),
	})
	if err != nil {
		log.Warnw("stripe_webhook_handle_failed",
			"channel_id", query.ChannelID,
			"event_type", eventType,
			"error", err,
		)
		h.enqueuePaymentExceptionAlert(c, jsonmap.JSON{
			"alert_type":  "stripe_webhook_handle_failed",
			"alert_level": "error",
			"message":     strings.TrimSpace(err.Error()),
			"provider":    constants.PaymentChannelTypeStripe,
		})
		respondPaymentCallbackError(c, err)
		return
	}
	respondWebhookSuccess(c, log, "stripe_webhook", query.ChannelID, eventType, payment)
}

// DujiaoPayWebhook DujiaoPay webhook 回调。
func (h *WebhookHandler) DujiaoPayWebhook(c *gin.Context) {
	log := ginutil.RequestLog(c)
	var query DujiaoPayWebhookQuery
	_ = c.ShouldBindQuery(&query)

	body, err := readWebhookBody(c)
	if err != nil {
		log.Warnw("dujiaopay_webhook_body_read_failed", "channel_id", query.ChannelID, "error", err)
		ginutil.RespondError(c, response.CodeBadRequest, "error.bad_request", err)
		return
	}
	log.Infow("dujiaopay_webhook_received",
		"channel_id", query.ChannelID,
		"client_ip", c.ClientIP(),
		"body_size", len(body),
		"dujiaopay_webhook_id", strings.TrimSpace(c.GetHeader("DJP-Webhook-ID")),
		"dujiaopay_webhook_timestamp", strings.TrimSpace(c.GetHeader("DJP-Webhook-Timestamp")),
	)

	payment, eventType, err := h.webhooks.HandleDujiaoPayWebhook(WebhookCallbackInput{
		ChannelID: query.ChannelID,
		Headers:   collectRequestHeaders(c),
		Body:      body,
		Context:   c.Request.Context(),
	})
	if err != nil {
		log.Warnw("dujiaopay_webhook_handle_failed",
			"channel_id", query.ChannelID,
			"event_type", eventType,
			"error", err,
		)
		h.enqueuePaymentExceptionAlert(c, jsonmap.JSON{
			"alert_type":  "dujiaopay_webhook_handle_failed",
			"alert_level": "error",
			"message":     strings.TrimSpace(err.Error()),
			"provider":    constants.PaymentProviderDujiaoPay,
		})
		respondPaymentCallbackError(c, err)
		return
	}
	respondWebhookSuccess(c, log, "dujiaopay_webhook", query.ChannelID, eventType, payment)
}

func readWebhookBody(c *gin.Context) ([]byte, error) {
	if c == nil || c.Request == nil || c.Request.Body == nil {
		return nil, nil
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxWebhookBodyBytes)
	return io.ReadAll(c.Request.Body)
}

func collectRequestHeaders(c *gin.Context) map[string]string {
	headers := make(map[string]string)
	for key, values := range c.Request.Header {
		if len(values) == 0 {
			continue
		}
		headers[key] = values[0]
	}
	return headers
}

type webhookLogger interface {
	Infow(msg string, keysAndValues ...interface{})
}

func respondWebhookSuccess(c *gin.Context, log webhookLogger, prefix string, channelID uint, eventType string, payment *paymentdomain.Payment) {
	if payment == nil {
		log.Infow(prefix+"_accepted_no_payment",
			"channel_id", channelID,
			"event_type", eventType,
		)
		response.Success(c, gin.H{
			"accepted":   true,
			"event_type": eventType,
			"updated":    false,
		})
		return
	}
	log.Infow(prefix+"_processed",
		"channel_id", channelID,
		"event_type", eventType,
		"payment_id", payment.ID,
		"status", payment.Status,
	)
	response.Success(c, gin.H{
		"accepted":   true,
		"event_type": eventType,
		"updated":    true,
		"payment_id": payment.ID,
		"status":     payment.Status,
	})
}

func (h *WebhookHandler) enqueuePaymentExceptionAlert(c *gin.Context, data jsonmap.JSON) {
	if h == nil || h.alerts == nil || c == nil || c.Request == nil {
		return
	}
	path := ""
	if c.Request.URL != nil {
		path = strings.TrimSpace(c.Request.URL.Path)
	}
	if err := h.alerts.EnqueuePaymentExceptionAlert(
		strings.TrimSpace(c.Request.Method),
		path,
		strings.TrimSpace(c.ClientIP()),
		data,
	); err != nil {
		ginutil.RequestLog(c).Warnw("enqueue_payment_exception_alert_failed", "error", err)
	}
}

func respondPaymentCallbackError(c *gin.Context, err error) {
	respondWithMappedError(c, err, paymentCallbackErrorRules, response.CodeInternal, "error.payment_callback_failed")
}

var paymentCallbackErrorRules = concatMappedErrors(
	[]mappedError{
		{target: ErrPaymentInvalid, code: response.CodeBadRequest, key: "error.payment_invalid"},
		{target: ErrPaymentNotFound, code: response.CodeNotFound, key: "error.payment_not_found"},
		{target: ErrPaymentStatusInvalid, code: response.CodeBadRequest, key: "error.payment_status_invalid"},
		{target: ErrPaymentAmountMismatch, code: response.CodeBadRequest, key: "error.payment_amount_mismatch"},
		{target: ErrPaymentCurrencyMismatch, code: response.CodeBadRequest, key: "error.payment_currency_mismatch"},
		{target: ErrPaymentChannelNotFound, code: response.CodeNotFound, key: "error.payment_channel_not_found"},
	},
	paymentProviderGatewayErrorRules,
)

// EpayRedirectPaymentLookup 只读取渲染易支付跳转表单所需的支付记录。
type EpayRedirectPaymentLookup interface {
	GetByID(id uint) (*paymentdomain.Payment, error)
}

// EpayRedirectHandler 把已保存的 v2 跳转参数渲染成自动提交的 POST 表单。
type EpayRedirectHandler struct {
	payments EpayRedirectPaymentLookup
}

func NewEpayRedirectHandler(payments EpayRedirectPaymentLookup) *EpayRedirectHandler {
	if payments == nil {
		panic("epay redirect handler: payments is nil")
	}
	return &EpayRedirectHandler{payments: payments}
}

type epayRedirectView struct {
	Action string
	Fields []epayRedirectField
}

type epayRedirectField struct {
	Name  string
	Value string
}

var epayRedirectTemplate = template.Must(template.New("epay-redirect").Parse(`<!DOCTYPE html>
<html>
<head><meta charset="utf-8"></head>
<body>
<form method="post" action="{{.Action}}">
{{- range .Fields}}
<input type="hidden" name="{{.Name}}" value="{{.Value}}">
{{- end}}
<input type="submit">
</form>
<script>document.forms[0].submit()</script>
</body>
</html>`))

// EpayRedirect 渲染自动提交的 POST 表单。不匹配的请求返回 404，且不包含表单。
func (h *EpayRedirectHandler) EpayRedirect(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	paymentID, token, ok := epayRedirectQuery(c)
	if !ok {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	payment, err := h.payments.GetByID(paymentID)
	if err != nil || !epayRedirectPayable(payment, time.Now()) {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	action, fields, accepted := epayRedirectForm(payment.ProviderPayload, token)
	if !accepted {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	var body bytes.Buffer
	if err := epayRedirectTemplate.Execute(&body, epayRedirectView{Action: action, Fields: fields}); err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", body.Bytes())
}

func epayRedirectQuery(c *gin.Context) (uint, string, bool) {
	rawID := strings.TrimSpace(c.Query("payment_id"))
	token := strings.TrimSpace(c.Query("token"))
	parsed, err := strconv.ParseUint(rawID, 10, 64)
	if err != nil || parsed == 0 || token == "" || uint64(uint(parsed)) != parsed {
		return 0, "", false
	}
	return uint(parsed), token, true
}

func epayRedirectPayable(payment *paymentdomain.Payment, now time.Time) bool {
	if payment == nil {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(payment.ProviderType), constants.PaymentProviderEpay) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(payment.InteractionMode), constants.PaymentInteractionRedirect) {
		return false
	}
	if payment.Status != constants.PaymentStatusPending {
		return false
	}
	if payment.ExpiredAt != nil && !payment.ExpiredAt.After(now) {
		return false
	}
	if payment.SupersededAt != nil || payment.SupersededByPaymentID != nil {
		return false
	}
	return true
}

func epayRedirectForm(payload jsonmap.JSON, providedToken string) (string, []epayRedirectField, bool) {
	if payload == nil {
		return "", nil, false
	}
	method, _ := payload["submit_method"].(string)
	if !strings.EqualFold(strings.TrimSpace(method), http.MethodPost) {
		return "", nil, false
	}
	storedToken, _ := payload["token"].(string)
	if !epayRedirectTokenMatch(storedToken, providedToken) {
		return "", nil, false
	}
	endpoint, _ := payload["endpoint"].(string)
	endpoint = strings.TrimSpace(endpoint)
	if !httpEndpoint(endpoint) {
		return "", nil, false
	}
	params, ok := epayRedirectParams(payload["params"])
	if !ok {
		return "", nil, false
	}
	keys := make([]string, 0, len(params))
	for key, value := range params {
		if strings.TrimSpace(key) == "" || strings.TrimSpace(value) == "" {
			continue
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return "", nil, false
	}
	sort.Strings(keys)
	fields := make([]epayRedirectField, 0, len(keys))
	for _, key := range keys {
		fields = append(fields, epayRedirectField{Name: key, Value: params[key]})
	}
	return endpoint, fields, true
}

func epayRedirectParams(raw interface{}) (map[string]string, bool) {
	params, ok := raw.(map[string]interface{})
	if !ok {
		return nil, false
	}
	out := make(map[string]string, len(params))
	for key, value := range params {
		text, ok := value.(string)
		if !ok {
			return nil, false
		}
		out[key] = text
	}
	return out, true
}

func httpEndpoint(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return false
	}
	return parsed.Host != ""
}

func epayRedirectTokenMatch(stored, provided string) bool {
	if stored == "" || provided == "" {
		return false
	}
	sumStored := sha256.Sum256([]byte(stored))
	sumProvided := sha256.Sum256([]byte(provided))
	return subtle.ConstantTimeCompare(sumStored[:], sumProvided[:]) == 1
}

// ErrMockPayNotFound 表示支付不存在或不是本地模拟支付。
var ErrMockPayNotFound = errors.New("mock payment not found")

// MockPayView 是 mock 收银台渲染所需的只读快照。
type MockPayView struct {
	Payment   *paymentdomain.Payment
	Channel   *paymentdomain.PaymentChannel
	OrderNo   string
	ReturnURL string
}

// MockPayService 是本地模拟支付收银台的应用端口。
type MockPayService interface {
	GetMockPayment(paymentID uint) (*MockPayView, error)
	ConfirmMockPayment(paymentID uint) (*MockPayView, error)
}

// MockPayHandler 提供仅本地调试使用的模拟收银台页面。
// 它不信任金额/订单号等客户端输入，所有支付事实都从数据库读取，
// 确认时复用真实的 PaymentService.HandleCallback 链路。
type MockPayHandler struct {
	service MockPayService
}

// NewMockPayHandler 构造 mock 收银台处理器。
func NewMockPayHandler(service MockPayService) *MockPayHandler {
	return &MockPayHandler{service: service}
}

// RegisterMockPayRoutes 注册 mock 收银台路由。
func RegisterMockPayRoutes(r gin.IRoutes, handler *MockPayHandler) {
	if r == nil || handler == nil {
		return
	}
	r.GET("/payments/mock/:id", handler.Show)
	r.POST("/payments/mock/:id/confirm", handler.Confirm)
}

// Show 展示模拟收银台。
func (h *MockPayHandler) Show(c *gin.Context) {
	paymentID, ok := parseMockPaymentID(c)
	if !ok {
		h.renderError(c, http.StatusNotFound, "支付单不存在")
		return
	}
	view, err := h.service.GetMockPayment(paymentID)
	if err != nil {
		if errors.Is(err, ErrMockPayNotFound) {
			h.renderError(c, http.StatusNotFound, "支付单不存在或不是模拟支付")
			return
		}
		h.renderError(c, http.StatusInternalServerError, "读取支付单失败")
		return
	}
	if !mockTokenValid(view.Channel, c.Query("token")) {
		h.renderError(c, http.StatusForbidden, "模拟支付令牌无效")
		return
	}
	h.render(c, view, c.Query("confirmed") == "1", "")
}

// Confirm 模拟支付成功，并走真实回调链路更新订单。
func (h *MockPayHandler) Confirm(c *gin.Context) {
	paymentID, ok := parseMockPaymentID(c)
	if !ok {
		h.renderError(c, http.StatusNotFound, "支付单不存在")
		return
	}
	view, err := h.service.GetMockPayment(paymentID)
	if err != nil {
		if errors.Is(err, ErrMockPayNotFound) {
			h.renderError(c, http.StatusNotFound, "支付单不存在或不是模拟支付")
			return
		}
		h.renderError(c, http.StatusInternalServerError, "读取支付单失败")
		return
	}
	if !mockTokenValid(view.Channel, c.PostForm("token")) {
		h.renderError(c, http.StatusForbidden, "模拟支付令牌无效")
		return
	}
	if view.Payment.Status == constants.PaymentStatusSuccess {
		c.Redirect(http.StatusSeeOther, mockPayPath(paymentID, c.PostForm("token"), true))
		return
	}
	if !mockPayable(view.Payment.Status) {
		h.render(c, view, false, fmt.Sprintf("当前支付状态为 %s，不能确认支付", view.Payment.Status))
		return
	}
	if _, err := h.service.ConfirmMockPayment(paymentID); err != nil {
		h.render(c, view, false, "模拟支付失败："+err.Error())
		return
	}
	c.Redirect(http.StatusSeeOther, mockPayPath(paymentID, c.PostForm("token"), true))
}

func parseMockPaymentID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return uint(id), true
}

func mockTokenValid(channel *paymentdomain.PaymentChannel, provided string) bool {
	if channel == nil {
		return false
	}
	expected := ""
	if channel.ConfigJSON != nil {
		if value, ok := channel.ConfigJSON["secret"]; ok && value != nil {
			expected = strings.TrimSpace(fmt.Sprint(value))
		}
	}
	if expected == "" {
		return true
	}
	return subtle.ConstantTimeCompare([]byte(strings.TrimSpace(provided)), []byte(expected)) == 1
}

func mockPayable(status string) bool {
	switch status {
	case constants.PaymentStatusInitiated, constants.PaymentStatusPending:
		return true
	default:
		return false
	}
}

func mockPayPath(paymentID uint, token string, confirmed bool) string {
	values := url.Values{}
	if strings.TrimSpace(token) != "" {
		values.Set("token", token)
	}
	if confirmed {
		values.Set("confirmed", "1")
	}
	path := fmt.Sprintf("/api/v1/payments/mock/%d", paymentID)
	if encoded := values.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}

func (h *MockPayHandler) render(c *gin.Context, view *MockPayView, confirmed bool, message string) {
	if view == nil || view.Payment == nil {
		h.renderError(c, http.StatusInternalServerError, "支付单数据不完整")
		return
	}
	status := strings.TrimSpace(view.Payment.Status)
	data := mockPageData{
		PaymentID:   view.Payment.ID,
		OrderNo:     strings.TrimSpace(view.OrderNo),
		Amount:      view.Payment.Amount.String(),
		Currency:    strings.ToUpper(strings.TrimSpace(view.Payment.Currency)),
		Status:      status,
		ProviderRef: strings.TrimSpace(view.Payment.ProviderRef),
		Token:       c.Query("token"),
		ReturnURL:   safeMockReturnURL(view.ReturnURL),
		IsSuccess:   status == constants.PaymentStatusSuccess,
		CanConfirm:  mockPayable(status),
		Confirmed:   confirmed,
		Message:     message,
	}
	if data.Token == "" {
		data.Token = c.PostForm("token")
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'")
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.Status(http.StatusOK)
	if err := mockPayTemplate.Execute(c.Writer, data); err != nil {
		_ = c.Error(err)
	}
}

func (h *MockPayHandler) renderError(c *gin.Context, status int, message string) {
	c.Header("Cache-Control", "no-store")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(status, "<!doctype html><html lang=\"zh-CN\"><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>模拟支付</title><body style=\"font-family:system-ui,sans-serif;padding:32px;background:#f6f7f9;color:#111\"><h1 style=\"font-size:20px\">模拟支付</h1><p>%s</p></body></html>", template.HTMLEscapeString(message))
}

func safeMockReturnURL(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "/"
	}
	if strings.HasPrefix(value, "/") && !strings.HasPrefix(value, "//") {
		return value
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "/"
	}
	return value
}

type mockPageData struct {
	PaymentID   uint
	OrderNo     string
	Amount      string
	Currency    string
	Status      string
	ProviderRef string
	Token       string
	ReturnURL   string
	IsSuccess   bool
	CanConfirm  bool
	Confirmed   bool
	Message     string
}

var mockPayTemplate = template.Must(template.New("mock-pay").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>模拟支付 · 本地联调</title>
<style>
:root{color-scheme:light}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;padding:20px;background:linear-gradient(160deg,#f4f7fb,#eef2f7 55%,#e8eef6);font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,"Helvetica Neue",Arial,"PingFang SC","Microsoft YaHei",sans-serif;color:#111827}
.card{width:100%;max-width:440px;background:#fff;border:1px solid #e5e7eb;border-radius:20px;box-shadow:0 20px 60px rgba(15,23,42,.10);overflow:hidden}
.head{padding:20px 22px 16px;border-bottom:1px solid #f1f5f9;display:flex;align-items:center;gap:12px}
.logo{width:40px;height:40px;border-radius:12px;background:#111827;color:#fff;display:grid;place-items:center;font-weight:700;font-size:16px;flex:none}
.title{font-size:17px;font-weight:700;line-height:1.25}
.sub{font-size:12px;color:#6b7280;margin-top:3px}
.body{padding:20px 22px 22px}
.notice{border:1px solid #fde68a;background:#fffbeb;color:#92400e;border-radius:12px;padding:10px 12px;font-size:12px;line-height:1.6;margin-bottom:16px}
.amount{font-size:34px;font-weight:800;letter-spacing:-.02em;margin:2px 0 4px}
.amount small{font-size:15px;font-weight:600;color:#6b7280;margin-left:6px}
.rows{border:1px solid #f1f5f9;border-radius:14px;overflow:hidden;margin:16px 0}
.row{display:flex;justify-content:space-between;gap:16px;padding:11px 14px;font-size:13px;line-height:1.5}
.row+.row{border-top:1px solid #f8fafc}
.key{color:#6b7280;flex:none}
.value{text-align:right;word-break:break-all;font-weight:600}
.value.status{color:#b45309}
.success{text-align:center;padding:8px 0 4px}
.check{width:56px;height:56px;border-radius:50%;background:#ecfdf5;color:#059669;display:grid;place-items:center;margin:0 auto 10px;font-size:30px;font-weight:700}
.success h2{font-size:20px;margin:0 0 6px}
.success p{font-size:13px;color:#6b7280;margin:0;line-height:1.6}
.error{border:1px solid #fecaca;background:#fef2f2;color:#b91c1c;border-radius:12px;padding:11px 13px;font-size:13px;line-height:1.6;margin-bottom:14px}
.btn{display:flex;width:100%;align-items:center;justify-content:center;height:46px;border:0;border-radius:12px;background:#111827;color:#fff;font-size:15px;font-weight:700;cursor:pointer;text-decoration:none;transition:transform .15s ease,opacity .15s ease}
.btn:hover{opacity:.92;transform:translateY(-1px)}
.btn.secondary{background:#fff;color:#111827;border:1px solid #d1d5db;margin-top:10px}
.foot{padding:0 22px 20px;font-size:11px;color:#9ca3af;line-height:1.6;text-align:center}
</style>
</head>
<body>
<main class="card">
  <div class="head">
    <div class="logo">M</div>
    <div>
      <div class="title">模拟在线支付</div>
      <div class="sub">本地联调 · 不会产生真实扣款</div>
    </div>
  </div>
  <div class="body">
    <div class="notice">此页面仅用于本地验证支付链路。点击确认后会通过真实回调逻辑更新订单、触发交付，请勿在正式环境使用。</div>
    {{if .IsSuccess}}
      <div class="success">
        <div class="check">✓</div>
        <h2>支付成功</h2>
        <p>订单已进入已支付状态，履约与通知流程已触发。</p>
      </div>
    {{else}}
      <div style="font-size:13px;color:#6b7280">应付金额</div>
      <div class="amount">{{.Amount}}<small>{{.Currency}}</small></div>
    {{end}}
    <div class="rows">
      <div class="row"><span class="key">订单号</span><span class="value">{{if .OrderNo}}{{.OrderNo}}{{else}}-{{end}}</span></div>
      <div class="row"><span class="key">支付单号</span><span class="value">#{{.PaymentID}}</span></div>
      <div class="row"><span class="key">支付状态</span><span class="value status">{{.Status}}</span></div>
      {{if .ProviderRef}}<div class="row"><span class="key">模拟流水号</span><span class="value">{{.ProviderRef}}</span></div>{{end}}
    </div>
    {{if .Message}}<div class="error">{{.Message}}</div>{{end}}
    {{if .CanConfirm}}
      <form method="post" action="/api/v1/payments/mock/{{.PaymentID}}/confirm">
        <input type="hidden" name="token" value="{{.Token}}">
        <button class="btn" type="submit">确认支付成功</button>
      </form>
    {{else if .IsSuccess}}
      <a class="btn" href="{{.ReturnURL}}">返回商城</a>
    {{else}}
      <div class="error">当前状态不能继续支付，请返回订单页重新发起支付。</div>
      <a class="btn secondary" href="{{.ReturnURL}}">返回商城</a>
    {{end}}
  </div>
  <div class="foot">Mock Pay · local debug only</div>
</main>
</body>
</html>`))
