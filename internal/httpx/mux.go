package httpx

import (
	"net/http"
	"strings"
)

// Route definiuje trasę: metodę, wzorzec ścieżki i handler.
type Route struct {
	Method  string
	Pattern string
	Handler http.Handler
}

// Mux to prosty router oparty na wzorcach z parametrami w stylu :id.
type Mux struct {
	routes []compiledRoute
}

type compiledRoute struct {
	method   string
	segments []string
	handler  http.Handler
}

// NewMux tworzy pusty router.
func NewMux() *Mux {
	return &Mux{}
}

// Handle rejestruje trasę.
func (m *Mux) Handle(method, pattern string, handler http.Handler) {
	m.routes = append(m.routes, compiledRoute{
		method:   strings.ToUpper(method),
		segments: splitPath(pattern),
		handler:  handler,
	})
}

// HandleFunc rejestruje trasę z HandlerFunc zwracającym błąd.
func (m *Mux) HandleFunc(method, pattern string, fn HandlerFunc) {
	m.Handle(method, pattern, Handle(fn))
}

// ServeHTTP dopasowuje trasę i wywołuje handler.
func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestSegments := splitPath(r.URL.Path)

	for _, route := range m.routes {
		if route.method != r.Method && route.method != http.MethodAny {
			continue
		}
		params, ok := matchSegments(route.segments, requestSegments)
		if !ok {
			continue
		}
		*r = *r.WithContext(WithParams(r.Context(), params))
		route.handler.ServeHTTP(w, r)
		return
	}

	if m.hasPath(requestSegments) {
		WriteError(w, NewError(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Metoda niedozwolona"))
		return
	}
	WriteError(w, NotFound("Nie znaleziono zasobu"))
}

func (m *Mux) hasPath(requestSegments []string) bool {
	for _, route := range m.routes {
		if _, ok := matchSegments(route.segments, requestSegments); ok {
			return true
		}
	}
	return false
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func matchSegments(pattern, request []string) (map[string]string, bool) {
	if len(pattern) != len(request) {
		return nil, false
	}

	params := make(map[string]string, 2)
	for index, segment := range pattern {
		if strings.HasPrefix(segment, ":") {
			if request[index] == "" {
				return nil, false
			}
			params[segment[1:]] = request[index]
			continue
		}
		if segment != request[index] {
			return nil, false
		}
	}
	return params, true
}
