package contentsvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

type Handlers struct {
	content   *repo.Content
	portal    *repo.Portal
	authors   *repo.Author
	tags      *repo.Tags
	community *repo.Community
}

func NewHandlers(content *repo.Content, portal *repo.Portal, authors *repo.Author,
	tags *repo.Tags, community *repo.Community) *Handlers {
	return &Handlers{content: content, portal: portal, authors: authors, tags: tags, community: community}
}

const (
	trendingLimit        = 5
	relatedLimit         = 3
	searchLimit          = 50
	allCategories        = "all"
	defaultBlockPosition = "left"
	defaultBlockType     = "nav_link"
)

func (h *Handlers) Categories(w http.ResponseWriter, r *http.Request) error {
	categories, err := h.content.Categories(r.Context())
	if err != nil {
		return err
	}
	payload := make([]model.Category, 0, len(categories)+1)
	payload = append(payload, model.Category{ID: allCategories, Slug: "wszystkie", Label: "Wszystkie"})
	payload = append(payload, categories...)
	httpx.WriteJSON(w, http.StatusOK, payload)
	return nil
}

func (h *Handlers) Localities(w http.ResponseWriter, r *http.Request) error {
	localities, err := h.content.Localities(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, localities)
	return nil
}

func (h *Handlers) Locality(w http.ResponseWriter, r *http.Request) error {
	locality, err := h.content.Locality(r.Context(), httpx.PathParam(r, "slug"))
	if err != nil {
		return notFound(err, "Lokalizacja nie znaleziona")
	}
	httpx.WriteJSON(w, http.StatusOK, locality)
	return nil
}

func (h *Handlers) Posts(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	posts, err := h.content.Posts(r.Context(), query.Get("category"), query.Get("locality"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

// MapPosts feeds the national map with every published article that has
// coordinates, so events and offers are drawn on the same frame.
func (h *Handlers) MapPosts(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.content.MapPosts(r.Context(), 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

func (h *Handlers) Post(w http.ResponseWriter, r *http.Request) error {
	post, err := h.content.Post(r.Context(), httpx.PathParam(r, "slug"))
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

func (h *Handlers) Related(w http.ResponseWriter, r *http.Request) error {
	post, err := h.content.Post(r.Context(), httpx.PathParam(r, "slug"))
	if err != nil {
		return notFound(err, "Artykuł nie znaleziony")
	}
	posts, err := h.content.Related(r.Context(), post.ID, post.CategorySlug, relatedLimit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

func (h *Handlers) Trending(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.content.Trending(r.Context(), trendingLimit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) error {
	phrase := strings.TrimSpace(r.URL.Query().Get("q"))
	if phrase == "" {
		httpx.WriteJSON(w, http.StatusOK, []model.Post{})
		return nil
	}

	posts, err := h.content.Search(r.Context(), phrase, searchLimit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

func (h *Handlers) PortalBlocks(w http.ResponseWriter, r *http.Request) error {
	blocks, err := h.portal.Blocks(r.Context(), true)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, blocks)
	return nil
}

func (h *Handlers) NotificationConfig(w http.ResponseWriter, r *http.Request) error {
	config, err := h.portal.NotificationConfig(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, config)
	return nil
}

func (h *Handlers) SitePage(w http.ResponseWriter, r *http.Request) error {
	page, err := h.portal.SitePage(r.Context(), httpx.PathParam(r, "slug"), true)
	if err != nil {
		return notFound(err, "Strona nie znaleziona")
	}
	httpx.WriteJSON(w, http.StatusOK, page)
	return nil
}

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

func (h *Handlers) CreateBlock(w http.ResponseWriter, r *http.Request) error {
	var payload blockRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.Label == nil || strings.TrimSpace(*payload.Label) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "label", Message: "Etykieta jest wymagana"})
	}

	block := model.PortalBlock{
		Position:  valueOr(payload.Position, defaultBlockPosition),
		Type:      valueOr(payload.Type, defaultBlockType),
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

	applyBlockChanges(&existing, payload)

	updated, err := h.portal.UpdateBlock(r.Context(), id, existing)
	if err != nil {
		return notFound(err, "Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
	return nil
}

func (h *Handlers) DeleteBlock(w http.ResponseWriter, r *http.Request) error {
	if err := h.portal.DeleteBlock(r.Context(), httpx.PathParam(r, "id")); err != nil {
		return notFound(err, "Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func (h *Handlers) EditorNotificationConfig(w http.ResponseWriter, r *http.Request) error {
	config, err := h.portal.NotificationConfig(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, config)
	return nil
}

type notificationConfigRequest struct {
	Title               *string `json:"title"`
	Subtitle            *string `json:"subtitle"`
	InstructionImageURL *string `json:"instructionImageUrl"`
	FabEnabled          *bool   `json:"fabEnabled"`
}

func (h *Handlers) UpdateNotificationConfig(w http.ResponseWriter, r *http.Request) error {
	var payload notificationConfigRequest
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
	if payload.Subtitle != nil {
		current.Subtitle = *payload.Subtitle
	}
	if payload.InstructionImageURL != nil {
		current.InstructionImageURL = payload.InstructionImageURL
	}
	if payload.FabEnabled != nil {
		current.FabEnabled = *payload.FabEnabled
	}

	updated, err := h.portal.UpdateNotificationConfig(r.Context(), current)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, updated)
	return nil
}

func (h *Handlers) EditorSitePages(w http.ResponseWriter, r *http.Request) error {
	pages, err := h.portal.SitePages(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, pages)
	return nil
}

func (h *Handlers) EditorSitePage(w http.ResponseWriter, r *http.Request) error {
	page, err := h.portal.SitePage(r.Context(), httpx.PathParam(r, "slug"), false)
	if err != nil {
		return notFound(err, "Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, page)
	return nil
}

type sitePageRequest struct {
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Sections    []model.SitePageSection `json:"sections"`
	IsPublished *bool                   `json:"isPublished"`
}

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

func applyBlockChanges(block *model.PortalBlock, payload blockRequest) {
	if payload.Position != nil {
		block.Position = *payload.Position
	}
	if payload.Type != nil {
		block.Type = *payload.Type
	}
	if payload.Title != nil {
		block.Title = payload.Title
	}
	if payload.Label != nil {
		block.Label = *payload.Label
	}
	if payload.Href != nil {
		block.Href = payload.Href
	}
	if payload.IconKey != nil {
		block.IconKey = payload.IconKey
	}
	if payload.Payload != nil {
		block.Payload = payload.Payload
	}
	if payload.SortOrder != nil {
		block.SortOrder = *payload.SortOrder
	}
	if payload.IsActive != nil {
		block.IsActive = *payload.IsActive
	}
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
