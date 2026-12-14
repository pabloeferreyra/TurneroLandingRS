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
	body := rec.Body.String()
	if !strings.Contains(body, `href="https://example.com/demo?a=1&amp;b=2"`) ||
		!strings.Contains(body, `href="https://example.com/contact"`) {
		t.Fatal("configured links missing or not escaped")
	}
	if !strings.Contains(body, "Acceso inmediato, sin registro obligatorio.") {
		t.Fatal("demo access conditions missing when the demo is configured")
	}
	if strings.Contains(body, "aria-disabled=\"true\"") {
		t.Fatal("a call to action is still disabled although both destinations are configured")
	}
}

func TestInvalidURLs(t *testing.T) {
	for _, value := range []string{"javascript:alert(1)", "//example.com", "******example.com", " https://example.com"} {
		if _, err := New(assets.Files, handlers.Config{DemoURL: value}); err == nil {
			t.Errorf("accepted URL %q", value)
		}
	}
	if _, err := New(assets.Files, handlers.Config{HeroScreenshotURL: "/static/images/turnero-panel-general.png"}); err != nil {
		t.Errorf("rejected bundled screenshot path: %v", err)
	}
	if _, err := New(assets.Files, handlers.Config{HeroScreenshotURL: "data:image/png;base64,AAAA"}); err == nil {
		t.Error("accepted a non-HTTP screenshot URL")
	}
}

func TestPendingDestinations(t *testing.T) {
	handler, err := New(assets.Files, handlers.Config{})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	for _, want := range []string{
		"El acceso a la demo todavía no está configurado.",
		"El contacto comercial todavía no está configurado.",
		`aria-disabled="true"`,
		"REPRESENTACIÓN ILUSTRATIVA",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if strings.Contains(body, "próximamente") {
		t.Error("body still announces the demo as coming soon")
	}
}

func TestScreenshots(t *testing.T) {
	handler, err := New(assets.Files, handlers.Config{
		HeroScreenshotURL: "https://example.com/agenda.png", FeaturesScreenshotURL: "https://example.com/pacientes.png",
	})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	body := rec.Body.String()
	for _, want := range []string{
		`<img src="https://example.com/agenda.png" alt="Captura de la agenda semanal de Turnero con turnos cargados"`,
		`<img src="https://example.com/pacientes.png" alt="Captura de la pantalla de pacientes de Turnero"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q", want)
		}
	}
	if strings.Contains(body, "REPRESENTACIÓN ILUSTRATIVA") {
		t.Error("illustration is still labeled while a real capture is configured")
	}
}

func TestBasePath(t *testing.T) {
	for _, bad := range []string{"/a/../b", "/..", "/a?x=1", "/a#f", "/a\nb", "/a\x00", "/a\\b", "/a b", "/a%2e%2e"} {
		if _, err := New(assets.Files, handlers.Config{BasePath: bad}); err == nil {
			t.Errorf("accepted BASE_PATH %q", bad)
		}
	}
	for in, want := range map[string]string{"": "", "/": "", "/Turnero": "/Turnero", "Turnero/": "/Turnero", "//Turnero//": "/Turnero", "/a//b": "/a/b"} {
		got, err := handlers.NormalizeBasePath(in)
		if err != nil || got != want {
			t.Errorf("NormalizeBasePath(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
}

func TestBasePathRendering(t *testing.T) {
	for _, tt := range []struct{ base, prefix string }{{"", ""}, {"/Turnero", "/Turnero"}} {
		handler, err := New(assets.Files, handlers.Config{BasePath: tt.base, HeroScreenshotURL: "/static/images/turnero-panel-general.png"})
		if err != nil {
			t.Fatal(err)
		}
		// The proxy strips the prefix, so the app always receives "/".
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		body := rec.Body.String()
		if rec.Code != 200 {
			t.Fatalf("base %q: status %d", tt.base, rec.Code)
		}
		for _, want := range []string{
			`href="` + tt.prefix + `/static/images/favicon.svg"`,
			`href="` + tt.prefix + `/static/css/style.css"`,
			`src="` + tt.prefix + `/static/js/main.js"`,
			`<a class="brand" href="` + tt.prefix + `/"`,
			`<a class="brand footer-brand" href="` + tt.prefix + `/"`,
			`src="` + tt.prefix + `/static/images/turnero-panel-general.png"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("base %q: body missing %q", tt.base, want)
			}
		}
		for _, bad := range []string{`href="/static/`, `src="/static/`, `href="/"`} {
			if tt.prefix != "" && strings.Contains(body, bad) {
				t.Errorf("base %q: body contains unprefixed %q", tt.base, bad)
			}
		}
		for _, p := range []string{"/static/css/style.css", "/static/js/main.js", "/static/images/favicon.svg"} {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
			if rec.Code != 200 {
				t.Errorf("base %q: %s status %d", tt.base, p, rec.Code)
			}
		}
	}
}
