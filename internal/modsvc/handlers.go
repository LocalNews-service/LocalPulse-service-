package modsvc

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/localpulse/service/internal/aggregator"
	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

type Handlers struct {
	content       *repo.Content
	posts         *repo.Posts
	submissions   *repo.Submissions
	moderation    *repo.Moderation
	portal        *repo.Portal
	notify        *repo.Notifier
	notifications *repo.Notifications
	workflow      *repo.Workflow
	aggregator    *repo.Aggregator
}

func NewHandlers(
	content *repo.Content,
	posts *repo.Posts,
	submissions *repo.Submissions,
	moderation *repo.Moderation,
	portal *repo.Portal,
	notify *repo.Notifier,
	notifications *repo.Notifications,
	workflow *repo.Workflow,
	aggregator *repo.Aggregator,
) *Handlers {
	return &Handlers{
		content:       content,
		posts:         posts,
		submissions:   submissions,
		moderation:    moderation,
		portal:        portal,
		notify:        notify,
		notifications: notifications,
		workflow:      workflow,
		aggregator:    aggregator,
	}
}

const (
	dateLayout       = "2006-01-02"
	timeLayout       = "15:04"
	defaultSeverity  = "low"
	publishedStatus  = "PUBLISHED"
	draftSummarySize  = 160
	notificationLimit = 50
)

func (h *Handlers) CreateSubmission(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload submissionRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	input, err := h.submissionInput(r, principal, payload)
	if err != nil {
		return err
	}

	submission, err := h.submissions.Create(r.Context(), input)
	if err != nil {
		return err
	}

	_, _ = h.notify.NotifyEditors(r.Context(), model.NotificationPayload{
		Type:    "submission_created",
		Title:   "Nowe zgłoszenie",
		Message: input.LocationName + " — " + input.Description,
		Link:    stringPointer("/panel/zgloszenia"),
		Refs:    model.NotificationRefs{SubmissionID: &submission.ID},
		ActorID: &principal.UserID,
	})

	httpx.WriteJSON(w, http.StatusCreated, submission)
	return nil
}

type submissionRequest struct {
	LocationName string   `json:"locationName"`
	Description  string   `json:"description"`
	Date         string   `json:"date"`
	Time         string   `json:"time"`
	Images       []string `json:"images"`
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	Phone        string   `json:"phone"`
	Lat          float64  `json:"lat"`
	Lng          float64  `json:"lng"`
}

func (h *Handlers) submissionInput(r *http.Request, principal auth.Principal, payload submissionRequest) (repo.CreateInput, error) {
	if strings.TrimSpace(payload.LocationName) == "" {
		return repo.CreateInput{}, httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "locationName", Message: "Lokalizacja jest wymagana"})
	}
	if strings.TrimSpace(payload.Description) == "" {
		return repo.CreateInput{}, httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "description", Message: "Opis jest wymagany"})
	}
	if len(payload.Images) > 5 {
		return repo.CreateInput{}, httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "images", Message: "Maksymalnie 5 zdjęć"})
	}

	occurredAt, err := parseOccurredAt(payload.Date, payload.Time)
	if err != nil {
		return repo.CreateInput{}, err
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = principal.Name
	}
	email := strings.TrimSpace(payload.Email)
	if email == "" {
		email = principal.Email
	}

	return repo.CreateInput{
		UserID:       principal.UserID,
		Name:         name,
		Email:        email,
		Phone:        strings.TrimSpace(payload.Phone),
		LocationName: strings.TrimSpace(payload.LocationName),
		Lat:          payload.Lat,
		Lng:          payload.Lng,
		Description:  strings.TrimSpace(payload.Description),
		OccurredAt:   occurredAt,
		Images:       payload.Images,
	}, nil
}

func parseOccurredAt(date, clock string) (time.Time, error) {
	value := strings.TrimSpace(date)
	if value == "" {
		return time.Now(), nil
	}
	combined := value + " " + strings.TrimSpace(clock)
	if parsed, err := time.ParseInLocation(dateLayout+" "+timeLayout, combined, time.Local); err == nil {
		return parsed, nil
	}
	parsed, err := time.ParseInLocation(dateLayout, value, time.Local)
	if err != nil {
		return time.Time{}, httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "date", Message: "Nieprawidłowa data zgłoszenia"})
	}
	return parsed, nil
}

func (h *Handlers) MySubmissions(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	submissions, err := h.submissions.ByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, submissions)
	return nil
}

func (h *Handlers) SubmissionByID(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	submission, err := h.submissions.ByID(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie znalezione")
	}
	if err != nil {
		return err
	}
	if submission.UserID != principal.UserID && !principal.IsEditor() {
		return httpx.Forbidden("Brak dostępu do zgłoszenia")
	}
	httpx.WriteJSON(w, http.StatusOK, submission)
	return nil
}

func (h *Handlers) EditorSubmissions(w http.ResponseWriter, r *http.Request) error {
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	submissions, err := h.submissions.ByStatus(r.Context(), status)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, submissions)
	return nil
}

func (h *Handlers) EditorSubmission(w http.ResponseWriter, r *http.Request) error {
	submission, err := h.submissions.ByID(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie znalezione")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, submission)
	return nil
}

type reviewRequest struct {
	Approve       *bool   `json:"approve"`
	RejectionNote *string `json:"rejectionNote"`
	Action        string  `json:"action"`
}

func (h *Handlers) ReviewSubmission(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	approve := reviewApproval(payload)
	submission, err := h.submissions.Review(r.Context(), repo.ReviewInput{
		ID:            httpx.PathParam(r, "id"),
		Approve:       approve,
		RejectionNote: payload.RejectionNote,
		ReviewerID:    principal.UserID,
	})
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie znalezione")
	}
	if errors.Is(err, repo.ErrAlreadyReviewed) {
		return httpx.NewError(http.StatusConflict, "ALREADY_REVIEWED", "Zgłoszenie zostało już rozpatrzone")
	}
	if err != nil {
		return err
	}

	h.record(r, "submission", reviewAction(approve), model.NotificationRefs{SubmissionID: &submission.ID})
	h.notifySubmitter(r, submission, approve, principal)
	httpx.WriteJSON(w, http.StatusOK, submission)
	return nil
}

func reviewAction(approve bool) string {
	if approve {
		return "approve"
	}
	return "reject"
}

func featureAction(enabled bool) string {
	if enabled {
		return "feature"
	}
	return "unfeature"
}

func reviewApproval(payload reviewRequest) bool {
	if payload.Approve != nil {
		return *payload.Approve
	}
	switch strings.ToLower(strings.TrimSpace(payload.Action)) {
	case "reject":
		return false
	default:
		return true
	}
}

func (h *Handlers) notifySubmitter(r *http.Request, submission model.Submission, approve bool, principal auth.Principal) {
	title := "Zgłoszenie odrzucone"
	message := "Twoje zgłoszenie zostało odrzucone."
	if approve {
		title = "Zgłoszenie zaakceptowane"
		message = "Twoje zgłoszenie zostało zaakceptowane."
	}
	_, _ = h.notify.Notify(r.Context(), submission.UserID, model.NotificationPayload{
		Type:    "submission_reviewed",
		Title:   title,
		Message: message,
		Link:    stringPointer("/panel/zgloszenia"),
		Refs:    model.NotificationRefs{SubmissionID: &submission.ID},
		ActorID: &principal.UserID,
	})
}

func (h *Handlers) PostDraft(w http.ResponseWriter, r *http.Request) error {
	submission, err := h.submissions.ByID(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie znalezione")
	}
	if err != nil {
		return err
	}

	categories, err := h.content.Categories(r.Context())
	if err != nil {
		return err
	}

	category := pickCategory(categories)
	draft := model.PostDraft{
		Title:      submission.LocationName,
		Summary:    truncate(submission.Description, draftSummarySize),
		Content:    buildContent(submission),
		CategoryID: category.ID,
		Category:   category.Label,
		Severity:   defaultSeverity,
		Location:   submission.LocationName,
		Lat:        submission.Lat,
		Lng:        submission.Lng,
		ImageURL:   firstImage(submission.Images),
		Images:     submission.Images,
	}

	httpx.WriteJSON(w, http.StatusOK, model.PostDraftResponse{Submission: submission, SuggestedPost: draft})
	return nil
}

type publishRequest struct {
	Title          string                `json:"title"`
	Summary        string                `json:"summary"`
	Content        string                `json:"content"`
	CategoryID     string                `json:"categoryId"`
	Severity       string                `json:"severity"`
	Location       string                `json:"location"`
	Lat            float64               `json:"lat"`
	Lng            float64               `json:"lng"`
	ImageURL       *string               `json:"imageUrl"`
	IsBreaking     bool                  `json:"isBreaking"`
	IsLive         bool                  `json:"isLive"`
	Timeline       []model.TimelineEntry `json:"timeline"`
	LocalityTags   []string              `json:"localityTags"`
	SubmissionID   *string               `json:"submissionId"`
}

func (h *Handlers) PublishPost(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload publishRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Title) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Tytuł jest wymagany"})
	}
	if strings.TrimSpace(payload.CategoryID) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "categoryId", Message: "Kategoria jest wymagana"})
	}

	postID, err := h.posts.Create(r.Context(), repo.CreatePostInput{
		AuthorID:     principal.UserID,
		SubmissionID: payload.SubmissionID,
		Title:        strings.TrimSpace(payload.Title),
		Summary:      payload.Summary,
		Content:      payload.Content,
		CategoryID:   payload.CategoryID,
		Severity:     severityOr(payload.Severity),
		Location:     payload.Location,
		Lat:          payload.Lat,
		Lng:          payload.Lng,
		ImageURL:     payload.ImageURL,
		IsBreaking:   payload.IsBreaking,
		IsLive:       payload.IsLive,
		Timeline:     payload.Timeline,
		LocalitySlug: payload.LocalityTags,
	})
	if err != nil {
		return err
	}

	if payload.SubmissionID != nil && *payload.SubmissionID != "" {
		if err := h.submissions.MarkPublished(r.Context(), *payload.SubmissionID); err != nil {
			return err
		}
		h.record(r, "post", "publish", model.NotificationRefs{SubmissionID: payload.SubmissionID, PostID: &postID})
	}

	if h.aggregator != nil {
		if err := h.recordOwnMaterial(r.Context(), postID, payload); err != nil {
			log.Printf("moderacja: nie zapisano materiału redakcji w kolejce agregatora: %v", err)
		}
	}

	post, err := h.content.PostByID(r.Context(), postID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, post)
	return nil
}

// recordOwnMaterial keeps the post in the newsroom's own source, which is what
// the aggregator compares against so the same story is never published twice.
func (h *Handlers) recordOwnMaterial(ctx context.Context, postID string, payload publishRequest) error {
	source, err := h.aggregator.DeskSource(ctx)
	if err != nil {
		return err
	}

	locality := ""
	if len(payload.LocalityTags) > 0 {
		locality = payload.LocalityTags[0]
	}

	item := model.AggregatedItem{
		SourceID:    source.ID,
		ExternalID:  postID,
		URL:         "/artykuly/" + postID,
		Title:       strings.TrimSpace(payload.Title),
		Summary:     repo.TrimText(payload.Summary, 400),
		Content:     payload.Content,
		PublishedAt: time.Now().UTC(),
		Fingerprint: aggregator.Fingerprint(payload.Title),
		Status:      model.AggregatedApproved,
		PostID:      &postID,
	}
	if strings.TrimSpace(payload.CategoryID) != "" {
		category := strings.TrimSpace(payload.CategoryID)
		item.CategoryID = &category
	}
	if locality != "" {
		item.LocalitySlug = &locality
	}

	_, err = h.aggregator.SaveItem(ctx, item)
	return err
}

func severityOr(severity string) string {
	value := strings.ToLower(strings.TrimSpace(severity))
	switch value {
	case "low", "medium", "high", "critical":
		return value
	default:
		return defaultSeverity
	}
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…"
}

func buildContent(submission model.Submission) string {
	parts := []string{submission.Description}
	if submission.LocationName != "" {
		parts = append(parts, "Lokalizacja: "+submission.LocationName)
	}
	if submission.Date != "" {
		parts = append(parts, "Data zdarzenia: "+submission.Date+" "+submission.Time)
	}
	return strings.Join(parts, "\n\n")
}

func pickCategory(categories []model.Category) model.Category {
	if len(categories) == 0 {
		return model.Category{}
	}
	return categories[0]
}

func stringPointer(value string) *string {
	return &value
}

func firstImage(images []string) *string {
	if len(images) == 0 {
		return nil
	}
	return &images[0]
}

func (h *Handlers) EditorUsers(w http.ResponseWriter, r *http.Request) error {
	users, err := h.moderation.EditorUsers(r.Context(), h.submissions)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, users)
	return nil
}

func (h *Handlers) EditorOverview(w http.ResponseWriter, r *http.Request) error {
	overview, err := h.moderation.Overview(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, overview)
	return nil
}

func (h *Handlers) EditorSettings(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	settings, err := h.moderation.EditorSettings(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, settings)
	return nil
}

type settingsRequest struct {
	DisplayName        *string `json:"displayName"`
	NotifyOnSubmission *bool   `json:"notifyOnSubmission"`
	DefaultCategoryID  *string `json:"defaultCategoryId"`
	EmailSignature     *string `json:"emailSignature"`
}

func (h *Handlers) UpdateEditorSettings(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload settingsRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	settings, err := h.moderation.UpdateEditorSettings(r.Context(), repo.EditorSettingsInput{
		UserID:             principal.UserID,
		DisplayName:        payload.DisplayName,
		NotifyOnSubmission: payload.NotifyOnSubmission,
		DefaultCategoryID:  payload.DefaultCategoryID,
		EmailSignature:     payload.EmailSignature,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, settings)
	return nil
}
