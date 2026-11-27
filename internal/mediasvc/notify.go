package mediasvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/newsletter"
)

// NotifyReaders is the editor action after an episode is published.
func (h *Handlers) NotifyReaders(w http.ResponseWriter, r *http.Request, notify newsletter.Sender) error {
	slug := strings.TrimSpace(httpx.PathParam(r, "slug"))

	var payload struct {
		Title string `json:"title"`
		URL   string `json:"url"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Title) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "title", Message: "Brak tytułu odcinka"})
	}

	item, err := h.series.BySlug(r.Context(), slug, "")
	if err != nil {
		return err
	}

	emails, err := h.subscriptions.NewEpisode(r.Context(), slug)
	if err != nil {
		return err
	}
	if len(emails) == 0 {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"sent": 0, "recipients": 0})
		return nil
	}

	body := `<h2>` + payload.Title + `</h2><p>Nowy odcinek programu „` + item.Title + `”.</p>` +
		`<p><a href="` + payload.URL + `">Posłuchaj</a></p>`
	sent, err := newsletter.SendBulk(notify, emails, "Nowy odcinek: "+payload.Title, body)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"sent": sent, "recipients": len(emails)})
	return nil
}
