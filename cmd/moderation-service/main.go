// Usługa moderacji: zgłoszenia, ogłoszenia, firmy, powiadomienia i publikacja artykułów.
package main

import (
	"log"
	"net/http"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/modsvc"
	"github.com/localpulse/service/internal/repo"
)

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
		repo.NewSubmissions(pool.Pool),
		repo.NewModeration(pool.Pool),
		repo.NewNotifications(pool.Pool),
		repo.NewWorkflow(pool.Pool),
		repo.NewContent(pool.Pool),
		repo.NewPosts(pool.Pool),
	)

	user := httpx.NewMux()
	user.HandleFunc(http.MethodPost, "/submissions", handlers.CreateSubmission)
	user.HandleFunc(http.MethodGet, "/submissions/mine", handlers.MySubmissions)
	user.HandleFunc(http.MethodGet, "/submissions/:id", handlers.Submission)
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
	editor.HandleFunc(http.MethodGet, "/submissions/:id/post-draft", handlers.SubmissionDraft)
	editor.HandleFunc(http.MethodPost, "/submissions/:id/review", handlers.ReviewSubmission)
	editor.HandleFunc(http.MethodGet, "/classifieds", handlers.EditorClassifieds)
	editor.HandleFunc(http.MethodPatch, "/classifieds/:id", handlers.PatchClassified)
	editor.HandleFunc(http.MethodPost, "/classifieds/:id/review", handlers.ReviewClassified)
	editor.HandleFunc(http.MethodGet, "/businesses", handlers.EditorBusinesses)
	editor.HandleFunc(http.MethodPatch, "/businesses/:id", handlers.PatchBusiness)
	editor.HandleFunc(http.MethodPost, "/businesses/:id/review", handlers.ReviewBusiness)
	editor.HandleFunc(http.MethodGet, "/posts", handlers.EditorPosts)
	editor.HandleFunc(http.MethodPost, "/posts", handlers.CreatePost)

	mux := httpx.NewMux()
	mux.Handle(http.MethodAny, "/editor", httpx.NewPrefix("/editor", authsvc.RequireTrustedEditor(editor)))
	mux.Handle(http.MethodAny, "/editor/*", httpx.NewPrefix("/editor", authsvc.RequireTrustedEditor(editor)))
	mux.HandleFunc(http.MethodGet, "/classifieds", handlers.PublicClassifieds)
	mux.HandleFunc(http.MethodGet, "/businesses", handlers.PublicBusinesses)
	mux.Handle(http.MethodAny, "/", authsvc.RequireTrustedAuth(user))
	mux.HandleFunc(http.MethodGet, "/health", app.Health(pool, cfg.ServiceName))

	if err := app.Run(cfg, app.Wrap(mux, cfg)); err != nil {
		log.Fatalf("moderation-service: %v", err)
	}
}
