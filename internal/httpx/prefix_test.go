package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPrefixStripsAndRejects(t *testing.T) {
	prefix := NewPrefix("/marketplace/ads", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"path": r.URL.Path})
	}))

	cases := map[string]struct {
		path   string
		status int
		body   string
	}{
		"/marketplace/ads":        {"/marketplace/ads", http.StatusOK, `{"path":"/"}` + "\n"},
		"/marketplace/ads/42":     {"/marketplace/ads/42", http.StatusOK, `{"path":"/42"}` + "\n"},
		"/marketplace/categories": {"/marketplace/categories", http.StatusNotFound, ""},
	}

	for name, want := range cases {
		recorder := httptest.NewRecorder()
		prefix.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, name, nil))
		if recorder.Code != want.status {
			t.Fatalf("%s: status = %d, chcę %d", name, recorder.Code, want.status)
		}
		if want.body != "" && recorder.Body.String() != want.body {
			t.Fatalf("%s: ciało = %q, chcę %q", name, recorder.Body.String(), want.body)
		}
	}
}
