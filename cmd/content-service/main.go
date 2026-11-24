package main

import (
	"log"
	"net/http"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/chatbotsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/contentsvc"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

var contentEditorPrefixes = []string{"/editor/portal", "/editor/site-pages"}

func main() {
	cfg, err := config.Load("content-service")
	if err != nil {
		log.Fatalf("content-service: %v", err)
	}

	pool, err := app.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("content-service: %v", err)
	}
	defer pool.Close()

	handlers := contentsvc.NewHandlers(repo.NewContent(pool.Pool), repo.NewPortal(pool.Pool))
	chatbot := chatbotsvc.NewHandlers(repo.NewSubmissions(pool.Pool))

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/categories", handlers.Categories)
	mux.HandleFunc(http.MethodGet, "/localities", handlers.Localities)
	mux.HandleFunc(http.MethodGet, "/localities/:slug", handlers.Locality)
	mux.HandleFunc(http.MethodGet, "/posts", handlers.Posts)
	mux.HandleFunc(http.MethodGet, "/posts/:slug", handlers.Post)
	mux.HandleFunc(http.MethodGet, "/incidents", handlers.Posts)
	mux.HandleFunc(http.MethodGet, "/incidents/trending", handlers.Trending)
	mux.HandleFunc(http.MethodGet, "/incidents/search", handlers.Search)
	mux.HandleFunc(http.MethodGet, "/portal/blocks", handlers.PortalBlocks)
	mux.HandleFunc(http.MethodGet, "/portal/notification-config", handlers.NotificationConfig)
	mux.HandleFunc(http.MethodGet, "/pages/:slug", handlers.SitePage)
	mux.HandleFunc(http.MethodPost, "/chatbot", chatbot.Chat)

	editor := httpx.NewMux()
	editor.HandleFunc(http.MethodGet, "/portal/blocks", handlers.EditorPortalBlocks)
	editor.HandleFunc(http.MethodPost, "/portal/blocks", handlers.CreateBlock)
	editor.HandleFunc(http.MethodPatch, "/portal/blocks/:id", handlers.UpdateBlock)
	editor.HandleFunc(http.MethodDelete, "/portal/blocks/:id", handlers.DeleteBlock)
	editor.HandleFunc(http.MethodGet, "/portal/notification-config", handlers.EditorNotificationConfig)
	editor.HandleFunc(http.MethodPatch, "/portal/notification-config", handlers.UpdateNotificationConfig)
	editor.HandleFunc(http.MethodGet, "/site-pages", handlers.EditorSitePages)
	editor.HandleFunc(http.MethodGet, "/site-pages/:slug", handlers.EditorSitePage)
	editor.HandleFunc(http.MethodPut, "/site-pages/:slug", handlers.UpsertSitePage)

	editorHandler := authsvc.RequireTrustedEditor(httpx.NewPrefix("/editor", editor))
	for _, prefix := range contentEditorPrefixes {
		mux.Handle(httpx.MethodAny, prefix, editorHandler)
		mux.Handle(httpx.MethodAny, prefix+"/*", editorHandler)
	}
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))

	sessions := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)
	trusted := authsvc.TrustedPrincipal(sessions)(mux)

	if err := app.Run(cfg, app.Wrap(trusted, cfg)); err != nil {
		log.Fatalf("content-service: %v", err)
	}
}
