package handlers

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"image"
	_ "image/png"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"
)

type Config struct {
	DemoURL               string
	ContactURL            string
	CompanyURL            string
	HeroScreenshotURL     string
	FeaturesScreenshotURL string
	BasePath              string
	SiteURL               string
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
	if _, err := NormalizeBasePath(c.BasePath); err != nil {
		return err
	}
	if c.SiteURL != "" {
		u, err := url.Parse(c.SiteURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil ||
			(u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || strings.TrimSpace(c.SiteURL) != c.SiteURL {
			return fmt.Errorf("invalid SITE_URL: expected an origin such as https://example.com")
		}
	}
	return nil
}

const (
	pageTitle       = "Turnero | Software de gestión de turnos para consultorios médicos"
	pageDescription = "Organizá los turnos, pacientes y consultas de tu consultorio con Turnero. Una plataforma de gestión médica diseñada para simplificar el trabajo diario de profesionales y consultorios."
	defaultOGImage  = "/static/images/turnero-panel-general.png"
)

// canonicalURL is the public, absolute address of the landing, including BASE_PATH.
func canonicalURL(config Config) string {
	return strings.TrimRight(config.SiteURL, "/") + config.BasePath + "/"
}

func absoluteURL(config Config, p string) string {
	if strings.HasPrefix(p, "/") {
		return strings.TrimRight(config.SiteURL, "/") + joinBase(config.BasePath, p)
	}
	return p
}

func imageSize(files fs.FS, p string) (int, int) {
	if !strings.HasPrefix(p, "/static/") || strings.Contains(p, "..") {
		return 0, 0
	}
	f, err := files.Open(strings.TrimPrefix(p, "/"))
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func jsonLD(config Config) (template.JS, error) {
	org := map[string]any{"@type": "Organization", "@id": canonicalURL(config) + "#organization", "name": "Rincon Software"}
	if config.CompanyURL != "" {
		org["url"] = config.CompanyURL
	}
	app := map[string]any{
		"@type":               "SoftwareApplication",
		"@id":                 canonicalURL(config) + "#software",
		"name":                "Turnero",
		"url":                 canonicalURL(config),
		"description":         pageDescription,
		"applicationCategory": "BusinessApplication",
		"inLanguage":          "es-AR",
		"publisher":           map[string]any{"@id": canonicalURL(config) + "#organization"},
	}
	b, err := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": []any{app, org}})
	return template.JS(b), err
}

type urlSet struct {
	XMLName xml.Name `xml:"urlset"`
	Xmlns   string   `xml:"xmlns,attr"`
	URLs    []string `xml:"url>loc"`
}

// Sitemap publishes only the canonical landing URL.
func (h *Handler) Sitemap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := xml.MarshalIndent(urlSet{Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9", URLs: []string{canonicalURL(h.config)}}, "", "  ")
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	if r.Method == http.MethodGet {
		_, _ = w.Write([]byte(xml.Header))
		_, _ = w.Write(body)
		_, _ = w.Write([]byte("\n"))
	}
}

// NormalizeBasePath returns "" for the root or a cleaned "/prefix" otherwise.
func NormalizeBasePath(value string) (string, error) {
	if value == "" || value == "/" {
		return "", nil
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == '?' || r == '#' || r == '\\' || r == '%' || r == ' ' {
			return "", fmt.Errorf("invalid BASE_PATH: unsupported character %q", r)
		}
	}
	for _, seg := range strings.Split(value, "/") {
		if seg == ".." || seg == "." {
			return "", fmt.Errorf("invalid BASE_PATH: path traversal is not allowed")
		}
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	cleaned := path.Clean(value)
	if cleaned == "/" {
		return "", nil
	}
	return cleaned, nil
}

// joinBase prefixes an absolute application path with the base path.
func joinBase(base, p string) string {
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return base + p
}

type Handler struct {
	templates *template.Template
	config    Config
}

func New(files fs.FS, config Config) (*Handler, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	base, err := NormalizeBasePath(config.BasePath)
	if err != nil {
		return nil, err
	}
	config.BasePath = base
	if config.SiteURL == "" {
		config.SiteURL = "https://rinconsoftware.cloud"
	}
	ld, err := jsonLD(config)
	if err != nil {
		return nil, err
	}
	funcs := template.FuncMap{
		// url builds an internal link; "/" becomes the base path root with a trailing slash.
		"url": func(p string) string {
			if p == "/" {
				return base + "/"
			}
			return joinBase(base, p)
		},
		"static":    func(p string) string { return joinBase(base, "/static/"+strings.TrimPrefix(p, "/")) },
		"canonical": func() string { return canonicalURL(config) },
		"title":     func() string { return pageTitle },
		"summary":   func() string { return pageDescription },
		"jsonld":    func() template.JS { return ld },
		// ogImage prefers the configured capture and falls back to the bundled one.
		"ogImage": func() string {
			if config.HeroScreenshotURL != "" {
				return absoluteURL(config, config.HeroScreenshotURL)
			}
			return absoluteURL(config, defaultOGImage)
		},
		"ogImageSize": func() [2]int {
			w, h := imageSize(files, defaultOGImage)
			if config.HeroScreenshotURL != "" {
				w, h = imageSize(files, config.HeroScreenshotURL)
			}
			return [2]int{w, h}
		},
		"imgSize": func(p string) template.HTMLAttr {
			if w, h := imageSize(files, p); w > 0 {
				return template.HTMLAttr(fmt.Sprintf(`width="%d" height="%d"`, w, h))
			}
			return ""
		},
		// asset leaves external URLs untouched and prefixes local absolute paths.
		"asset": func(p string) string {
			if strings.HasPrefix(p, "/") {
				return joinBase(base, p)
			}
			return p
		},
	}
	t, err := template.New("").Funcs(funcs).ParseFS(files, "web/templates/layouts/*.html", "web/templates/pages/*.html", "web/templates/partials/*.html")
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
