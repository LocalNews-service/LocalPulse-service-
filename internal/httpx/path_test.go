package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicPathStripsAPIPrefix(t *testing.T) {
	cases := map[string]string{
		"/api":            "/",
		"/api/":           "/",
		"/api/auth/login": "/auth/login",
		"/api/ads/42":     "/ads/42",
		"/auth/login":     "/auth/login",
		"/apix/ads":       "/apix/ads",
		"/":               "/",
	}

	for input, want := range cases {
		request := httptest.NewRequest(http.MethodGet, input, nil)
		if got := PublicPath(request); got != want {
			t.Fatalf("PublicPath(%q) = %q, chcę %q", input, got, want)
		}
	}
}

func TestMuxServesAPIPrefixedRoutes(t *testing.T) {
	mux := NewMux()
	mux.HandleFunc(http.MethodPost, "/auth/login", func(w http.ResponseWriter, r *http.Request) error {
		WriteJSON(w, http.StatusOK, map[string]string{"path": PublicPath(r)})
		return nil
	})

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/auth/login", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, chcę 200", recorder.Code)
	}
	if body := recorder.Body.String(); body != `{"path":"/auth/login"}`+"\n" {
		t.Fatalf("ciało = %q", body)
	}
}
