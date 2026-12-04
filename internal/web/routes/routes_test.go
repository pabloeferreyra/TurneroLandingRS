package routes

import (
	"net/http/httptest"
	"strings"
	"testing"

	assets "github.com/pabloeferreyra/TurneroLandingRS"
	"github.com/pabloeferreyra/TurneroLandingRS/internal/web/handlers"
)

func TestRoutes(t *testing.T) {
	handler, err := New(assets.Files, handlers.Config{CompanyURL: "https://rinconsoftware.cloud"})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		method, path string
		status       int
		contains     string
	}{
		{"GET", "/", 200, "<title>Turnero | Tu consultorio, mejor organizado</title>"},
		{"GET", "/health", 200, "ok\n"},
		{"HEAD", "/health", 200, ""},
		{"POST", "/", 405, "Method not allowed"},
		{"POST", "/health", 405, "Method not allowed"},
		{"GET", "/missing", 404, "404"},
		{"GET", "/static/css/style.css", 200, ":root"},
		{"GET", "/static/missing", 404, "404"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Fatalf("got status %d and body %q", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestConfiguredLinks(t *testing.T) {
	handler, err := New(assets.Files, handlers.Config{
		DemoURL: "https://example.com/demo?a=1&b=2", ContactURL: "https://example.com/contact",
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), `href="https://example.com/demo?a=1&amp;b=2"`) ||
		!strings.Contains(rec.Body.String(), `href="https://example.com/contact"`) {
		t.Fatal("configured links missing or not escaped")
	}
}

func TestInvalidURLs(t *testing.T) {
	for _, value := range []string{"javascript:alert(1)", "//example.com", "******example.com", " https://example.com"} {
		if _, err := New(assets.Files, handlers.Config{DemoURL: value}); err == nil {
			t.Errorf("accepted URL %q", value)
		}
	}
}
