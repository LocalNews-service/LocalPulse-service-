package directorysvc

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	defaultPage      = 1
	defaultPageLimit = 24
	maxPageLimit     = 60
	reviewMaxLength  = 1200
	minRating        = 1
	maxRating        = 5
)

type Handlers struct {
	directory *repo.Directory
}

func NewHandlers(directory *repo.Directory) *Handlers {
	return &Handlers{directory: directory}
}

// Businesses is the directory list: published places with rating and the
// open/closed state, filterable by category, city and a search phrase.
func (h *Handlers) Businesses(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	page := intQuery(query.Get("page"), defaultPage)
	limit := intQuery(query.Get("limit"), defaultPageLimit)
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	items, total, err := h.directory.Published(r.Context(), repo.BusinessFilters{
		Search:   strings.TrimSpace(query.Get("q")),
		Category: strings.TrimSpace(query.Get("category")),
		City:     strings.TrimSpace(query.Get("city")),
		Limit:    limit,
		Offset:   (page - 1) * limit,
	})
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"data": items,
		"pagination": map[string]int{
			"total":      total,
			"page":       page,
			"limit":      limit,
			"totalPages": pages(total, limit),
		},
	})
	return nil
}

func (h *Handlers) Business(w http.ResponseWriter, r *http.Request) error {
	viewerID := ""
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		viewerID = principal.UserID
	}

	item, err := h.directory.BySlug(r.Context(), httpx.PathParam(r, "slug"), viewerID)
	if errors.Is(err, repo.ErrBusinessNotFound) {
		return httpx.NotFound("Nie znaleziono firmy")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

func (h *Handlers) Categories(w http.ResponseWriter, r *http.Request) error {
	items, err := h.directory.Categories(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) Map(w http.ResponseWriter, r *http.Request) error {
	result, err := h.directory.Map(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, result)
	return nil
}

type reviewRequest struct {
	Rating  int    `json:"rating"`
	Content string `json:"content"`
}

// Review stores the signed-in reader's rating of one business.
func (h *Handlers) Review(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.Rating < minRating || payload.Rating > maxRating {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "rating", Message: "Ocena musi być od 1 do 5"})
	}

	slug := httpx.PathParam(r, "slug")
	item, err := h.directory.BySlug(r.Context(), slug, principal.UserID)
	if errors.Is(err, repo.ErrBusinessNotFound) {
		return httpx.NotFound("Nie znaleziono firmy")
	}
	if err != nil {
		return err
	}

	if err := h.directory.UpsertReview(r.Context(), item.ID, principal.UserID, payload.Rating,
		repo.TrimText(payload.Content, reviewMaxLength)); err != nil {
		return err
	}

	updated, err := h.directory.BySlug(r.Context(), slug, principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, model.BusinessRating{
		Average: updated.Rating.Average,
		Count:   updated.Rating.Count,
		Mine:    updated.Rating.Mine,
	})
	return nil
}

func intQuery(raw string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func pages(total, limit int) int {
	if limit <= 0 {
		return 0
	}
	return (total + limit - 1) / limit
}
