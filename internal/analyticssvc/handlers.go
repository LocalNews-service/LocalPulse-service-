package analyticssvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxMetricLength = 32
	maxPathLength   = 200
	maxVisitor      = 64
)

type Handlers struct {
	vitals *repo.Vitals
}

func NewHandlers(vitals *repo.Vitals) *Handlers {
	return &Handlers{vitals: vitals}
}

type vitalRequest struct {
	Metric     string  `json:"metric"`
	Value      float64 `json:"value"`
	Rating     string  `json:"rating"`
	Path       string  `json:"path"`
	DeviceType string  `json:"deviceType"`
	Connection string  `json:"connection"`
	VisitorID  string  `json:"visitorId"`
}

// Collect stores one Core Web Vitals sample. It is a beacon: the browser never
// waits for the answer.
func (h *Handlers) Collect(w http.ResponseWriter, r *http.Request) error {
	var payload vitalRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	metric := strings.TrimSpace(payload.Metric)
	if metric == "" || len(metric) > maxMetricLength {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "metric", Message: "Brak metryki"})
	}

	vital := model.WebVital{
		Metric:     metric,
		Value:      payload.Value,
		Rating:     ratingOf(payload.Rating),
		Path:       repo.TrimText(payload.Path, maxPathLength),
		DeviceType: deviceOf(payload.DeviceType),
		Connection: repo.TrimText(payload.Connection, 24),
		VisitorID:  repo.TrimText(payload.VisitorID, maxVisitor),
	}
	if vital.Path == "" {
		vital.Path = "/"
	}

	if err := h.vitals.Record(r.Context(), vital); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// Summary is the editor's view: p75 per metric over a week, plus the slowest
// pages of the metric asked for.
func (h *Handlers) Summary(w http.ResponseWriter, r *http.Request) error {
	summary, err := h.vitals.Summary(r.Context())
	if err != nil {
		return err
	}

	metric := strings.TrimSpace(r.URL.Query().Get("metric"))
	pages := []model.WebVitalSummary{}
	if metric != "" {
		pages, err = h.vitals.ByPath(r.Context(), metric, 20)
		if err != nil {
			return err
		}
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"metrics": summary,
		"pages":   pages,
		"window":  "7d",
	})
	return nil
}

func ratingOf(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "good", "needs-improvement", "poor":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "good"
	}
}

func deviceOf(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "mobile", "tablet", "desktop":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "desktop"
	}
}
