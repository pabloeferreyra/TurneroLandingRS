package routes

import (
	"encoding/json"
	"encoding/xml"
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
		{"GET", "/", 200, "<title>Turnero | Software de gestión de turnos para consultorios médicos</title>"},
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

func TestSEO(t *testing.T) {
	for _, tt := range []struct{ base, canonical string }{
		{"", "https://rinconsoftware.cloud/"},
		{"/Turnero", "https://rinconsoftware.cloud/Turnero/"},
	} {
		handler, err := New(assets.Files, handlers.Config{BasePath: tt.base, CompanyURL: "https://rinconsoftware.cloud"})
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
		body := rec.Body.String()
		for _, want := range []string{
			`<html lang="es-AR">`,
			`<link rel="canonical" href="` + tt.canonical + `">`,
			`<meta property="og:url" content="` + tt.canonical + `">`,
			`<meta property="og:image" content="` + tt.canonical + `static/images/turnero-panel-general.png">`,
			`<meta name="twitter:image" content="` + tt.canonical + `static/images/turnero-panel-general.png">`,
			`<meta name="twitter:card" content="summary_large_image">`,
			`<meta property="og:locale" content="es_AR">`,
			`<meta property="og:image:width" content="1646">`,
			`<meta name="description" content="Organizá los turnos, pacientes y consultas de tu consultorio con Turnero.`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("base %q: body missing %q", tt.base, want)
			}
		}

		const open = `<script type="application/ld+json">`
		i := strings.Index(body, open)
		if i < 0 {
			t.Fatal("JSON-LD missing")
		}
		raw := body[i+len(open):]
		raw = raw[:strings.Index(raw, "</script>")]
		var ld struct {
			Context string           `json:"@context"`
			Graph   []map[string]any `json:"@graph"`
		}
		if err := json.Unmarshal([]byte(raw), &ld); err != nil {
			t.Fatalf("invalid JSON-LD: %v", err)
		}
		if ld.Context != "https://schema.org" || len(ld.Graph) != 2 {
			t.Fatalf("unexpected JSON-LD: %s", raw)
		}
		if ld.Graph[0]["@type"] != "SoftwareApplication" || ld.Graph[0]["url"] != tt.canonical || ld.Graph[0]["name"] != "Turnero" {
			t.Errorf("bad SoftwareApplication: %v", ld.Graph[0])
		}
		if ld.Graph[1]["@type"] != "Organization" || ld.Graph[1]["name"] != "Rincon Software" {
			t.Errorf("bad Organization: %v", ld.Graph[1])
		}
		for _, banned := range []string{"offers", "aggregateRating", "review", "price"} {
			if _, ok := ld.Graph[0][banned]; ok {
				t.Errorf("JSON-LD contains unverifiable %q", banned)
			}
		}

		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("GET", "/sitemap.xml", nil))
		if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/xml") {
			t.Fatalf("sitemap: status %d, type %q", rec.Code, rec.Header().Get("Content-Type"))
		}
		var sm struct {
			URLs []string `xml:"url>loc"`
		}
		if err := xml.Unmarshal(rec.Body.Bytes(), &sm); err != nil || len(sm.URLs) != 1 || sm.URLs[0] != tt.canonical {
			t.Errorf("base %q: sitemap %q, err %v", tt.base, rec.Body.String(), err)
		}
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest("POST", "/sitemap.xml", nil))
		if rec.Code != 405 {
			t.Errorf("POST sitemap: status %d", rec.Code)
		}
	}
}

func TestSiteURL(t *testing.T) {
	for _, bad := range []string{"rinconsoftware.cloud", "https://x.com/path", "https://x.com?a=1", "javascript:alert(1)"} {
		if _, err := New(assets.Files, handlers.Config{SiteURL: bad}); err == nil {
			t.Errorf("accepted SITE_URL %q", bad)
		}
	}
	handler, err := New(assets.Files, handlers.Config{SiteURL: "https://ejemplo.com/", BasePath: "/Turnero"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), `<link rel="canonical" href="https://ejemplo.com/Turnero/">`) {
		t.Error("canonical ignores SITE_URL")
	}
}

func TestHeroImageDimensions(t *testing.T) {
	handler, err := New(assets.Files, handlers.Config{BasePath: "/Turnero", HeroScreenshotURL: "/static/images/turnero-panel-general.png"})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), `src="/Turnero/static/images/turnero-panel-general.png" alt="Captura de la agenda semanal de Turnero con turnos cargados" width="1646" height="459"`) {
		t.Error("hero image missing prefixed src or dimensions")
	}
}
