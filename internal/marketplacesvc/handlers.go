// Package marketplacesvc implementuje mikroserwis ogłoszeń lokalnych.
package marketplacesvc

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/marketplacerepo"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
	"github.com/localpulse/service/internal/validate"
)

// Handlers to warstwa HTTP serwisu ogłoszeń.
type Handlers struct {
	ads      *marketplacerepo.Repo
	workflow *repo.Workflow
}

// NewHandlers tworzy handlery ogłoszeń.
func NewHandlers(ads *marketplacerepo.Repo, workflow *repo.Workflow) *Handlers {
	return &Handlers{ads: ads, workflow: workflow}
}

var (
	adTypes     = []string{"SELL", "BUY", "COMMUNITY"}
	adStatuses  = []string{"ACTIVE", "RESERVED", "SOLD", "HIDDEN"}
	conditions  = []string{"NEW", "USED_LIKE_NEW", "USED_GOOD", "USED_FAIR", "DAMAGED", "NOT_APPLICABLE"}
	reportCauses = []string{"SPAM", "FRAUD", "ILLEGAL_CONTENT", "DUPLICATE"}
)

// Categories obsługuje GET /marketplace/categories.
func (h *Handlers) Categories(w http.ResponseWriter, r *http.Request) error {
	if err := h.ads.EnsureCategories(r.Context()); err != nil {
		return err
	}
	categories, err := h.ads.Categories(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, categories)
	return nil
}

// CreateCategory obsługuje POST /editor/marketplace/categories.
func (h *Handlers) CreateCategory(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if len(strings.TrimSpace(payload.Name)) < 2 {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "name", Message: "Nazwa kategorii jest wymagana"})
	}
	icon := payload.Icon
	if icon == "" {
		icon = "Tag"
	}
	category, err := h.ads.CreateCategory(r.Context(), strings.TrimSpace(payload.Name), icon)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, category)
	return nil
}

// ListAds obsługuje GET /marketplace/ads oraz /editor/marketplace/ads.
func (h *Handlers) ListAds(w http.ResponseWriter, r *http.Request) error {
	principal, authenticated := auth.PrincipalFrom(r.Context())
	query := r.URL.Query()

	filters := marketplacerepo.Filters{
		Type:       query.Get("type"),
		CategoryID: query.Get("category"),
		City:       query.Get("city"),
		Condition:  query.Get("condition"),
		Search:     strings.TrimSpace(query.Get("search")),
		HasImage:   query.Get("hasImage") == "true",
		SortBy:     query.Get("sortBy"),
		Limit:      atoiOr(query.Get("limit"), 60),
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}
	page := atoiOr(query.Get("page"), 1)
	if page < 1 {
		page = 1
	}
	filters.Offset = (page - 1) * filters.Limit

	if raw := query.Get("status"); raw != "" && authenticated && principal.IsEditor() {
		filters.Status = raw
	}
	if raw := query.Get("minPrice"); raw != "" {
		if value, err := strconv.ParseFloat(raw, 64); err == nil {
			filters.MinPrice = &value
		}
	}
	if raw := query.Get("maxPrice"); raw != "" {
		if value, err := strconv.ParseFloat(raw, 64); err == nil {
			filters.MaxPrice = &value
		}
	}
	if raw := query.Get("userLat"); raw != "" {
		if value, err := strconv.ParseFloat(raw, 64); err == nil {
			filters.UserLat = &value
		}
	}
	if raw := query.Get("userLng"); raw != "" {
		if value, err := strconv.ParseFloat(raw, 64); err == nil {
			filters.UserLng = &value
		}
	}
	if raw := query.Get("radius"); raw != "" {
		if value, err := strconv.ParseFloat(raw, 64); err == nil {
			filters.Radius = &value
		}
	}

	ads, total, err := h.ads.List(r.Context(), filters)
	if err != nil {
		return err
	}

	totalPages := 0
	if filters.Limit > 0 {
		totalPages = (total + filters.Limit - 1) / filters.Limit
	}
	httpx.WriteJSON(w, http.StatusOK, model.MarketplaceAdList{
		Data: ads,
		Pagination: model.MarketplacePagination{
			Total: total, Page: page, Limit: filters.Limit, TotalPages: totalPages,
		},
	})
	return nil
}

// MyAds obsługuje GET /marketplace/ads/mine.
func (h *Handlers) MyAds(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	ads, _, err := h.ads.List(r.Context(), marketplacerepo.Filters{OwnerUserID: principal.UserID, Limit: 200})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, ads)
	return nil
}

// Autocomplete obsługuje GET /marketplace/ads/autocomplete.
func (h *Handlers) Autocomplete(w http.ResponseWriter, r *http.Request) error {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		httpx.WriteJSON(w, http.StatusOK, []string{})
		return nil
	}
	suggestions, err := h.ads.Autocomplete(r.Context(), query)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, suggestions)
	return nil
}

// Ad obsługuje GET /marketplace/ads/{id}.
func (h *Handlers) Ad(w http.ResponseWriter, r *http.Request) error {
	principal, authenticated := auth.PrincipalFrom(r.Context())
	ad, err := h.ads.ByID(r.Context(), httpx.PathParam(r, "id"))
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if ad.Status == "HIDDEN" && (!authenticated || (!principal.IsEditor() && principal.UserID != ad.UserID)) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}

	if err := h.ads.IncrementViews(r.Context(), ad.ID); err != nil {
		return err
	}
	ad.Views++

	comments, err := h.ads.Comments(r.Context(), ad.ID, 20)
	if err != nil {
		return err
	}
	ad.Comments = comments

	similar, err := h.ads.Similar(r.Context(), ad.ID, ad.CategoryID, 4)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, model.MarketplaceAdDetail{Data: ad, SimilarAds: similar})
	return nil
}

type adRequest struct {
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	Price             float64  `json:"price"`
	IsNegotiable      bool     `json:"isNegotiable"`
	Condition         string   `json:"condition"`
	City              string   `json:"city"`
	Lat               *float64 `json:"lat"`
	Lng               *float64 `json:"lng"`
	CategoryID        string   `json:"categoryId"`
	CategoryName      string   `json:"categoryName"`
	Subcategory       *string  `json:"subcategory"`
	Type              string   `json:"type"`
	Status            string   `json:"status"`
	VideoURL          *string  `json:"videoUrl"`
	PickupPersonal    *bool    `json:"pickupPersonal"`
	ShippingAvailable *bool    `json:"shippingAvailable"`
	Tags              []string `json:"tags"`
	Images            []string `json:"images"`
	PromotionPlan     *string  `json:"promotionPlan"`
	IsPromoted        *bool    `json:"isPromoted"`
}

// CreateAd obsługuje POST /marketplace/ads.
func (h *Handlers) CreateAd(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload adRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Required("title", payload.Title, 5, "Tytuł musi mieć minimum 5 znaków")
	errors.MaxLength("title", payload.Title, 120, "Tytuł jest za długi")
	errors.Required("description", payload.Description, 20, "Opis musi mieć minimum 20 znaków")
	errors.Required("city", payload.City, 2, "Miejscowość jest wymagana")
	errors.OneOf("type", payload.Type, adTypes, "Nieprawidłowy typ ogłoszenia")
	errors.OneOf("condition", payload.Condition, conditions, "Nieprawidłowy stan")
	if payload.Price < 0 {
		errors.Add("price", "Cena nie może być ujemna")
	}
	if !errors.Empty() {
		return &httpx.APIError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: "Błąd walidacji ogłoszenia", Details: toDetails(errors)}
	}

	categoryID, err := h.ads.ResolveCategory(r.Context(), payload.CategoryID, payload.CategoryName)
	if err != nil {
		return err
	}

	lat, lng := payload.Lat, payload.Lng
	if lat == nil || lng == nil {
		cityLat, cityLng := model.CoordinatesForCity(payload.City)
		lat, lng = &cityLat, &cityLng
	}

	adType := payload.Type
	if adType == "" {
		adType = "SELL"
	}
	condition := payload.Condition
	if condition == "" {
		if adType == "COMMUNITY" {
			condition = "NOT_APPLICABLE"
		} else {
			condition = "USED_GOOD"
		}
	}

	var promotedUntil *time.Time
	if payload.PromotionPlan != nil && *payload.PromotionPlan != "" {
		until := model.PromotionEnd(*payload.PromotionPlan, time.Now())
		promotedUntil = &until
	}

	ad, err := h.ads.Create(r.Context(), marketplacerepo.CreateInput{
		UserID: principal.UserID, Title: payload.Title, Description: payload.Description,
		Price: payload.Price, IsNegotiable: payload.IsNegotiable, Condition: condition,
		City: payload.City, Lat: lat, Lng: lng, CategoryID: categoryID, Subcategory: payload.Subcategory,
		Type: adType, VideoURL: payload.VideoURL,
		PickupPersonal: boolOr(payload.PickupPersonal, true),
		ShippingAvailable: boolOr(payload.ShippingAvailable, false),
		Tags: generateTags(payload.Tags, payload.Title), IsPromoted: payload.PromotionPlan != nil,
		PromotionPlan: payload.PromotionPlan, PromotedUntil: promotedUntil, Images: payload.Images,
	})
	if err != nil {
		return err
	}

	actorID := principal.UserID
	_ = h.workflow.NotifyEditors(r.Context(), repo.Notification{
		ActorID: &actorID, Type: "SYSTEM", Title: "Nowe ogłoszenie w marketplace",
		Message: ad.Title, Link: ptr("/ads/" + ad.ID),
	})

	httpx.WriteJSON(w, http.StatusCreated, ad)
	return nil
}

// UpdateAd obsługuje PUT /marketplace/ads/{id}.
func (h *Handlers) UpdateAd(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	id := httpx.PathParam(r, "id")

	existing, err := h.ads.ByID(r.Context(), id)
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if existing.UserID != principal.UserID && !principal.IsEditor() {
		return httpx.Forbidden("Brak dostępu")
	}

	var payload adRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	update := marketplacerepo.UpdateInput{
		IsNegotiable:      &payload.IsNegotiable,
		PickupPersonal:    payload.PickupPersonal,
		ShippingAvailable: payload.ShippingAvailable,
		IsPromoted:        payload.IsPromoted,
	}
	if payload.Title != "" {
		update.Title = &payload.Title
	}
	if payload.Description != "" {
		update.Description = &payload.Description
	}
	if payload.Price > 0 {
		update.Price = &payload.Price
	}
	if payload.Condition != "" {
		update.Condition = &payload.Condition
	}
	if payload.City != "" {
		update.City = &payload.City
	}
	update.Lat, update.Lng = payload.Lat, payload.Lng
	if payload.Subcategory != nil {
		update.Subcategory = payload.Subcategory
	}
	if payload.Type != "" {
		update.Type = &payload.Type
	}
	if payload.Status != "" {
		update.Status = &payload.Status
	}
	if payload.VideoURL != nil {
		update.VideoURL = payload.VideoURL
	}
	if len(payload.Tags) > 0 {
		update.Tags = payload.Tags
	}
	if payload.Images != nil {
		update.Images = payload.Images
		update.ReplaceImages = true
	}
	if payload.CategoryID != "" || payload.CategoryName != "" {
		categoryID, err := h.ads.ResolveCategory(r.Context(), payload.CategoryID, payload.CategoryName)
		if err != nil {
			return err
		}
		update.CategoryID = &categoryID
	}

	ad, err := h.ads.Update(r.Context(), id, update)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, ad)
	return nil
}

// DeleteAd obsługuje DELETE /marketplace/ads/{id}.
func (h *Handlers) DeleteAd(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	id := httpx.PathParam(r, "id")

	existing, err := h.ads.ByID(r.Context(), id)
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if existing.UserID != principal.UserID && !principal.IsEditor() {
		return httpx.Forbidden("Brak dostępu")
	}
	if err := h.ads.Delete(r.Context(), id); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// ReserveAd obsługuje POST /marketplace/ads/{id}/reserve.
func (h *Handlers) ReserveAd(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	id := httpx.PathParam(r, "id")

	ad, err := h.ads.ByID(r.Context(), id)
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}

	next := "RESERVED"
	if ad.Status == "RESERVED" {
		next = "ACTIVE"
	}
	updated, err := h.ads.SetStatus(r.Context(), id, next)
	if err != nil {
		return err
	}

	if ad.UserID != principal.UserID {
		actorID := principal.UserID
		title := "Oferta została zarezerwowana"
		if next == "ACTIVE" {
			title = "Rezerwacja została anulowana"
		}
		_ = h.workflow.Notify(r.Context(), repo.Notification{
			UserID: ad.UserID, ActorID: &actorID, Type: "SYSTEM",
			Title: title, Message: ad.Title, Link: ptr("/ads/" + ad.ID),
		})
	}

	httpx.WriteJSON(w, http.StatusOK, updated)
	return nil
}

// PromoteAd obsługuje POST /marketplace/ads/{id}/promote.
func (h *Handlers) PromoteAd(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	id := httpx.PathParam(r, "id")

	existing, err := h.ads.ByID(r.Context(), id)
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if existing.UserID != principal.UserID && !principal.IsEditor() {
		return httpx.Forbidden("Brak dostępu")
	}

	var payload struct {
		Plan string `json:"plan"`
	}
	_ = httpx.DecodeJSON(r, &payload)
	if payload.Plan == "" {
		payload.Plan = "VIP_30D"
	}

	ad, err := h.ads.SetPromotion(r.Context(), id, payload.Plan, model.PromotionEnd(payload.Plan, time.Now()))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, ad)
	return nil
}

// Favorites obsługuje GET /marketplace/favorites.
func (h *Handlers) Favorites(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	ads, err := h.ads.Favorites(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, ads)
	return nil
}

// ToggleFavorite obsługuje POST /marketplace/ads/{id}/favorite.
func (h *Handlers) ToggleFavorite(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	isFavorite, err := h.ads.ToggleFavorite(r.Context(), principal.UserID, httpx.PathParam(r, "id"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"isFavorite": isFavorite})
	return nil
}

type messageRequest struct {
	ReceiverID *string `json:"receiverId"`
	AdID       *string `json:"adId"`
	Message    string  `json:"message"`
	ImageURL   *string `json:"imageUrl"`
}

// SendMessage obsługuje POST /marketplace/messages.
func (h *Handlers) SendMessage(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload messageRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Message) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "message", Message: "Wiadomość nie może być pusta"})
	}

	receiverID := payload.ReceiverID
	if receiverID == nil && payload.AdID != nil {
		ad, err := h.ads.ByID(r.Context(), *payload.AdID)
		if err != nil {
			return httpx.NotFound("Ogłoszenie nie istnieje")
		}
		receiverID = &ad.UserID
	}
	if receiverID == nil {
		return httpx.NewError(http.StatusBadRequest, "NO_RECEIVER", "Brak odbiorcy")
	}

	message, err := h.ads.SendMessage(r.Context(), principal.UserID, *receiverID, payload.AdID, payload.Message, payload.ImageURL)
	if err != nil {
		return err
	}

	actorID := principal.UserID
	_ = h.workflow.Notify(r.Context(), repo.Notification{
		UserID: *receiverID, ActorID: &actorID, Type: "SYSTEM",
		Title: "Nowa wiadomość", Message: truncate(payload.Message, 140), Link: ptr("/messages"),
	})

	httpx.WriteJSON(w, http.StatusCreated, message)
	return nil
}

// Conversations obsługuje GET /marketplace/messages/conversations.
func (h *Handlers) Conversations(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	conversations, err := h.ads.Conversations(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, conversations)
	return nil
}

// MessagesWith obsługuje GET /marketplace/messages/{userId}.
func (h *Handlers) MessagesWith(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	messages, err := h.ads.MessagesWith(r.Context(), principal.UserID, httpx.PathParam(r, "userId"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, messages)
	return nil
}

// SellerReviews obsługuje GET /marketplace/reviews/seller/{sellerId}.
func (h *Handlers) SellerReviews(w http.ResponseWriter, r *http.Request) error {
	reviews, err := h.ads.SellerReviews(r.Context(), httpx.PathParam(r, "sellerId"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, reviews)
	return nil
}

// CreateReview obsługuje POST /marketplace/reviews.
func (h *Handlers) CreateReview(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload struct {
		SellerID *string `json:"sellerId"`
		Rating   int     `json:"rating"`
		Comment  *string `json:"comment"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.SellerID == nil || *payload.SellerID == principal.UserID {
		return httpx.NewError(http.StatusBadRequest, "INVALID_SELLER", "Nieprawidłowy sprzedawca")
	}
	if payload.Rating < 1 || payload.Rating > 5 {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "rating", Message: "Ocena musi być w skali 1–5"})
	}
	comment := payload.Comment
	if comment == nil {
		fallback := "Polecam."
		comment = &fallback
	}

	review, err := h.ads.CreateReview(r.Context(), principal.UserID, *payload.SellerID, payload.Rating, comment)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, review)
	return nil
}

// CreateReport obsługuje POST /marketplace/reports.
func (h *Handlers) CreateReport(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	var payload struct {
		AdID   *string `json:"adId"`
		Reason string  `json:"reason"`
		Note   *string `json:"note"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.AdID == nil || !validate.Contains(reportCauses, payload.Reason) {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "reason", Message: "Nieprawidłowy powód zgłoszenia"})
	}

	id, status, err := h.ads.CreateReport(r.Context(), principal.UserID, *payload.AdID, payload.Reason, payload.Note)
	if err != nil {
		return err
	}

	actorID := principal.UserID
	_ = h.workflow.NotifyEditors(r.Context(), repo.Notification{
		ActorID: &actorID, Type: "SYSTEM", Title: "Nowe zgłoszenie naruszenia",
		Message: payload.Reason, Link: ptr("/editor/reports"),
	})

	httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id, "status": status})
	return nil
}

// Reports obsługuje GET /editor/reports.
func (h *Handlers) Reports(w http.ResponseWriter, r *http.Request) error {
	reports, err := h.ads.Reports(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, reports)
	return nil
}

// UpdateReport obsługuje PATCH /editor/reports/{id}.
func (h *Handlers) UpdateReport(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		Status string `json:"status"`
		HideAd bool   `json:"hideAd"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if !validate.Contains([]string{"PENDING", "RESOLVED", "DISMISSED"}, payload.Status) {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "status", Message: "Nieprawidłowy status"})
	}
	status, err := h.ads.UpdateReport(r.Context(), httpx.PathParam(r, "id"), payload.Status, payload.HideAd)
	if err != nil {
		return httpx.NotFound("Nie znaleziono")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": httpx.PathParam(r, "id"), "status": status})
	return nil
}

// React obsługuje POST /marketplace/ads/{id}/reactions.
func (h *Handlers) React(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	id := httpx.PathParam(r, "id")

	ad, err := h.ads.ByID(r.Context(), id)
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if ad.Type != "COMMUNITY" {
		return httpx.NewError(http.StatusBadRequest, "REACTIONS_DISABLED", "Reakcje są dostępne tylko przy ogłoszeniach grzecznościowych")
	}

	var payload struct {
		Type string `json:"type"`
	}
	_ = httpx.DecodeJSON(r, &payload)
	if payload.Type == "" {
		payload.Type = "LIKE"
	}
	if err := h.ads.React(r.Context(), principal.UserID, id, payload.Type); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"adId": id, "type": payload.Type, "userId": principal.UserID})
	return nil
}

// Comment obsługuje POST /marketplace/ads/{id}/comments.
func (h *Handlers) Comment(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	id := httpx.PathParam(r, "id")

	ad, err := h.ads.ByID(r.Context(), id)
	if errors.Is(err, marketplacerepo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie istnieje")
	}
	if err != nil {
		return err
	}
	if ad.Type != "COMMUNITY" {
		return httpx.NewError(http.StatusBadRequest, "COMMENTS_DISABLED", "Komentarze są dostępne tylko przy ogłoszeniach grzecznościowych")
	}

	var payload struct {
		Content string `json:"content"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Content) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "content", Message: "Komentarz nie może być pusty"})
	}

	comment, err := h.ads.Comment(r.Context(), principal.UserID, id, payload.Content)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, comment)
	return nil
}

// Follow obsługuje POST /marketplace/follows/{userId}.
func (h *Handlers) Follow(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	target := httpx.PathParam(r, "userId")
	if target == principal.UserID {
		return httpx.NewError(http.StatusBadRequest, "INVALID_FOLLOW", "Nie możesz obserwować siebie")
	}
	if err := h.ads.Follow(r.Context(), principal.UserID, target); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"following": true})
	return nil
}

// Unfollow obsługuje DELETE /marketplace/follows/{userId}.
func (h *Handlers) Unfollow(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	if err := h.ads.Unfollow(r.Context(), principal.UserID, httpx.PathParam(r, "userId")); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"following": false})
	return nil
}

func generateTags(manual []string, title string) []string {
	seen := make(map[string]struct{}, 16)
	tags := make([]string, 0, 16)
	add := func(tag string) {
		if tag == "" || len(tags) >= 16 {
			return
		}
		if _, ok := seen[tag]; ok {
			return
		}
		seen[tag] = struct{}{}
		tags = append(tags, tag)
	}

	for _, tag := range manual {
		add(tag)
	}
	for _, word := range strings.Fields(strings.ToLower(title)) {
		if len([]rune(word)) > 3 {
			add("#" + strings.TrimPrefix(word, "#"))
		}
	}
	return tags
}

func atoiOr(value string, fallback int) int {
	if parsed, err := strconv.Atoi(value); err == nil {
		return parsed
	}
	return fallback
}

func boolOr(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func ptr(value string) *string { return &value }

func truncate(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

func toDetails(errors *validate.Errors) []httpx.FieldDetail {
	details := make([]httpx.FieldDetail, 0, len(errors.Items()))
	for _, item := range errors.Items() {
		details = append(details, httpx.FieldDetail{Field: item.Field, Message: item.Message})
	}
	return details
}
