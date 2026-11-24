package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"time"

	"github.com/localpulse/service/internal/app"
	"github.com/localpulse/service/internal/authsvc"
	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	maxIdleConnections   = 200
	maxIdlePerHost       = 50
	idleConnectionExpiry = 90 * time.Second
)

func main() {
	cfg, err := config.Load("gateway")
	if err != nil {
		log.Fatalf("gateway: %v", err)
	}

	pool, err := app.Bootstrap(cfg)
	if err != nil {
		log.Fatalf("gateway: %v", err)
	}
	defer pool.Close()

	auth := authsvc.NewService(repo.NewUsers(pool.Pool), repo.NewSessions(pool.Pool), cfg.SessionTTL)

	proxy := httpx.NewMux()
	for _, item := range routes(cfg) {
		target, parseErr := url.Parse(item.target)
		if parseErr != nil {
			log.Fatalf("gateway: nieprawidłowy adres %s: %v", item.target, parseErr)
		}

		handler := http.Handler(newReverseProxy(target))
		if !item.public {
			handler = authsvc.RequireTrustedAuth(handler)
		}
		prefixed := httpx.NewPrefix(item.prefix, handler)
		proxy.Handle(http.MethodAny, item.prefix, prefixed)
		proxy.Handle(http.MethodAny, item.prefix+"/*", prefixed)
	}

	mux := httpx.NewMux()
	mux.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, r *http.Request) error {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": cfg.ServiceName})
		return nil
	})
	mux.Handle(http.MethodAny, "/", authsvc.TrustedPrincipal(proxy))

	if err := app.Run(cfg, app.Wrap(mux, cfg)); err != nil {
		log.Fatalf("gateway: %v", err)
	}
}

type route struct {
	prefix string
	target string
	public bool
}

func routes(cfg config.Config) []route {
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
		{prefix: "/editor", target: cfg.ModerationURL, public: false},
		{prefix: "/content", target: cfg.ContentURL, public: true},
	}
}

func newReverseProxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: &http.Transport{
			MaxIdleConns:        maxIdleConnections,
			MaxIdleConnsPerHost: maxIdlePerHost,
			IdleConnTimeout:     idleConnectionExpiry,
		},
		Rewrite: func(request *httputil.ProxyRequest) {
			request.SetURL(target)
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
