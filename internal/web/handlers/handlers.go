package handlers

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"strings"
)

type Config struct {
	DemoURL               string
	ContactURL            string
	CompanyURL            string
	HeroScreenshotURL     string
	FeaturesScreenshotURL string
}

func validURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil
}

func validScreenshotURL(value string) bool {
	return validURL(value) || (strings.HasPrefix(value, "/static/") && !strings.Contains(value, ".."))
}

// Validate rejects unsafe or incomplete link destinations before serving requests.
func (c Config) Validate() error {
	for name, value := range map[string]string{
		"TURNERO_DEMO_URL": c.DemoURL, "TURNERO_CONTACT_URL": c.ContactURL, "RINCON_SOFTWARE_URL": c.CompanyURL,
		"TURNERO_HERO_SCREENSHOT_URL": c.HeroScreenshotURL, "TURNERO_FEATURES_SCREENSHOT_URL": c.FeaturesScreenshotURL,
	} {
		valid := validURL(value)
		if name == "TURNERO_HERO_SCREENSHOT_URL" || name == "TURNERO_FEATURES_SCREENSHOT_URL" {
			valid = validScreenshotURL(value)
		}
		if value != "" && (!valid || strings.TrimSpace(value) != value) {
			return fmt.Errorf("invalid %s: expected an absolute HTTP or HTTPS URL without credentials", name)
		}
	}
	return nil
}

type Handler struct {
	templates *template.Template
	config    Config
}

func New(files fs.FS, config Config) (*Handler, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	t, err := template.ParseFS(files, "web/templates/layouts/*.html", "web/templates/pages/*.html", "web/templates/partials/*.html")
	if err != nil {
		return nil, err
	}
	return &Handler{templates: t, config: config}, nil
}

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body bytes.Buffer
	if err := h.templates.ExecuteTemplate(&body, "layout", h.config); err != nil {
		log.Printf("render landing: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodGet {
		_, _ = body.WriteTo(w)
	}
}

func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if r.Method == http.MethodGet {
		_, _ = w.Write([]byte("ok\n"))
	}
}
