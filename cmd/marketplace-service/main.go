package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/analyticssvc"
	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/expsvc"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/marketplacerepo"
	"github.com/localpulse/service/internal/marketplacesvc"
	"github.com/localpulse/service/internal/repo"
)

var (
	marketplaceEditorPrefixes = []string{"/editor/marketplace", "/editor/reports",
		"/editor/analytics", "/editor/experiments"}

	// marketplaceAliases are the short public addresses the frontend calls.
	marketplaceAliases = map[string]string{
		"/ads":       "/marketplace/ads",
		"/favorites": "/marketplace/favorites",
		"/messages":  "/marketplace/messages",
	}
)

func main() {
	cfg, err := config.Load("marketplace-service")
	if err != nil {
		log.Fatalf("marketplace-service: %v", err)
	}

	pool, err := app.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("marketplace-service: %v", err)
	}
	defer pool.Close()

	analytics := analyticssvc.NewHandlers(repo.NewVitals(pool.Pool), repo.NewJsErrors(pool.Pool))
	experiments := expsvc.NewHandlers(repo.NewExperiments(pool.Pool))
	ads := marketplacerepo.New(pool.Pool)
	handlers := marketplacesvc.NewHandlers(ads, repo.NewNotifier(pool.Pool), repo.NewWorkflow(pool.Pool),
		repo.NewCommunity(pool.Pool), repo.NewSavedSearches(pool.Pool))

	user := httpx.NewMux()
	user.HandleFunc(http.MethodGet, "/marketplace/ads/mine", handlers.MyAds)
	user.HandleFunc(http.MethodPost, "/marketplace/ads", handlers.CreateAd)
	user.HandleFunc(http.MethodPut, "/marketplace/ads/:id", handlers.UpdateAd)
	user.HandleFunc(http.MethodDelete, "/marketplace/ads/:id", handlers.DeleteAd)
	user.HandleFunc(http.MethodPatch, "/marketplace/ads/:id/status", handlers.SetStatus)
	user.HandleFunc(http.MethodPost, "/marketplace/ads/:id/reserve", handlers.Reserve)
	user.HandleFunc(http.MethodPost, "/marketplace/ads/:id/promote", handlers.Promote)
	user.HandleFunc(http.MethodPost, "/marketplace/ads/:id/favorite", handlers.ToggleFavorite)
	user.HandleFunc(http.MethodPost, "/marketplace/ads/:id/reactions", handlers.React)
	user.HandleFunc(http.MethodPost, "/marketplace/ads/:id/comments", handlers.AddComment)
	user.HandleFunc(http.MethodGet, "/marketplace/saved-searches", handlers.SavedSearches)
	user.HandleFunc(http.MethodPost, "/marketplace/saved-searches", handlers.CreateSavedSearch)
	user.HandleFunc(http.MethodPatch, "/marketplace/saved-searches/:id", handlers.UpdateSavedSearch)
	user.HandleFunc(http.MethodDelete, "/marketplace/saved-searches/:id", handlers.DeleteSavedSearch)
	user.HandleFunc(http.MethodGet, "/marketplace/saved-searches/:id/matches", handlers.SavedSearchMatches)
	user.HandleFunc(http.MethodGet, "/marketplace/favorites", handlers.Favorites)
	user.HandleFunc(http.MethodGet, "/marketplace/messages/conversations", handlers.Conversations)
	user.HandleFunc(http.MethodGet, "/marketplace/messages/:userId", handlers.MessagesWith)
	user.HandleFunc(http.MethodPost, "/marketplace/messages", handlers.SendMessage)
	user.HandleFunc(http.MethodPost, "/marketplace/reviews", handlers.CreateReview)
	user.HandleFunc(http.MethodPost, "/marketplace/reports", handlers.CreateReport)
	user.HandleFunc(http.MethodPost, "/marketplace/ads/:id/reports", handlers.CreateReport)
	user.HandleFunc(http.MethodPost, "/marketplace/follows/:userId", handlers.Follow)
	user.HandleFunc(http.MethodDelete, "/marketplace/follows/:userId", handlers.Unfollow)

	internal := httpx.NewMux()
	internal.HandleFunc(http.MethodPost, "/saved-searches/notify", handlers.NotifySavedSearches)

	editor := httpx.NewMux()
	editor.HandleFunc(http.MethodGet, "/marketplace/ads", handlers.Ads)
	editor.HandleFunc(http.MethodGet, "/marketplace/categories", handlers.Categories)
	editor.HandleFunc(http.MethodPost, "/marketplace/categories", handlers.CreateCategory)
	editor.HandleFunc(http.MethodGet, "/reports", handlers.Reports)
	editor.HandleFunc(http.MethodPatch, "/reports/:id", handlers.UpdateReport)
	editor.HandleFunc(http.MethodGet, "/analytics/vitals", analytics.Summary)
	editor.HandleFunc(http.MethodGet, "/analytics/errors", analytics.ErrorRate)
	editor.HandleFunc(http.MethodGet, "/experiments/:key/results", experiments.Results)

	mux := httpx.NewMux()
	editorHandler := authsvc.RequireTrustedEditor(httpx.NewPrefix("/editor", editor))
	for _, prefix := range marketplaceEditorPrefixes {
		mux.Handle(httpx.MethodAny, prefix, editorHandler)
		mux.Handle(httpx.MethodAny, prefix+"/*", editorHandler)
	}
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))
	mux.Handle(httpx.MethodAny, "/internal/*", internal)

	mux.HandleFunc(http.MethodGet, "/marketplace/categories", handlers.Categories)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads", handlers.PublicAds)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads/autocomplete", handlers.Autocomplete)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads/:id", handlers.Ad)
	mux.HandleFunc(http.MethodPost, "/marketplace/ads/:id/views", handlers.IncrementViews)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads/:id/comments", handlers.Comments)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads/facets", handlers.Facets)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads/map", handlers.MapPoints)
	mux.HandleFunc(http.MethodGet, "/marketplace/ads/:id/community", handlers.Community)
	mux.HandleFunc(http.MethodGet, "/marketplace/reviews/seller/:id", handlers.SellerReviews)

	userHandler := authsvc.RequireTrustedAuth(user)
	mux.Handle(httpx.MethodAny, "/marketplace/ads/mine", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/ads/*", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/favorites", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/messages", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/messages/*", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/reviews", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/reports", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/follows/*", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/saved-searches", userHandler)
	mux.Handle(httpx.MethodAny, "/marketplace/saved-searches/*", userHandler)

	// The gateway rewrites /ads to /marketplace/ads and /messages to
	// /marketplace/messages; the browser proxy calls /api/ads, so the same
	// addresses are accepted here as well.
	mountAliases(mux, "", mux)
	mountAliases(mux, httpx.APIPrefix, mux)

	ctx, stopNotifier := context.WithCancel(context.Background())
	defer stopNotifier()
	marketplacesvc.StartSavedSearchNotifier(ctx, marketplacesvc.NewSavedSearchesNotifier(handlers))

	sessions := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)
	trusted := authsvc.TrustedPrincipal(sessions)(mux)

	if err := app.Run(cfg, app.Wrap(trusted, cfg)); err != nil {
		log.Fatalf("marketplace-service: %v", err)
	}
}

// mountAliases maps every public alias of the marketplace under prefix:
// /ads, /favorites and /messages are the addresses the frontend uses.
func mountAliases(mux *httpx.Mux, prefix string, next http.Handler) {
	for alias, target := range marketplaceAliases {
		handler := newAliasHandler(alias, target, next)
		for _, pattern := range []string{prefix + alias, prefix + alias + "/*"} {
			mux.Handle(httpx.MethodAny, pattern, handler)
		}
	}
}

func newAliasHandler(alias, target string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rewritten := *r
		rewritten.URL.Path = target + strings.TrimPrefix(r.URL.Path, alias)
		next.ServeHTTP(w, &rewritten)
	})
}
