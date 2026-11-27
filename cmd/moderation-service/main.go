package main

import (
	"log"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/modsvc"
	"github.com/localpulse/service/internal/repo"
)

var moderationEditorPrefixes = []string{
	"/editor/overview",
	"/editor/users",
	"/editor/settings",
	"/editor/submissions",
	"/editor/classifieds",
	"/editor/businesses",
	"/editor/posts",
}

func main() {
	cfg, err := config.Load("moderation-service")
	if err != nil {
		log.Fatalf("moderation-service: %v", err)
	}

	pool, err := app.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("moderation-service: %v", err)
	}
	defer pool.Close()

	handlers := modsvc.NewHandlers(
		repo.NewContent(pool.Pool),
		repo.NewPosts(pool.Pool),
		repo.NewSubmissions(pool.Pool),
		repo.NewModeration(pool.Pool),
		repo.NewPortal(pool.Pool),
		repo.NewNotifier(pool.Pool),
		repo.NewNotifications(pool.Pool),
		repo.NewWorkflow(pool.Pool),
		repo.NewAggregator(pool.Pool),
	)

	user := httpx.NewMux()
	user.HandleFunc(http.MethodPost, "/submissions", handlers.CreateSubmission)
	user.HandleFunc(http.MethodGet, "/submissions/mine", handlers.MySubmissions)
	user.HandleFunc(http.MethodGet, "/submissions/:id", handlers.SubmissionByID)
	user.HandleFunc(http.MethodPost, "/classifieds", handlers.CreateClassified)
	user.HandleFunc(http.MethodGet, "/classifieds/mine", handlers.MyClassifieds)
	user.HandleFunc(http.MethodPost, "/businesses", handlers.CreateBusiness)
	user.HandleFunc(http.MethodGet, "/businesses/mine", handlers.MyBusinesses)
	user.HandleFunc(http.MethodGet, "/notifications", handlers.Notifications)
	user.HandleFunc(http.MethodPatch, "/notifications/read-all", handlers.MarkAllNotificationsRead)
	user.HandleFunc(http.MethodPatch, "/notifications/:id/read", handlers.MarkNotificationRead)

	editor := httpx.NewMux()
	editor.HandleFunc(http.MethodGet, "/overview", handlers.EditorOverview)
	editor.HandleFunc(http.MethodGet, "/users", handlers.EditorUsers)
	editor.HandleFunc(http.MethodGet, "/settings", handlers.EditorSettings)
	editor.HandleFunc(http.MethodPatch, "/settings", handlers.UpdateEditorSettings)
	editor.HandleFunc(http.MethodGet, "/submissions", handlers.EditorSubmissions)
	editor.HandleFunc(http.MethodGet, "/submissions/:id", handlers.EditorSubmission)
	editor.HandleFunc(http.MethodGet, "/submissions/:id/post-draft", handlers.PostDraft)
	editor.HandleFunc(http.MethodPost, "/submissions/:id/review", handlers.ReviewSubmission)
	editor.HandleFunc(http.MethodGet, "/classifieds", handlers.EditorClassifieds)
	editor.HandleFunc(http.MethodPost, "/classifieds/:id/review", handlers.ReviewClassified)
	editor.HandleFunc(http.MethodPatch, "/classifieds/:id", handlers.FeatureClassified)
	editor.HandleFunc(http.MethodGet, "/businesses", handlers.EditorBusinesses)
	editor.HandleFunc(http.MethodPost, "/businesses/:id/review", handlers.ReviewBusiness)
	editor.HandleFunc(http.MethodPatch, "/businesses/:id", handlers.PromoteBusiness)
	editor.HandleFunc(http.MethodPost, "/submissions/:id/publish", handlers.PublishPost)

	mux := httpx.NewMux()
	editorHandler := authsvc.RequireTrustedEditor(httpx.NewPrefix("/editor", editor))
	for _, prefix := range moderationEditorPrefixes {
		mux.Handle(httpx.MethodAny, prefix, editorHandler)
		mux.Handle(httpx.MethodAny, prefix+"/*", editorHandler)
	}
	mux.HandleFunc(http.MethodGet, "/classifieds", handlers.PublicClassifieds)
	mux.HandleFunc(http.MethodGet, "/businesses", handlers.PublicBusinesses)
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))

	// The browser proxy calls every address under /api, so the same routes are
	// mounted a second time there; the session still reaches the handlers.
	mountAPIAliases(mux)

	userHandler := authsvc.RequireTrustedAuth(user)
	mux.Handle(httpx.MethodAny, "/submissions", userHandler)
	mux.Handle(httpx.MethodAny, "/submissions/*", userHandler)
	mux.Handle(httpx.MethodAny, "/classifieds/mine", userHandler)
	mux.Handle(httpx.MethodAny, "/businesses/mine", userHandler)
	mux.Handle(httpx.MethodAny, "/notifications", userHandler)
	mux.Handle(httpx.MethodAny, "/notifications/*", userHandler)
	mux.Handle(http.MethodPost, "/classifieds", userHandler)
	mux.Handle(http.MethodPost, "/businesses", userHandler)

	sessions := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)
	trusted := authsvc.TrustedPrincipal(sessions)(mux)
	if err := app.Run(cfg, app.Wrap(trusted, cfg)); err != nil {
		log.Fatalf("moderation-service: %v", err)
	}
}

// publicAliases are the moderation addresses the frontend calls without
// authentication (or with a session the handler itself checks).
var publicAliases = []string{"/classifieds", "/businesses"}

// mountAPIAliases mounts the public moderation addresses under /api, where the
// browser proxy sends them. The session token still reaches the handlers, so
// the writes (/businesses POST, /classifieds POST) keep their authentication.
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
