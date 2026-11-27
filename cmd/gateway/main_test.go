package main

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
)

func apiStub(t *testing.T) http.Handler {
	t.Helper()
	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, r *http.Request) error {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	})
	mux.Handle(httpx.MethodAny, "/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"path": httpx.PublicPath(r)})
	}))
	return mux
}

func staticDir(t *testing.T) fs.FS {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>app</html>"), 0o600); err != nil {
		t.Fatalf("index.html: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o700); err != nil {
		t.Fatalf("assets: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("console.log(1)"), 0o600); err != nil {
		t.Fatalf("app.js: %v", err)
	}
	return os.DirFS(dir)
}

var testRoots = []string{"/health", "/api", "/auth", "/ads", "/marketplace"}

func serve(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	return serveAs(t, handler, method, path, "text/html,application/xhtml+xml")
}

// serveAs sends a request with the given Accept header: a browser asks for
// text/html, the page's own fetch asks for JSON.
func serveAs(t *testing.T, handler http.Handler, method, path, accept string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Accept", accept)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestSPAFallbackServesAppRoutes(t *testing.T) {
	handler := spaAware(apiStub(t), staticDir(t), testRoots)

	for _, path := range []string{"/", "/login", "/register", "/ads", "/ads/42", "/user/history"} {
		recorder := serve(t, handler, http.MethodGet, path)
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: status = %d, chcę 200", path, recorder.Code)
		}
		if body := recorder.Body.String(); body != "<html>app</html>" {
			t.Fatalf("%s: ciało = %q, chcę index.html", path, body)
		}
	}
}

func TestSPAKeepsAPIRoutes(t *testing.T) {
	handler := spaAware(apiStub(t), staticDir(t), testRoots)

	cases := map[string]string{
		"/health":           `{"status":"ok"}`,
		"/api/auth/login":   `{"path":"/auth/login"}`,
		"/api/ads":          `{"path":"/ads"}`,
		"/api/marketplace/categories": `{"path":"/marketplace/categories"}`,
	}

	for path, want := range cases {
		recorder := serveAs(t, handler, http.MethodGet, path, "application/json")
		if recorder.Code != http.StatusOK {
			t.Fatalf("%s: status = %d", path, recorder.Code)
		}
		if body := strings.TrimSpace(recorder.Body.String()); body != want {
			t.Fatalf("%s: ciało = %q, chcę %q", path, body, want)
		}
	}
}

func TestStaticAssetsAreServedWithLongCache(t *testing.T) {
	handler := spaAware(apiStub(t), staticDir(t), testRoots)

	recorder := serve(t, handler, http.MethodGet, "/assets/app.js")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if got := recorder.Body.String(); got != "console.log(1)" {
		t.Fatalf("ciało = %q", got)
	}
	if cache := recorder.Header().Get("Cache-Control"); cache == "" {
		t.Fatal("brak nagłówka Cache-Control dla pliku z /assets")
	}
}

func TestStaticAssetsMissingWithoutIndex(t *testing.T) {
	if assets := staticAssets(t.TempDir()); assets != nil {
		t.Fatal("katalog bez index.html nie może być serwowany")
	}
	if assets := staticAssets(""); assets != nil {
		t.Fatal("pusty STATIC_DIR nie może być serwowany")
	}
}

func TestRewritePathPrefersLongestEntry(t *testing.T) {
	rewrites := map[string]string{
		"/editor/posts/submissions/": "/editor/submissions/",
		"/editor/posts/":             "/editor/publish/",
	}

	cases := map[string]string{
		"/editor/posts/submissions/42/publish": "/editor/submissions/42/publish",
		"/editor/posts/42":                     "/editor/publish/42",
		"/ads":                                 "/ads",
	}

	for input, want := range cases {
		if got := rewritePath(input, "", rewrites); got != want {
			t.Fatalf("rewritePath(%q) = %q, chcę %q", input, got, want)
		}
	}

	if got := rewritePath("/ads/42", "/marketplace/ads", nil); got != "/marketplace/ads" {
		t.Fatalf("rewrite stały = %q", got)
	}
}

func TestGatewayRoutesKeepAliasesOnTheMarketplace(t *testing.T) {
	routes := gatewayRoutes(config.Config{
		AuthServiceURL: "http://auth:8080",
		ContentURL:     "http://content:8080",
		ModerationURL:  "http://moderation:8080",
		MarketplaceURL: "http://marketplace:8080",
	})

	for _, prefix := range []string{"/ads", "/favorites", "/messages", "/marketplace", "/auth"} {
		found := false
		for _, item := range routes {
			if item.prefix == prefix {
				found = true
			}
		}
		if !found {
			t.Fatalf("brak trasy dla %s", prefix)
		}
	}
}

func TestAPIRootsCoverEveryServicePrefix(t *testing.T) {
	routes := gatewayRoutes(config.Config{
		AuthServiceURL: "http://auth:8080",
		ContentURL:     "http://content:8080",
		ModerationURL:  "http://moderation:8080",
		MarketplaceURL: "http://marketplace:8080",
	})
	roots := apiRoots(routes)

	for _, want := range []string{"/api", "/health", "/auth", "/ads", "/messages", "/marketplace", "/editor", "/classifieds"} {
		if !isAPIResource(roots, want) {
			t.Fatalf("%s nie jest traktowane jako API", want)
		}
	}
	for _, page := range []string{"/", "/login", "/register", "/user/history"} {
		if isAPIResource(roots, page) {
			t.Fatalf("%s jest stroną aplikacji, nie API", page)
		}
	}
}

func TestBrowserAndClientShareTheAdsAddress(t *testing.T) {
	handler := spaAware(apiStub(t), staticDir(t), testRoots)

	page := serveAs(t, handler, http.MethodGet, "/ads", "text/html,application/xhtml+xml")
	if body := page.Body.String(); body != "<html>app</html>" {
		t.Fatalf("przeglądarka dostaje %q, chcę index.html", body)
	}

	list := serveAs(t, handler, http.MethodGet, "/ads", "application/json")
	if body := strings.TrimSpace(list.Body.String()); body != `{"path":"/ads"}` {
		t.Fatalf("aplikacja dostaje %q, chcę JSON z API", body)
	}
}

func TestAPIPrefixIsAlwaysAPI(t *testing.T) {
	handler := spaAware(apiStub(t), staticDir(t), testRoots)

	recorder := serveAs(t, handler, http.MethodGet, "/api/ads", "text/html")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if body := strings.TrimSpace(recorder.Body.String()); body != `{"path":"/ads"}` {
		t.Fatalf("/api/ads zwróciło %q, chcę JSON z API", body)
	}
}
