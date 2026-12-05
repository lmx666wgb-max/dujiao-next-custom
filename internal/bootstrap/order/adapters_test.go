package orderwiring

import (
	"errors"
	"testing"

	orderapp "github.com/dujiao-next/internal/modules/order/application"
	ordertransport "github.com/dujiao-next/internal/modules/order/transport/http"
)

func TestMapOrderTransportErrorGuestPasswordRequired(t *testing.T) {
	err := mapOrderTransportError(orderapp.ErrGuestPasswordRequired)
	if !errors.Is(err, ordertransport.ErrGuestPasswordRequired) {
		t.Fatalf("expected transport guest password error, got %v", err)
	}
}

func TestMapOrderTransportErrorGuestNotFound(t *testing.T) {
	err := mapOrderTransportError(orderapp.ErrGuestOrderNotFound)
	if !errors.Is(err, ordertransport.ErrGuestOrderNotFound) {
		t.Fatalf("expected transport guest order not found error, got %v", err)
	}
}

func TestMapOrderTransportErrorCardSecretInsufficient(t *testing.T) {
	err := mapOrderTransportError(orderapp.ErrCardSecretInsufficient)
	if !errors.Is(err, ordertransport.ErrCardSecretInsufficient) {
		t.Fatalf("expected transport card secret insufficient error, got %v", err)
	}
}
