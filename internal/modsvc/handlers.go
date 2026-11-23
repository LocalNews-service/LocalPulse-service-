// Package modsvc implementuje mikroserwis moderacji i zgłoszeń użytkowników.
package modsvc

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
	"github.com/localpulse/service/internal/validate"
)

// Handlers to warstwa HTTP serwisu moderacji.
type Handlers struct {
	submissions   *repo.Submissions
	moderation    *repo.Moderation
	notifications *repo.Notifications
	workflow      *repo.Workflow
	content       *repo.Content
	posts         *repo.Posts
}

// NewHandlers tworzy handlery moderacji.
func NewHandlers(
	submissions *repo.Submissions,
	moderation *repo.Moderation,
	notifications *repo.Notifications,
	workflow *repo.Workflow,
	content *repo.Content,
	posts *repo.Posts,
) *Handlers {
	return &Handlers{
		submissions:   submissions,
		moderation:    moderation,
		notifications: notifications,
		workflow:      workflow,
		content:       content,
		posts:         posts,
	}
}

type submissionRequest struct {
	Name         string   `json:"name"`
	Email        string   `json:"email"`
	Phone        string   `json:"phone"`
	LocationName string   `json:"locationName"`
	Lat          float64  `json:"lat"`
	Lng          float64  `json:"lng"`
	Description  string   `json:"description"`
	Date         string   `json:"date"`
	Time         string   `json:"time"`
	Images       []string `json:"images"`
}

// CreateSubmission obsługuje POST /submissions.
func (h *Handlers) CreateSubmission(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())

	var payload submissionRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Required("name", payload.Name, 2, "Imię musi mieć minimum 2 znaki")
	errors.Email("email", payload.Email)
	errors.Required("phone", payload.Phone, 9, "Telefon musi mieć minimum 9 znaków")
	errors.Required("locationName", payload.LocationName, 3, "Opisz miejsce zdarzenia")
	errors.Required("description", payload.Description, 10, "Opis musi mieć minimum 10 znaków")
	errors.Required("date", payload.Date, 1, "Podaj datę zdarzenia")
	errors.Required("time", payload.Time, 1, "Podaj godzinę zdarzenia")
	if !errors.Empty() {
		return &httpx.APIError{
			Status:  http.StatusBadRequest,
			Code:    "VALIDATION_ERROR",
			Message: "Błąd walidacji zgłoszenia",
			Details: toDetails(errors),
		}
	}

	submission, err := h.submissions.Create(r.Context(), repo.CreateInput{
		UserID:       principal.UserID,
		Name:         payload.Name,
		Email:        payload.Email,
		Phone:        payload.Phone,
		LocationName: payload.LocationName,
		Lat:          payload.Lat,
		Lng:          payload.Lng,
		Description:  payload.Description,
		OccurredAt:   parseOccurredAt(payload.Date, payload.Time),
		Images:       payload.Images,
	})
	if err != nil {
		return err
	}

	userID := principal.UserID
	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity: "SUBMISSION", Action: "CREATED", UserID: &userID,
		SubmissionID: &submission.ID,
		Note:         ptr("Nowe zgłoszenie: " + submission.LocationName),
	})
	_ = h.workflow.NotifyEditors(r.Context(), repo.Notification{
		ActorID: &userID, Type: "SUBMISSION_RECEIVED",
		Title:        "Nowe zgłoszenie od użytkownika",
		Message:      submission.Name + " zgłosił(a): " + submission.LocationName,
		Link:         ptr("/editor/submissions?status=PENDING"),
		SubmissionID: &submission.ID,
	})

	httpx.WriteJSON(w, http.StatusCreated, submission)
	return nil
}

// MySubmissions obsługuje GET /submissions/mine.
func (h *Handlers) MySubmissions(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	submissions, err := h.submissions.ByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, submissions)
	return nil
}

// Submission obsługuje GET /submissions/{id}.
func (h *Handlers) Submission(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	submission, err := h.submissions.ByID(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if submission.UserID != principal.UserID && !principal.IsEditor() {
		return httpx.Forbidden("Brak dostępu")
	}
	httpx.WriteJSON(w, http.StatusOK, submission)
	return nil
}

// EditorSubmissions obsługuje GET /editor/submissions.
func (h *Handlers) EditorSubmissions(w http.ResponseWriter, r *http.Request) error {
	submissions, err := h.submissions.ByStatus(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, submissions)
	return nil
}

type reviewRequest struct {
	Action        string  `json:"action"`
	RejectionNote *string `json:"rejectionNote"`
}

// ReviewSubmission obsługuje POST /editor/submissions/{id}/review.
func (h *Handlers) ReviewSubmission(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.Action != "approve" && payload.Action != "reject" {
		return httpx.BadRequest("Nieprawidłowe dane", httpx.FieldDetail{Field: "action", Message: "Dozwolone akcje: approve, reject"})
	}

	id := httpx.PathParam(r, "id")
	existing, err := h.submissions.ByID(r.Context(), id)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}

	updated, err := h.submissions.Review(r.Context(), repo.ReviewInput{
		ID: id, Approve: payload.Action == "approve",
		RejectionNote: payload.RejectionNote, ReviewerID: principal.UserID,
	})
	if errors.Is(err, repo.ErrAlreadyReviewed) {
		return httpx.NewError(http.StatusBadRequest, "ALREADY_REVIEWED", "To zgłoszenie zostało już rozpatrzone")
	}
	if err != nil {
		return err
	}

	editorID := principal.UserID
	userID := existing.UserID
	action := "REJECTED"
	notificationType := "SUBMISSION_REJECTED"
	title := "Zgłoszenie odrzucone"
	message := derefOr(updated.RejectionNote, "Redakcja odrzuciła zgłoszenie.")
	if payload.Action == "approve" {
		action = "APPROVED"
		notificationType = "SUBMISSION_APPROVED"
		title = "Zgłoszenie zatwierdzone"
		message = "Redakcja zatwierdziła Twoje zgłoszenie. Teraz może powstać z niego artykuł."
	}

	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity: "SUBMISSION", Action: action, UserID: &userID, EditorID: &editorID,
		SubmissionID: &id, Note: &message,
	})
	_ = h.workflow.Notify(r.Context(), repo.Notification{
		UserID: userID, ActorID: &editorID, Type: notificationType,
		Title: title, Message: message, Link: ptr("/user/history/" + id), SubmissionID: &id,
	})

	httpx.WriteJSON(w, http.StatusOK, updated)
	return nil
}

// EditorOverview obsługuje GET /editor/overview.
func (h *Handlers) EditorOverview(w http.ResponseWriter, r *http.Request) error {
	overview, err := h.moderation.Overview(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, overview)
	return nil
}

// EditorUsers obsługuje GET /editor/users.
func (h *Handlers) EditorUsers(w http.ResponseWriter, r *http.Request) error {
	users, err := h.moderation.EditorUsers(r.Context(), h.submissions)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, users)
	return nil
}

type classifiedRequest struct {
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Category     string  `json:"category"`
	Price        *string `json:"price"`
	Location     string  `json:"location"`
	ContactPhone *string `json:"contactPhone"`
	ContactEmail *string `json:"contactEmail"`
}

// CreateClassified obsługuje POST /classifieds.
func (h *Handlers) CreateClassified(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload classifiedRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Required("title", payload.Title, 5, "Tytuł musi mieć minimum 5 znaków")
	errors.MaxLength("title", payload.Title, 120, "Tytuł jest za długi")
	errors.Required("description", payload.Description, 20, "Opis musi mieć minimum 20 znaków")
	errors.Required("category", payload.Category, 2, "Kategoria jest wymagana")
	errors.Required("location", payload.Location, 2, "Miejscowość jest wymagana")
	if !errors.Empty() {
		return &httpx.APIError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "Błąd walidacji", Details: toDetails(errors)}
	}

	item, err := h.moderation.CreateClassified(r.Context(), repo.CreateClassifiedInput{
		UserID: principal.UserID, Title: payload.Title, Description: payload.Description,
		Category: payload.Category, Price: payload.Price, Location: payload.Location,
		ContactPhone: payload.ContactPhone, ContactEmail: payload.ContactEmail,
	})
	if err != nil {
		return err
	}

	userID := principal.UserID
	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity: "CLASSIFIED", Action: "CREATED", UserID: &userID,
		ClassifiedID: &item.ID, Note: ptr("Nowe ogłoszenie: " + item.Title),
	})
	_ = h.workflow.NotifyEditors(r.Context(), repo.Notification{
		ActorID: &userID, Type: "CLASSIFIED_RECEIVED", Title: "Nowe ogłoszenie do moderacji",
		Message: item.Title, Link: ptr("/editor/classifieds?status=PENDING"), ClassifiedID: &item.ID,
	})

	httpx.WriteJSON(w, http.StatusCreated, item)
	return nil
}

// MyClassifieds obsługuje GET /classifieds/mine.
func (h *Handlers) MyClassifieds(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	items, err := h.moderation.ClassifiedsByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// PublicClassifieds obsługuje GET /classifieds.
func (h *Handlers) PublicClassifieds(w http.ResponseWriter, r *http.Request) error {
	featured := r.URL.Query().Get("featured") == "1"
	limit := 50
	if featured {
		limit = 10
	}
	items, err := h.moderation.Classifieds(r.Context(), "", true, limit)
	if err != nil {
		return err
	}
	if featured {
		filtered := items[:0]
		for _, item := range items {
			if item.IsFeatured {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// EditorClassifieds obsługuje GET /editor/classifieds.
func (h *Handlers) EditorClassifieds(w http.ResponseWriter, r *http.Request) error {
	items, err := h.moderation.Classifieds(r.Context(), r.URL.Query().Get("status"), false, 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// ReviewClassified obsługuje POST /editor/classifieds/{id}/review.
func (h *Handlers) ReviewClassified(w http.ResponseWriter, r *http.Request) error {
	return h.reviewContent(w, r, "CLASSIFIED")
}

// ReviewBusiness obsługuje POST /editor/businesses/{id}/review.
func (h *Handlers) ReviewBusiness(w http.ResponseWriter, r *http.Request) error {
	return h.reviewContent(w, r, "BUSINESS")
}

func (h *Handlers) reviewContent(w http.ResponseWriter, r *http.Request, entity string) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.Action != "approve" && payload.Action != "reject" {
		return httpx.BadRequest("Nieprawidłowe dane", httpx.FieldDetail{Field: "action", Message: "Dozwolone akcje: approve, reject"})
	}

	id := httpx.PathParam(r, "id")
	approve := payload.Action == "approve"
	editorID := principal.UserID

	if entity == "CLASSIFIED" {
		item, err := h.moderation.ReviewClassified(r.Context(), id, approve, payload.RejectionNote, editorID)
		if errors.Is(err, repo.ErrNotFound) {
			return httpx.NotFound("Nie znaleziono")
		}
		if err != nil {
			return err
		}
		action, notificationType := "REJECTED", "CLASSIFIED_REJECTED"
		title, message := "Ogłoszenie odrzucone", derefOr(item.RejectionNote, "Redakcja odrzuciła ogłoszenie.")
		link := "/user/classifieds"
		if approve {
			action, notificationType = "APPROVED", "CLASSIFIED_APPROVED"
			title, message = "Ogłoszenie opublikowane", "Twoje ogłoszenie „"+item.Title+"” jest widoczne w serwisie."
			link = "/ogloszenia/przegladaj"
		}
		userID := item.UserID
		_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
			Entity: "CLASSIFIED", Action: action, UserID: &userID, EditorID: &editorID,
			ClassifiedID: &id, Note: &message,
		})
		_ = h.workflow.Notify(r.Context(), repo.Notification{
			UserID: userID, ActorID: &editorID, Type: notificationType, Title: title,
			Message: message, Link: &link, ClassifiedID: &id,
		})
		httpx.WriteJSON(w, http.StatusOK, item)
		return nil
	}

	item, err := h.moderation.ReviewBusiness(r.Context(), id, approve, payload.RejectionNote, editorID)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Nie znaleziono")
	}
	if err != nil {
		return err
	}
	action, notificationType := "REJECTED", "BUSINESS_REJECTED"
	title, message := "Firma odrzucona", derefOr(item.RejectionNote, "Redakcja odrzuciła wizytówkę firmy.")
	link := "/user/business"
	if approve {
		action, notificationType = "APPROVED", "BUSINESS_APPROVED"
		title, message = "Firma opublikowana", "Wizytówka „"+item.Name+"” jest widoczna w katalogu firm."
		link = "/katalog-firm/przegladaj"
	}
	userID := item.UserID
	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity: "BUSINESS", Action: action, UserID: &userID, EditorID: &editorID,
		BusinessListingID: &id, Note: &message,
	})
	_ = h.workflow.Notify(r.Context(), repo.Notification{
		UserID: userID, ActorID: &editorID, Type: notificationType, Title: title,
		Message: message, Link: &link, BusinessListingID: &id,
	})
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

// PatchClassified obsługuje PATCH /editor/classifieds/{id}.
func (h *Handlers) PatchClassified(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		IsFeatured *bool `json:"isFeatured"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.IsFeatured == nil {
		return httpx.BadRequest("Nieprawidłowe dane", httpx.FieldDetail{Field: "isFeatured", Message: "Brak pola isFeatured"})
	}
	item, err := h.moderation.SetClassifiedFeatured(r.Context(), httpx.PathParam(r, "id"), *payload.IsFeatured)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Nie znaleziono")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

// PatchBusiness obsługuje PATCH /editor/businesses/{id}.
func (h *Handlers) PatchBusiness(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		IsPromoted *bool `json:"isPromoted"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.IsPromoted == nil {
		return httpx.BadRequest("Nieprawidłowe dane", httpx.FieldDetail{Field: "isPromoted", Message: "Brak pola isPromoted"})
	}
	item, err := h.moderation.SetBusinessPromoted(r.Context(), httpx.PathParam(r, "id"), *payload.IsPromoted)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Nie znaleziono")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

type businessRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Address     string  `json:"address"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Website     *string `json:"website"`
}

// CreateBusiness obsługuje POST /businesses.
func (h *Handlers) CreateBusiness(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload businessRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Required("name", payload.Name, 2, "Nazwa firmy jest wymagana")
	errors.Required("description", payload.Description, 20, "Opis musi mieć minimum 20 znaków")
	errors.Required("category", payload.Category, 2, "Branża jest wymagana")
	errors.Required("address", payload.Address, 5, "Adres jest wymagany")
	if payload.Website != nil {
		errors.URL("website", *payload.Website)
	}
	if !errors.Empty() {
		return &httpx.APIError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "Błąd walidacji", Details: toDetails(errors)}
	}

	item, err := h.moderation.CreateBusiness(r.Context(), repo.CreateBusinessInput{
		UserID: principal.UserID, Name: payload.Name, Description: payload.Description,
		Category: payload.Category, Address: payload.Address, Phone: payload.Phone,
		Email: payload.Email, Website: payload.Website,
	})
	if err != nil {
		return err
	}

	userID := principal.UserID
	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity: "BUSINESS", Action: "CREATED", UserID: &userID,
		BusinessListingID: &item.ID, Note: ptr("Nowa firma: " + item.Name),
	})
	_ = h.workflow.NotifyEditors(r.Context(), repo.Notification{
		ActorID: &userID, Type: "BUSINESS_RECEIVED", Title: "Nowa firma do moderacji",
		Message: item.Name, Link: ptr("/editor/business?status=PENDING"), BusinessListingID: &item.ID,
	})

	httpx.WriteJSON(w, http.StatusCreated, item)
	return nil
}

// MyBusinesses obsługuje GET /businesses/mine.
func (h *Handlers) MyBusinesses(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	items, err := h.moderation.BusinessesByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// PublicBusinesses obsługuje GET /businesses.
func (h *Handlers) PublicBusinesses(w http.ResponseWriter, r *http.Request) error {
	promoted := r.URL.Query().Get("promoted") == "1"
	limit := 50
	if promoted {
		limit = 10
	}
	items, err := h.moderation.Businesses(r.Context(), "", true, limit)
	if err != nil {
		return err
	}
	if promoted {
		filtered := items[:0]
		for _, item := range items {
			if item.IsPromoted {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// EditorBusinesses obsługuje GET /editor/businesses.
func (h *Handlers) EditorBusinesses(w http.ResponseWriter, r *http.Request) error {
	items, err := h.moderation.Businesses(r.Context(), r.URL.Query().Get("status"), false, 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// Notifications obsługuje GET /notifications.
func (h *Handlers) Notifications(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	query := r.URL.Query()
	unreadOnly := query.Get("unreadOnly") == "1" || query.Get("unreadOnly") == "true"
	limit := 20
	if raw := query.Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 1 && parsed <= 50 {
			limit = parsed
		}
	}
	list, err := h.notifications.List(r.Context(), principal.UserID, unreadOnly, limit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, list)
	return nil
}

// MarkNotificationRead obsługuje PATCH /notifications/{id}/read.
func (h *Handlers) MarkNotificationRead(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	item, err := h.notifications.MarkRead(r.Context(), principal.UserID, httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Powiadomienie nie istnieje")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, item)
	return nil
}

// MarkAllNotificationsRead obsługuje PATCH /notifications/read-all.
func (h *Handlers) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	if err := h.notifications.MarkAllRead(r.Context(), principal.UserID); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// EditorPosts obsługuje GET /editor/posts.
func (h *Handlers) EditorPosts(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.content.Posts(r.Context(), r.URL.Query().Get("category"), "")
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, posts)
	return nil
}

type postRequest struct {
	Title        string               `json:"title"`
	Summary      string               `json:"summary"`
	Content      string               `json:"content"`
	CategoryID   string               `json:"categoryId"`
	Severity     string               `json:"severity"`
	Location     string               `json:"location"`
	Lat          float64              `json:"lat"`
	Lng          float64              `json:"lng"`
	ImageURL     *string              `json:"imageUrl"`
	IsBreaking   bool                 `json:"isBreaking"`
	IsLive       bool                 `json:"isLive"`
	SubmissionID *string              `json:"submissionId"`
	LocalitySlug []string             `json:"localitySlugs"`
	Timeline     []model.TimelineEntry `json:"timeline"`
}

// CreatePost obsługuje POST /editor/posts.
func (h *Handlers) CreatePost(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload postRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Required("title", payload.Title, 5, "Tytuł musi mieć minimum 5 znaków")
	errors.Required("summary", payload.Summary, 10, "Lead musi mieć minimum 10 znaków")
	errors.Required("content", payload.Content, 20, "Treść musi mieć minimum 20 znaków")
	errors.Required("categoryId", payload.CategoryID, 1, "Kategoria jest wymagana")
	errors.Required("location", payload.Location, 2, "Lokalizacja jest wymagana")
	errors.OneOf("severity", payload.Severity, []string{"low", "medium", "high", "critical"}, "Nieprawidłowa waga zdarzenia")
	if !errors.Empty() {
		return &httpx.APIError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "Błąd walidacji artykułu", Details: toDetails(errors)}
	}

	var submission *model.Submission
	if payload.SubmissionID != nil {
		found, err := h.submissions.ByID(r.Context(), *payload.SubmissionID)
		if errors.Is(err, repo.ErrNotFound) {
			return httpx.NotFound("Zgłoszenie nie istnieje")
		}
		if err != nil {
			return err
		}
		if found.StatusCode != "APPROVED" && found.StatusCode != "PUBLISHED" {
			return httpx.NewError(http.StatusBadRequest, "SUBMISSION_NOT_APPROVED", "Zgłoszenie musi być zatwierdzone przed publikacją")
		}
		submission = &found
	}

	imageURL := payload.ImageURL
	if imageURL == nil && submission != nil && len(submission.Images) > 0 {
		imageURL = &submission.Images[0]
	}

	postID, err := h.posts.Create(r.Context(), repo.CreatePostInput{
		AuthorID: principal.UserID, SubmissionID: payload.SubmissionID, Title: payload.Title,
		Summary: payload.Summary, Content: payload.Content, CategoryID: payload.CategoryID,
		Severity: payload.Severity, Location: payload.Location, Lat: payload.Lat, Lng: payload.Lng,
		ImageURL: imageURL, IsBreaking: payload.IsBreaking, IsLive: payload.IsLive,
		Timeline: payload.Timeline, LocalitySlug: payload.LocalitySlug,
	})
	if err != nil {
		return err
	}

	post, err := h.content.PostByID(r.Context(), postID)
	if err != nil {
		return err
	}

	if len(payload.LocalitySlug) == 0 {
		if localities, err := h.content.Localities(r.Context()); err == nil {
			text := strings.Join([]string{payload.Title, payload.Summary, payload.Content, payload.Location}, " ")
			_ = h.posts.TagLocalities(r.Context(), postID, localities, text)
		}
	}

	if submission != nil {
		_ = h.submissions.MarkPublished(r.Context(), submission.ID)
		editorID := principal.UserID
		userID := submission.UserID
		_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
			Entity: "POST", Action: "PUBLISHED", UserID: &userID, EditorID: &editorID,
			SubmissionID: &submission.ID, PostID: &postID, Note: ptr("Opublikowano artykuł: " + post.Title),
		})
		_ = h.workflow.Notify(r.Context(), repo.Notification{
			UserID: userID, ActorID: &editorID, Type: "POST_PUBLISHED",
			Title: "Twoje zgłoszenie jest już artykułem",
			Message: "Redakcja opublikowała artykuł: " + post.Title,
			Link: ptr("/artykuly/" + post.Slug), SubmissionID: &submission.ID, PostID: &postID,
		})
	}

	httpx.WriteJSON(w, http.StatusCreated, post)
	return nil
}

// EditorSettings obsługuje GET /editor/settings.
func (h *Handlers) EditorSettings(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	settings, err := h.moderation.EditorSettings(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, settings)
	return nil
}

// UpdateEditorSettings obsługuje PATCH /editor/settings.
func (h *Handlers) UpdateEditorSettings(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload struct {
		DisplayName        *string `json:"displayName"`
		NotifyOnSubmission *bool   `json:"notifyOnSubmission"`
		DefaultCategoryID  *string `json:"defaultCategoryId"`
		EmailSignature     *string `json:"emailSignature"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	settings, err := h.moderation.UpdateEditorSettings(r.Context(), repo.EditorSettingsInput{
		UserID: principal.UserID, DisplayName: payload.DisplayName,
		NotifyOnSubmission: payload.NotifyOnSubmission, DefaultCategoryID: payload.DefaultCategoryID,
		EmailSignature: payload.EmailSignature,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, settings)
	return nil
}

// SubmissionDraft obsługuje GET /editor/submissions/{id}/post-draft.
func (h *Handlers) SubmissionDraft(w http.ResponseWriter, r *http.Request) error {
	submission, err := h.submissions.ByID(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Zgłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}

	response := model.PostDraftResponse{Submission: submission}
	response.SuggestedPost.Title = truncate(submission.Description, 120)
	response.SuggestedPost.Summary = truncate(submission.Description, 280)
	response.SuggestedPost.Content = submission.Description
	response.SuggestedPost.CategoryID = "accident"
	response.SuggestedPost.Severity = "medium"
	response.SuggestedPost.Location = submission.LocationName
	response.SuggestedPost.Lat = submission.Lat
	response.SuggestedPost.Lng = submission.Lng
	if len(submission.Images) > 0 {
		response.SuggestedPost.ImageURL = submission.Images[0]
	}
	response.SuggestedPost.SubmissionID = submission.ID

	httpx.WriteJSON(w, http.StatusOK, response)
	return nil
}

func parseOccurredAt(date, clock string) time.Time {
	if parsed, err := time.Parse("2006-01-02T15:04", date+"T"+clock); err == nil {
		return parsed
	}
	return time.Now()
}

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func ptr(value string) *string { return &value }

func derefOr(value *string, fallback string) string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return fallback
	}
	return *value
}

func toDetails(errors *validate.Errors) []httpx.FieldDetail {
	details := make([]httpx.FieldDetail, 0, len(errors.Items()))
	for _, item := range errors.Items() {
		details = append(details, httpx.FieldDetail{Field: item.Field, Message: item.Message})
	}
	return details
}
