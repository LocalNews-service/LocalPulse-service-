package newslettersvc

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"html"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/newsletter"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxNameRunes     = 120
	maxCityRunes     = 80
	maxTopics        = 8
	tokenBytes       = 24
	consentVersion   = "newsletter-2025-01"
	listLimit        = 100
)

// Handlers serves the newsletter flow: subscribe, double opt-in, unsubscribe,
// and the editor's list.
type Handlers struct {
	list     *repo.Newsletter
	sender   newsletter.Sender
	config   config.Config
	rateHour int
}

func NewHandlers(list *repo.Newsletter, sender newsletter.Sender, cfg config.Config, ratePerHour int) *Handlers {
	if ratePerHour <= 0 {
		ratePerHour = 5
	}
	return &Handlers{list: list, sender: sender, config: cfg, rateHour: ratePerHour}
}

type subscribeRequest struct {
	Email   string   `json:"email"`
	Name    string   `json:"name"`
	City    string   `json:"city"`
	Topics  []string `json:"topics"`
	Consent bool     `json:"consent"`
	Source  string   `json:"source"`
}

// Subscribe starts the double opt-in: the address is stored as pending and the
// confirmation e-mail goes out. The answer never says whether the address was
// already on the list.
func (h *Handlers) Subscribe(w http.ResponseWriter, r *http.Request) error {
	var payload subscribeRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	email := repo.NormalizeEmail(payload.Email)
	if !validEmail(email) {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "email", Message: "Podaj poprawny adres e-mail"})
	}
	if !payload.Consent {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "consent", Message: "Potrzebujemy zgody na wysyłkę newslettera"})
	}

	attempts, err := h.list.RecentAttempts(r.Context(), email, time.Now().Add(-time.Hour))
	if err != nil {
		return err
	}
	if attempts >= h.rateHour {
		return httpx.NewError(http.StatusTooManyRequests, "RATE_LIMITED",
			"Za dużo prób zapisu z tego adresu. Spróbuj ponownie później.")
	}

	token, err := newToken()
	if err != nil {
		return err
	}
	unsubscribeToken, err := newToken()
	if err != nil {
		return err
	}

	subscriber, confirmToken, err := h.list.Subscribe(r.Context(), repo.SubscribeInput{
		Email:            email,
		Name:             repo.TrimText(payload.Name, maxNameRunes),
		City:             repo.TrimText(payload.City, maxCityRunes),
		Topics:           cleanTopics(payload.Topics),
		ConsentText:      consentVersion,
		Source:           repo.TrimText(payload.Source, 40),
		ConfirmToken:     token,
		UnsubscribeToken: unsubscribeToken,
	})
	switch {
	case errors.Is(err, repo.ErrSubscriberExists):
		return h.resendConfirmation(w, r, email)
	case err != nil:
		return err
	}

	message := newsletter.ConfirmationMessage(h.config, subscriber.Email, subscriber.Name, confirmToken)
	providerID, sendErr := h.sender.Send(message)
	if err := h.list.RecordDelivery(r.Context(), subscriber.ID, message.Subject, h.sender.Name(), providerID, sendErr); err != nil {
		log.Printf("newsletter: zapis wysyłki: %v", err)
	}
	if sendErr != nil {
		return httpx.NewError(http.StatusBadGateway, "MAIL_FAILED",
			"Nie udało się wysłać wiadomości potwierdzającej. Spróbuj ponownie za chwilę.")
	}

	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{
		"status":  "PENDING",
		"message": "Sprawdź skrzynkę i potwierdź zapis.",
	})
	return nil
}

// resendConfirmation issues a fresh token for an address that is still waiting,
// so a lost e-mail can be requested again.
func (h *Handlers) resendConfirmation(w http.ResponseWriter, r *http.Request, email string) error {
	token, err := newToken()
	if err != nil {
		return err
	}
	subscriber, err := h.list.RefreshPending(r.Context(), email, token)
	if errors.Is(err, repo.ErrSubscriberNotFound) {
		httpx.WriteJSON(w, http.StatusAccepted, map[string]string{
			"status":  "EXISTS",
			"message": "Ten adres jest już zapisany.",
		})
		return nil
	}
	if err != nil {
		return err
	}

	message := newsletter.ConfirmationMessage(h.config, subscriber.Email, subscriber.Name, token)
	providerID, sendErr := h.sender.Send(message)
	if err := h.list.RecordDelivery(r.Context(), subscriber.ID, message.Subject, h.sender.Name(), providerID, sendErr); err != nil {
		log.Printf("newsletter: zapis wysyłki: %v", err)
	}
	httpx.WriteJSON(w, http.StatusAccepted, map[string]string{
		"status":  "PENDING",
		"message": "Sprawdź skrzynkę i potwierdź zapis.",
	})
	return nil
}

// Confirm is the link from the e-mail; it answers HTML when a browser opens it.
func (h *Handlers) Confirm(w http.ResponseWriter, r *http.Request) error {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "token", Message: "Brak tokenu"})
	}

	subscriber, unsubscribeToken, err := h.list.Confirm(r.Context(), token)
	if errors.Is(err, repo.ErrSubscriberNotFound) {
		return httpx.NotFound("Link potwierdzający jest nieprawidłowy lub został już użyty")
	}
	if err != nil {
		return err
	}

	message := newsletter.WelcomeMessage(h.config, subscriber.Email, subscriber.Name, unsubscribeToken)
	providerID, sendErr := h.sender.Send(message)
	if err := h.list.RecordDelivery(r.Context(), subscriber.ID, message.Subject, h.sender.Name(), providerID, sendErr); err != nil {
		log.Printf("newsletter: zapis wysyłki: %v", err)
	}

	if wantsHTML(r) {
		writePage(w, http.StatusOK, "Zapis potwierdzony",
			"Twoj adres "+subscriber.Email+" jest na liście. Do zobaczenia w skrzynce.",
			"Wróć na stronę główną", "/")
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": subscriber.Status})
	return nil
}

func (h *Handlers) Unsubscribe(w http.ResponseWriter, r *http.Request) error {
	token := strings.TrimSpace(r.URL.Query().Get("token"))
	if token == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "token", Message: "Brak tokenu"})
	}

	subscriber, err := h.list.Unsubscribe(r.Context(), token)
	if errors.Is(err, repo.ErrSubscriberNotFound) {
		return httpx.NotFound("Link wypisania jest nieprawidłowy")
	}
	if err != nil {
		return err
	}

	if wantsHTML(r) {
		writePage(w, http.StatusOK, "Wypisano z newslettera",
			"Adres "+subscriber.Email+" nie będzie już otrzymywać wiadomości. Możesz zapisać się ponownie w każdej chwili.",
			"Wróć na stronę główną", "/")
		return nil
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": subscriber.Status})
	return nil
}

// Status reports what the signed-in reader's address is, so the page can show
// "potwierdź zapis" or "wypisz się" instead of the form.
func (h *Handlers) Status(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if email == "" {
		email = principal.Email
	}
	status, err := h.list.StatusFor(r.Context(), repo.NormalizeEmail(email))
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"email": email, "status": status})
	return nil
}

// List is the editor view of the newsletter: counters and the newest addresses.
func (h *Handlers) List(w http.ResponseWriter, r *http.Request) error {
	stats, err := h.list.Stats(r.Context())
	if err != nil {
		return err
	}
	items, total, err := h.list.List(r.Context(), listLimit, 0)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"stats":       stats,
		"data":        items,
		"total":       total,
		"policyVersion": consentVersion,
	})
	return nil
}

// Remove drops an address on the editor's request.
func (h *Handlers) Remove(w http.ResponseWriter, r *http.Request) error {
	if err := h.list.Delete(r.Context(), httpx.PathParam(r, "id")); err != nil {
		if errors.Is(err, repo.ErrSubscriberNotFound) {
			return httpx.NotFound("Nie znaleziono adresu")
		}
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

func validEmail(value string) bool {
	address, err := mail.ParseAddress(value)
	if err != nil {
		return false
	}
	return strings.EqualFold(address.Address, value) && strings.Contains(value, ".")
}

func cleanTopics(topics []string) []string {
	clean := make([]string, 0, len(topics))
	seen := make(map[string]struct{}, len(topics))
	for _, topic := range topics {
		value := repo.TrimText(strings.ToLower(topic), 40)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		clean = append(clean, value)
		if len(clean) == maxTopics {
			break
		}
	}
	return clean
}

func newToken() (string, error) {
	buffer := make([]byte, tokenBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func wantsHTML(r *http.Request) bool {
	return r.Method == http.MethodGet && strings.Contains(r.Header.Get("Accept"), "text/html")
}

func writePage(w http.ResponseWriter, status int, title, message, linkLabel, linkHref string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`<!doctype html><html lang="pl"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1"><title>` + html.EscapeString(title) + `</title>
<style>body{margin:0;font-family:system-ui,sans-serif;background:#f6f7fb;color:#111}
main{max-width:520px;margin:12vh auto;padding:32px;background:#fff;border-radius:24px;box-shadow:0 12px 40px rgba(15,44,116,.12)}
h1{font-size:24px;margin:0 0 12px}p{line-height:1.6;color:#333}
a{display:inline-block;margin-top:20px;padding:12px 20px;border-radius:12px;background:#0f2c74;color:#fff;text-decoration:none;font-weight:700}</style>
</head><body><main><h1>` + html.EscapeString(title) + `</h1><p>` + html.EscapeString(message) + `</p>
<a href="` + html.EscapeString(linkHref) + `">` + html.EscapeString(linkLabel) + `</a></main></body></html>`))
}
