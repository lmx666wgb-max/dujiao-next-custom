package settingsstorefront

import (
	"errors"
	"testing"
)

func TestSupportConnectionDefaultsAreEmpty(t *testing.T) {
	setting := DefaultSupportConnectionSetting()
	if setting.Enabled {
		t.Fatalf("expected default disabled")
	}
	if setting.LibredeskURL != "" || setting.AdminURL != "" || setting.InboxID != "" || setting.InboxSecret != "" {
		t.Fatalf("expected all connection fields empty, got %+v", setting)
	}
	if setting.SessionTTLSeconds != 300 || setting.RequestTimeoutSeconds != 5 {
		t.Fatalf("unexpected default timeouts: %+v", setting)
	}
	mask := MaskSupportConnectionSettingForAdmin(setting)
	if _, ok := mask["inbox_secret"]; ok {
		t.Fatalf("masked admin view must not contain inbox_secret")
	}
	if mask["has_secret"] != false {
		t.Fatalf("expected has_secret=false, got %v", mask["has_secret"])
	}
}

func TestSupportConnectionPatchKeepsSecretAndTrims(t *testing.T) {
	empty := ""
	current := SupportConnectionSetting{
		Enabled:               true,
		LibredeskURL:          "http://127.0.0.1:9000",
		AdminURL:              "https://kefu.example.com/",
		InboxID:               " inbox-1 ",
		InboxSecret:           "secret-1",
		SessionTTLSeconds:     0,
		RequestTimeoutSeconds: 999,
	}
	next := ApplySupportConnectionPatch(current, SupportConnectionPatch{InboxSecret: &empty})
	next = NormalizeSupportConnectionSetting(next)
	if next.InboxSecret != "secret-1" {
		t.Fatalf("blank secret must keep existing value, got %q", next.InboxSecret)
	}
	if next.AdminURL != "https://kefu.example.com" {
		t.Fatalf("expected root trailing slash trimmed, got %q", next.AdminURL)
	}
	if next.InboxID != "inbox-1" {
		t.Fatalf("expected trimmed inbox id, got %q", next.InboxID)
	}
	if next.SessionTTLSeconds != SupportSessionTTLDefaultSeconds || next.RequestTimeoutSeconds != SupportRequestTimeoutMaxSeconds {
		t.Fatalf("unexpected normalized timeouts: %+v", next)
	}

	replacement := "secret-2"
	updated := ApplySupportConnectionPatch(next, SupportConnectionPatch{InboxSecret: &replacement})
	if updated.InboxSecret != "secret-2" {
		t.Fatalf("non-empty secret should replace existing, got %q", updated.InboxSecret)
	}
}

func TestSupportConnectionValidation(t *testing.T) {
	valid := SupportConnectionSetting{
		Enabled:               true,
		LibredeskURL:          "http://127.0.0.1:9000",
		AdminURL:              "https://kefu.example.com",
		InboxID:               "inbox-1",
		InboxSecret:           "secret-1",
		SessionTTLSeconds:     300,
		RequestTimeoutSeconds: 5,
	}
	if err := ValidateSupportConnectionSetting(valid); err != nil {
		t.Fatalf("expected valid config, got %v", err)
	}

	missingSecret := valid
	missingSecret.InboxSecret = ""
	if err := ValidateSupportConnectionSetting(missingSecret); !errors.Is(err, ErrSupportConnectionInvalid) {
		t.Fatalf("expected invalid error for missing secret, got %v", err)
	}

	badPath := valid
	badPath.LibredeskURL = "http://127.0.0.1:9000/subpath"
	if err := ValidateSupportConnectionSetting(badPath); !errors.Is(err, ErrSupportConnectionInvalid) {
		t.Fatalf("expected invalid error for subpath, got %v", err)
	}

	badScheme := valid
	badScheme.AdminURL = "ftp://kefu.example.com"
	if err := ValidateSupportConnectionSetting(badScheme); !errors.Is(err, ErrSupportConnectionInvalid) {
		t.Fatalf("expected invalid error for non-http admin url, got %v", err)
	}
}

func TestSupportConnectionAvailability(t *testing.T) {
	raw := map[string]interface{}{
		"enabled":       true,
		"libredesk_url": "https://kefu.example.com",
		"admin_url":     "https://kefu.example.com",
		"inbox_id":      "inbox-1",
		"inbox_secret":  "enc:v1:abc",
	}
	if !SupportConnectionAvailableAny(raw) {
		t.Fatalf("expected configured enabled support to be available")
	}
	raw["enabled"] = false
	if SupportConnectionAvailableAny(raw) {
		t.Fatalf("disabled support must not be available")
	}
	delete(raw, "inbox_secret")
	raw["enabled"] = true
	if SupportConnectionAvailableAny(raw) {
		t.Fatalf("missing secret must not be available")
	}
}
