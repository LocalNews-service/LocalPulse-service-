// Brama API: weryfikuje sesję i kieruje żądania do mikroserwisów.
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

	routes := []route{
		{prefix: "/auth", target: cfg.AuthServiceURL, public: true},
		{prefix: "/chatbot", target: cfg.ContentURL, public: true},
		{prefix: "/marketplace", target: cfg.MarketplaceURL, public: true},
		{prefix: "/editor", target: cfg.ModerationURL, public: false},
		{prefix: "/content", target: cfg.ContentURL, public: true},
	}

	proxy := httpx.NewMux()
	for _, item := range routes {
		target, parseErr := url.Parse(item.target)
		if parseErr != nil {
			log.Fatalf("gateway: nieprawidłowy adres %s: %v", item.target, parseErr)
		}
		reverse := newReverseProxy(target)
		handler := http.Handler(reverse)
		if !item.public {
			handler = authsvc.RequireTrustedAuth(handler)
		}
		proxy.Handle(http.MethodAny, item.prefix, httpx.NewPrefix(item.prefix, handler))
		proxy.Handle(http.MethodAny, item.prefix+"/*", httpx.NewPrefix(item.prefix, handler))
	}

	handler := httpx.NewMux()
	handler.HandleFunc(http.MethodGet, "/health", func(w http.ResponseWriter, r *http.Request) error {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": cfg.ServiceName})
		return nil
	})
	handler.Handle(http.MethodAny, "/", authsvc.TrustedPrincipal(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})))

	if err := app.Run(cfg, app.Wrap(handler, cfg)); err != nil {
		log.Fatalf("gateway: %v", err)
	}
}

type route struct {
	prefix string
	target string
	public bool
}

func newReverseProxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Transport: &http.Transport{
			MaxIdleConns:        200,
			MaxIdleConnsPerHost: 50,
			IdleConnTimeout:     90 * time.Second,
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
