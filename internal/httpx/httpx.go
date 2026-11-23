// Package httpx dostarcza wspólne helpery HTTP: odpowiedzi JSON, obsługę błędów,
// middleware CORS, logowanie i odzyskiwanie po panice.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// ErrorBody to standardowa odpowiedź błędu API.
type ErrorBody struct {
	Error   string        `json:"error"`
	Code    string        `json:"code"`
	Details []FieldDetail `json:"details,omitempty"`
}

// FieldDetail opisuje błąd pojedynczego pola formularza.
type FieldDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// APIError to błąd domenowy z kodem HTTP.
type APIError struct {
	Status  int
	Code    string
	Message string
	Details []FieldDetail
}

func (e *APIError) Error() string { return e.Message }

// Nowy błąd o podanym statusie i kodzie.
func NewError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

// BadRequest tworzy błąd 400 z kodem VALIDATION_ERROR.
func BadRequest(message string, details ...FieldDetail) *APIError {
	return &APIError{Status: http.StatusBadRequest, Code: "VALIDATION_ERROR", Message: message, Details: details}
}

// NotFound tworzy błąd 404.
func NotFound(message string) *APIError {
	return NewError(http.StatusNotFound, "NOT_FOUND", message)
}

// Forbidden tworzy błąd 403.
func Forbidden(message string) *APIError {
	return NewError(http.StatusForbidden, "FORBIDDEN", message)
}

// Unauthorized tworzy błąd 401.
func Unauthorized(message string) *APIError {
	return NewError(http.StatusUnauthorized, "UNAUTHORIZED", message)
}

// WriteJSON zapisuje dowolną wartość jako JSON.
func WriteJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Error("nie udało się zapisać odpowiedzi JSON", "error", err)
	}
}

// WriteError tłumaczy błąd na odpowiedź JSON.
func WriteError(w http.ResponseWriter, err error) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		apiErr = NewError(http.StatusInternalServerError, "INTERNAL_ERROR", "Błąd serwera")
	}
	if apiErr.Status >= http.StatusInternalServerError {
		slog.Error("błąd obsługi żądania", "error", err)
	}
	WriteJSON(w, apiErr.Status, ErrorBody{
		Error:   apiErr.Message,
		Code:    apiErr.Code,
		Details: apiErr.Details,
	})
}

// DecodeJSON czyta ciało żądania do podanej struktury.
func DecodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 4<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return BadRequest("Nieprawidłowe dane wejściowe")
	}
	return nil
}

// HandlerFunc to funkcja obsługi zwracająca błąd zamiast ręcznego pisania odpowiedzi.
type HandlerFunc func(http.ResponseWriter, *http.Request) error

// Handle opakowuje HandlerFunc w http.HandlerFunc z obsługą błędów.
func Handle(fn HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			WriteError(w, err)
		}
	}
}

// Recover zamienia panikę na odpowiedź 500.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("panic podczas obsługi żądania", "panic", recovered, "stack", string(debug.Stack()))
				WriteJSON(w, http.StatusInternalServerError, ErrorBody{
					Error: "Błąd serwera",
					Code:  "INTERNAL_ERROR",
				})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Logger loguje każde żądanie wraz z czasem obsługi.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		slog.Info("żądanie",
			"method", r.Method,
			"path", r.URL.Path,
			"status", recorder.status,
			"duration", time.Since(started).String(),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// CORS dodaje nagłówki cross-origin dla dozwolonych źródeł.
func CORS(allowedOrigins []string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		allowed[origin] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && isAllowed(origin, allowed) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isAllowed(origin string, allowed map[string]struct{}) bool {
	if _, ok := allowed[origin]; ok {
		return true
	}
	trimmed := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
	host := trimmed
	if idx := strings.IndexAny(trimmed, ":/"); idx >= 0 {
		host = trimmed[:idx]
	}
	return host == "localhost" || host == "127.0.0.1"
}

// Chain składa middleware w kolejności od pierwszego do ostatniego.
func Chain(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
	wrapped := handler
	for index := len(middlewares) - 1; index >= 0; index-- {
		wrapped = middlewares[index](wrapped)
	}
	return wrapped
}
