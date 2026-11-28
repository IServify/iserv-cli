package client_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/IServify/iserv-go"

	"github.com/IServify/iserv-cli/internal/client"
)

func TestFriendlyErrorPreservesSentinels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		sentinel error
		substr   string
	}{
		{
			name:     "invalid credentials",
			err:      &iserv.Error{Err: iserv.ErrInvalidCredentials, Code: "invalid_credentials"},
			sentinel: iserv.ErrInvalidCredentials,
			substr:   "invalid IServ username or password",
		},
		{
			name:     "invalid domain",
			err:      &iserv.Error{Err: iserv.ErrInvalidDomain, Code: "insecure_scheme"},
			sentinel: iserv.ErrInvalidDomain,
			substr:   "insecure_scheme",
		},
		{
			name:     "upstream unavailable with status",
			err:      &iserv.Error{Err: iserv.ErrUpstreamUnavailable, StatusCode: 503},
			sentinel: iserv.ErrUpstreamUnavailable,
			substr:   "HTTP 503",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := client.FriendlyError(tt.err)
			if !errors.Is(got, tt.sentinel) {
				t.Errorf("FriendlyError lost sentinel %v: %v", tt.sentinel, got)
			}
			if !strings.Contains(got.Error(), tt.substr) {
				t.Errorf("FriendlyError(%v) = %q, want substring %q", tt.err, got.Error(), tt.substr)
			}
		})
	}
}
