package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestCredentialsValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		credentials Credentials
		wantErr     error
	}{
		{name: "valid", credentials: Credentials{Username: "yan", Password: "secret-password"}, wantErr: nil},
		{name: "empty username", credentials: Credentials{Username: "", Password: "secret-password"}, wantErr: ErrValidation},
		{name: "blank username", credentials: Credentials{Username: "  ", Password: "secret-password"}, wantErr: ErrValidation},
		{name: "short password", credentials: Credentials{Username: "yan", Password: "short"}, wantErr: ErrValidation},
		{name: "too long password", credentials: Credentials{Username: "yan", Password: strings.Repeat("a", 73)}, wantErr: ErrValidation},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := test.credentials.Validate()
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}
