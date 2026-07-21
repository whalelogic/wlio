// Package password securely hashes and verifies user passwords.
package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	saltLength              = 16
	hashLength              = 32
	memory                  = 19 * 1024
	iterations       uint32 = 2
	parallelism      uint8  = 1
	maxPasswordBytes        = 1024
)

// Hash returns an encoded Argon2id password hash.
func Hash(value string) (string, error) {
	if err := validate(value); err != nil {
		return "", err
	}

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}
	hash := argon2.IDKey([]byte(value), salt, iterations, memory, parallelism, hashLength)

	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		memory,
		iterations,
		parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	), nil
}

// Verify reports whether value matches an encoded Argon2id password hash.
func Verify(value, encodedHash string) (bool, error) {
	if err := validate(value); err != nil {
		return false, err
	}

	salt, expectedHash, err := parse(encodedHash)
	if err != nil {
		return false, err
	}
	actualHash := argon2.IDKey([]byte(value), salt, iterations, memory, parallelism, uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(actualHash, expectedHash) == 1, nil
}

func validate(value string) error {
	if value == "" {
		return errors.New("password is required")
	}
	if len(value) > maxPasswordBytes {
		return fmt.Errorf("password exceeds %d bytes", maxPasswordBytes)
	}
	return nil
}

func parse(encodedHash string) ([]byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" ||
		parts[3] != fmt.Sprintf("m=%d,t=%d,p=%d", memory, iterations, parallelism) {
		return nil, nil, errors.New("invalid password hash")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != saltLength {
		return nil, nil, errors.New("invalid password hash salt")
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(hash) != hashLength {
		return nil, nil, errors.New("invalid password hash value")
	}
	return salt, hash, nil
}
