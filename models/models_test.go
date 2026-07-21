package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserDoesNotSerializePasswordHash(t *testing.T) {
	t.Parallel()

	value, err := json.Marshal(User{
		Username:     "user",
		PasswordHash: "secret-hash",
	})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if strings.Contains(string(value), "secret-hash") || strings.Contains(string(value), "password_hash") {
		t.Fatalf("serialized user exposes password hash: %s", value)
	}
}
