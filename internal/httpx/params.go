package httpx

import "context"

type paramsKey struct{}

// WithParams zapisuje parametry ścieżki w kontekście żądania.
func WithParams(ctx context.Context, params map[string]string) context.Context {
	return context.WithValue(ctx, paramsKey{}, params)
}

// PathParam zwraca parametr ścieżki o podanej nazwie.
func PathParam(r interface{ Context() context.Context }, name string) string {
	params, ok := r.Context().Value(paramsKey{}).(map[string]string)
	if !ok {
		return ""
	}
	return params[name]
}
