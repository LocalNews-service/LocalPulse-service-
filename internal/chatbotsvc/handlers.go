package chatbotsvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

type Handlers struct {
	submissions *repo.Submissions
}

func NewHandlers(submissions *repo.Submissions) *Handlers {
	return &Handlers{submissions: submissions}
}

const maxMessageSize = 2000

type chatRequest struct {
	Message   string         `json:"message"`
	SessionID string         `json:"sessionId"`
	Context   map[string]any `json:"context"`
}

type chatResponse struct {
	Reply     string   `json:"reply"`
	SessionID string   `json:"sessionId"`
	Intent    string   `json:"intent"`
	Options   []string `json:"options"`
	ActionURL string   `json:"actionUrl,omitempty"`
}

func (h *Handlers) Chat(w http.ResponseWriter, r *http.Request) error {
	var payload chatRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	message := strings.TrimSpace(payload.Message)
	if message == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "message", Message: "Wiadomość jest wymagana"})
	}
	if len([]rune(message)) > maxMessageSize {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "message", Message: "Wiadomość jest zbyt długa"})
	}

	reply := respond(message)
	if sessionID := strings.TrimSpace(payload.SessionID); sessionID != "" {
		reply.SessionID = sessionID
	}

	httpx.WriteJSON(w, http.StatusOK, reply)
	return nil
}

func (h *Handlers) MyStatus(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	submissions, err := h.submissions.ByUser(r.Context(), principal.UserID)
	if err != nil {
		return err
	}

	pending := 0
	published := 0
	for _, submission := range submissions {
		switch submission.StatusCode {
		case "PENDING":
			pending++
		case "PUBLISHED":
			published++
		}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"total":     len(submissions),
		"pending":   pending,
		"published": published,
	})
	return nil
}

func respond(message string) chatResponse {
	normalized := strings.ToLower(message)
	switch {
	case containsAny(normalized, "zgłos", "zglos", "dodać", "dodac", "raport"):
		return chatResponse{
			Reply:     "Możesz dodać zgłoszenie w formularzu — opisz sytuację, dodaj zdjęcia i lokalizację.",
			Intent:    "submit",
			Options:   []string{"Dodaj zgłoszenie", "Jakie są zasady?", "Pomoc"},
			ActionURL: "/zglos",
		}
	case containsAny(normalized, "artykuł", "artykul", "aktualno", "news"):
		return chatResponse{
			Reply:     "Najnowsze materiały znajdziesz w sekcji Aktualności.",
			Intent:    "news",
			Options:   []string{"Pokaż aktualności", "Popularne", "Pomoc"},
			ActionURL: "/aktualnosci",
		}
	case containsAny(normalized, "ogłosze", "oglosze", "sprzeda", "kupię", "kupie"):
		return chatResponse{
			Reply:     "Ogłoszenia lokalne są w sekcji Marketplace — możesz dodać własne w kilka chwil.",
			Intent:    "marketplace",
			Options:   []string{"Otwórz marketplace", "Dodaj ogłoszenie", "Pomoc"},
			ActionURL: "/marketplace",
		}
	case containsAny(normalized, "pomoc", "pomóż", "pomoz", "jak"):
		return chatResponse{
			Reply:   "Mogę pomóc ze zgłoszeniami, aktualnościami i ogłoszeniami. O co dokładnie chodzi?",
			Intent:  "help",
			Options: []string{"Dodaj zgłoszenie", "Pokaż aktualności", "Otwórz marketplace"},
		}
	default:
		return chatResponse{
			Reply:   "Jestem lokalnym asystentem. Opisz sprawę, a podpowiem, gdzie ją zgłosić.",
			Intent:  "unknown",
			Options: []string{"Dodaj zgłoszenie", "Pokaż aktualności", "Pomoc"},
		}
	}
}

func containsAny(haystack string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(haystack, needle) {
			return true
		}
	}
	return false
}
