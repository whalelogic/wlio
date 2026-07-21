package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

func TestServesCompiledStylesheet(t *testing.T) {
	app := fiber.New()
	app.Use("/static", static.New("static", static.Config{FS: staticFiles}))

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/static/css/app.css", nil))
	if err != nil {
		t.Fatalf("app.Test() error = %v", err)
	}
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
	}
	if contentType := response.Header.Get(fiber.HeaderContentType); !strings.HasPrefix(contentType, "text/css") {
		t.Fatalf("Content-Type = %q, want CSS", contentType)
	}
}
