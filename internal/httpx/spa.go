package httpx

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// SPA serves a single page application: an existing file wins, every other
// path falls back to index.html so deep links such as /login or /ads/42 work
// after a reload. Unknown /api paths stay 404 so a broken call is not answered
// with HTML.
func SPA(assets fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(assets))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cleaned := path.Clean("/" + r.URL.Path)
		if strings.HasPrefix(cleaned, APIPrefix) {
			WriteError(w, NotFound("Nie znaleziono zasobu"))
			return
		}

		if file, err := assets.Open(strings.TrimPrefix(cleaned, "/")); err == nil {
			_ = file.Close()
			serveAsset(w, r, fileServer)
			return
		}

		serveIndex(w, r, assets)
	})
}

func serveAsset(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if strings.HasPrefix(r.URL.Path, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
	}
	next.ServeHTTP(w, r)
}

func serveIndex(w http.ResponseWriter, r *http.Request, assets fs.FS) {
	content, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		WriteError(w, NotFound("Aplikacja nie została zbudowana"))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(content)
}
