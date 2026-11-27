package personalizationsvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxVisitorLength = 64
	maxCategorySlug  = 80
	feedSize         = 40
)

type Handlers struct {
	preferences *repo.Preferences
}

func NewHandlers(preferences *repo.Preferences) *Handlers {
	return &Handlers{preferences: preferences}
}

type trackRequest struct {
	VisitorID string `json:"visitorId"`
	Category  string `json:"category"`
}

// Track records a category the reader opened. It is the only personalisation
// signal kept: no third-party cookies, no cross-site identifier.
func (h *Handlers) Track(w http.ResponseWriter, r *http.Request) error {
	var payload trackRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	category := strings.TrimSpace(payload.Category)
	if category == "" || len(category) > maxCategorySlug {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "category", Message: "Brak kategorii"})
	}

	visitor := strings.TrimSpace(payload.VisitorID)
	if len(visitor) > maxVisitorLength {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "visitorId", Message: "Zbyt długi identyfikator"})
	}

	userID := ""
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		userID = principal.UserID
	}
	if userID == "" && visitor == "" {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "visitorId", Message: "Brak identyfikatora przeglądarki"})
	}

	if err := h.preferences.Track(r.Context(), userID, visitor, category); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// Feed is "Dla Ciebie": the freshest articles of the categories this reader
// opens most, with the categories themselves so the page can explain the choice.
func (h *Handlers) Feed(w http.ResponseWriter, r *http.Request) error {
	userID := ""
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		userID = principal.UserID
	}

	visitor := strings.TrimSpace(r.URL.Query().Get("visitorId"))
	if len(visitor) > maxVisitorLength {
		visitor = ""
	}

	categories, err := h.preferences.TopCategories(r.Context(), userID, visitor, 5)
	if err != nil {
		return err
	}

	posts, err := h.preferences.ForYou(r.Context(), categories)
	if err != nil {
		return err
	}
	if len(posts) > feedSize {
		posts = posts[:feedSize]
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"categories":    h.labels(r, categories),
		"categorySlugs": categories,
		"data":          posts,
		"personalized":  len(categories) > 0,
	})
	return nil
}

// labels turns the stored category slugs into the names the page shows.
func (h *Handlers) labels(r *http.Request, slugs []string) []string {
	if len(slugs) == 0 {
		return []string{}
	}
	names, err := h.preferences.CategoryLabels(r.Context(), slugs)
	if err != nil || len(names) == 0 {
		return slugs
	}
	return names
}

// Reset forgets what this reader opened, so personalisation can start over.
func (h *Handlers) Reset(w http.ResponseWriter, r *http.Request) error {
	visitor := strings.TrimSpace(r.URL.Query().Get("visitorId"))
	userID := ""
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		userID = principal.UserID
	}
	if userID == "" && visitor == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "visitorId", Message: "Brak identyfikatora"})
	}

	if err := h.preferences.Reset(r.Context(), userID, visitor); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
