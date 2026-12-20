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
	cfg      Config
	provider *ConfigStore
	users    usercontract.Store
	client   *http.Client
	now      func() time.Time
}

// NewService builds a support session service with a fixed config (used by tests
// and legacy call sites).
func NewService(cfg Config, users usercontract.Store, client *http.Client) *Service {
	cfg = normalizeRuntimeConfig(cfg)
	if client == nil {
		client = &http.Client{Timeout: cfg.RequestTimeout}
	}
	return &Service{cfg: cfg, users: users, client: client, now: time.Now}
}

// NewServiceWithStore builds a support session service that reads the latest
// saved connection settings on every request (changes take effect immediately).
func NewServiceWithStore(store *ConfigStore, users usercontract.Store) *Service {
	return &Service{
		provider: store,
		users:    users,
		client:   &http.Client{},
		now:      time.Now,
	}
}

func normalizeRuntimeConfig(cfg Config) Config {
	if cfg.APIBase == "" {
		cfg.APIBase = SupportAPIPrefix
	}
	if cfg.WSPath == "" {
		cfg.WSPath = SupportWSPath
	}
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = 5 * time.Minute
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = 5 * time.Second
	}
	return cfg
}

func (s *Service) currentConfig() (Config, error) {
	if s == nil {
		return Config{}, ErrNotConfigured
	}
	if s.provider != nil {
		cfg, err := s.provider.Runtime()
		if err != nil {
			return Config{}, err
		}
		return normalizeRuntimeConfig(cfg), nil
	}
	return normalizeRuntimeConfig(s.cfg), nil
}

func validateRuntimeConfig(cfg Config, requireEnabled bool) error {
	if requireEnabled && !cfg.Enabled {
		return ErrDisabled
	}
	if strings.TrimSpace(cfg.InboxID) == "" || strings.TrimSpace(cfg.InboxSecret) == "" {
		return ErrNotConfigured
	}
	base, err := normalizeBaseURL(cfg.LibredeskURL)
	if err != nil {
		return ErrNotConfigured
	}
	cfg.LibredeskURL = base
	return nil
}

// Ready validates the minimum connection settings without exposing secrets.
func (s *Service) Ready() error {
	cfg, err := s.currentConfig()
	if err != nil {
		return ErrNotConfigured
	}
	if err := validateRuntimeConfig(cfg, true); err != nil {
		return err
	}
	return nil
}

// TestConnection performs a signed visitor exchange against Libredesk to verify
// the server URL, inbox ID and inbox secret. It ignores the Enabled switch so
// administrators can test before turning support on.
func (s *Service) TestConnection(ctx context.Context) error {
	cfg, err := s.currentConfig()
	if err != nil {
		return err
	}
	cfg.Enabled = true
	if err := validateRuntimeConfig(cfg, false); err != nil {
		return err
	}
	now := s.now()
	claims := jwt.MapClaims{
		"external_user_id": externalUserIDPrefix + "connection-test",
		"email":            "support-probe@example.com",
		"first_name":       "Connection Test",
		"last_name":        "",
		"iat":              now.Unix(),
		"exp":              now.Add(time.Minute).Unix(),
	}
	signed, err := signVisitorToken(cfg.InboxSecret, claims)
	if err != nil {
		return err
	}
	_, err = s.exchange(ctx, signed, cfg)
	return err
}

// CreateSession returns a fresh Libredesk widget session for a storefront user.
func (s *Service) CreateSession(ctx context.Context, userID uint) (*Session, error) {
	cfg, err := s.currentConfig()
	if err != nil {
		return nil, err
	}
	if err := validateRuntimeConfig(cfg, true); err != nil {
		return nil, err
	}
	if s.users == nil {
		return nil, ErrNotConfigured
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
		"exp":              now.Add(cfg.SessionTTL).Unix(),
	}
	signed, err := signVisitorToken(cfg.InboxSecret, claims)
	if err != nil {
		return nil, err
	}

	token, err := s.exchange(ctx, signed, cfg)
	if err != nil {
		return nil, err
	}
	return &Session{
		SessionToken: token,
		APIBase:      cfg.APIBase,
		WSPath:       cfg.WSPath,
		InboxID:      cfg.InboxID,
	}, nil
}

func signVisitorToken(secret string, claims jwt.MapClaims) (string, error) {
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("signing support visitor token: %w", err)
	}
	return signed, nil
}

func (s *Service) exchange(ctx context.Context, signedJWT string, cfg Config) (string, error) {
	body, err := json.Marshal(map[string]string{"jwt": signedJWT})
	if err != nil {
		return "", fmt.Errorf("encoding support exchange request: %w", err)
	}

	base, err := normalizeBaseURL(cfg.LibredeskURL)
	if err != nil {
		return "", ErrNotConfigured
	}
	reqCtx, cancel := context.WithTimeout(ctx, cfg.RequestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, base+exchangePath, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("building support exchange request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Libredesk-Inbox-ID", cfg.InboxID)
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
