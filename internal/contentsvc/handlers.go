// Package contentsvc implementuje mikroserwis treści publicznych (kategorie,
// miejscowości, artykuły, sekcje portalu, strony informacyjne).
package contentsvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

// Handlers to warstwa HTTP serwisu treści.
type Handlers struct {
	content *repo.Content
	portal  *repo.Portal
}

// NewHandlers tworzy handlery treści.
func NewHandlers(content *repo.Content, portal *repo.Portal) *Handlers {
	return &Handlers{content: content, portal: portal}
}

// Categories obsługuje GET /categories.
func (h *Handlers) Categories(w http.ResponseWriter, r *http.Request) error {
	categories, err := h.content.Categories(r.Context())
	if err != nil {
		return err
	}
	payload := make([]model.Category, 0, len(categories)+1)
	payload = append(payload, model.Category{ID: "all", Slug: "wszystkie", Label: "Wszystkie"})
	payload = append(payload, categories...)
	httpx.WriteJSON(w, http.StatusOK, payload)
	return nil
}

// Localities obsługuje GET /localities.
func (h *Handlers) Localities(w http.ResponseWriter, r *http.Request) error {
	localities, err := h.content.Localities(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, localities)
	return nil
}

// Locality obsługuje GET /localities/{slug}.
func (h *Handlers) Locality(w http.ResponseWriter, r *http.Request) error {
	locality, err := h.content.Locality(r.Context(), httpx.PathParam(r, "slug"))
	if err != nil {
		return notFound(err, "Lokalizacja nie znaleziona")
	}
	httpx.WriteJSON(w, http.StatusOK, locality)
	return nil
}

// Posts obsługuje GET /posts oraz /incidents.
func (h *Handlers) Posts(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	posts, err := h.content.Posts(r.Context(), query.Get("category"), query.Get("locality"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

// Post obsługuje GET /posts/{slug} i zwiększa licznik odsłon.
func (h *Handlers) Post(w http.ResponseWriter, r *http.Request) error {
	slug := httpx.PathParam(r, "slug")
	post, err := h.content.Post(r.Context(), slug)
	if err != nil {
		return notFound(err, "Artykuł nie znaleziony")
	}
	if err := h.content.IncrementViews(r.Context(), post.ID); err != nil {
		return err
	}
	post.Views++
	httpx.WriteJSON(w, http.StatusOK, post)
	return nil
}

// Trending obsługuje GET /incidents/trending.
func (h *Handlers) Trending(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.content.Trending(r.Context(), 5)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

// Search obsługuje GET /incidents/search.
func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) error {
	phrase := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if phrase == "" {
		httpx.WriteJSON(w, http.StatusOK, []model.Post{})
		return nil
	}

	posts, err := h.content.Posts(r.Context(), "", "")
	if err != nil {
		return err
	}

	matches := make([]model.Post, 0, 8)
	for _, post := range posts {
		if strings.Contains(strings.ToLower(post.Title), phrase) ||
			strings.Contains(strings.ToLower(post.Summary), phrase) ||
			strings.Contains(strings.ToLower(post.Location), phrase) {
			matches = append(matches, post)
			if len(matches) >= 50 {
				break
			}
		}
	}
	httpx.WriteJSON(w, http.StatusOK, matches)
	return nil
}

// PortalBlocks obsługuje GET /portal/blocks.
func (h *Handlers) PortalBlocks(w http.ResponseWriter, r *http.Request) error {
	blocks, err := h.portal.Blocks(r.Context(), true)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, blocks)
	return nil
}

// NotificationConfig obsługuje GET /portal/notification-config.
func (h *Handlers) NotificationConfig(w http.ResponseWriter, r *http.Request) error {
	config, err := h.portal.NotificationConfig(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, config)
	return nil
}

// SitePage obsługuje GET /pages/{slug}.
func (h *Handlers) SitePage(w http.ResponseWriter, r *http.Request) error {
	page, err := h.portal.SitePage(r.Context(), httpx.PathParam(r, "slug"), true)
	if err != nil {
		return notFound(err, "Strona nie znaleziona")
	}
	httpx.WriteJSON(w, http.StatusOK, page)
	return nil
}

// EditorPortalBlocks obsługuje GET /editor/portal/blocks.
func (h *Handlers) EditorPortalBlocks(w http.ResponseWriter, r *http.Request) error {
	blocks, err := h.portal.Blocks(r.Context(), false)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, blocks)
	return nil
}

type blockRequest struct {
	Position  *string        `json:"position"`
	Type      *string        `json:"type"`
	Title     *string        `json:"title"`
	Label     *string        `json:"label"`
	Href      *string        `json:"href"`
	IconKey   *string        `json:"iconKey"`
	Payload   map[string]any `json:"payload"`
	SortOrder *int           `json:"sortOrder"`
	IsActive  *bool          `json:"isActive"`
}

// CreateBlock obsługuje POST /editor/portal/blocks.
func (h *Handlers) CreateBlock(w http.ResponseWriter, r *http.Request) error {
	var payload blockRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.Label == nil || strings.TrimSpace(*payload.Label) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "label", Message: "Etykieta jest wymagana"})
	}

	block := model.PortalBlock{
		Position:  valueOr(payload.Position, "left"),
		Type:      valueOr(payload.Type, "nav_link"),
		Title:     payload.Title,
		Label:     *payload.Label,
		Href:      payload.Href,
		IconKey:   payload.IconKey,
		Payload:   payload.Payload,
		SortOrder: intOr(payload.SortOrder, 0),
		IsActive:  boolOr(payload.IsActive, true),
	}

	created, err := h.portal.CreateBlock(r.Context(), block)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, created)
	return nil
}

// UpdateBlock obsługuje PATCH /editor/portal/blocks/{id}.
func (h *Handlers) UpdateBlock(w http.ResponseWriter, r *http.Request) error {
	id := httpx.PathParam(r, "id")
	existing, err := h.portal.Block(r.Context(), id)
	if err != nil {
		return notFound(err, "Nie znaleziono")
	}

	var payload blockRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	if payload.Position != nil {
		existing.Position = *payload.Position
	}
	if payload.Type != nil {
		existing.Type = *payload.Type
	}
	if payload.Title != nil {
		existing.Title = payload.Title
	}
	if payload.Label != nil {
		existing.Label = *payload.Label
	}
	if payload.Href != nil {
		existing.Href = payload.Href
	}
	if payload.IconKey != nil {
		existing.IconKey = payload.IconKey
	}
	if payload.Payload != nil {
		existing.Payload = payload.Payload
	}
	if payload.SortOrder != nil {
		existing.SortOrder = *payload.SortOrder
	}
	if payload.IsActive != nil {
		existing.IsActive = *payload.IsActive
	}

	updated, err := h.portal.UpdateBlock(r.Context(), id, existing)
	if err != nil {
		return notFound(err, "Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
	return nil
}

// DeleteBlock obsługuje DELETE /editor/portal/blocks/{id}.
func (h *Handlers) DeleteBlock(w http.ResponseWriter, r *http.Request) error {
	if err := h.portal.DeleteBlock(r.Context(), httpx.PathParam(r, "id")); err != nil {
		return notFound(err, "Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// EditorNotificationConfig obsługuje GET /editor/portal/notification-config.
func (h *Handlers) EditorNotificationConfig(w http.ResponseWriter, r *http.Request) error {
	config, err := h.portal.NotificationConfig(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, config)
	return nil
}

// UpdateNotificationConfig obsługuje PATCH /editor/portal/notification-config.
func (h *Handlers) UpdateNotificationConfig(w http.ResponseWriter, r *http.Request) error {
	var payload blockRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	current, err := h.portal.NotificationConfig(r.Context())
	if err != nil {
		return err
	}
	if payload.Title != nil {
		current.Title = *payload.Title
	}
	if payload.Label != nil {
		current.Subtitle = *payload.Label
	}
	if payload.Href != nil {
		current.InstructionImageURL = payload.Href
	}
	if payload.IsActive != nil {
		current.FabEnabled = *payload.IsActive
	}

	updated, err := h.portal.UpdateNotificationConfig(r.Context(), current)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
	return nil
}

// EditorSitePages obsługuje GET /editor/site-pages.
func (h *Handlers) EditorSitePages(w http.ResponseWriter, r *http.Request) error {
	pages, err := h.portal.SitePages(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, pages)
	return nil
}

// EditorSitePage obsługuje GET /editor/site-pages/{slug}.
func (h *Handlers) EditorSitePage(w http.ResponseWriter, r *http.Request) error {
	page, err := h.portal.SitePage(r.Context(), httpx.PathParam(r, "slug"), false)
	if err != nil {
		return notFound(err, "Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, page)
	return nil
}

type sitePageRequest struct {
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Sections    []model.SitePageSection `json:"sections"`
	IsPublished *bool                 `json:"isPublished"`
}

// UpsertSitePage obsługuje PUT /editor/site-pages/{slug}.
func (h *Handlers) UpsertSitePage(w http.ResponseWriter, r *http.Request) error {
	var payload sitePageRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Title) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Tytuł jest wymagany"})
	}

	page, err := h.portal.UpsertSitePage(r.Context(), model.SitePage{
		Slug:        httpx.PathParam(r, "slug"),
		Title:       payload.Title,
		Description: payload.Description,
		Sections:    payload.Sections,
		IsPublished: boolOr(payload.IsPublished, true),
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, page)
	return nil
}

func notFound(err error, message string) error {
	if err == repo.ErrNotFound {
		return httpx.NotFound(message)
	}
	return err
}

func valueOr(value *string, fallback string) string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return fallback
	}
	return *value
}

func intOr(value *int, fallback int) int {
	if value == nil {
		return fallback
	}
	return *value
}

func boolOr(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}
