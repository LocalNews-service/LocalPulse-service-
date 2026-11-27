package consentsvc

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	policyVersion    = "tcf-2025-01"
	maxVisitorLength = 64
	historyLimit     = 20
)

// Purposes are the consent categories the panel asks about. A purpose the
// request does not mention is denied, never granted.
var purposes = []string{"necessary", "analytics", "advertising", "personalization", "measurement"}

type Handlers struct {
	consents *repo.Consents
}

func NewHandlers(consents *repo.Consents) *Handlers {
	return &Handlers{consents: consents}
}

type consentRequest struct {
	VisitorID     string          `json:"visitorId"`
	Purposes      map[string]bool `json:"purposes"`
	PolicyVersion string          `json:"policyVersion"`
}

// Save records one consent decision with its timestamp, the policy version and
// a hashed address, so the choice can be proven later.
func (h *Handlers) Save(w http.ResponseWriter, r *http.Request) error {
	var payload consentRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	visitorID := strings.TrimSpace(payload.VisitorID)
	if visitorID == "" || len(visitorID) > maxVisitorLength {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "visitorId", Message: "Brak identyfikatora przeglądarki"})
	}

	userID := ""
	if principal, ok := auth.PrincipalFrom(r.Context()); ok {
		userID = principal.UserID
	}

	decision := make(map[string]bool, len(purposes))
	for _, purpose := range purposes {
		decision[purpose] = purpose == "necessary" || payload.Purposes[purpose]
	}

	version := strings.TrimSpace(payload.PolicyVersion)
	if version == "" {
		version = policyVersion
	}

	record, err := h.consents.Save(r.Context(), repo.ConsentInput{
		VisitorID:     visitorID,
		UserID:        userID,
		Purposes:      decision,
		PolicyVersion: version,
		UserAgent:     httpx.TrimHeader(r.Header.Get("User-Agent"), 300),
		IPHash:        hashAddress(r),
	})
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusCreated, record)
	return nil
}

// History answers what this browser decided, newest first, so the panel can
// show "zmieniono 12 maja" instead of guessing.
func (h *Handlers) History(w http.ResponseWriter, r *http.Request) error {
	visitorID := strings.TrimSpace(r.URL.Query().Get("visitorId"))
	if visitorID == "" || len(visitorID) > maxVisitorLength {
		return httpx.BadRequest("Błąd walidacji",
			httpx.FieldDetail{Field: "visitorId", Message: "Brak identyfikatora przeglądarki"})
	}

	items, err := h.consents.History(r.Context(), visitorID, historyLimit)
	if err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"data":          items,
		"purposes":      purposes,
		"policyVersion": policyVersion,
	})
	return nil
}

func hashAddress(r *http.Request) string {
	address := httpx.ClientAddress(r)
	if address == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(address + "|" + time.Now().UTC().Format("2006-01-02")))
	return hex.EncodeToString(sum[:])
}
