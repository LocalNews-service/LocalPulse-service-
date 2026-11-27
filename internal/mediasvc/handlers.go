package mediasvc

import (
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const maxSlugLength = 120

type Handlers struct {
	series        *repo.Series
	subscriptions *repo.Subscriptions
}

func NewHandlers(series *repo.Series, subscriptions *repo.Subscriptions) *Handlers {
	return &Handlers{series: series, subscriptions: subscriptions}
}

func (h *Handlers) Series(w http.ResponseWriter, r *http.Request) error {
	items, err := h.series.Published(r.Context(), viewerID(r))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) SeriesDetail(w http.ResponseWriter, r *http.Request) error {
	slug := strings.TrimSpace(httpx.PathParam(r, "slug"))
	if slug == "" || len(slug) > maxSlugLength {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "slug", Message: "Brak nazwy programu"})
	}

	item, err := h.series.BySlug(r.Context(), slug, viewerID(r))
	if errors.Is(err, repo.ErrSeriesNotFound) {
		return httpx.NotFound("Nie znaleziono programu")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

type subscribeRequest struct {
	Email string `json:"email"`
}

type unsubscribeRequest struct {
	Email string `json:"email"`
}

func (h *Handlers) Subscribe(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload subscribeRequest
	if r.ContentLength != 0 {
		if err := httpx.DecodeJSON(r, &payload); err != nil {
			return err
		}
	}

	seriesID, err := h.series.IDBySlug(r.Context(), httpx.PathParam(r, "slug"))
	if errors.Is(err, repo.ErrSeriesNotFound) {
		return httpx.NotFound("Nie znaleziono programu")
	}
	if err != nil {
		return err
	}

	total, err := h.series.Subscribe(r.Context(), seriesID, principal.UserID, repo.NormalizeEmail(payload.Email))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"subscribed": true, "subscribers": total})
	return nil
}

func (h *Handlers) Unsubscribe(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	seriesID, err := h.series.IDBySlug(r.Context(), httpx.PathParam(r, "slug"))
	if errors.Is(err, repo.ErrSeriesNotFound) {
		return httpx.NotFound("Nie znaleziono programu")
	}
	if err != nil {
		return err
	}

	var payload unsubscribeRequest
	if r.ContentLength != 0 {
		if err := httpx.DecodeJSON(r, &payload); err != nil {
			return err
		}
	}

	total, err := h.series.Unsubscribe(r.Context(), seriesID, principal.UserID, repo.NormalizeEmail(payload.Email))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"subscribed": false, "subscribers": total})
	return nil
}

func viewerID(r *http.Request) string {
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		return principal.UserID
	}
	return ""
}
