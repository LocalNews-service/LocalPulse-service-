package app

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/db"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/seed"
)

const (
	shutdownTimeout = 10 * time.Second
	bootstrapTimout = 30 * time.Second
)

func Run(cfg config.Config, handler http.Handler) error {
	server := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("%s: nasłuchuje na %s", cfg.ServiceName, cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("%s: %v", cfg.ServiceName, err)
			stop <- syscall.SIGTERM
		}
	}()

	<-stop
	shutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return server.Shutdown(shutdown)
}

func Bootstrap(cfg config.Config) (*db.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), bootstrapTimout)
	defer cancel()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if dir := os.Getenv("MIGRATIONS_DIR"); dir != "" {
		if err := pool.Migrate(ctx, dir); err != nil {
			pool.Close()
			return nil, err
		}
	}
	if cfg.Seed {
		if err := seed.Run(ctx, pool.Pool); err != nil {
			pool.Close()
			return nil, err
		}
	}
	return pool, nil
}

type HealthResponse struct {
	Status   string `json:"status"`
	Service  string `json:"service"`
	OK       bool   `json:"ok"`
	Database bool   `json:"database"`
}

func Health(pool *db.Pool, serviceName string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		healthy := pool.Healthy(r.Context())
		status := http.StatusOK
		label := "ok"
		if !healthy {
			status = http.StatusServiceUnavailable
			label = "degraded"
		}
		httpx.WriteJSON(w, status, HealthResponse{
			Status:   label,
			Service:  serviceName,
			OK:       healthy,
			Database: healthy,
		})
		return nil
	}
}

func Wrap(handler http.Handler, cfg config.Config) http.Handler {
	return httpx.Chain(handler, httpx.Recover, httpx.Logger, httpx.CORS(cfg.AllowedOrigins))
}
