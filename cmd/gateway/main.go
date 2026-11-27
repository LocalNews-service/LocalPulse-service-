package main

import (
	"io/fs"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxIdleConnections   = 100
	maxIdlePerHost       = 20
	idleConnectionExpiry = 90 * time.Second
)

func main() {
	cfg, loadErr := config.Load("gateway")
	if loadErr != nil {
		log.Fatalf("gateway: %v", loadErr)
	}

	pool, err := app.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("gateway: %v", err)
	}
	defer pool.Close()

	sessions := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)
	routes := gatewayRoutes(cfg)
	upstream := newUpstreamRouter(routes)
	api := apiRoots(routes)

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, r *http.Request) error {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": cfg.ServiceName})
		return nil
	})
	mux.Handle(httpx.MethodAny, "/", authsvc.TrustedPrincipal(sessions)(upstream))

	var handler http.Handler = mux
	if assets := staticAssets(cfg.StaticDir); assets != nil {
		handler = spaAware(mux, assets, api)
	}

	if err := app.Run(cfg, app.Wrap(handler, cfg)); err != nil {
		log.Fatalf("gateway: %v", err)
	}
}

// spaAware lets the gateway serve the built frontend when STATIC_DIR points at
// it. A browser asks for a page (text/html in Accept) and gets index.html for
// every application route; a fetch from the page asks for JSON and keeps the
// API routing, so /ads is the marketplace page for the browser and the
// marketplace list for the Vue client.
func spaAware(api http.Handler, assets fs.FS, roots []string) http.Handler {
	spa := httpx.SPA(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, httpx.APIPrefix) || (isAPIResource(roots, httpx.PublicPath(r)) && !wantsHTML(r)) {
			api.ServeHTTP(w, r)
			return
		}
		spa.ServeHTTP(w, r)
	})
}

func wantsHTML(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}

// staticAssets opens STATIC_DIR; an empty or unreadable directory leaves the
// gateway API only.
func staticAssets(dir string) fs.FS {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	assets := os.DirFS(dir)
	if _, err := fs.Stat(assets, "index.html"); err != nil {
		log.Printf("gateway: STATIC_DIR=%s bez index.html, serwuję tylko API", dir)
		return nil
	}
	return assets
}

// isAPIResource keeps the unprefixed API addresses (used by the Docker image
// and by the smoke tests) out of the single page application fallback.
func isAPIResource(roots []string, path string) bool {
	for _, prefix := range roots {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}

type route struct {
	prefix     string
	target     string
	rewrite    string
	rewriteMap map[string]string
	exclude    []string
}

type upstreamRoute struct {
	prefix      string
	proxy       *httputil.ReverseProxy
	excludes    []string
	specificity int
}

type upstreamRouter struct {
	routes []upstreamRoute
}

func newUpstreamRouter(routes []route) *upstreamRouter {
	prepared := make([]upstreamRoute, 0, len(routes))
	for _, item := range routes {
		target, err := url.Parse(item.target)
		if err != nil {
			log.Fatalf("gateway: nieprawidłowy adres %s: %v", item.target, err)
		}
		prepared = append(prepared, upstreamRoute{
			prefix:      item.prefix,
			proxy:       newReverseProxy(target, item.rewrite, item.rewriteMap),
			excludes:    item.exclude,
			specificity: len(strings.Trim(item.prefix, "/")),
		})
	}

	sort.SliceStable(prepared, func(i, j int) bool {
		return prepared[i].specificity > prepared[j].specificity
	})
	return &upstreamRouter{routes: prepared}
}

func (u *upstreamRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := httpx.PublicPath(r)
	for _, item := range u.routes {
		if !matchesPrefix(path, item.prefix) || isExcluded(path, item.excludes) {
			continue
		}
		item.proxy.ServeHTTP(w, r)
		return
	}
	httpx.WriteError(w, httpx.NotFound("Nie znaleziono zasobu"))
}

func matchesPrefix(path, prefix string) bool {
	trimmed := strings.TrimSuffix(prefix, "/")
	if trimmed == "" {
		return true
	}
	return path == trimmed || strings.HasPrefix(path, trimmed+"/")
}

func isExcluded(path string, excludes []string) bool {
	for _, item := range excludes {
		if matchesPrefix(path, item) {
			return true
		}
	}
	return false
}

// apiRoots are the first segments the gateway forwards to a service, derived
// from the route table so the single page application never swallows an API
// address.
func apiRoots(routes []route) []string {
	seen := make(map[string]struct{}, len(routes)+1)
	roots := make([]string, 0, len(routes)+1)
	add := func(root string) {
		if _, ok := seen[root]; ok {
			return
		}
		seen[root] = struct{}{}
		roots = append(roots, root)
	}

	add("/health")
	add(httpx.APIPrefix)
	for _, item := range routes {
		if root := "/" + strings.SplitN(strings.Trim(item.prefix, "/"), "/", 2)[0]; root != "/" {
			add(root)
		}
	}
	return roots
}

func gatewayRoutes(cfg config.Config) []route {
	return []route{
		{prefix: "/auth", target: cfg.AuthServiceURL},
		{prefix: "/chatbot", target: cfg.ContentURL},
		{prefix: "/search", target: cfg.ContentURL},
		{prefix: "/categories", target: cfg.ContentURL},
		{prefix: "/localities", target: cfg.ContentURL},
		{prefix: "/posts", target: cfg.ContentURL},
		{prefix: "/incidents", target: cfg.ContentURL},
		{prefix: "/portal", target: cfg.ContentURL},
		{prefix: "/pages", target: cfg.ContentURL},
		{prefix: "/authors", target: cfg.ContentURL},
		{prefix: "/tags", target: cfg.ContentURL},
		{prefix: "/consent", target: cfg.ContentURL},
		{prefix: "/newsletter", target: cfg.ContentURL},
		{prefix: "/series", target: cfg.ContentURL},
		{prefix: "/personalization", target: cfg.ContentURL},
		{prefix: "/push", target: cfg.ContentURL},
		{prefix: "/analytics", target: cfg.ContentURL},
		{prefix: "/experiments", target: cfg.ContentURL},
		{prefix: "/rss", target: cfg.ContentURL},
		{prefix: "/atom", target: cfg.ContentURL},
		{prefix: "/sitemap.xml", target: cfg.ContentURL},
		{prefix: "/robots.txt", target: cfg.ContentURL},
		{prefix: "/marketplace", target: cfg.MarketplaceURL},
		{prefix: "/ads", target: cfg.MarketplaceURL, rewrite: "/marketplace/ads"},
		{prefix: "/favorites", target: cfg.MarketplaceURL, rewrite: "/marketplace/favorites"},
		{
			prefix:  "/messages",
			target:  cfg.MarketplaceURL,
			rewrite: "/marketplace/messages",
			rewriteMap: map[string]string{
				"/messages/conversations": "/marketplace/messages/conversations",
			},
		},
		{prefix: "/classifieds", target: cfg.ModerationURL},
		{prefix: "/businesses", target: cfg.ModerationURL},
		{prefix: "/submissions", target: cfg.ModerationURL},
		{prefix: "/notifications", target: cfg.ModerationURL},
		{prefix: "/editor/portal", target: cfg.ContentURL},
		{prefix: "/editor/site-pages", target: cfg.ContentURL},
		{prefix: "/editor/authors", target: cfg.ContentURL},
		{prefix: "/editor/newsletter", target: cfg.ContentURL},
		{prefix: "/editor/push", target: cfg.ContentURL},
		{prefix: "/editor/analytics", target: cfg.ContentURL},
		{prefix: "/editor/experiments", target: cfg.ContentURL},
		{prefix: "/editor/aggregator", target: cfg.ContentURL},
		{prefix: "/editor/marketplace", target: cfg.MarketplaceURL},
		{prefix: "/editor/reports", target: cfg.MarketplaceURL},
		{
			prefix:  "/editor/posts",
			target:  cfg.ModerationURL,
			rewrite: "/editor/submissions/publish",
			rewriteMap: map[string]string{
				"/editor/posts/submissions/": "/editor/submissions/",
			},
		},
		{
			prefix:  "/editor",
			target:  cfg.ModerationURL,
			exclude: []string{"/editor/portal", "/editor/site-pages", "/editor/authors", "/editor/newsletter",
				"/editor/push", "/editor/analytics", "/editor/experiments", "/editor/aggregator",
				"/editor/marketplace", "/editor/reports", "/editor/posts"},
		},
		{prefix: "/content", target: cfg.ContentURL},
	}
}

func newReverseProxy(target *url.URL, rewrite string, routeRewrite map[string]string) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: &http.Transport{
			MaxIdleConns:        maxIdleConnections,
			MaxIdleConnsPerHost: maxIdlePerHost,
			IdleConnTimeout:     idleConnectionExpiry,
		},
		Rewrite: func(request *httputil.ProxyRequest) {
			request.Out.URL.Scheme = target.Scheme
			request.Out.URL.Host = target.Host
			request.Out.URL.Path = rewritePath(httpx.PublicPath(request.In), rewrite, routeRewrite)
			request.Out.URL.RawPath = ""
			request.Out.URL.RawQuery = request.In.URL.RawQuery
			request.Out.Host = target.Host
			request.Out.Header.Del("X-User-Id")
			request.Out.Header.Del("X-User-Role")
			request.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("gateway: %s %s: %v", r.Method, r.URL.Path, err)
			httpx.WriteError(w, httpx.NewError(http.StatusBadGateway, "UPSTREAM_UNAVAILABLE", "Usługa jest chwilowo niedostępna"))
		},
	}
}

// rewritePath maps a public address onto the internal one: the longest
// rewriteMap entry that matches wins, otherwise the fixed rewrite applies.
func rewritePath(path, rewrite string, rewriteMap map[string]string) string {
	longest := ""
	for prefix := range rewriteMap {
		if strings.HasPrefix(path, prefix) && len(prefix) > len(longest) {
			longest = prefix
		}
	}
	if longest != "" {
		return rewriteMap[longest] + strings.TrimPrefix(path, longest)
	}
	if rewrite == "" {
		return path
	}
	return rewrite
}
