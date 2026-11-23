// Package app udostępnia wspólną obsługę cyklu życia usług HTTP.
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
)

// Run uruchamia usługę HTTP z graceful shutdown.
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
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdown)
}

// Bootstrap otwiera bazę, wykonuje migracje i zwraca pulę.
func Bootstrap(cfg config.Config) (*db.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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
	return pool, nil
}

// Health zwraca handler kontroli stanu usługi.
func Health(pool *db.Pool, serviceName string) httpx.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if !pool.Healthy(r.Context()) {
			return httpx.NewError(http.StatusServiceUnavailable, "DB_UNAVAILABLE", "Baza danych jest niedostępna")
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": serviceName})
		return nil
	}
}

// Wrap opakowuje router w łańcuch middleware.
func Wrap(handler http.Handler, cfg config.Config) http.Handler {
	return httpx.Chain(handler, httpx.Recover, httpx.Logger, httpx.CORS(cfg.AllowedOrigins))
}
