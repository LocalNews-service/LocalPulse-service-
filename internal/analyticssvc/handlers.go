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
	errors *repo.JsErrors
}

func NewHandlers(vitals *repo.Vitals, jsErrors *repo.JsErrors) *Handlers {
	return &Handlers{vitals: vitals, errors: jsErrors}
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
		Path:       valueOr(payload.Path, "/"),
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

// StartSession records one browsing session, the denominator of the error rate.
func (h *Handlers) StartSession(w http.ResponseWriter, r *http.Request) error {
	var payload struct {
		SessionID  string `json:"sessionId"`
		DeviceType string `json:"deviceType"`
	}
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	session := strings.TrimSpace(payload.SessionID)
	if session == "" || len(session) > maxVisitor {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "sessionId", Message: "Brak identyfikatora sesji"})
	}

	if err := h.vitals.StartSession(r.Context(), session, deviceOf(payload.DeviceType)); err != nil {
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

type jsErrorRequest struct {
	Message    string `json:"message"`
	Source     string `json:"source"`
	Stack      string `json:"stack"`
	Path       string `json:"path"`
	DeviceType string `json:"deviceType"`
	SessionID  string `json:"sessionId"`
}

// CollectError stores one uncaught browser error, so the newsroom can see how
// many sessions break.
func (h *Handlers) CollectError(w http.ResponseWriter, r *http.Request) error {
	var payload jsErrorRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	message := strings.TrimSpace(payload.Message)
	if message == "" || strings.TrimSpace(payload.SessionID) == "" {
		return httpx.BadRequest("Błąd walidacji", httpx.FieldDetail{Field: "message", Message: "Brak treści błędu"})
	}

	err := h.errors.Record(r.Context(), model.JsError{
		Message:    repo.TrimText(message, 300),
		Source:     repo.TrimText(payload.Source, 200),
		Stack:      repo.TrimText(payload.Stack, 2000),
		Path:       valueOr(payload.Path, "/"),
		DeviceType: deviceOf(payload.DeviceType),
		SessionID:  repo.TrimText(payload.SessionID, maxVisitor),
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// ErrorRate is the share of sessions with at least one error.
func (h *Handlers) ErrorRate(w http.ResponseWriter, r *http.Request) error {
	rate, err := h.errors.Rate(r.Context())
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, rate)
	return nil
}

func valueOr(value, fallback string) string {
	trimmed := repo.TrimText(value, maxPathLength)
	if trimmed == "" {
		return fallback
	}
	return trimmed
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
