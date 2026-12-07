package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	neptune "github.com/eWloYW8/neptune-charge-go-sdk"
)

// version is injected at build time with -ldflags "-X main.version=...".
var version = "dev"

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
		AreaID:          envInt("NEPTUNE_DEFAULT_AREA_ID", 6),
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

// envInt reads an integer environment variable, falling back to def.
func envInt(key string, def int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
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

	// Shut down cleanly on SIGTERM so container stops are graceful.
	go func() {
		stop := make(chan os.Signal, 1)
		signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
		<-stop
		log.Printf("neptune-charge shutting down")
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("shutdown: %v", err)
		}
	}()

	log.Printf("neptune-charge %s listening on %s", version, cfg.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
