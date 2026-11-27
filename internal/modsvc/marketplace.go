package modsvc

import (
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

type classifiedRequest struct {
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	Category     string  `json:"category"`
	Price        *string `json:"price"`
	Location     string  `json:"location"`
	ContactPhone *string `json:"contactPhone"`
	ContactEmail *string `json:"contactEmail"`
}

func (h *Handlers) CreateClassified(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload classifiedRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Title) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Tytuł jest wymagany"})
	}

	classified, err := h.moderation.CreateClassified(r.Context(), repo.CreateClassifiedInput{
		UserID:       principal.UserID,
		Title:        strings.TrimSpace(payload.Title),
		Description:  payload.Description,
		Category:     payload.Category,
		Price:        payload.Price,
		Location:     payload.Location,
		ContactPhone: payload.ContactPhone,
		ContactEmail: payload.ContactEmail,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, classified)
	return nil
}

func (h *Handlers) MyClassifieds(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	items, err := h.moderation.ClassifiedsByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) PublicClassifieds(w http.ResponseWriter, r *http.Request) error {
	items, err := h.moderation.Classifieds(r.Context(), "", true, 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) EditorClassifieds(w http.ResponseWriter, r *http.Request) error {
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	items, err := h.moderation.Classifieds(r.Context(), status, false, 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) ReviewClassified(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	approve := reviewApproval(payload)
	classified, err := h.moderation.ReviewClassified(
		r.Context(), httpx.PathParam(r, "id"), approve, payload.RejectionNote, principal.UserID)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie znalezione")
	}
	if err != nil {
		return err
	}
	h.record(r, "classified", reviewAction(approve), model.NotificationRefs{ClassifiedID: &classified.ID})
	httpx.WriteJSON(w, http.StatusOK, classified)
	return nil
}

type featureRequest struct {
	Featured *bool `json:"featured"`
	Promoted *bool `json:"promoted"`
}

func (h *Handlers) FeatureClassified(w http.ResponseWriter, r *http.Request) error {
	var payload featureRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	featured := payload.Featured != nil && *payload.Featured
	classified, err := h.moderation.SetClassifiedFeatured(r.Context(), httpx.PathParam(r, "id"), featured)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Ogłoszenie nie znalezione")
	}
	if err != nil {
		return err
	}
	h.record(r, "classified", featureAction(featured), model.NotificationRefs{ClassifiedID: &classified.ID})
	httpx.WriteJSON(w, http.StatusOK, classified)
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

func (h *Handlers) CreateBusiness(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload businessRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Name) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "name", Message: "Nazwa jest wymagana"})
	}

	listing, err := h.moderation.CreateBusiness(r.Context(), repo.CreateBusinessInput{
		UserID:      principal.UserID,
		Name:        strings.TrimSpace(payload.Name),
		Description: payload.Description,
		Category:    payload.Category,
		Address:     payload.Address,
		Phone:       payload.Phone,
		Email:       payload.Email,
		Website:     payload.Website,
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, listing)
	return nil
}

func (h *Handlers) MyBusinesses(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	items, err := h.moderation.BusinessesByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// PublicBusinesses lists the published directory. promoted=1 narrows it to the
// featured cards the home page shows.
func (h *Handlers) PublicBusinesses(w http.ResponseWriter, r *http.Request) error {
	items, err := h.moderation.Businesses(r.Context(), "", true, 0)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("promoted")), "1") {
		items = featuredBusinesses(items)
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

// featuredBusinesses keeps the promoted cards of a published list.
func featuredBusinesses(items []model.BusinessListing) []model.BusinessListing {
	promoted := make([]model.BusinessListing, 0, len(items))
	for _, item := range items {
		if item.IsPromoted {
			promoted = append(promoted, item)
		}
	}
	return promoted
}

func (h *Handlers) EditorBusinesses(w http.ResponseWriter, r *http.Request) error {
	status := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("status")))
	items, err := h.moderation.Businesses(r.Context(), status, false, 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, items)
	return nil
}

func (h *Handlers) ReviewBusiness(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload reviewRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	approve := reviewApproval(payload)
	listing, err := h.moderation.ReviewBusiness(
		r.Context(), httpx.PathParam(r, "id"), approve, payload.RejectionNote, principal.UserID)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Wizytówka nie znaleziona")
	}
	if err != nil {
		return err
	}
	h.record(r, "business", reviewAction(approve), model.NotificationRefs{BusinessListingID: &listing.ID})
	httpx.WriteJSON(w, http.StatusOK, listing)
	return nil
}

func (h *Handlers) PromoteBusiness(w http.ResponseWriter, r *http.Request) error {
	var payload featureRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	promoted := payload.Promoted != nil && *payload.Promoted
	listing, err := h.moderation.SetBusinessPromoted(r.Context(), httpx.PathParam(r, "id"), promoted)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.NotFound("Wizytówka nie znaleziona")
	}
	if err != nil {
		return err
	}
	h.record(r, "business", featureAction(promoted), model.NotificationRefs{BusinessListingID: &listing.ID})
	httpx.WriteJSON(w, http.StatusOK, listing)
	return nil
}
