package auth

import "context"

type principalKey struct{}

// WithPrincipal zapisuje zalogowanego użytkownika w kontekście.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFrom zwraca zalogowanego użytkownika z kontekstu.
func PrincipalFrom(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(Principal)
	return principal, ok
}
