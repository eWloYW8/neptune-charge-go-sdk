package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

//go:embed all:web/dist
var webFS embed.FS

// serverConfig holds the deployment settings for the companion server.
type serverConfig struct {
	BaseURL         string
	SecureURL       string
	UploadURL       string
	TextAdsURL      string
	AreaID          int64
	SessionTTL      time.Duration
	UpstreamTimeout time.Duration
	Addr            string
	ReservationFile string
}

func loadConfig() serverConfig {
	cfg := serverConfig{
		BaseURL:         envOr("NEPTUNE_BASE_URL", neptune.DefaultBaseURL),
		SecureURL:       envOr("NEPTUNE_SECURE_URL", neptune.DefaultSecureURL),
		UploadURL:       envOr("NEPTUNE_UPLOAD_URL", neptune.DefaultUploadURL),
		TextAdsURL:      envOr("NEPTUNE_TEXTADS_URL", neptune.DefaultTextAdsURL),
		AreaID:          6,
		SessionTTL:      72 * time.Hour,
		UpstreamTimeout: 30 * time.Second,
		Addr:            envOr("NEPTUNE_ADDR", ":8080"),
		ReservationFile: envOr("NEPTUNE_RESERVATIONS", "neptune-reservations.json"),
	}
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "listen address")
	flag.StringVar(&cfg.BaseURL, "base-url", cfg.BaseURL, "HTTP API root")
	flag.StringVar(&cfg.SecureURL, "secure-url", cfg.SecureURL, "HTTPS API root")
	flag.StringVar(&cfg.UploadURL, "upload-url", cfg.UploadURL, "image upload endpoint")
	flag.Int64Var(&cfg.AreaID, "default-area-id", cfg.AreaID, "default areaId for login")
	flag.StringVar(&cfg.ReservationFile, "reservations", cfg.ReservationFile, "reservation persistence file")
	flag.Parse()
	return cfg
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	cfg := loadConfig()

	a := &app{
		store:   newSessionStore(cfg.SessionTTL),
		resv:    newReservationStore(cfg.ReservationFile),
		cfg:     cfg,
		timeout: int(cfg.UpstreamTimeout / time.Second),
	}
	a.startSweeper()
	go a.runReservationWorker()

	mux := http.NewServeMux()
	a.routes(mux)

	dist, err := fs.Sub(webFS, "web/dist")
	if err != nil {
		log.Fatalf("embedded assets: %v", err)
	}
	mux.Handle("GET /", spaHandler(dist))

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      logRequest(mux),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	log.Printf("neptune-charge listening on %s", cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
