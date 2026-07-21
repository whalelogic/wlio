package users

import (
	"context"
	"testing"
)

func TestNilPoolGuards(t *testing.T) {
	t.Parallel()

	if err := SetPassword(context.Background(), nil, "user-id", "password"); err == nil {
		t.Fatal("SetPassword() error = nil, want error")
	}
	if _, err := Authenticate(context.Background(), nil, "user@example.com", "password"); err == nil {
		t.Fatal("Authenticate() error = nil, want error")
	}
}
