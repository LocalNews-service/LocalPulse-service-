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
	cookies := authsvc.NewCookiePolicy(cfg.CookieSecure, cfg.SessionTTL)
	handlers := authsvc.NewHandlers(service, authsvc.NewRecaptcha(cfg.RecaptchaKey, cfg.RecaptchaScore), cookies, cfg.EditorSignupKey)
	middleware := authsvc.NewMiddleware(service)

	mux := httpx.NewMux()
	registerAuthRoutes(mux, handlers, middleware)
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))

	if err := app.Run(cfg, app.Wrap(mux, cfg)); err != nil {
		log.Fatalf("auth-service: %v", err)
	}
}

// registerAuthRoutes mounts the session endpoints twice: once under /auth and
// once under /api/auth, so the browser can call them through the frontend proxy
// without a second rewrite.
func registerAuthRoutes(mux *httpx.Mux, handlers *authsvc.Handlers, middleware *authsvc.Middleware) {
	for _, prefix := range []string{"/auth", httpx.APIPrefix + "/auth"} {
		mux.HandleFunc(http.MethodPost, prefix+"/register", handlers.Register)
		mux.HandleFunc(http.MethodPost, prefix+"/login", handlers.Login)
		mux.Handle(http.MethodPost, prefix+"/logout", middleware.OptionalAuth(httpx.Handle(handlers.Logout)))
		mux.Handle(http.MethodGet, prefix+"/me", middleware.RequireAuth(httpx.Handle(handlers.Me)))
		mux.Handle(http.MethodGet, prefix+"/session", middleware.RequireAuth(httpx.Handle(handlers.Session)))
	}
	mux.Handle(http.MethodGet, "/internal/session", middleware.RequireAuth(httpx.Handle(handlers.Session)))
}
