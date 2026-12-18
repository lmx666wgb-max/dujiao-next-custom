package support

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	settingsstorefront "github.com/dujiao-next/internal/modules/settings/schema/storefront"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type fakeSettingsStore struct {
	mu   sync.Mutex
	data map[string]jsonmap.JSON
}

func newFakeSettingsStore() *fakeSettingsStore {
	return &fakeSettingsStore{data: map[string]jsonmap.JSON{}}
}

func (f *fakeSettingsStore) GetByKey(key string) (jsonmap.JSON, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	raw, ok := f.data[key]
	if !ok || raw == nil {
		return nil, nil
	}
	cloned := jsonmap.JSON{}
	for k, v := range raw {
		cloned[k] = v
	}
	return cloned, nil
}

func (f *fakeSettingsStore) Update(key string, value map[string]interface{}) (jsonmap.JSON, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	stored := jsonmap.JSON{}
	for k, v := range value {
		stored[k] = v
	}
	f.data[key] = stored
	return stored, nil
}

func TestConfigStoreEncryptsSecretAndKeepsBlankOnPatch(t *testing.T) {
	store := newFakeSettingsStore()
	configStore := NewConfigStore(store, "unit-test-secret-key")

	enabled := true
	libredeskURL := "http://127.0.0.1:9000"
	adminURL := "https://kefu.example.com"
	inboxID := "inbox-1"
	secret := "super-secret-inbox-key"
	ttl := 300
	timeout := 5
	saved, err := configStore.Save(settingsstorefront.SupportConnectionPatch{
		Enabled:               &enabled,
		LibredeskURL:          &libredeskURL,
		AdminURL:              &adminURL,
		InboxID:               &inboxID,
		InboxSecret:           &secret,
		SessionTTLSeconds:     &ttl,
		RequestTimeoutSeconds: &timeout,
	})
	if err != nil {
		t.Fatalf("save failed: %v", err)
	}
	if _, ok := saved["inbox_secret"]; ok {
		t.Fatalf("save response must not contain plaintext secret")
	}
	if saved["has_secret"] != true {
		t.Fatalf("expected has_secret=true")
	}

	raw, _ := store.GetByKey("support_connection_config")
	storedSecret, _ := raw["inbox_secret"].(string)
	if storedSecret == secret || !strings.HasPrefix(storedSecret, supportSecretCipherPrefix) {
		t.Fatalf("secret must be encrypted at rest, got %q", storedSecret)
	}

	current, err := configStore.GetSetting()
	if err != nil {
		t.Fatalf("get setting failed: %v", err)
	}
	if current.InboxSecret != secret {
		t.Fatalf("expected decrypted secret from cache, got %q", current.InboxSecret)
	}

	// A fresh store (simulating restart) must decrypt the persisted secret.
	reloaded := NewConfigStore(store, "unit-test-secret-key")
	reloadedSetting, err := reloaded.GetSetting()
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if reloadedSetting.InboxSecret != secret {
		t.Fatalf("expected decrypted secret after reload, got %q", reloadedSetting.InboxSecret)
	}

	// Blank secret patch preserves the existing secret and ciphertext.
	blank := "   "
	if _, err := reloaded.Save(settingsstorefront.SupportConnectionPatch{InboxSecret: &blank}); err != nil {
		t.Fatalf("patch with blank secret failed: %v", err)
	}
	rawAfter, _ := store.GetByKey("support_connection_config")
	rawAfterSecret, _ := rawAfter["inbox_secret"].(string)
	if rawAfterSecret == secret || !strings.HasPrefix(rawAfterSecret, supportSecretCipherPrefix) {
		t.Fatalf("secret must remain encrypted after blank patch, got %q", rawAfterSecret)
	}
	afterSetting, err := reloaded.GetSetting()
	if err != nil {
		t.Fatalf("get after patch failed: %v", err)
	}
	if afterSetting.InboxSecret != secret {
		t.Fatalf("blank secret patch changed plaintext secret, got %q", afterSetting.InboxSecret)
	}
	freshReload := NewConfigStore(store, "unit-test-secret-key")
	freshSetting, err := freshReload.GetSetting()
	if err != nil {
		t.Fatalf("reload after patch failed: %v", err)
	}
	if freshSetting.InboxSecret != secret {
		t.Fatalf("blank secret patch changed persisted secret, got %q", freshSetting.InboxSecret)
	}
}

func TestConfigStoreTestConnection(t *testing.T) {
	var receivedInbox string
	var receivedToken string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != exchangePath {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		receivedInbox = r.Header.Get("X-Libredesk-Inbox-ID")
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		receivedToken = body["jwt"]
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","data":{"session_token":"session-token"}}`))
	}))
	defer upstream.Close()

	store := newFakeSettingsStore()
	configStore := NewConfigStore(store, "unit-test-secret-key")
	enabled := true
	libredeskURL := upstream.URL
	adminURL := "https://kefu.example.com"
	inboxID := "inbox-1"
	secret := "secret-1"
	if _, err := configStore.Save(settingsstorefront.SupportConnectionPatch{
		Enabled: &enabled, LibredeskURL: &libredeskURL, AdminURL: &adminURL, InboxID: &inboxID, InboxSecret: &secret,
	}); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	// Test with a draft patch where secret is blank: must reuse the saved secret.
	blank := ""
	result := configStore.Test(context.Background(), settingsstorefront.SupportConnectionPatch{InboxSecret: &blank})
	if !result.OK {
		t.Fatalf("expected test success, got %+v", result)
	}
	if receivedInbox != inboxID {
		t.Fatalf("expected inbox header %q, got %q", inboxID, receivedInbox)
	}
	if receivedToken == "" {
		t.Fatalf("expected signed visitor jwt")
	}

	// Upstream rejection maps to upstream_rejected.
	rejecting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer rejecting.Close()
	rejectingURL := rejecting.URL
	rejected := configStore.Test(context.Background(), settingsstorefront.SupportConnectionPatch{LibredeskURL: &rejectingURL})
	if rejected.OK || rejected.Code != "upstream_rejected" {
		t.Fatalf("expected upstream_rejected, got %+v", rejected)
	}

	// Incomplete settings map to invalid_config.
	empty := ""
	invalid := configStore.Test(context.Background(), settingsstorefront.SupportConnectionPatch{InboxID: &empty})
	if invalid.OK || invalid.Code != "invalid_config" {
		t.Fatalf("expected invalid_config, got %+v", invalid)
	}
}
