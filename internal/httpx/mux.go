package httpx

import (
	"net/http"
	"strings"
)

const MethodAny = "*"

type Route struct {
	Method  string
	Pattern string
	Handler http.Handler
}

type Mux struct {
	routes []compiledRoute
}

type compiledRoute struct {
	method   string
	segments []string
	tail     bool
	handler  http.Handler
}

func NewMux() *Mux {
	return &Mux{}
}

func (m *Mux) Handle(method, pattern string, handler http.Handler) {
	trimmed := strings.TrimSuffix(pattern, "*")
	route := compiledRoute{
		method:   strings.ToUpper(method),
		segments: splitPath(trimmed),
		tail:     strings.HasSuffix(pattern, "*"),
		handler:  handler,
	}
	m.routes = append(m.routes, route)
}

func (m *Mux) HandleFunc(method, pattern string, fn HandlerFunc) {
	m.Handle(method, pattern, Handle(fn))
}

func (m *Mux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestSegments := splitPath(r.URL.Path)

	for _, route := range m.routes {
		if route.method != r.Method && route.method != MethodAny {
			continue
		}
		params, ok := matchRoute(route, requestSegments)
		if !ok {
			continue
		}
		route.handler.ServeHTTP(w, r.WithContext(WithParams(r.Context(), params)))
		return
	}

	for _, route := range m.routes {
		if route.method != MethodAny {
			continue
		}
		params, ok := matchRoute(route, requestSegments)
		if !ok {
			continue
		}
		route.handler.ServeHTTP(w, r.WithContext(WithParams(r.Context(), params)))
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
		if _, ok := matchRoute(route, requestSegments); ok {
			return true
		}
	}
	return false
}

func matchRoute(route compiledRoute, request []string) (map[string]string, bool) {
	if !route.tail {
		return matchSegments(route.segments, request)
	}

	if len(route.segments) == 0 {
		return map[string]string{}, true
	}
	if len(request) < len(route.segments) {
		return nil, false
	}
	params, ok := matchSegments(route.segments, request[:len(route.segments)])
	if !ok {
		return nil, false
	}
	for index := len(route.segments); index < len(request); index++ {
		if request[index] == "" {
			return nil, false
		}
	}
	return params, true
}

func splitPath(path string) []string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func isParam(segment string) bool {
	if len(segment) < 2 || !strings.HasPrefix(segment, ":") {
		return false
	}
	for _, char := range segment[1:] {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && (char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func matchSegments(pattern, request []string) (map[string]string, bool) {
	if len(pattern) == 0 {
		return map[string]string{}, true
	}
	if len(pattern) != len(request) {
		return nil, false
	}

	params := make(map[string]string, 2)
	for index, segment := range pattern {
		if isParam(segment) {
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
