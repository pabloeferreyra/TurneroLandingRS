package routes

import (
	"io/fs"
	"net/http"

	"github.com/pabloeferreyra/TurneroLandingRS/internal/web/handlers"
)

func New(files fs.FS, config handlers.Config) (http.Handler, error) {
	home, err := handlers.New(files, config)
	if err != nil {
		return nil, err
	}
	static, err := fs.Sub(files, "static")
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("/health", handlers.Health)
	mux.HandleFunc("/sitemap.xml", home.Sitemap)
	mux.HandleFunc("/", home.Home)
	return mux, nil
}
