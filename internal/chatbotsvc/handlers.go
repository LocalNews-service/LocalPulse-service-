// Package chatbotsvc implementuje prostego asystenta rozmowy portalu.
package chatbotsvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

// Handlers to warstwa HTTP asystenta.
type Handlers struct {
	content *repo.Content
	portal  *repo.Portal
}

// NewHandlers tworzy handlery asystenta.
func NewHandlers(content *repo.Content, portal *repo.Portal) *Handlers {
	return &Handlers{content: content, portal: portal}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type request struct {
	Messages []message `json:"messages"`
}

type response struct {
	Reply  string   `json:"reply"`
	Links  []string `json:"links"`
	Intent string   `json:"intent"`
}

// Chat obsługuje POST /chatbot.
func (h *Handlers) Chat(w http.ResponseWriter, r *http.Request) error {
	var payload request
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	question := ""
	for i := len(payload.Messages) - 1; i >= 0; i-- {
		if payload.Messages[i].Role == "user" && strings.TrimSpace(payload.Messages[i].Content) != "" {
			question = strings.TrimSpace(payload.Messages[i].Content)
			break
		}
	}
	if question == "" {
		return httpx.BadRequest("Brak pytania", httpx.FieldDetail{Field: "messages", Message: "Podaj treść pytania"})
	}

	lowered := strings.ToLower(question)
	switch {
	case containsAny(lowered, "artykuł", "artykul", "news", "wiadomośc", "wiadomosc", "informacj"):
		posts, err := h.content.Trending(r.Context(), 3)
		if err != nil {
			return err
		}
		links := make([]string, 0, len(posts))
		for _, post := range posts {
			links = append(links, "/artykuly/"+post.Slug)
		}
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "content",
			Reply:  "Oto najczęściej czytane materiały z naszego portalu. Kliknij, aby otworzyć artykuł.",
			Links:  links,
		})
		return nil

	case containsAny(lowered, "ogłoszeni", "ogloszeni", "kupić", "kupic", "sprzeda", "marketplace"):
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "marketplace",
			Reply:  "W zakładce Ogłoszenia znajdziesz oferty sprzedaży, kupna i ogłoszenia grzecznościowe z Twojej okolicy.",
			Links:  []string{"/ogloszenia/przegladaj"},
		})
		return nil

	case containsAny(lowered, "firm", "usług", "uslug", "katalog"):
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "business",
			Reply:  "Katalog firm grupuje lokalne usługi i przedsiębiorców z powiatu biłgorajskiego.",
			Links:  []string{"/katalog-firm/przegladaj"},
		})
		return nil

	case containsAny(lowered, "zgłos", "zglos", "zdarzeni", "wypadek", "awari"):
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "submission",
			Reply:  "Możesz zgłosić zdarzenie w formularzu Zgłoś zdarzenie. Redakcja zweryfikuje zgłoszenie i opublikuje artykuł.",
			Links:  []string{"/zglos-zdarzenie"},
		})
		return nil

	case containsAny(lowered, "konto", "logowan", "rejestr", "hasł", "hasl"):
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "account",
			Reply:  "Zaloguj się lub utwórz konto, aby śledzić swoje zgłoszenia, ogłoszenia i wizytówki firm.",
			Links:  []string{"/logowanie", "/rejestracja"},
		})
		return nil

	case containsAny(lowered, "kontakt", "redakcj", "telefon", "e-mail", "email"):
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "contact",
			Reply:  "Dane kontaktowe redakcji znajdziesz na stronie Kontakt.",
			Links:  []string{"/kontakt"},
		})
		return nil

	default:
		httpx.WriteJSON(w, http.StatusOK, response{
			Intent: "fallback",
			Reply:  "Jestem asystentem portalu. Mogę pomóc znaleźć artykuły, ogłoszenia, firmy oraz wyjaśnić, jak zgłosić zdarzenie.",
			Links:  []string{"/", "/artykuly", "/ogloszenia/przegladaj"},
		})
		return nil
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, needle) {
			return true
		}
	}
	return false
}
