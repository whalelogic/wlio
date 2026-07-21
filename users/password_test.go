package users

import (
	"context"
	"testing"
)

func TestNilPoolGuards(t *testing.T) {
	t.Parallel()

	if err := SetPassword(context.Background(), nil, 1, "password"); err == nil {
		t.Fatal("SetPassword() error = nil, want error")
	}
	if err := Update(context.Background(), nil, 1, UpdateParams{}); err == nil {
		t.Fatal("Update() error = nil, want error")
	}
	if err := Delete(context.Background(), nil, 1); err == nil {
		t.Fatal("Delete() error = nil, want error")
	}
	if _, err := Get(context.Background(), nil, 1); err == nil {
		t.Fatal("Get() error = nil, want error")
	}
	if _, err := Authenticate(context.Background(), nil, "user@example.com", "password"); err == nil {
		t.Fatal("Authenticate() error = nil, want error")
	}
}
