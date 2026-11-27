package contentsvc

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	authorPostLimit  = 60
	tagCloudLimit    = 24
	tagPostLimit     = 60
	commentMaxLength = 2000
	authorBioMax     = 400
	savedSearchMax   = 120
)

// Author returns the public profile and the feed of one redaktor.
func (h *Handlers) Author(w http.ResponseWriter, r *http.Request) error {
	slug := httpx.PathParam(r, "slug")
	author, err := h.authors.BySlug(r.Context(), slug)
	if err != nil {
		return notFound(err, "Nie znaleziono autora")
	}

	posts, err := h.authors.Posts(r.Context(), author.ID, authorPostLimit)
	if err != nil {
		return err
	}
	h.decorate(r.Context(), posts)

	httpx.WriteJSON(w, http.StatusOK, model.ContentAuthorPage{Author: author, Posts: posts})
	return nil
}

// AuthorOfPost resolves the author card shown under an article.
func (h *Handlers) AuthorOfPost(w http.ResponseWriter, r *http.Request) error {
	post, err := h.content.Post(r.Context(), httpx.PathParam(r, "slug"))
	if err != nil {
		return notFound(err, "Artykuł nie znaleziony")
	}
	author, err := h.authors.ByUserID(r.Context(), post.Author.ID)
	if err != nil {
		return notFound(err, "Nie znaleziono autora")
	}
	httpx.WriteJSON(w, http.StatusOK, author)
	return nil
}

func (h *Handlers) Tags(w http.ResponseWriter, r *http.Request) error {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	tags, err := h.tags.Cloud(r.Context(), limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, tags)
	return nil
}

func (h *Handlers) Tag(w http.ResponseWriter, r *http.Request) error {
	slug := httpx.PathParam(r, "slug")
	tag, err := h.tags.BySlug(r.Context(), slug)
	if err != nil {
		return notFound(err, "Nie znaleziono tematu")
	}

	posts, err := h.tags.Posts(r.Context(), slug, tagPostLimit)
	if err != nil {
		return err
	}
	h.decorate(r.Context(), posts)

	httpx.WriteJSON(w, http.StatusOK, model.ContentTagPage{Tag: tag, Posts: posts})
	return nil
}

// PostCommunity is the comment thread and the reaction tally of an article.
func (h *Handlers) PostCommunity(w http.ResponseWriter, r *http.Request) error {
	slug := httpx.PathParam(r, "slug")
	if _, err := h.content.Post(r.Context(), slug); err != nil {
		return notFound(err, "Artykuł nie znaleziony")
	}

	community, err := h.community.ForPost(r.Context(), slug, principalID(r))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, community)
	return nil
}

func (h *Handlers) AddPostComment(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload struct {
		Content string `json:"content"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	content := strings.TrimSpace(payload.Content)
	if content == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "content", Message: "Treść jest wymagana"})
	}
	if len([]rune(content)) > commentMaxLength {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "content", Message: "Komentarz może mieć najwyżej 2000 znaków"})
	}

	comment, err := h.community.CommentPost(r.Context(), httpx.PathParam(r, "slug"), principal.UserID, content)
	if err != nil {
		return notFound(err, "Artykuł nie znaleziony")
	}
	httpx.WriteJSON(w, http.StatusCreated, comment)
	return nil
}

func (h *Handlers) ReactToPost(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload struct {
		Type string `json:"type"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	reaction, valid := model.NormalizeReaction(payload.Type)
	if !valid {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "type", Message: "Dozwolone reakcje: " + strings.Join(model.ReactionTypes(), ", ")})
	}

	slug := httpx.PathParam(r, "slug")
	if err := h.community.ReactPost(r.Context(), slug, principal.UserID, reaction); err != nil {
		return err
	}
	summary, err := h.community.ForPost(r.Context(), slug, principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, summary.Reactions)
	return nil
}

// UpsertAuthorProfile lets a redaktor keep the byline shown under articles.
func (h *Handlers) UpsertAuthorProfile(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload struct {
		DisplayName string  `json:"displayName"`
		Bio         string  `json:"bio"`
		Role        string  `json:"role"`
		AvatarURL   *string `json:"avatarUrl"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	displayName := strings.TrimSpace(payload.DisplayName)
	if displayName == "" {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "displayName", Message: "Nazwa autora jest wymagana"})
	}

	author, err := h.authors.Upsert(r.Context(), principal.UserID, displayName,
		repo.TrimText(payload.Bio, authorBioMax), valueOr(&payload.Role, "Redakcja"), payload.AvatarURL)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, author)
	return nil
}

// AttachTags links topics to a published article; the editor panel sends the
// labels written in the draft.
func (h *Handlers) AttachTags(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		Tags []string `json:"tags"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	slug := httpx.PathParam(r, "slug")
	post, err := h.content.Post(r.Context(), slug)
	if err != nil {
		return notFound(err, "Artykuł nie znaleziony")
	}
	if err := h.tags.Attach(r.Context(), post.ID, payload.Tags); err != nil {
		return err
	}
	posts := []model.Post{post}
	if err := h.tags.AttachToPosts(r.Context(), posts); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts[0].Tags)
	return nil
}

// decorate fills the fields a post card shows but the post row does not hold:
// the author page slug and the topics.
func (h *Handlers) decorate(ctx context.Context, posts []model.Post) {
	if len(posts) == 0 {
		return
	}
	_ = h.authors.AttachAuthorIDs(ctx, posts)
	_ = h.tags.AttachToPosts(ctx, posts)
}

func principalID(r *http.Request) string {
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		return principal.UserID
	}
	return ""
}
