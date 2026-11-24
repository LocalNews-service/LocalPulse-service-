package authsvc

import (
	"net/http"
	"strings"
	"time"

	"github.com/localpulse/service/internal/auth"
)

const (
	SessionCookieName   = "lp_session"
	sessionCookiePath   = "/"
	secureCookieOffFlag = "off"
)

type CookiePolicy struct {
	Secure   bool
	SameSite http.SameSite
	TTL      time.Duration
}

func NewCookiePolicy(secure bool, ttl time.Duration) CookiePolicy {
	return CookiePolicy{Secure: secure, SameSite: http.SameSiteLaxMode, TTL: ttl}
}

func (p CookiePolicy) Write(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     sessionCookiePath,
		HttpOnly: true,
		Secure:   p.Secure,
		SameSite: p.SameSite,
		MaxAge:   int(p.TTL.Seconds()),
	})
}

func (p CookiePolicy) Clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     sessionCookiePath,
		HttpOnly: true,
		Secure:   p.Secure,
		SameSite: p.SameSite,
		MaxAge:   -1,
	})
}

func RequestToken(r *http.Request) string {
	if token := auth.BearerToken(r.Header.Get("Authorization")); token != "" {
		return token
	}
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(cookie.Value)
}
