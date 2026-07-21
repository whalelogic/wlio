// Package handlers tests cover the demo application's routes.
package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestIndexReturnsHTML(t *testing.T) {
	app := fiber.New()
	app.Get("/", Index)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if contentType := response.Header.Get(fiber.HeaderContentType); contentType != fiber.MIMETextHTMLCharsetUTF8 {
		t.Fatalf("Content-Type = %q, want %q", contentType, fiber.MIMETextHTMLCharsetUTF8)
	}
}

func TestNewUserReturnsHTML(t *testing.T) {
	app := fiber.New()
	app.Get("/users/new", NewUser)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/users/new", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if contentType := response.Header.Get(fiber.HeaderContentType); contentType != fiber.MIMETextHTMLCharsetUTF8 {
		t.Fatalf("Content-Type = %q, want %q", contentType, fiber.MIMETextHTMLCharsetUTF8)
	}
}

func TestHealthReturnsOK(t *testing.T) {
	app := fiber.New()
	SetupRoutes(app, nil)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}
	if string(body) != "Status: OK (200)" {
		t.Fatalf("body = %q, want health status", body)
	}
}

func TestSQLConsoleIsDisabledByDefault(t *testing.T) {
	app := fiber.New()
	SetupRoutes(app, nil)

	response, err := app.Test(httptest.NewRequest(http.MethodPost, "/admin/sql", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusNotFound)
	}
}

func TestSensitiveColumnsAreRedactedFromTableBrowser(t *testing.T) {
	t.Parallel()

	for _, column := range []string{"password_hash", "api_key", "private_key", "access_token"} {
		if !isSensitiveColumn(column) {
			t.Errorf("isSensitiveColumn(%q) = false, want true", column)
		}
	}

	for _, column := range []string{"id", "email", "created_at"} {
		if isSensitiveColumn(column) {
			t.Errorf("isSensitiveColumn(%q) = true, want false", column)
		}
	}
}

func TestFormatValueFormatsUUID(t *testing.T) {
	t.Parallel()

	value := pgtype.UUID{
		Bytes: [16]byte{0x12, 0x34, 0x56, 0x78, 0x90, 0xab, 0xcd, 0xef, 0x12, 0x34, 0x56, 0x78, 0x90, 0xab, 0xcd, 0xef},
		Valid: true,
	}
	if got, want := formatValue(value), "12345678-90ab-cdef-1234-567890abcdef"; got != want {
		t.Fatalf("formatValue(UUID) = %q, want %q", got, want)
	}
}

func TestParseUserID(t *testing.T) {
	t.Parallel()

	if got, err := parseUserID("55"); err != nil || got != 55 {
		t.Fatalf("parseUserID(%q) = (%d, %v), want (55, nil)", "55", got, err)
	}
	for _, value := range []string{"0", "-1", "not-an-id"} {
		if _, err := parseUserID(value); err == nil {
			t.Errorf("parseUserID(%q) error = nil, want error", value)
		}
	}
}
