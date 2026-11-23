// Package auth zawiera wspólne typy sesji i tokenów używane przez bramę oraz
// serwisy wewnętrzne LocalPulse.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"time"
)

// Role to rola użytkownika w systemie.
type Role string

// Dostępne role.
const (
	RoleUser   Role = "USER"
	RoleEditor Role = "EDITOR"
)

// ClientRole zwraca rolę w formacie używanym przez frontend.
func (r Role) ClientRole() string {
	if r == RoleEditor {
		return "editor"
	}
	return "user"
}

// Principal opisuje zalogowanego użytkownika w kontekście żądania.
type Principal struct {
	UserID string
	Email  string
	Name   string
	Role   Role
	Token  string
}

// IsEditor informuje, czy użytkownik jest redaktorem.
func (p Principal) IsEditor() bool {
	return p.Role == RoleEditor
}

// Session opisuje sesję w bazie danych.
type Session struct {
	Token     string
	UserID    string
	Role      Role
	ExpiresAt time.Time
}

// Expired informuje, czy sesja wygasła.
func (s Session) Expired(now time.Time) bool {
	return !s.ExpiresAt.After(now)
}

// NewToken generuje token sesji w formacie lp_<32 znaki hex>.
func NewToken() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return "lp_" + hex.EncodeToString(buffer), nil
}

// BearerToken wyciąga token z nagłówka Authorization.
func BearerToken(header string) string {
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if !strings.HasPrefix(token, "lp_") {
		return ""
	}
	return token
}

// ConstantTimeEqual porównuje dwa łańcuchy w stałym czasie.
func ConstantTimeEqual(left, right string) bool {
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}
