// Package support creates short-lived Libredesk widget sessions for signed-in
// storefront users. It never exposes the Libredesk inbox secret to the browser.
package support

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	usercontract "github.com/dujiao-next/internal/modules/identity/user/contract"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

	"github.com/golang-jwt/jwt/v5"
)

const (
	externalUserIDPrefix = "shop:"
	maxExternalUserIDLen = 128
	maxEmailLen          = 320
	maxNameRunes         = 40
	exchangePath         = "/api/v1/widget/chat/auth/exchange"
	maxExchangeBody      = 64 << 10
)

var (
	// ErrDisabled means the storefront has not enabled support.
	ErrDisabled = errors.New("support is disabled")
	// ErrNotConfigured means the Libredesk connection settings are incomplete.
	ErrNotConfigured = errors.New("support is not configured")
	// ErrEmailRequired means the storefront account has no usable email.
	ErrEmailRequired = errors.New("support requires an email address")
	// ErrUpstreamRejected means Libredesk refused the signed visitor token.
	ErrUpstreamRejected = errors.New("libredesk rejected the visitor token")
	// ErrUpstreamUnavailable means Libredesk could not be reached or failed.
	ErrUpstreamUnavailable = errors.New("libredesk is unavailable")
)

// Config is the runtime connection contract for the Libredesk widget API.
type Config struct {
	Enabled        bool
	LibredeskURL   string
	InboxID        string
	InboxSecret    string
	APIBase        string
	WSPath         string
	SessionTTL     time.Duration
	RequestTimeout time.Duration
}

// Session is the browser-safe handoff returned to the storefront.
type Session struct {
	SessionToken string `json:"session_token"`
	APIBase      string `json:"api_base"`
	WSPath       string `json:"ws_path"`
	InboxID      string `json:"inbox_id"`
}

// Service signs a visitor JWT and exchanges it for a Libredesk session token.
type Service struct {
	cfg    Config
	users  usercontract.Store
	client *http.Client
	now    func() time.Time
}

// NewService builds a support session service.
func NewService(cfg Config, users usercontract.Store, client *http.Client) *Service {
	if cfg.APIBase == "" {
		cfg.APIBase = "/support-api"
	}
	if cfg.WSPath == "" {
		cfg.WSPath = "/support-ws"
	}
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = 5 * time.Minute
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = 5 * time.Second
	}
	if client == nil {
		client = &http.Client{Timeout: cfg.RequestTimeout}
	}
	return &Service{cfg: cfg, users: users, client: client, now: time.Now}
}

// Ready validates the minimum connection settings without exposing secrets.
func (s *Service) Ready() error {
	if s == nil || !s.cfg.Enabled {
		return ErrDisabled
	}
	if s.users == nil || strings.TrimSpace(s.cfg.InboxID) == "" || strings.TrimSpace(s.cfg.InboxSecret) == "" {
		return ErrNotConfigured
	}
	base, err := normalizeBaseURL(s.cfg.LibredeskURL)
	if err != nil {
		return ErrNotConfigured
	}
	s.cfg.LibredeskURL = base
	return nil
}

// CreateSession returns a fresh Libredesk widget session for a storefront user.
func (s *Service) CreateSession(ctx context.Context, userID uint) (*Session, error) {
	if err := s.Ready(); err != nil {
		return nil, err
	}
	if userID == 0 {
		return nil, ErrEmailRequired
	}

	user, err := s.users.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("loading support user: %w", err)
	}
	if user == nil {
		return nil, ErrEmailRequired
	}
	email := strings.TrimSpace(user.Email)
	if email == "" || len(email) > maxEmailLen {
		return nil, ErrEmailRequired
	}

	now := s.now()
	claims := jwt.MapClaims{
		"external_user_id": externalUserIDPrefix + fmt.Sprintf("%d", user.ID),
		"email":            email,
		"first_name":       supportFirstName(user, email),
		"last_name":        "",
		"iat":              now.Unix(),
		"exp":              now.Add(s.cfg.SessionTTL).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.InboxSecret))
	if err != nil {
		return nil, fmt.Errorf("signing support visitor token: %w", err)
	}

	token, err := s.exchange(ctx, signed)
	if err != nil {
		return nil, err
	}
	return &Session{
		SessionToken: token,
		APIBase:      s.cfg.APIBase,
		WSPath:       s.cfg.WSPath,
		InboxID:      s.cfg.InboxID,
	}, nil
}

func (s *Service) exchange(ctx context.Context, signedJWT string) (string, error) {
	body, err := json.Marshal(map[string]string{"jwt": signedJWT})
	if err != nil {
		return "", fmt.Errorf("encoding support exchange request: %w", err)
	}

	reqCtx, cancel := context.WithTimeout(ctx, s.cfg.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, s.cfg.LibredeskURL+exchangePath, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("building support exchange request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Libredesk-Inbox-ID", s.cfg.InboxID)
	req.Header.Set("User-Agent", "dujiao-next-support/1.0")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUpstreamUnavailable, err)
	}
	defer resp.Body.Close()

	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxExchangeBody))
	if err != nil {
		return "", fmt.Errorf("%w: reading response: %v", ErrUpstreamUnavailable, err)
	}
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusBadRequest {
			return "", ErrUpstreamRejected
		}
		return "", fmt.Errorf("%w: upstream status %d", ErrUpstreamUnavailable, resp.StatusCode)
	}

	var envelope struct {
		Status string `json:"status"`
		Data   struct {
			SessionToken string `json:"session_token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return "", fmt.Errorf("%w: invalid response", ErrUpstreamUnavailable)
	}
	token := strings.TrimSpace(envelope.Data.SessionToken)
	if token == "" || len(token) > 4096 {
		return "", ErrUpstreamRejected
	}
	return token, nil
}

func normalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty libredesk url")
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("invalid libredesk url")
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("invalid libredesk url")
	}
	if u.Path != "" && u.Path != "/" {
		return "", errors.New("libredesk url must not contain a path")
	}
	return strings.TrimRight(raw, "/"), nil
}

func supportFirstName(user *userdomain.User, email string) string {
	name := userdomain.SanitizeDisplayName(user.DisplayName)
	if name == "" {
		name = strings.TrimSpace(strings.SplitN(email, "@", 2)[0])
	}
	if name == "" {
		name = fmt.Sprintf("用户%d", user.ID)
	}
	if utf8.RuneCountInString(name) > maxNameRunes {
		name = string([]rune(name)[:maxNameRunes])
	}
	return strings.TrimSpace(name)
}
