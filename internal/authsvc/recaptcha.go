package authsvc

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/localpulse/service/internal/httpx"
)

// Recaptcha weryfikuje tokeny Google reCAPTCHA v3.
type Recaptcha struct {
	secret   string
	minScore float64
	client   *http.Client
}

// NewRecaptcha tworzy weryfikator; pusty sekret wyłącza sprawdzanie.
func NewRecaptcha(secret string, minScore float64) *Recaptcha {
	return &Recaptcha{
		secret:   secret,
		minScore: minScore,
		client:   &http.Client{Timeout: 8 * time.Second},
	}
}

type recaptchaResponse struct {
	Success bool    `json:"success"`
	Score   float64 `json:"score"`
}

// Verify sprawdza token reCAPTCHA.
func (r *Recaptcha) Verify(ctx context.Context, token, remoteIP string) error {
	if strings.TrimSpace(r.secret) == "" {
		return nil
	}
	if strings.TrimSpace(token) == "" {
		return httpx.NewError(http.StatusBadRequest, "RECAPTCHA_FAILED", "Brak tokenu reCAPTCHA")
	}

	form := url.Values{"secret": {r.secret}, "response": {token}}
	if remoteIP != "" {
		form.Set("remoteip", remoteIP)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://www.google.com/recaptcha/api/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := r.client.Do(request)
	if err != nil {
		return httpx.NewError(http.StatusBadRequest, "RECAPTCHA_FAILED", "Weryfikacja reCAPTCHA nie powiodła się")
	}
	defer func() { _ = response.Body.Close() }()

	var payload recaptchaResponse
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return httpx.NewError(http.StatusBadRequest, "RECAPTCHA_FAILED", "Weryfikacja reCAPTCHA nie powiodła się")
	}
	if !payload.Success {
		return httpx.NewError(http.StatusBadRequest, "RECAPTCHA_FAILED", "Weryfikacja reCAPTCHA nie powiodła się")
	}
	if payload.Score > 0 && payload.Score < r.minScore {
		return httpx.NewError(http.StatusBadRequest, "RECAPTCHA_FAILED", fmt.Sprintf("Wynik reCAPTCHA zbyt niski (%.2f)", payload.Score))
	}
	return nil
}
