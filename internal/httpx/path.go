package httpx

import (
	"net/http"
	"strings"
)

// APIPrefix is the single address the browser talks to.
const APIPrefix = "/api"

// PublicPath returns the path as the browser sent it, undoing the /api prefix
// added by the frontend proxy. Both the proxy and the gateway strip it, so a
// handler can resolve the same address no matter which hop it serves.
func PublicPath(r *http.Request) string {
	path := r.URL.Path
	if path == APIPrefix {
		return "/"
	}
	if rest, found := strings.CutPrefix(path, APIPrefix+"/"); found {
		return "/" + rest
	}
	return path
}
