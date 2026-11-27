package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/aggregator"
	"github.com/localpulse/service/internal/aggregatorsvc"
	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/chatbotsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/analyticssvc"
	"github.com/localpulse/service/internal/consentsvc"
	"github.com/localpulse/service/internal/contentsvc"
	"github.com/localpulse/service/internal/directorysvc"
	"github.com/localpulse/service/internal/expsvc"
	"github.com/localpulse/service/internal/feedsvc"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/mediasvc"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/newsletter"
	"github.com/localpulse/service/internal/newslettersvc"
	"github.com/localpulse/service/internal/personalizationsvc"
	"github.com/localpulse/service/internal/push"
	"github.com/localpulse/service/internal/pushsvc"
	"github.com/localpulse/service/internal/repo"
	"github.com/localpulse/service/internal/searchsvc"
)

var contentEditorPrefixes = []string{"/editor/portal", "/editor/site-pages", "/editor/authors", "/editor/posts",
	"/editor/newsletter", "/editor/push", "/editor/aggregator"}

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

	handlers := contentsvc.NewHandlers(repo.NewContent(pool.Pool), repo.NewPortal(pool.Pool),
		repo.NewAuthor(pool.Pool), repo.NewTags(pool.Pool), repo.NewCommunity(pool.Pool))
	chatbot := chatbotsvc.NewHandlers(repo.NewSubmissions(pool.Pool))
	feeds := feedsvc.NewHandlers(repo.NewFeed(pool.Pool), repo.NewSeries(pool.Pool), cfg)
	directory := directorysvc.NewHandlers(repo.NewDirectory(pool.Pool))
	consents := consentsvc.NewHandlers(repo.NewConsents(pool.Pool))
	mailer := newsletter.New(cfg)
	newsletters := newslettersvc.NewHandlers(repo.NewNewsletter(pool.Pool), mailer, cfg, cfg.NewsletterRatePerHour)
	search := searchsvc.NewHandlers(repo.NewSearch(pool.Pool))
	media := mediasvc.NewHandlers(repo.NewSeries(pool.Pool), repo.NewSubscriptions(pool.Pool))
	personalization := personalizationsvc.NewHandlers(repo.NewPreferences(pool.Pool))
	pushSender := push.New(cfg)
	pushes := pushsvc.NewHandlers(repo.NewPush(pool.Pool), pushSender)
	analytics := analyticssvc.NewHandlers(repo.NewVitals(pool.Pool), repo.NewJsErrors(pool.Pool))
	experiments := expsvc.NewHandlers(repo.NewExperiments(pool.Pool))

	aggregatorStore := repo.NewAggregator(pool.Pool)
	aggregatorSettings := aggregator.Settings{
		Enabled:           cfg.AggregatorEnabled,
		AutoPublish:       cfg.AggregatorAutoPublish,
		AutoPublishTrust:  trustList(cfg.AggregatorAutoTrust),
		AuthorID:          cfg.AggregatorAuthorID,
		DefaultCategoryID: cfg.AggregatorDefaultCategory,
		DefaultLocality:   cfg.AggregatorDefaultLocality,
	}
	aggregatorService := aggregator.NewService(aggregatorStore, repo.NewPosts(pool.Pool), repo.NewContent(pool.Pool), aggregatorSettings)
	aggregatorHandlers := aggregatorsvc.NewHandlers(aggregatorStore, aggregatorService)

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/categories", handlers.Categories)
	mux.HandleFunc(http.MethodGet, "/localities", handlers.Localities)
	mux.HandleFunc(http.MethodGet, "/localities/:slug", handlers.Locality)
	mux.HandleFunc(http.MethodGet, "/posts", handlers.Posts)
	mux.HandleFunc(http.MethodGet, "/posts/map", handlers.MapPosts)
	mux.HandleFunc(http.MethodGet, "/posts/:slug", handlers.Post)
	mux.HandleFunc(http.MethodGet, "/posts/:slug/related", handlers.Related)
	mux.HandleFunc(http.MethodGet, "/posts/:slug/community", handlers.PostCommunity)
	mux.HandleFunc(http.MethodPost, "/posts/:slug/comments", handlers.AddPostComment)
	mux.HandleFunc(http.MethodPost, "/posts/:slug/reactions", handlers.ReactToPost)
	mux.HandleFunc(http.MethodGet, "/posts/:slug/author", handlers.AuthorOfPost)
	mux.HandleFunc(http.MethodGet, "/authors/:slug", handlers.Author)
	mux.HandleFunc(http.MethodGet, "/tags", handlers.Tags)
	mux.HandleFunc(http.MethodGet, "/tags/:slug", handlers.Tag)
	mux.HandleFunc(http.MethodGet, "/rss/artykuly.xml", feeds.ArticlesRSS)
	mux.HandleFunc(http.MethodGet, "/atom/artykuly.xml", feeds.ArticlesAtom)
	mux.HandleFunc(http.MethodGet, "/rss/ogloszenia.xml", feeds.OffersRSS)
	mux.HandleFunc(http.MethodGet, "/sitemap.xml", feeds.Sitemap)
	mux.HandleFunc(http.MethodGet, "/robots.txt", feeds.Robots)
	mux.HandleFunc(http.MethodGet, "/businesses", directory.Businesses)
	mux.HandleFunc(http.MethodGet, "/businesses/categories", directory.Categories)
	mux.HandleFunc(http.MethodGet, "/businesses/map", directory.Map)
	mux.HandleFunc(http.MethodPost, "/businesses/:slug/reviews", directory.Review)
	mux.HandleFunc(http.MethodGet, "/businesses/:slug", directory.Business)
	mux.HandleFunc(http.MethodPost, "/consent", consents.Save)
	mux.HandleFunc(http.MethodGet, "/consent/history", consents.History)
	mux.HandleFunc(http.MethodGet, "/series", media.Series)
	mux.HandleFunc(http.MethodGet, "/series/:slug/feed.xml", feeds.SeriesRSS)
	mux.HandleFunc(http.MethodPost, "/series/:slug/subscribe", media.Subscribe)
	mux.HandleFunc(http.MethodDelete, "/series/:slug/subscribe", media.Unsubscribe)
	mux.HandleFunc(http.MethodGet, "/series/:slug", media.SeriesDetail)
	mux.HandleFunc(http.MethodPost, "/personalization/track", personalization.Track)
	mux.HandleFunc(http.MethodGet, "/personalization/feed", personalization.Feed)
	mux.HandleFunc(http.MethodDelete, "/personalization", personalization.Reset)
	mux.HandleFunc(http.MethodPost, "/push/subscribe", pushes.Subscribe)
	mux.HandleFunc(http.MethodPost, "/push/unsubscribe", pushes.Unsubscribe)
	mux.HandleFunc(http.MethodPost, "/analytics/vitals", analytics.Collect)
	mux.HandleFunc(http.MethodPost, "/analytics/session", analytics.StartSession)
	mux.HandleFunc(http.MethodPost, "/analytics/errors", analytics.CollectError)
	mux.HandleFunc(http.MethodPost, "/experiments/track", experiments.Track)
	mux.HandleFunc(http.MethodGet, "/experiments/:key", experiments.Assign)
	mux.HandleFunc(http.MethodPost, "/newsletter/subscribe", newsletters.Subscribe)
	mux.HandleFunc(http.MethodGet, "/newsletter/confirm", newsletters.Confirm)
	mux.HandleFunc(http.MethodGet, "/newsletter/unsubscribe", newsletters.Unsubscribe)
	mux.HandleFunc(http.MethodGet, "/newsletter/status", newsletters.Status)
	mux.HandleFunc(http.MethodGet, "/incidents", handlers.Posts)
	mux.HandleFunc(http.MethodGet, "/incidents/trending", handlers.Trending)
	mux.HandleFunc(http.MethodGet, "/incidents/search", handlers.Search)
	mux.HandleFunc(http.MethodGet, "/portal/blocks", handlers.PortalBlocks)
	mux.HandleFunc(http.MethodGet, "/portal/notification-config", handlers.NotificationConfig)
	mux.HandleFunc(http.MethodGet, "/pages/:slug", handlers.SitePage)
	mux.HandleFunc(http.MethodPost, "/chatbot", chatbot.Chat)
	mux.HandleFunc(http.MethodGet, "/search", search.Search)
	mux.HandleFunc(http.MethodGet, "/search/suggest", search.Suggest)

	// The browser proxy calls every address under /api; the read-only content
	// routes are mounted there as well.
	mountAPIAliases(mux)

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
	editor.HandleFunc(http.MethodPut, "/authors/me", handlers.UpsertAuthorProfile)
	editor.HandleFunc(http.MethodPut, "/posts/:slug/tags", handlers.AttachTags)

	editor.HandleFunc(http.MethodPost, "/series/:slug/notify", func(w http.ResponseWriter, r *http.Request) error {
		return media.NotifyReaders(w, r, mailer)
	})
	editor.HandleFunc(http.MethodPost, "/push/nearby", pushes.NotifyNearby)
	editor.HandleFunc(http.MethodGet, "/analytics/vitals", analytics.Summary)
	editor.HandleFunc(http.MethodGet, "/analytics/errors", analytics.ErrorRate)
	editor.HandleFunc(http.MethodGet, "/experiments/:key/results", experiments.Results)

	editor.HandleFunc(http.MethodGet, "/aggregator/sources", aggregatorHandlers.Sources)
	editor.HandleFunc(http.MethodPost, "/aggregator/sources", aggregatorHandlers.SaveSource)
	editor.HandleFunc(http.MethodDelete, "/aggregator/sources/:id", aggregatorHandlers.DeleteSource)
	editor.HandleFunc(http.MethodPost, "/aggregator/sources/:id/test", aggregatorHandlers.TestSource)
	editor.HandleFunc(http.MethodGet, "/aggregator/items", aggregatorHandlers.Items)
	editor.HandleFunc(http.MethodGet, "/aggregator/items/:id", aggregatorHandlers.Item)
	editor.HandleFunc(http.MethodPost, "/aggregator/items/:id/review", aggregatorHandlers.Review)
	editor.HandleFunc(http.MethodPost, "/aggregator/items/:id/publish", aggregatorHandlers.Publish)
	editor.HandleFunc(http.MethodPost, "/aggregator/cycle", aggregatorHandlers.Cycle)
	editor.HandleFunc(http.MethodGet, "/aggregator/check", aggregatorHandlers.CheckDraft)
	editor.HandleFunc(http.MethodPost, "/aggregator/desk", aggregatorHandlers.RecordDesk)
	editor.HandleFunc(http.MethodDelete, "/aggregator/desk", aggregatorHandlers.ForgetDesk)
	editor.HandleFunc(http.MethodGet, "/aggregator/report", aggregatorHandlers.Report)

	editor.HandleFunc(http.MethodGet, "/newsletter", newsletters.List)
	editor.HandleFunc(http.MethodDelete, "/newsletter/:id", newsletters.Remove)

	editorHandler := authsvc.RequireTrustedEditor(httpx.NewPrefix("/editor", editor))
	for _, prefix := range contentEditorPrefixes {
		mux.Handle(httpx.MethodAny, prefix, editorHandler)
		mux.Handle(httpx.MethodAny, prefix+"/*", editorHandler)
	}
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))

	sessions := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)
	trusted := authsvc.TrustedPrincipal(sessions)(mux)

	if cfg.AggregatorEnabled {
		if err := aggregatorService.EnsureSources(context.Background()); err != nil {
			log.Printf("content-service: nie przygotowano źródeł agregatora: %v", err)
		}
		aggregatorService.Start(context.Background())
	}

	if err := app.Run(cfg, app.Wrap(trusted, cfg)); err != nil {
		log.Fatalf("content-service: %v", err)
	}
}

// trustList turns the configured trust levels into the model's own values.
func trustList(values []string) []model.SourceTrust {
	trusts := make([]model.SourceTrust, 0, len(values))
	for _, value := range values {
		trimmed := strings.ToUpper(strings.TrimSpace(value))
		if trimmed == "" {
			continue
		}
		trusts = append(trusts, model.SourceTrust(trimmed))
	}
	return trusts
}

// publicAliases are the content addresses the frontend calls without a session.
var publicAliases = []string{"/categories", "/localities", "/posts", "/incidents", "/portal", "/pages",
	"/chatbot", "/search", "/authors", "/tags", "/businesses", "/consent", "/newsletter",
	"/series", "/personalization", "/push", "/analytics", "/experiments"}

// mountAPIAliases mounts the public content addresses under /api, where the
// browser proxy sends them. The session header still reaches the handlers, so
// /portal and /pages answer differently for a redaktor.
func mountAPIAliases(mux *httpx.Mux) {
	for _, alias := range publicAliases {
		handler := apiAlias(alias, mux)
		for _, pattern := range []string{httpx.APIPrefix + alias, httpx.APIPrefix + alias + "/*"} {
			mux.Handle(httpx.MethodAny, pattern, handler)
		}
	}
}

func apiAlias(alias string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rewritten := *r
		rewritten.URL.Path = alias + strings.TrimPrefix(httpx.PublicPath(r), alias)
		next.ServeHTTP(w, &rewritten)
	})
}
