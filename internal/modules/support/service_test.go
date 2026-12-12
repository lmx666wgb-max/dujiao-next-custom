package support

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	usercontract "github.com/dujiao-next/internal/modules/identity/user/contract"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	"github.com/golang-jwt/jwt/v5"
)

type fakeUserStore struct {
	user *userdomain.User
}

func (f *fakeUserStore) GetByID(id uint) (*userdomain.User, error) {
	if f.user == nil || f.user.ID != id {
		return nil, nil
	}
	return f.user, nil
}
func (f *fakeUserStore) GetByEmail(string) (*userdomain.User, error) { return nil, nil }
func (f *fakeUserStore) ListByIDs([]uint) ([]userdomain.User, error) { return nil, nil }
func (f *fakeUserStore) Create(*userdomain.User) error              { return nil }
func (f *fakeUserStore) Update(*userdomain.User) error              { return nil }
func (f *fakeUserStore) List(usercontract.ListFilter) ([]userdomain.User, int64, error) {
	return nil, 0, nil
}
func (f *fakeUserStore) BatchUpdateStatus([]uint, string) error { return nil }
func (f *fakeUserStore) UpdateTOTPPending(uint, string, time.Time) error {
	return nil
}
func (f *fakeUserStore) UpdateTOTPEnabled(uint, string, time.Time, string) error {
	return nil
}
func (f *fakeUserStore) UpdateRecoveryCodes(uint, string) error { return nil }
func (f *fakeUserStore) ClearTOTP(uint) error                   { return nil }

func TestCreateSessionExchangesSignedVisitorToken(t *testing.T) {
	const secret = "DujiaoSupport2026SecretKey32Byte"
	fixedNow := time.Unix(1765600000, 0)
	var receivedJWT string

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != exchangePath {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("X-Libredesk-Inbox-ID"); got != "inbox-1" {
			t.Errorf("inbox header = %q", got)
		}
		var body struct {
			JWT string `json:"jwt"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		receivedJWT = body.JWT
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"session_token":"session-123"}}`))
	}))
	defer upstream.Close()

	service := NewService(Config{
		Enabled:        true,
		LibredeskURL:   upstream.URL,
		InboxID:        "inbox-1",
		InboxSecret:    secret,
		SessionTTL:     5 * time.Minute,
		RequestTimeout: 2 * time.Second,
	}, &fakeUserStore{user: &userdomain.User{
		ID:          42,
		Email:       "visitor@example.com",
		DisplayName: "喵喵",
	}}, upstream.Client())
	service.now = func() time.Time { return fixedNow }

	session, err := service.CreateSession(context.Background(), 42)
	if err != nil {
		t.Fatalf("CreateSession error: %v", err)
	}
	if session.SessionToken != "session-123" || session.InboxID != "inbox-1" {
		t.Fatalf("unexpected session: %+v", session)
	}
	if session.APIBase != "/support-api" || session.WSPath != "/support-ws" {
		t.Fatalf("unexpected proxy paths: %+v", session)
	}
	if receivedJWT == "" {
		t.Fatal("upstream did not receive a JWT")
	}

	token, err := jwt.Parse(receivedJWT, func(token *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithTimeFunc(func() time.Time { return fixedNow }))
	if err != nil || !token.Valid {
		t.Fatalf("parse visitor jwt: %v", err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatal("unexpected claims type")
	}
	if claims["email"] != "visitor@example.com" || claims["first_name"] != "喵喵" {
		t.Fatalf("unexpected identity claims: %+v", claims)
	}
	if claims["external_user_id"] != "shop:42" {
		t.Fatalf("external_user_id = %v", claims["external_user_id"])
	}
	if claims["exp"].(float64)-claims["iat"].(float64) != 300 {
		t.Fatalf("unexpected jwt ttl: %+v", claims)
	}
}

func TestCreateSessionRequiresEmail(t *testing.T) {
	service := NewService(Config{
		Enabled:      true,
		LibredeskURL: "http://127.0.0.1:1",
		InboxID:      "inbox-1",
		InboxSecret:  "secret",
	}, &fakeUserStore{user: &userdomain.User{ID: 7, DisplayName: "无邮箱"}}, nil)

	if _, err := service.CreateSession(context.Background(), 7); err != ErrEmailRequired {
		t.Fatalf("error = %v, want ErrEmailRequired", err)
	}
}

func TestCreateSessionDisabled(t *testing.T) {
	service := NewService(Config{}, &fakeUserStore{}, nil)
	if _, err := service.CreateSession(context.Background(), 1); err != ErrDisabled {
		t.Fatalf("error = %v, want ErrDisabled", err)
	}
}
