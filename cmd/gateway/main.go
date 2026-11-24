package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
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
	upstream := newUpstreamRouter(gatewayRoutes(cfg))

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, r *http.Request) error {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": cfg.ServiceName})
		return nil
	})
	mux.Handle(httpx.MethodAny, "/", authsvc.TrustedPrincipal(sessions)(upstream))

	if err := app.Run(cfg, app.Wrap(mux, cfg)); err != nil {
		log.Fatalf("gateway: %v", err)
	}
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
	for _, item := range u.routes {
		if !matchesPrefix(r.URL.Path, item.prefix) || isExcluded(r.URL.Path, item.excludes) {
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

func gatewayRoutes(cfg config.Config) []route {
	return []route{
		{prefix: "/auth", target: cfg.AuthServiceURL},
		{prefix: "/chatbot", target: cfg.ContentURL},
		{prefix: "/categories", target: cfg.ContentURL},
		{prefix: "/localities", target: cfg.ContentURL},
		{prefix: "/posts", target: cfg.ContentURL},
		{prefix: "/incidents", target: cfg.ContentURL},
		{prefix: "/portal", target: cfg.ContentURL},
		{prefix: "/pages", target: cfg.ContentURL},
		{prefix: "/marketplace", target: cfg.MarketplaceURL},
		{prefix: "/ads", target: cfg.MarketplaceURL, rewrite: "/marketplace/ads"},
		{prefix: "/favorites", target: cfg.MarketplaceURL, rewrite: "/marketplace/favorites"},
		{prefix: "/messages", target: cfg.MarketplaceURL, rewrite: "/marketplace/messages"},
		{prefix: "/classifieds", target: cfg.ModerationURL},
		{prefix: "/businesses", target: cfg.ModerationURL},
		{prefix: "/submissions", target: cfg.ModerationURL},
		{prefix: "/notifications", target: cfg.ModerationURL},
		{prefix: "/editor/portal", target: cfg.ContentURL},
		{prefix: "/editor/site-pages", target: cfg.ContentURL},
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
			exclude: []string{"/editor/portal", "/editor/site-pages", "/editor/marketplace", "/editor/reports", "/editor/posts"},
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
			request.Out.URL.Path = rewritePath(request.In.URL.Path, rewrite, routeRewrite)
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

func rewritePath(path, rewrite string, rewriteMap map[string]string) string {
	for prefix, replacement := range rewriteMap {
		if strings.HasPrefix(path, prefix) {
			return replacement + strings.TrimPrefix(path, prefix)
		}
	}
	if rewrite == "" {
		return path
	}
	return rewrite
}
