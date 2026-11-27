package pushsvc

import (
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/push"
	"github.com/localpulse/service/internal/repo"
)

const maxEndpointLength = 500

type Handlers struct {
	subscriptions *repo.Push
	sender        push.Sender
}

func NewHandlers(subscriptions *repo.Push, sender push.Sender) *Handlers {
	return &Handlers{subscriptions: subscriptions, sender: sender}
}

type subscribeRequest struct {
	Endpoint string   `json:"endpoint"`
	Keys     struct {
		P256DH string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	Lat      *float64 `json:"lat"`
	Lng      *float64 `json:"lng"`
	RadiusKm float64  `json:"radiusKm"`
}

// Subscribe stores the browser subscription the reader granted.
func (h *Handlers) Subscribe(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload subscribeRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	endpoint := strings.TrimSpace(payload.Endpoint)
	if endpoint == "" || len(endpoint) > maxEndpointLength || !strings.HasPrefix(endpoint, "https://") {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "endpoint", Message: "Nieprawidłowy adres subskrypcji"})
	}
	if payload.Keys.P256DH == "" || payload.Keys.Auth == "" {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "keys", Message: "Brak kluczy subskrypcji"})
	}

	err := h.subscriptions.Subscribe(r.Context(), principal.UserID, model.PushSubscriptionInput{
		Endpoint: endpoint,
		P256DH:   payload.Keys.P256DH,
		Auth:     payload.Keys.Auth,
		Lat:      payload.Lat,
		Lng:      payload.Lng,
		RadiusKm: payload.RadiusKm,
	})
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusCreated, map[string]any{"subscribed": true, "enabled": h.sender.Enabled()})
	return nil
}

func (h *Handlers) Unsubscribe(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	var payload struct {
		Endpoint string `json:"endpoint"`
	}
	if r.ContentLength != 0 {
		if err := httpx.DecodeJSON(r, &payload); err != nil {
			return err
		}
	}

	err := h.subscriptions.Unsubscribe(r.Context(), principal.UserID, strings.TrimSpace(payload.Endpoint))
	if errors.Is(err, repo.ErrSubscriptionNotFound) {
		return httpx.NotFound("Nie znaleziono subskrypcji")
	}
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"subscribed": false})
	return nil
}

// NotifyNearby pushes an editorial message to readers whose area covers the
// event. Subscriptions the push service has dropped are removed on the way.
func (h *Handlers) NotifyNearby(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		Title    string  `json:"title"`
		Body     string  `json:"body"`
		URL      string  `json:"url"`
		Tag      string  `json:"tag"`
		Lat      float64 `json:"lat"`
		Lng      float64 `json:"lng"`
		RadiusKm float64 `json:"radiusKm"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Title) == "" || (payload.Lat == 0 && payload.Lng == 0) {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "title", Message: "Brak treści powiadomienia"})
	}

	endpoints, err := h.subscriptions.Nearby(r.Context(), payload.Lat, payload.Lng, payload.RadiusKm)
	if err != nil {
		return err
	}

	message := push.Message{Title: payload.Title, Body: payload.Body, URL: payload.URL, Tag: payload.Tag}
	sent, gone := 0, make([]string, 0, 8)
	for _, endpoint := range endpoints {
		if err := h.sender.Send(r.Context(), push.Subscription{Endpoint: endpoint}, message); err != nil {
			if errors.Is(err, push.ErrGone) {
				gone = append(gone, endpoint)
			}
			continue
		}
		sent++
	}

	if err := h.subscriptions.Drop(r.Context(), gone); err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"targeted": len(endpoints),
		"sent":     sent,
		"removed":  len(gone),
		"enabled":  h.sender.Enabled(),
	})
	return nil
}
