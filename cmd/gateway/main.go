package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"strings"
	"net/url"
	"time"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxIdleConnections  = 100
	maxIdlePerHost      = 20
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

	proxy := httpx.NewMux()
	for _, item := range gatewayRoutes(cfg) {
		target, parseErr := url.Parse(item.target)
		if parseErr != nil {
			log.Fatalf("gateway: nieprawidłowy adres %s: %v", item.target, parseErr)
		}

		handler := http.Handler(newReverseProxy(target, item.strip))
		proxy.Handle(httpx.MethodAny, item.prefix, handler)
		proxy.Handle(httpx.MethodAny, item.prefix+"/*", handler)
	}

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, r *http.Request) error {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": cfg.ServiceName})
		return nil
	})
	mux.Handle(httpx.MethodAny, "/", authsvc.TrustedPrincipal(sessions)(proxyHandler(proxy)))

	if err := app.Run(cfg, app.Wrap(mux, cfg)); err != nil {
		log.Fatalf("gateway: %v", err)
	}
}

func proxyHandler(proxy *httpx.Mux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := httpx.NewRecorder()
		proxy.ServeHTTP(recorder, r)
		if recorder.Status() != http.StatusNotFound {
			recorder.Flush(w)
			return
		}

		httpx.WriteError(w, httpx.NotFound("Nie znaleziono zasobu"))
	})
}

type route struct {
	prefix string
	target string
	public bool
	strip  string
}

func gatewayRoutes(cfg config.Config) []route {
	return []route{
		{prefix: "/auth", target: cfg.AuthServiceURL, public: true},
		{prefix: "/chatbot", target: cfg.ContentURL, public: true},
		{prefix: "/categories", target: cfg.ContentURL, public: true},
		{prefix: "/localities", target: cfg.ContentURL, public: true},
		{prefix: "/posts", target: cfg.ContentURL, public: true},
		{prefix: "/incidents", target: cfg.ContentURL, public: true},
		{prefix: "/portal", target: cfg.ContentURL, public: true},
		{prefix: "/pages", target: cfg.ContentURL, public: true},
		{prefix: "/marketplace", target: cfg.MarketplaceURL, public: true},
		{prefix: "/classifieds", target: cfg.ModerationURL, public: true},
		{prefix: "/businesses", target: cfg.ModerationURL, public: true},
		{prefix: "/submissions", target: cfg.ModerationURL, public: false},
		{prefix: "/notifications", target: cfg.ModerationURL, public: false},
		{prefix: "/editor/portal", target: cfg.ContentURL, public: false},
		{prefix: "/editor/site-pages", target: cfg.ContentURL, public: false},
		{prefix: "/editor/marketplace", target: cfg.MarketplaceURL, public: false},
		{prefix: "/editor/reports", target: cfg.MarketplaceURL, public: false},
		{prefix: "/editor/submissions/publish", target: cfg.ModerationURL, public: false, strip: "/editor"},
		{prefix: "/editor", target: cfg.ModerationURL, public: false},
		{prefix: "/content", target: cfg.ContentURL, public: true},
	}
}

func newReverseProxy(target *url.URL, strip string) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: &http.Transport{
			MaxIdleConns:        maxIdleConnections,
			MaxIdleConnsPerHost: maxIdlePerHost,
			IdleConnTimeout:     idleConnectionExpiry,
		},
		Rewrite: func(request *httputil.ProxyRequest) {
			path := request.In.URL.Path
			if strip != "" {
				path = strings.TrimPrefix(path, strip)
				if !strings.HasPrefix(path, "/") {
					path = "/" + path
				}
			}
			query := request.In.URL.RawQuery

			request.Out.URL.Scheme = target.Scheme
			request.Out.URL.Host = target.Host
			request.Out.URL.Path = path
			request.Out.URL.RawPath = ""
			request.Out.URL.RawQuery = query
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
