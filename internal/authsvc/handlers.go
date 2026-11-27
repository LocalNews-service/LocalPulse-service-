package authsvc

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
	"github.com/localpulse/service/internal/validate"
)

type Handlers struct {
	service   *Service
	recaptcha RecaptchaVerifier
	cookies   CookiePolicy
	editorKey string
}

type RecaptchaVerifier interface {
	Verify(ctx context.Context, token, remoteIP string) error
}

func NewHandlers(service *Service, recaptcha RecaptchaVerifier, cookies CookiePolicy, editorKey string) *Handlers {
	return &Handlers{service: service, recaptcha: recaptcha, cookies: cookies, editorKey: editorKey}
}

type registerRequest struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirmPassword"`
	AcceptTerms     any    `json:"acceptTerms"`
	Role            string `json:"role"`
	EditorKey       string `json:"editorKey"`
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


func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) error {
	var payload registerRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	if err := h.recaptcha.Verify(r.Context(), payload.RecaptchaToken, clientIP(r)); err != nil {
		return err
	}

	if details := validateRegistration(payload); len(details) > 0 {
		return validationError("Błąd walidacji", details)
	}

	var (
		user    model.User
		session auth.Session
		err     error
	)
	if strings.EqualFold(strings.TrimSpace(payload.Role), "editor") {
		user, session, err = h.service.RegisterEditor(
			r.Context(),
			strings.TrimSpace(payload.Name),
			normalizeEmail(payload.Email),
			payload.Password,
			payload.EditorKey,
			h.editorKey,
		)
	} else {
		user, session, err = h.service.Register(
			r.Context(),
			strings.TrimSpace(payload.Name),
			normalizeEmail(payload.Email),
			payload.Password,
			auth.RoleUser,
		)
	}
	if errors.Is(err, ErrEditorKeyRequired) {
		return httpx.NewError(http.StatusForbidden, "EDITOR_KEY_REQUIRED", "Rejestracja redakcji jest wyłączona — skontaktuj się z administratorem portalu")
	}
	if errors.Is(err, ErrEditorKeyInvalid) {
		return httpx.Forbidden("Nieprawidłowy klucz redakcji")
	}
	if errors.Is(err, ErrEmailExists) {
		return httpx.NewError(http.StatusConflict, "EMAIL_EXISTS", "Konto z tym adresem email już istnieje")
	}
	if err != nil {
		return err
	}

	h.cookies.Write(w, session.Token)
	httpx.WriteJSON(w, http.StatusCreated, authResponse{
		Message: "Konto utworzone.",
		UserID:  user.ID,
		Token:   session.Token,
		User:    user.ToClient(),
	})
	return nil
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) error {
	var payload loginRequest
	if err := httpx.DecodeJSON(r, &payload); err != nil {
		return err
	}

	if err := h.recaptcha.Verify(r.Context(), payload.RecaptchaToken, clientIP(r)); err != nil {
		return err
	}

	if details := validateLogin(payload); len(details) > 0 {
		return validationError("Błąd walidacji", details)
	}

	user, session, err := h.service.Login(
		r.Context(),
		normalizeEmail(payload.Email),
		payload.Password,
		strings.EqualFold(strings.TrimSpace(payload.Role), "editor"),
	)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		return httpx.NewError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Nieprawidłowy email lub hasło")
	case errors.Is(err, ErrNotEditor):
		return httpx.Forbidden("To konto nie ma uprawnień redaktora")
	case err != nil:
		return err
	}

	h.cookies.Write(w, session.Token)
	httpx.WriteJSON(w, http.StatusOK, authResponse{Token: session.Token, User: user.ToClient()})
	return nil
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) error {
	principal, ok := auth.PrincipalFrom(r.Context())
	if !ok {
		return httpx.Unauthorized("Wymagane logowanie")
	}

	user, err := h.service.UserByID(r.Context(), principal.UserID)
	if errors.Is(err, repo.ErrNotFound) {
		return httpx.Unauthorized("Sesja wygasła")
	}
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]model.ClientUser{"user": user.ToClient()})
	return nil
}

// Logout always succeeds for the browser: the session cookie is cleared even
// when the token had already expired, so a stale tab cannot keep a dead session.
func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) error {
	principal, _ := auth.PrincipalFrom(r.Context())
	h.cookies.Clear(w)
	if principal.Token == "" {
		httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return nil
	}
	if err := h.service.Logout(r.Context(), principal.Token); err != nil {
		return err
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}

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

func validateRegistration(payload registerRequest) []httpx.FieldDetail {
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
	if strings.EqualFold(strings.TrimSpace(payload.Role), "editor") && strings.TrimSpace(payload.EditorKey) == "" {
		errors.Add("editorKey", "Klucz redakcji jest wymagany")
	}
	return toDetails(errors)
}

func validateLogin(payload loginRequest) []httpx.FieldDetail {
	errors := &validate.Errors{}
	errors.Email("email", payload.Email)
	errors.Required("password", payload.Password, 8, "Hasło musi mieć minimum 8 znaków")
	errors.MaxLength("password", payload.Password, 128, "Hasło jest za długie")
	return toDetails(errors)
}

func validationError(message string, details []httpx.FieldDetail) error {
	return &httpx.APIError{
		Status:  http.StatusBadRequest,
		Code:    "VALIDATION_ERROR",
		Message: message,
		Details: details,
	}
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
		if candidate := strings.TrimSpace(parts[0]); candidate != "" {
			return candidate
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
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
