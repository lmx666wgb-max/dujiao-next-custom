package application

import (
	"errors"
	"testing"
)

func TestOrderServiceNormalizeGuestEmailEnforcesPolicy(t *testing.T) {
	svc := &OrderService{}

	normalized, err := svc.normalizeGuestEmail("  Buyer@QQ.COM ")
	if err != nil || normalized != "buyer@qq.com" {
		t.Fatalf("normalize allowed email: got %q err=%v", normalized, err)
	}
	if _, err := svc.normalizeGuestEmail("buyer@outlook.com"); !errors.Is(err, ErrEmailDomainNotAllowed) {
		t.Fatalf("outlook.com: want ErrEmailDomainNotAllowed, got %v", err)
	}
	if _, err := svc.normalizeGuestEmail("buyer@proton.me"); !errors.Is(err, ErrEmailDomainNotAllowed) {
		t.Fatalf("proton.me: want ErrEmailDomainNotAllowed, got %v", err)
	}
	if _, err := svc.normalizeGuestEmail("telegram_123@login.local"); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("placeholder email: want ErrInvalidEmail, got %v", err)
	}
	if _, err := svc.normalizeGuestEmail("not-an-email"); !errors.Is(err, ErrInvalidEmail) {
		t.Fatalf("invalid format: want ErrInvalidEmail, got %v", err)
	}
	if _, err := svc.normalizeGuestEmail(" "); !errors.Is(err, ErrGuestEmailRequired) {
		t.Fatalf("empty email: want ErrGuestEmailRequired, got %v", err)
	}
}