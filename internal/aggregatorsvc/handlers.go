package aggregatorsvc

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/localpulse/service/internal/aggregator"
	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	sourceNameMax   = 120
	sourceURLMax    = 500
	itemPageDefault = 50
)

type Handlers struct {
	store   *repo.Aggregator
	service *aggregator.Service
}

func NewHandlers(store *repo.Aggregator, service *aggregator.Service) *Handlers {
	return &Handlers{store: store, service: service}
}

type sourcePayload struct {
	Slug                string `json:"slug"`
	Name                string `json:"name"`
	Kind                string `json:"kind"`
	Trust               string `json:"trust"`
	URL                 string `json:"url"`
	APIKey              string `json:"apiKey"`
	Homepage            string `json:"homepage"`
	DefaultCategoryID   string `json:"defaultCategoryId"`
	DefaultLocalitySlug string `json:"defaultLocalitySlug"`
	IsActive            *bool  `json:"isActive"`
	AllowFullText       *bool  `json:"allowFullText"`
	MaxPerCycle         int    `json:"maxPerCycle"`
}

func (h *Handlers) Sources(w http.ResponseWriter, r *http.Request) error {
	sources, err := h.store.Sources(r.Context(), false)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, sources)
	return nil
}

func (h *Handlers) SaveSource(w http.ResponseWriter, r *http.Request) error {
	var payload sourcePayload
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	name := repo.TrimText(payload.Name, sourceNameMax)
	target := repo.TrimText(payload.URL, sourceURLMax)
	if name == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "name", Message: "Nazwa jest wymagana"})
	}
	if !strings.HasPrefix(target, "http") {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "url", Message: "Adres musi zaczynać się od http"})
	}

	slug := strings.TrimSpace(payload.Slug)
	if slug == "" {
		slug = repo.Slugify(name)
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	source := model.NewsSource{
		Slug:                slug,
		Name:                name,
		Kind:                model.SourceKind(strings.ToUpper(strings.TrimSpace(payload.Kind))),
		Trust:               model.SourceTrust(strings.ToUpper(strings.TrimSpace(payload.Trust))),
		URL:                 target,
		APIKey:              strings.TrimSpace(payload.APIKey),
		Homepage:            strings.TrimSpace(payload.Homepage),
		IsActive:            isActive,
		AllowFullText:       payload.AllowFullText != nil && *payload.AllowFullText,
		MaxPerCycle:         payload.MaxPerCycle,
		DefaultCategoryID:   optional(payload.DefaultCategoryID),
		DefaultLocalitySlug: optional(payload.DefaultLocalitySlug),
	}
	if source.Kind == "" {
		source.Kind = model.SourceRSS
	}
	if source.Trust == "" {
		source.Trust = model.SourcePublicRSS
	}

	saved, err := h.store.UpsertSource(r.Context(), source)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, saved)
	return nil
}

func (h *Handlers) DeleteSource(w http.ResponseWriter, r *http.Request) error {
	if err := h.store.DeleteSource(r.Context(), httpx.PathParam(r, "id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) Items(w http.ResponseWriter, r *http.Request) error {
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	limit, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("limit")))
	if limit <= 0 {
		limit = itemPageDefault
	}

	items, err := h.store.Items(r.Context(), status, limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) Item(w http.ResponseWriter, r *http.Request) error {
	item, err := h.store.Item(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Nie znaleziono materiału")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

func (h *Handlers) Review(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload struct {
		Status string `json:"status"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	status := strings.ToUpper(strings.TrimSpace(payload.Status))
	if status != string(model.AggregatedApproved) && status != string(model.AggregatedRejected) &&
		status != string(model.AggregatedDuplicate) {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "status", Message: "Dozwolone: APPROVED, REJECTED, DUPLICATE"})
	}

	if err := h.store.Review(r.Context(), httpx.PathParam(r, "id"), status, principal.UserID); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return httpx.NotFound("Nie znaleziono materiału")
		}
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) Publish(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	postID, err := h.service.Publish(r.Context(), httpx.PathParam(r, "id"), principal.UserID, false)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Nie znaleziono materiału")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]string{"postId": postID})
	return nil
}

// Cycle runs one pass over the sources by hand, for when the desk wants fresh
// material now instead of waiting for the five-minute timer.
func (h *Handlers) Cycle(w http.ResponseWriter, r *http.Request) error {
	run := h.service.RunCycle(r.Context())
	httpx.WriteJSON(w, http.StatusOK, run)
	return nil
}

// CheckDraft tells the panel whether a hand-written title already exists on the
// site, before the redaktor publishes it.
func (h *Handlers) CheckDraft(w http.ResponseWriter, r *http.Request) error {
	title := repo.TrimText(r.URL.Query().Get("title"), 300)
	if title == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Tytuł jest wymagany"})
	}

	verdict, err := h.service.CheckDesk(r.Context(), title)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"duplicate":  verdict.Duplicate,
		"similarity": verdict.Similarity,
		"match":      verdict.Twin,
		"threshold":  verdict.Threshold,
	})
	return nil
}

// RecordDesk stores a post written in the panel as the newsroom's own material,
// so neither the aggregator nor a later check publishes the same story twice.
func (h *Handlers) RecordDesk(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		PostID       string `json:"postId"`
		Title        string `json:"title"`
		Summary      string `json:"summary"`
		Content      string `json:"content"`
		CategoryID   string `json:"categoryId"`
		LocalitySlug string `json:"localitySlug"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	title := repo.TrimText(payload.Title, 300)
	if title == "" || strings.TrimSpace(payload.PostID) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Tytuł i identyfikator posta są wymagane"})
	}

	if err := h.service.RecordDesk(r.Context(), payload.PostID, title, payload.Summary, payload.Content,
		payload.CategoryID, payload.LocalitySlug); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// TestSource checks one source's address without storing anything.
func (h *Handlers) TestSource(w http.ResponseWriter, r *http.Request) error {
	count, sample, err := h.service.TestSource(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Nie znaleziono źródła")
	}
	if errors.Is(err, aggregator.ErrDeskSource) {
		return httpx.BadRequest("To źródło redakcji — materiały własne, nie kanał do pobierania",
			httpx.FieldDetail{Field: "source", Message: "Źródło redakcji nie ma kanału"})
	}
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":      sample != "" || count > 0,
		"entries": count,
		"sample":  sample,
	})
	return nil
}

// ForgetDesk drops the newsroom record of a deleted post.
func (h *Handlers) ForgetDesk(w http.ResponseWriter, r *http.Request) error {
	postID := strings.TrimSpace(r.URL.Query().Get("postId"))
	if postID == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "postId", Message: "Brak identyfikatora posta"})
	}
	if err := h.store.DropDesk(r.Context(), postID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) Report(w http.ResponseWriter, r *http.Request) error {
	report, err := h.store.Report(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, report)
	return nil
}

func optional(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
