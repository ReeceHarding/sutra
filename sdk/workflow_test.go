package sutra

import (
	"errors"
	"fmt"
	"testing"
)

func TestToAPIError(t *testing.T) {
	gateway := NewError("GatewayDown", "503")
	declined := NewNonRetryableError("CardDeclined", "no funds")
	wrapped := fmt.Errorf("charge order 42: %w", gateway)

	tests := []struct {
		name  string
		err   error
		inner *Error // nil when err holds no sutra.Error
		want  Error
	}{
		{"plain", errors.New("boom"), nil, Error{Type: "Error", Message: "boom"}},
		{"unwrapped", gateway, gateway, Error{Type: "GatewayDown", Message: "503"}},
		{"wrapped once", wrapped, gateway, Error{Type: "GatewayDown", Message: "charge order 42: GatewayDown: 503"}},
		{"wrapped twice", fmt.Errorf("checkout: %w", wrapped), gateway,
			Error{Type: "GatewayDown", Message: "checkout: charge order 42: GatewayDown: 503"}},
		{"wrapped non-retryable", fmt.Errorf("charge: %w", declined), declined,
			Error{Type: "CardDeclined", Message: "charge: CardDeclined: no funds", NonRetryable: true}},
		{"wrapped canceled", fmt.Errorf("wait: %w", ErrCanceled), ErrCanceled,
			Error{Type: "Canceled", Message: "wait: Canceled: canceled"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var before Error
			if tt.inner != nil {
				before = *tt.inner
			}

			got := toAPIError(tt.err)

			if *got != tt.want {
				t.Errorf("toAPIError() = %+v, want %+v", *got, tt.want)
			}
			if tt.inner == nil {
				return
			}
			if *tt.inner != before {
				t.Errorf("inner error changed to %+v, was %+v", *tt.inner, before)
			}
			if unwrapped := tt.err == error(tt.inner); (got == tt.inner) != unwrapped {
				t.Errorf("returned the inner value = %t, want %t", got == tt.inner, unwrapped)
			}
		})
	}
}
