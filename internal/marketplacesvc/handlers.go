package marketplacesvc

import (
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

type Handlers struct {
	repo     *marketplacerepo.Repo
	notify   *repo.Notifier
	workflow *repo.Workflow
}

func NewHandlers(ads *marketplacerepo.Repo, notify *repo.Notifier, workflow *repo.Workflow) *Handlers {
	return &Handlers{repo: ads, notify: notify, workflow: workflow}
}

const (
	defaultPage      = 1
	defaultPageLimit = 24
	maxPageLimit     = 60
	similarLimit     = 4
	commentLimit     = 50
	autocompleteLen  = 10
	defaultPlan      = "BASIC_7D"
	communityAdType  = "COMMUNITY"
)

func (h *Handlers) Categories(w http.ResponseWriter, r *http.Request) error {
	categories, err := h.repo.Categories(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, categories)
	return nil
}

func (h *Handlers) Ads(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	page := intQuery(query.Get("page"), defaultPage)
	limit := intQuery(query.Get("limit"), defaultPageLimit)
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	filters := marketplacerepo.Filters{
		Status:      upperQuery(query.Get("status")),
		Type:        upperQuery(query.Get("type")),
		CategoryID:  query.Get("categoryId"),
		City:        query.Get("city"),
		Condition:   upperQuery(query.Get("condition")),
		Search:      strings.TrimSpace(query.Get("q")),
		SortBy:      query.Get("sort"),
		HasImage:    parseBoolQuery(query, "hasImage"),
		MinPrice:    floatQuery(query.Get("minPrice")),
		MaxPrice:    floatQuery(query.Get("maxPrice")),
		UserLat:     floatQuery(query.Get("lat")),
		UserLng:     floatQuery(query.Get("lng")),
		Radius:      floatQuery(query.Get("radius")),
		OwnerUserID: query.Get("userId"),
		Limit:       limit,
		Offset:      (page - 1) * limit,
	}

	ads, total, err := h.repo.List(r.Context(), filters)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, model.MarketplaceAdList{
		Data: ads,
		Pagination: model.MarketplacePagination{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: pages(total, limit),
		},
	})
	return nil
}

func (h *Handlers) MyAds(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	ads, _, err := h.repo.List(r.Context(), marketplacerepo.Filters{OwnerUserID: principal.UserID, Limit: maxPageLimit})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, ads)
	return nil
}

func (h *Handlers) PublicAds(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	page := intQuery(query.Get("page"), defaultPage)
	limit := intQuery(query.Get("limit"), defaultPageLimit)
	if limit > maxPageLimit {
		limit = maxPageLimit
	}

	filters := marketplacerepo.Filters{
		Status:      publicStatus(query.Get("status")),
		Type:        upperQuery(query.Get("type")),
		CategoryID:  categoryQuery(query),
		City:        query.Get("city"),
		Condition:   upperQuery(query.Get("condition")),
		Search:      strings.TrimSpace(query.Get("q")),
		SortBy:      query.Get("sort"),
		HasImage:    parseBoolQuery(query, "hasImage"),
		MinPrice:    floatQuery(query.Get("minPrice")),
		MaxPrice:    floatQuery(query.Get("maxPrice")),
		UserLat:     floatQuery(query.Get("lat")),
		UserLng:     floatQuery(query.Get("lng")),
		Radius:      floatQuery(query.Get("radius")),
		Limit:       limit,
		Offset:      (page - 1) * limit,
	}

	ads, total, err := h.repo.List(r.Context(), filters)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, model.MarketplaceAdList{
		Data: ads,
		Pagination: model.MarketplacePagination{
			Total:      total,
			Page:       page,
			Limit:      limit,
			TotalPages: pages(total, limit),
		},
	})
	return nil
}

func (h *Handlers) Ad(w http.ResponseWriter, r *http.Request) error {
	ad, err := h.repo.ByID(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return marketplaceError(err)
	}

	similar, err := h.repo.Similar(r.Context(), ad.ID, ad.CategoryID, similarLimit)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, model.MarketplaceAdDetail{Data: ad, SimilarAds: similar})
	return nil
}

func (h *Handlers) IncrementViews(w http.ResponseWriter, r *http.Request) error {
	if err := h.repo.IncrementViews(r.Context(), httpx.PathParam(r, "id")); err != nil {
		return marketplaceError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

type adRequest struct {
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	Price             any      `json:"price"`
	IsNegotiable      *bool    `json:"isNegotiable"`
	Condition         string   `json:"condition"`
	City              string   `json:"city"`
	Lat               *float64 `json:"lat"`
	Lng               *float64 `json:"lng"`
	CategoryID        string   `json:"categoryId"`
	CategoryName      string   `json:"category"`
	CategoryNameSnake string   `json:"categoryName"`
	Subcategory       *string  `json:"subcategory"`
	Type              string   `json:"type"`
	VideoURL          *string  `json:"videoUrl"`
	PickupPersonal    *bool    `json:"pickupPersonal"`
	ShippingAvailable *bool    `json:"shippingAvailable"`
	Tags              []string `json:"tags"`
	Images            []string `json:"images"`
	IsPromoted        *bool    `json:"isPromoted"`
	PromotionPlan     *string  `json:"promotionPlan"`
	Status            *string  `json:"status"`
}

func (h *Handlers) CreateAd(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload adRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Title) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Tytuł jest wymagany"})
	}

	categoryName := payload.CategoryName
	if categoryName == "" {
		categoryName = payload.CategoryNameSnake
	}
	categoryID, err := h.repo.ResolveCategory(r.Context(), payload.CategoryID, categoryName)
	if err != nil {
		return err
	}

	lat, lng := payload.Lat, payload.Lng
	if lat == nil || lng == nil {
		fallbackLat, fallbackLng := model.CoordinatesForCity(payload.City)
		lat, lng = &fallbackLat, &fallbackLng
	}

	ad, err := h.repo.Create(r.Context(), marketplacerepo.CreateInput{
		UserID:            principal.UserID,
		Title:             strings.TrimSpace(payload.Title),
		Description:       payload.Description,
		Price:             amountOf(payload.Price),
		IsNegotiable:      boolValue(payload.IsNegotiable),
		Condition:         conditionOr(payload.Condition),
		City:              payload.City,
		Lat:               lat,
		Lng:               lng,
		CategoryID:        categoryID,
		Subcategory:       payload.Subcategory,
		Type:              typeOr(payload.Type),
		VideoURL:          payload.VideoURL,
		PickupPersonal:    boolValue(payload.PickupPersonal),
		ShippingAvailable: boolValue(payload.ShippingAvailable),
		Tags:              normalizeTags(payload.Tags),
		IsPromoted:        boolValue(payload.IsPromoted),
		PromotionPlan:     payload.PromotionPlan,
		Images:            payload.Images,
	})
	if err != nil {
		return err
	}
	h.record(r, "ad", "create")
	httpx.WriteJSON(w, http.StatusCreated, ad)
	return nil
}

func (h *Handlers) UpdateAd(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	existing, err := h.repo.ByID(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return marketplaceError(err)
	}
	if !principal.IsEditor() && existing.UserID != principal.UserID {
		return httpx.Forbidden("Brak dostępu do ogłoszenia")
	}

	var payload adRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	input := marketplacerepo.UpdateInput{
		Price:             amountPointer(payload.Price),
		IsNegotiable:      payload.IsNegotiable,
		Lat:               payload.Lat,
		Lng:               payload.Lng,
		Subcategory:       payload.Subcategory,
		VideoURL:          payload.VideoURL,
		PickupPersonal:    payload.PickupPersonal,
		ShippingAvailable: payload.ShippingAvailable,
		IsPromoted:        payload.IsPromoted,
		ReplaceImages:     payload.Images != nil,
		Images:            payload.Images,
	}
	input.Title = textPointer(payload.Title)
	input.Description = textPointer(payload.Description)
	input.City = textPointer(payload.City)
	input.Condition = enumPointer(payload.Condition)
	input.Type = enumPointer(payload.Type)
	if payload.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*payload.Status))
		input.Status = &status
	}
	if payload.CategoryID != "" || payload.CategoryName != "" || payload.CategoryNameSnake != "" {
		categoryName := payload.CategoryName
		if categoryName == "" {
			categoryName = payload.CategoryNameSnake
		}
		categoryID, err := h.repo.ResolveCategory(r.Context(), payload.CategoryID, categoryName)
		if err != nil {
			return err
		}
		input.CategoryID = &categoryID
	}
	if payload.Tags != nil {
		input.Tags = normalizeTags(payload.Tags)
	}

	ad, err := h.repo.Update(r.Context(), existing.ID, input)
	if err != nil {
		return marketplaceError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, ad)
	return nil
}

func (h *Handlers) DeleteAd(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	existing, err := h.repo.ByID(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return marketplaceError(err)
	}
	if !principal.IsEditor() && existing.UserID != principal.UserID {
		return httpx.Forbidden("Brak dostępu do ogłoszenia")
	}
	if err := h.repo.Delete(r.Context(), existing.ID); err != nil {
		return marketplaceError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

type statusRequest struct {
	Status string `json:"status"`
}

func (h *Handlers) SetStatus(w http.ResponseWriter, r *http.Request) error {
	var payload statusRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	status := strings.ToUpper(strings.TrimSpace(payload.Status))
	if status == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "status", Message: "Status jest wymagany"})
	}

	ad, err := h.repo.SetStatus(r.Context(), httpx.PathParam(r, "id"), status)
	if err != nil {
		return marketplaceError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, ad)
	return nil
}

func (h *Handlers) Reserve(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	ad, err := h.repo.Reserve(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return marketplaceError(err)
	}

	if ad.UserID != principal.UserID {
		title := "Oferta została zarezerwowana"
		if ad.Status != "RESERVED" {
			title = "Rezerwacja została anulowana"
		}
		_, _ = h.notify.Notify(r.Context(), ad.UserID, model.NotificationPayload{
			Type:    "SYSTEM",
			Title:   title,
			Message: ad.Title,
			Link:    linkPointer("/marketplace/ads/" + ad.ID),
			ActorID: &principal.UserID,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, ad)
	return nil
}

type promotionRequest struct {
	Plan string `json:"plan"`
}

func (h *Handlers) Promote(w http.ResponseWriter, r *http.Request) error {
	var payload promotionRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	plan := strings.ToUpper(strings.TrimSpace(payload.Plan))
	if plan == "" {
		plan = defaultPlan
	}

	ad, err := h.repo.SetPromotion(r.Context(), httpx.PathParam(r, "id"), plan, model.PromotionEnd(plan, nowFunc()))
	if err != nil {
		return marketplaceError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, ad)
	return nil
}

func (h *Handlers) Favorites(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	ads, err := h.repo.Favorites(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, ads)
	return nil
}

func (h *Handlers) ToggleFavorite(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	favorite, err := h.repo.ToggleFavorite(r.Context(), principal.UserID, httpx.PathParam(r, "id"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"isFavorite": favorite})
	return nil
}

func (h *Handlers) Comments(w http.ResponseWriter, r *http.Request) error {
	comments, err := h.repo.Comments(r.Context(), httpx.PathParam(r, "id"), commentLimit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, comments)
	return nil
}

type commentRequest struct {
	Content string `json:"content"`
}

func (h *Handlers) AddComment(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload commentRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Content) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "content", Message: "Treść jest wymagana"})
	}

	ad, err := h.repo.ByID(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return marketplaceError(err)
	}
	if ad.Type != communityAdType {
		return httpx.BadRequest("Komentarze są dostępne tylko przy ogłoszeniach grzecznościowych", httpx.FieldDetail{Field: "type", Message: "COMMENTS_DISABLED"})
	}

	comment, err := h.repo.Comment(r.Context(), principal.UserID, ad.ID, strings.TrimSpace(payload.Content))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, comment)
	return nil
}

type reactionRequest struct {
	Type string `json:"type"`
}

func (h *Handlers) React(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reactionRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	reactionType := strings.ToUpper(strings.TrimSpace(payload.Type))
	if reactionType == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "type", Message: "Typ reakcji jest wymagany"})
	}

	ad, err := h.repo.ByID(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return marketplaceError(err)
	}
	if ad.Type != communityAdType {
		return httpx.BadRequest("Reakcje są dostępne tylko przy ogłoszeniach grzecznościowych", httpx.FieldDetail{Field: "type", Message: "REACTIONS_DISABLED"})
	}

	if err := h.repo.React(r.Context(), principal.UserID, ad.ID, reactionType); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

type messageRequest struct {
	ReceiverID string  `json:"receiverId"`
	Message    string  `json:"message"`
	AdID       *string `json:"adId"`
	ImageURL   *string `json:"imageUrl"`
}

func (h *Handlers) SendMessage(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload messageRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	receiverID := strings.TrimSpace(payload.ReceiverID)
	if receiverID == "" && payload.AdID != nil && strings.TrimSpace(*payload.AdID) != "" {
		ad, err := h.repo.ByID(r.Context(), strings.TrimSpace(*payload.AdID))
		if err != nil {
			return marketplaceError(err)
		}
		receiverID = ad.UserID
	}
	if receiverID == "" {
		return httpx.NewError(http.StatusBadRequest, "NO_RECEIVER", "Brak odbiorcy")
	}
	if strings.TrimSpace(payload.Message) == "" && payload.ImageURL == nil {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "message", Message: "Treść jest wymagana"})
	}

	message, err := h.repo.SendMessage(r.Context(), principal.UserID, receiverID,
		payload.AdID, strings.TrimSpace(payload.Message), payload.ImageURL)
	if err != nil {
		return err
	}

	_, _ = h.notify.Notify(r.Context(), receiverID, model.NotificationPayload{
		Type:    "marketplace_message",
		Title:   "Nowa wiadomość",
		Message: truncateMessage(message.Message),
		Link:    linkPointer("/marketplace/wiadomosci"),
		ActorID: &principal.UserID,
	})

	httpx.WriteJSON(w, http.StatusCreated, message)
	return nil
}

func (h *Handlers) Conversations(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	conversations, err := h.repo.Conversations(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, conversations)
	return nil
}

func (h *Handlers) MessagesWith(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	messages, err := h.repo.MessagesWith(r.Context(), principal.UserID, httpx.PathParam(r, "userId"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, messages)
	return nil
}

func (h *Handlers) SellerReviews(w http.ResponseWriter, r *http.Request) error {
	reviews, err := h.repo.SellerReviews(r.Context(), httpx.PathParam(r, "id"))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, reviews)
	return nil
}

type reviewRequest struct {
	SellerID string  `json:"sellerId"`
	Rating   int     `json:"rating"`
	Comment  *string `json:"comment"`
}

func (h *Handlers) CreateReview(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if payload.Rating < 1 || payload.Rating > 5 {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "rating", Message: "Ocena musi być w skali 1-5"})
	}
	if strings.TrimSpace(payload.SellerID) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "sellerId", Message: "Sprzedawca jest wymagany"})
	}
	if payload.SellerID == principal.UserID {
		return httpx.NewError(http.StatusBadRequest, "INVALID_SELLER", "Nieprawidłowy sprzedawca")
	}

	review, err := h.repo.CreateReview(r.Context(), principal.UserID, payload.SellerID, payload.Rating, payload.Comment)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, review)
	return nil
}

type reportRequest struct {
	AdID   *string `json:"adId"`
	Reason string  `json:"reason"`
	Note   *string `json:"note"`
}

func (h *Handlers) CreateReport(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reportRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	reason := strings.ToUpper(strings.TrimSpace(payload.Reason))
	if reason == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "reason", Message: "Powód jest wymagany"})
	}

	adID := httpx.PathParam(r, "id")
	if adID == "" && payload.AdID != nil {
		adID = strings.TrimSpace(*payload.AdID)
	}
	if adID == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "adId", Message: "Ogłoszenie jest wymagane"})
	}

	id, status, err := h.repo.CreateReport(r.Context(), principal.UserID, adID, reason, payload.Note)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id, "status": status})
	return nil
}

func (h *Handlers) Reports(w http.ResponseWriter, r *http.Request) error {
	reports, err := h.repo.Reports(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, reports)
	return nil
}

type reportStatusRequest struct {
	Status string `json:"status"`
	HideAd bool   `json:"hideAd"`
}

func (h *Handlers) UpdateReport(w http.ResponseWriter, r *http.Request) error {
	var payload reportStatusRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	status := strings.ToUpper(strings.TrimSpace(payload.Status))
	if status == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "status", Message: "Status jest wymagany"})
	}

	updated, err := h.repo.UpdateReport(r.Context(), httpx.PathParam(r, "id"), status, payload.HideAd)
	if err != nil {
		return marketplaceError(err)
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": updated})
	return nil
}

func (h *Handlers) Follow(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}
	if err := h.repo.Follow(r.Context(), principal.UserID, httpx.PathParam(r, "userId")); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"following": true})
	return nil
}

func (h *Handlers) Unfollow(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}
	if err := h.repo.Unfollow(r.Context(), principal.UserID, httpx.PathParam(r, "userId")); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"following": false})
	return nil
}

func (h *Handlers) Autocomplete(w http.ResponseWriter, r *http.Request) error {
	phrase := strings.TrimSpace(r.URL.Query().Get("q"))
	if phrase == "" {
		httpx.WriteJSON(w, http.StatusOK, []string{})
		return nil
	}

	suggestions, err := h.repo.Autocomplete(r.Context(), phrase)
	if err != nil {
		return err
	}
	if len(suggestions) > autocompleteLen {
		suggestions = suggestions[:autocompleteLen]
	}
	httpx.WriteJSON(w, http.StatusOK, suggestions)
	return nil
}

func (h *Handlers) CreateCategory(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		Name string `json:"name"`
		Icon string `json:"icon"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Name) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "name", Message: "Nazwa jest wymagana"})
	}

	category, err := h.repo.CreateCategory(r.Context(), strings.TrimSpace(payload.Name), iconOr(payload.Icon))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, category)
	return nil
}

const messagePreviewSize = 120

func truncateMessage(message string) string {
	runes := []rune(message)
	if len(runes) <= messagePreviewSize {
		return message
	}
	return string(runes[:messagePreviewSize]) + "…"
}

func linkPointer(value string) *string {
	return &value
}

func (h *Handlers) record(r *http.Request, entity, action string) {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return
	}
	_ = h.workflow.Record(r.Context(), repo.ModerationEvent{
		Entity: strings.ToUpper(entity),
		Action: strings.ToUpper(action),
		UserID: &principal.UserID,
	})
}

func marketplaceError(err error) error {
	if err == marketplacerepo.ErrNotFound {
		return httpx.NotFound("Ogłoszenie nie znalezione")
	}
	return err
}

// publicStatus keeps the public listing to published offers: an unknown or
// hidden status falls back to ACTIVE instead of leaking drafts.
func publicStatus(raw string) string {
	switch upperQuery(raw) {
	case "RESERVED":
		return "RESERVED"
	case "SOLD":
		return "SOLD"
	default:
		return "ACTIVE"
	}
}

// categoryQuery accepts both the category id and the filter name the frontend
// sends under `category`.
func categoryQuery(query url.Values) string {
	if id := strings.TrimSpace(query.Get("categoryId")); id != "" {
		return id
	}
	return strings.TrimSpace(query.Get("category"))
}

// parseBoolQuery reads a flag sent as 1/0, true/false or on/off.
func parseBoolQuery(query url.Values, key string) bool {
	switch strings.ToLower(strings.TrimSpace(query.Get(key))) {
	case "1", "true", "on", "yes":
		return true
	default:
		return false
	}
}

func pages(total, limit int) int {
	if limit <= 0 {
		return 1
	}
	count := total / limit
	if total%limit != 0 {
		count++
	}
	if count == 0 {
		return 1
	}
	return count
}

func intQuery(raw string, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value <= 0 {
		return fallback
	}
	return value
}

func floatQuery(raw string) *float64 {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	value, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return nil
	}
	return &value
}

func upperQuery(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func textPointer(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func enumPointer(value string) *string {
	trimmed := strings.ToUpper(strings.TrimSpace(value))
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func boolValue(value *bool) bool {
	return value != nil && *value
}

func conditionOr(condition string) string {
	value := strings.ToUpper(strings.TrimSpace(condition))
	switch value {
	case "NEW", "USED_LIKE_NEW", "USED_GOOD", "USED_FAIR", "DAMAGED", "NOT_APPLICABLE":
		return value
	case "LIKE_NEW":
		return "USED_LIKE_NEW"
	case "GOOD", "USED":
		return "USED_GOOD"
	case "FOR_PARTS":
		return "DAMAGED"
	default:
		return "USED_GOOD"
	}
}

func typeOr(adType string) string {
	value := strings.ToUpper(strings.TrimSpace(adType))
	switch value {
	case "SELL", "BUY", "COMMUNITY":
		return value
	case "OFFER":
		return "SELL"
	case "WANTED":
		return "BUY"
	case "FREE", "EXCHANGE":
		return "COMMUNITY"
	default:
		return "SELL"
	}
}

func iconOr(icon string) string {
	trimmed := strings.TrimSpace(icon)
	if trimmed == "" {
		return "Tag"
	}
	return trimmed
}

func normalizeTags(tags []string) []string {
	normalized := make([]string, 0, len(tags))
	seen := make(map[string]struct{}, len(tags))
	for _, tag := range tags {
		value := strings.TrimSpace(tag)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized
}
