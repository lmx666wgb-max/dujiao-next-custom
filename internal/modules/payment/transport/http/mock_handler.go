package paymenthttp

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/dujiao-next/internal/constants"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"

	"github.com/gin-gonic/gin"
)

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
