package guestcred

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/dujiao-next/internal/crypto"
)

const (
	// ResumeTTL 支付返回凭证有效期，覆盖用户在支付渠道内停留与回跳时间。
	ResumeTTL = 30 * time.Minute
	// ResumeQueryKey 支付渠道同步回跳 URL 携带的一次性游客凭证参数名。
	ResumeQueryKey = "pay_resume"
	// ResumeHeader 前端回跳后请求游客接口携带的凭证头。
	ResumeHeader = "X-Guest-Pay-Resume"
)

type credentialsKey struct{}

// WithCredentials 把已校验的游客凭证写入请求 context，供支付服务生成回跳凭证。
func WithCredentials(ctx context.Context, email, password string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	email = strings.TrimSpace(strings.ToLower(email))
	password = strings.TrimSpace(password)
	if email == "" {
		return ctx
	}
	return context.WithValue(ctx, credentialsKey{}, [2]string{email, password})
}

// FromContext 读取游客凭证。
func FromContext(ctx context.Context) (string, string, bool) {
	if ctx == nil {
		return "", "", false
	}
	value, ok := ctx.Value(credentialsKey{}).([2]string)
	if !ok || strings.TrimSpace(value[0]) == "" {
		return "", "", false
	}
	return value[0], value[1], true
}

type resumeClaims struct {
	OrderNo  string `json:"order_no"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Expires  int64  `json:"exp"`
}

// IssueResumeToken 生成加密的游客支付回跳凭证，避免把邮箱密码明文放进 URL。
func IssueResumeToken(secret, orderNo, email, password string, now time.Time, ttl time.Duration) string {
	secret = strings.TrimSpace(secret)
	orderNo = strings.TrimSpace(orderNo)
	email = strings.TrimSpace(strings.ToLower(email))
	if secret == "" || orderNo == "" || email == "" {
		return ""
	}
	if ttl <= 0 {
		ttl = ResumeTTL
	}
	payload, err := json.Marshal(resumeClaims{
		OrderNo:  orderNo,
		Email:    email,
		Password: strings.TrimSpace(password),
		Expires:  now.Add(ttl).Unix(),
	})
	if err != nil {
		return ""
	}
	token, err := crypto.Encrypt(crypto.DeriveKey(secret), string(payload))
	if err != nil {
		return ""
	}
	return token
}

// ParseResumeToken 校验并解出游客支付回跳凭证。
func ParseResumeToken(secret, token string, now time.Time) (orderNo, email, password string, ok bool) {
	secret = strings.TrimSpace(secret)
	token = strings.TrimSpace(token)
	if secret == "" || token == "" || len(token) > 8192 {
		return "", "", "", false
	}
	plain, err := crypto.Decrypt(crypto.DeriveKey(secret), token)
	if err != nil {
		return "", "", "", false
	}
	var claims resumeClaims
	if err := json.Unmarshal([]byte(plain), &claims); err != nil {
		return "", "", "", false
	}
	if strings.TrimSpace(claims.OrderNo) == "" || strings.TrimSpace(claims.Email) == "" {
		return "", "", "", false
	}
	if claims.Expires <= now.Unix() {
		return "", "", "", false
	}
	return strings.TrimSpace(claims.OrderNo), strings.TrimSpace(strings.ToLower(claims.Email)), claims.Password, true
}
