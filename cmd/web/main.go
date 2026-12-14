package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	assets "github.com/pabloeferreyra/TurneroLandingRS"
	"github.com/pabloeferreyra/TurneroLandingRS/internal/web/handlers"
	"github.com/pabloeferreyra/TurneroLandingRS/internal/web/routes"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	companyURL := os.Getenv("RINCON_SOFTWARE_URL")
	if companyURL == "" {
		companyURL = "https://rinconsoftware.cloud"
	}
	handler, err := routes.New(assets.Files, handlers.Config{
		DemoURL:               os.Getenv("TURNERO_DEMO_URL"),
		ContactURL:            os.Getenv("TURNERO_CONTACT_URL"),
		CompanyURL:            companyURL,
		HeroScreenshotURL:     os.Getenv("TURNERO_HERO_SCREENSHOT_URL"),
		FeaturesScreenshotURL: os.Getenv("TURNERO_FEATURES_SCREENSHOT_URL"),
		BasePath:              os.Getenv("BASE_PATH"),
		SiteURL:               os.Getenv("SITE_URL"),
	})
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()
	log.Printf("listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
