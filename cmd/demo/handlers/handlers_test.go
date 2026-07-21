// Package handlers tests cover the demo application's routes.
package handlers

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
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
