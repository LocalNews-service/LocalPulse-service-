package authsvc

import (
	"errors"
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

type Middleware struct {
	service *Service
}

func NewMiddleware(service *Service) *Middleware {
	return &Middleware{service: service}
}

func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, err := m.principal(r)
		if err != nil {
			httpx.WriteError(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
	})
}

func (m *Middleware) RequireEditor(next http.Handler) http.Handler {
	return m.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, _ := auth.PrincipalFrom(r.Context())
		if !principal.IsEditor() {
			httpx.WriteError(w, httpx.Forbidden("Wymagane uprawnienia redaktora"))
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (m *Middleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if principal, err := m.principal(r); err == nil {
			r = r.WithContext(auth.WithPrincipal(r.Context(), principal))
		}
		next.ServeHTTP(w, r)
	})
}

func TrustedPrincipal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := strings.TrimSpace(r.Header.Get("X-User-Id"))
		if userID == "" {
			next.ServeHTTP(w, r)
			return
		}
		role := auth.RoleUser
		if strings.EqualFold(r.Header.Get("X-User-Role"), string(auth.RoleEditor)) {
			role = auth.RoleEditor
		}
		principal := auth.Principal{
			UserID: userID,
			Role:   role,
			Token:  auth.BearerToken(r.Header.Get("Authorization")),
		}
		next.ServeHTTP(w, r.WithContext(auth.WithPrincipal(r.Context(), principal)))
	})
}

func RequireTrustedAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.PrincipalFrom(r.Context()); !ok {
			httpx.WriteError(w, httpx.Unauthorized("Wymagane logowanie"))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func RequireTrustedEditor(next http.Handler) http.Handler {
	return RequireTrustedAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		principal, _ := auth.PrincipalFrom(r.Context())
		if !principal.IsEditor() {
			httpx.WriteError(w, httpx.Forbidden("Wymagane uprawnienia redaktora"))
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func (m *Middleware) principal(r *http.Request) (auth.Principal, error) {
	token := auth.BearerToken(r.Header.Get("Authorization"))
	if token == "" {
		return auth.Principal{}, httpx.Unauthorized("Wymagane logowanie")
	}

	session, user, err := m.service.Authenticate(r.Context(), token)
	if errors.Is(err, repo.ErrNotFound) {
		return auth.Principal{}, httpx.Unauthorized("Sesja wygasła")
	}
	if err != nil {
		return auth.Principal{}, err
	}

	return auth.Principal{
		UserID: user.ID,
		Email:  user.Email,
		Name:   user.Name,
		Role:   session.Role,
		Token:  token,
	}, nil
}
