package marketplacesvc

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/marketplacerepo"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	facetQueryLimit   = 60
	savedSearchMaxLen = 120
	notificationLimit = 200
)

// Facets counts the offers behind every filter value, so the filter panel can
// show how many results each option would give.
func (h *Handlers) Facets(w http.ResponseWriter, r *http.Request) error {
	facets, err := h.repo.Facets(r.Context(), filtersFromQuery(r.URL.Query(), false))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, facets)
	return nil
}

func (h *Handlers) SavedSearches(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	items, err := h.saved.List(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

type savedSearchRequest struct {
	Name  string `json:"name"`
	Query string `json:"query"`
	Notify *bool `json:"notify"`
}

func (h *Handlers) CreateSavedSearch(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload savedSearchRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Name) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "name", Message: "Nazwa jest wymagana"})
	}

	filters, err := url.ParseQuery(payload.Query)
	if err != nil {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "query", Message: "Nieprawidłowe filtry"})
	}
	filters.Del("page")

	item, err := h.saved.Create(r.Context(), principal.UserID,
		repo.TrimText(payload.Name, savedSearchMaxLen), filters, payload.Notify == nil || *payload.Notify)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, item)
	return nil
}

func (h *Handlers) UpdateSavedSearch(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload struct {
		Name   *string `json:"name"`
		Notify *bool   `json:"notify"`
		Seen   *bool   `json:"seen"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	id := httpx.PathParam(r, "id")
	if payload.Seen != nil && *payload.Seen {
		item, err := h.saved.MarkSeen(r.Context(), principal.UserID, id)
		if err != nil {
			return savedSearchError(err)
		}
		httpx.WriteJSON(w, http.StatusOK, item)
		return nil
	}

	var name *string
	if payload.Name != nil {
		trimmed := repo.TrimText(*payload.Name, savedSearchMaxLen)
		name = &trimmed
	}
	item, err := h.saved.Update(r.Context(), principal.UserID, id, name, payload.Notify)
	if err != nil {
		return savedSearchError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

func (h *Handlers) DeleteSavedSearch(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	if err := h.saved.Delete(r.Context(), principal.UserID, httpx.PathParam(r, "id")); err != nil {
		return savedSearchError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// SavedSearchMatches answers what a saved search would find right now: the
// new offers and the notification already sent for them, if any.
func (h *Handlers) SavedSearchMatches(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	items, err := h.saved.List(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	id := httpx.PathParam(r, "id")
	for _, item := range items {
		if item.ID != id {
			continue
		}

		query, err := url.ParseQuery(item.Query)
		if err != nil {
			return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "query", Message: "Nieprawidłowe filtry"})
		}
		offers, err := h.repo.NewSince(r.Context(), filtersFromQuery(query, false), item.LastSeenAt, facetQueryLimit)
		if err != nil {
			return err
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"search": item,
			"offers": offers,
			"count":  len(offers),
		})
		return nil
	}
	return httpx.NotFound("Nie znaleziono zapisanego wyszukiwania")
}

// notifySavedSearches is the routine behind "powiadom mnie o nowych ofertach":
// it walks every watched search, notifies its owner about offers published
// since the last run, moves the watermark forward and returns how many
// notifications it sent.
func (h *Handlers) notifySavedSearches(ctx context.Context) (int, error) {
	watched, err := h.saved.Watching(ctx)
	if err != nil {
		return 0, err
	}

	sent := 0
	for _, owner := range watched {
		query, err := url.ParseQuery(owner.Search.Query)
		if err != nil {
			continue
		}

		since := owner.Search.LastSeenAt
		if owner.Search.LastNotifiedAt != nil {
			since = owner.Search.LastNotifiedAt.UTC().Format(timeLayout)
		}

		offers, err := h.repo.NewSince(ctx, filtersFromQuery(query, false), since, notificationLimit)
		if err != nil {
			return sent, err
		}
		if len(offers) == 0 {
			if _, err := h.saved.MarkSeen(ctx, owner.UserID, owner.Search.ID); err != nil {
				return sent, err
			}
			continue
		}

		if _, err := h.notify.Notify(ctx, owner.UserID, model.NotificationPayload{
			Type:    "SYSTEM",
			Title:   "Nowe oferty: " + owner.Search.Name,
			Message: offerMessage(offers),
			Link:    "/ads?" + owner.Search.Query,
		}); err != nil {
			return sent, err
		}
		if err := h.saved.MarkNotified(ctx, owner.Search.ID); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

const timeLayout = "2006-01-02T15:04:05Z07:00"

// offerMessage names the first offers and counts the rest.
func offerMessage(offers []model.NewOffer) string {
	limit := 3
	if len(offers) < limit {
		limit = len(offers)
	}

	names := make([]string, 0, limit)
	for _, offer := range offers[:limit] {
		names = append(names, offer.Title)
	}

	message := strings.Join(names, ", ")
	if rest := len(offers) - limit; rest > 0 {
		message += " i " + strconv.Itoa(rest) + " więcej"
	}
	return message
}

// filtersFromQuery reads the same filter names the listing page uses.
func filtersFromQuery(query url.Values, owner bool) marketplacerepo.Filters {
	filters := marketplacerepo.Filters{
		Type:      upperQuery(query.Get("type")),
		CategoryID: categoryQuery(query),
		City:      strings.TrimSpace(query.Get("city")),
		Condition: upperQuery(query.Get("condition")),
		Search:    strings.TrimSpace(query.Get("q")),
		SortBy:    query.Get("sort"),
		HasImage:  parseBoolQuery(query, "hasImage"),
		MinPrice:  floatQuery(query.Get("minPrice")),
		MaxPrice:  floatQuery(query.Get("maxPrice")),
		UserLat:   floatQuery(query.Get("lat")),
		UserLng:   floatQuery(query.Get("lng")),
		Radius:    floatQuery(query.Get("radius")),
	}
	if owner {
		filters.OwnerUserID = query.Get("userId")
	}
	return filters
}

func savedSearchError(err error) error {
	if err == repo.ErrNotFound {
		return httpx.NotFound("Nie znaleziono zapisanego wyszukiwania")
	}
	return err
}
