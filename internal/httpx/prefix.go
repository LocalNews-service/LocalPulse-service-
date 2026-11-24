package httpx

import (
	"net/http"
	"strings"
)

type Prefix struct {
	prefix  string
	handler http.Handler
}

func NewPrefix(prefix string, handler http.Handler) *Prefix {
	return &Prefix{prefix: strings.TrimSuffix(prefix, "/"), handler: handler}
}

func stripPrefix(path, prefix string) string {
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" {
		return "/"
	}
	if !strings.HasPrefix(rest, "/") {
		return "/" + rest
	}
	return rest
}

func (p *Prefix) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != p.prefix && !strings.HasPrefix(r.URL.Path, p.prefix+"/") {
		WriteError(w, NotFound("Nie znaleziono zasobu"))
		return
	}

	trimmed := *r
	trimmed.URL.Path = stripPrefix(r.URL.Path, p.prefix)
	p.handler.ServeHTTP(w, &trimmed)
}
