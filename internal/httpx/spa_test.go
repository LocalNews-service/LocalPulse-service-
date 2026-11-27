package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func testAssets() fstest.MapFS {
	return fstest.MapFS{
		"index.html":   {Data: []byte("<html>app</html>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
}

func TestSPAServesRoutesAndAssets(t *testing.T) {
	spa := SPA(testAssets())

	cases := []struct {
		path   string
		status int
		body   string
	}{
		{"/", http.StatusOK, "<html>app</html>"},
		{"/login", http.StatusOK, "<html>app</html>"},
		{"/ads/42", http.StatusOK, "<html>app</html>"},
		{"/assets/app.js", http.StatusOK, "console.log(1)"},
		{"/api/ads", http.StatusNotFound, ""},
	}

	for _, want := range cases {
		recorder := httptest.NewRecorder()
		spa.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, want.path, nil))
		if recorder.Code != want.status {
			t.Fatalf("%s: status = %d, chcę %d", want.path, recorder.Code, want.status)
		}
		if want.body != "" && recorder.Body.String() != want.body {
			t.Fatalf("%s: ciało = %q, chcę %q", want.path, recorder.Body.String(), want.body)
		}
	}
}

func TestSPAReportsMissingBuild(t *testing.T) {
	recorder := httptest.NewRecorder()
	SPA(fstest.MapFS{}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, chcę 404", recorder.Code)
	}
}
