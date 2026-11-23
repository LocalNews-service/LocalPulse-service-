package httpx

import (
	"net/http"
	"strings"
)

// Prefix to router zagnieżdżony, który dopasowuje ścieżki zaczynające się od prefiksu.
type Prefix struct {
	prefix  string
	handler http.Handler
}

// NewPrefix tworzy router zagnieżdżony dla prefiksu.
func NewPrefix(prefix string, handler http.Handler) *Prefix {
	return &Prefix{prefix: strings.TrimSuffix(prefix, "/"), handler: handler}
}

// ServeHTTP usuwa prefiks ze ścieżki i przekazuje żądanie dalej.
func (p *Prefix) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, p.prefix+"/") {
		WriteError(w, NotFound("Nie znaleziono zasobu"))
		return
	}

	trimmed := *r
	trimmed.URL.Path = strings.TrimPrefix(r.URL.Path, p.prefix)
	p.handler.ServeHTTP(w, &trimmed)
}
