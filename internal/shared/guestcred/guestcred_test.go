package guestcred

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestResumeTokenRoundTripAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	token := IssueResumeToken("app-secret", "DJ202612180001", "Buyer@Example.com", "pass123", now, 30*time.Minute)
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if strings.Contains(token, "Buyer") || strings.Contains(token, "pass123") {
		t.Fatal("token must not expose plaintext credentials")
	}
	orderNo, email, password, ok := ParseResumeToken("app-secret", token, now.Add(29*time.Minute))
	if !ok || orderNo != "DJ202612180001" || email != "buyer@example.com" || password != "pass123" {
		t.Fatalf("unexpected claims: orderNo=%q email=%q password=%q ok=%v", orderNo, email, password, ok)
	}
	if _, _, _, ok := ParseResumeToken("wrong-secret", token, now); ok {
		t.Fatal("wrong secret must not parse")
	}
	if _, _, _, ok := ParseResumeToken("app-secret", token, now.Add(31*time.Minute)); ok {
		t.Fatal("expired token must be rejected")
	}
	if _, _, _, ok := ParseResumeToken("app-secret", token+"tampered", now); ok {
		t.Fatal("tampered token must be rejected")
	}
}

func TestContextCredentials(t *testing.T) {
	ctx := WithCredentials(context.Background(), " Buyer@Example.com ", " pass123 ")
	email, password, ok := FromContext(ctx)
	if !ok || email != "buyer@example.com" || password != "pass123" {
		t.Fatalf("unexpected credentials: email=%q password=%q ok=%v", email, password, ok)
	}
	if _, _, ok := FromContext(context.Background()); ok {
		t.Fatal("empty context should have no credentials")
	}
}
