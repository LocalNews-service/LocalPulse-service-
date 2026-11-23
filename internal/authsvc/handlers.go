package authsvc

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
	"github.com/localpulse/service/internal/validate"
)

// Handlers to warstwa HTTP serwisu uwierzytelniania.
type Handlers struct {
	service   *Service
	recaptcha RecaptchaVerifier
}

// RecaptchaVerifier weryfikuje tokeny Google reCAPTCHA.
type RecaptchaVerifier interface {
	Verify(ctx context.Context, token, remoteIP string) error
}

// NewHandlers tworzy handlery uwierzytelniania.
func NewHandlers(service *Service, recaptcha RecaptchaVerifier) *Handlers {
	return &Handlers{service: service, recaptcha: recaptcha}
}

type registerRequest struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	AcceptTerms     any    `json:"acceptTerms"`
	Role            string `json:"role"`
	RecaptchaToken  string `json:"recaptchaToken"`
}

type loginRequest struct {
	Email          string `json:"email"`
	Password       string `json:"password"`
	Role           string `json:"role"`
	RecaptchaToken string `json:"recaptchaToken"`
}

type authResponse struct {
	Message string           `json:"message,omitempty"`
	UserID  string           `json:"userId,omitempty"`
	Token   string           `json:"token"`
	User    model.ClientUser `json:"user"`
}

// Register obsługuje POST /auth/register.
func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) error {
	var payload registerRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	if err := h.recaptcha.Verify(r.Context(), payload.RecaptchaToken, clientIP(r)); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Required("name", payload.Name, 2, "Imię musi mieć minimum 2 znaki")
	errors.MaxLength("name", payload.Name, 50, "Imię jest za długie")
	errors.Email("email", payload.Email)
	errors.PasswordStrength("password", payload.Password)
	if payload.Password != payload.ConfirmPassword {
		errors.Add("confirmPassword", "Hasła nie są identyczne")
	}
	if !acceptedTerms(payload.AcceptTerms) {
		errors.Add("acceptTerms", "Musisz zaakceptować regulamin")
	}
	if !errors.Empty() {
		return &httpx.APIError{
			Status:  http.StatusBadRequest,
			Code:    "VALIDATION_ERROR",
			Message: "Błąd walidacji",
			Details: toDetails(errors),
		}
	}

	role := auth.RoleUser
	if strings.EqualFold(payload.Role, "editor") {
		role = auth.RoleEditor
	}

	user, session, err := h.service.Register(r.Context(), strings.TrimSpace(payload.Name), normalizeEmail(payload.Email), payload.Password, role)
	if errors.Is(err, ErrEmailExists) {
		return httpx.NewError(http.StatusConflict, "EMAIL_EXISTS", "Konto z tym adresem email już istnieje")
	}
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusCreated, authResponse{
		Message: "Konto utworzone.",
		UserID:  user.ID,
		Token:   session.Token,
		User:    user.ToClient(),
	})
	return nil
}

// Login obsługuje POST /auth/login.
func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) error {
	var payload loginRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	if err := h.recaptcha.Verify(r.Context(), payload.RecaptchaToken, clientIP(r)); err != nil {
		return err
	}

	errors := &validate.Errors{}
	errors.Email("email", payload.Email)
	errors.Required("password", payload.Password, 8, "Hasło musi mieć minimum 8 znaków")
	errors.MaxLength("password", payload.Password, 128, "Hasło jest za długie")
	if !errors.Empty() {
		return &httpx.APIError{
			Status:  http.StatusBadRequest,
			Code:    "VALIDATION_ERROR",
			Message: "Błąd walidacji",
			Details: toDetails(errors),
		}
	}

	user, session, err := h.service.Login(r.Context(), normalizeEmail(payload.Email), payload.Password, payload.Role == "editor")
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		return httpx.NewError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Nieprawidłowy email lub hasło")
	case errors.Is(err, ErrNotEditor):
		return httpx.Forbidden("To konto nie ma uprawnień redaktora")
	case err != nil:
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, authResponse{Token: session.Token, User: user.ToClient()})
	return nil
}

// Me obsługuje GET /auth/me.
func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	user, err := h.service.users.FindByID(r.Context(), principal.UserID)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.Unauthorized("Sesja wygasła")
	}
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]model.ClientUser{"user": user.ToClient()})
	return nil
}

// Logout obsługuje POST /auth/logout.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	if err := h.service.Logout(r.Context(), principal.Token); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

// Session obsługuje GET /auth/session dla bramy.
func (h *Handlers) Session(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"userId": principal.UserID,
		"role":   string(principal.Role),
		"email":  principal.Email,
		"name":   principal.Name,
	})
	return nil
}

func acceptedTerms(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return typed == "on" || typed == "true"
	default:
		return false
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}
	return r.RemoteAddr
}

func toDetails(errors *validate.Errors) []httpx.FieldDetail {
	details := make([]httpx.FieldDetail, 0, len(errors.Items()))
	for _, item := range errors.Items() {
		details = append(details, httpx.FieldDetail{Field: item.Field, Message: item.Message})
	}
	return details
}
