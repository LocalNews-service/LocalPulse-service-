// Usługa uwierzytelniania: rejestracja, logowanie, sesje i profile użytkowników.
package main

import (
	"log"
	"net/http"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

func main() {
	cfg, err := config.Load("auth-service")
	if err != nil {
		log.Fatalf("auth-service: %v", err)
	}

	pool, err := app.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("auth-service: %v", err)
	}
	defer pool.Close()

	service := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)
	handlers := authsvc.NewHandlers(service, authsvc.NewRecaptcha(cfg.RecaptchaKey, cfg.RecaptchaScore))
	middleware := authsvc.NewMiddleware(service)

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodPost, "/auth/register", handlers.Register)
	mux.HandleFunc(http.MethodPost, "/auth/login", handlers.Login)
	mux.HandleFunc(http.MethodPost, "/auth/logout", handlers.Logout)
	mux.HandleFunc(http.MethodGet, "/auth/me", handlers.Me)
	mux.HandleFunc(http.MethodGet, "/auth/session", handlers.Session)
	mux.Handle(http.MethodGet, "/internal/session", middleware.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = handlers.Session(w, r)
	})))
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))

	if err := app.Run(cfg, app.Wrap(mux, cfg)); err != nil {
		log.Fatalf("auth-service: %v", err)
	}
}
