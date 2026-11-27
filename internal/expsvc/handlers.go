package expsvc

import (
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxKeyLength     = 64
	maxVisitorLength = 64
)

type Handlers struct {
	experiments *repo.Experiments
}

func NewHandlers(experiments *repo.Experiments) *Handlers {
	return &Handlers{experiments: experiments}
}

// Assign answers which variant this visitor sees. An unknown experiment is not
// an error for the page: it just gets the default layout.
func (h *Handlers) Assign(w http.ResponseWriter, r *http.Request) error {
	key := strings.TrimSpace(httpx.PathParam(r, "key"))
	visitor := strings.TrimSpace(r.URL.Query().Get("visitorId"))
	if key == "" || len(key) > maxKeyLength {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "key", Message: "Brak nazwy testu"})
	}
	if visitor == "" || len(visitor) > maxVisitorLength {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "visitorId", Message: "Brak identyfikatora"})
	}

	experiment, variant, err := h.experiments.Assign(r.Context(), key, visitor)
	if errors.Is(err, repo.ErrExperimentNotFound) {
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"key": key, "variant": "", "active": false})
		return nil
	}
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"key":      experiment.Key,
		"surface":  experiment.Surface,
		"variant":  variant,
		"active":   true,
	})
	return nil
}

type eventRequest struct {
	Key       string `json:"key"`
	VisitorID string `json:"visitorId"`
	Variant   string `json:"variant"`
	Event     string `json:"event"`
}

// Track records an exposure or a click so the panel can compare variants.
func (h *Handlers) Track(w http.ResponseWriter, r *http.Request) error {
	var payload eventRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}
	if strings.TrimSpace(payload.Key) == "" || strings.TrimSpace(payload.VisitorID) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "key", Message: "Brak testu lub czytelnika"})
	}

	err := h.experiments.Record(r.Context(), strings.TrimSpace(payload.Key), payload.VisitorID,
		strings.TrimSpace(payload.Variant), strings.TrimSpace(payload.Event))
	if errors.Is(err, repo.ErrExperimentNotFound) {
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handlers) Results(w http.ResponseWriter, r *http.Request) error {
	result, err := h.experiments.Results(r.Context(), strings.TrimSpace(httpx.PathParam(r, "key")))
	if errors.Is(err, repo.ErrExperimentNotFound) {
		return httpx.NotFound("Nie znaleziono testu")
	}
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, result)
	return nil
}
