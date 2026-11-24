package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"time"
)

type Role string

const (
	RoleUser   Role = "USER"
	RoleEditor Role = "EDITOR"
)

const tokenPrefix = "lp_"

func (r Role) ClientRole() string {
	if r == RoleEditor {
		return "editor"
	}
	return "user"
}

type Principal struct {
	UserID string
	Email  string
	Name   string
	Role   Role
	Token  string
}

func (p Principal) IsEditor() bool {
	return p.Role == RoleEditor
}

type Session struct {
	Token     string
	UserID    string
	Role      Role
	ExpiresAt time.Time
}

func (s Session) Expired(now time.Time) bool {
	return !s.ExpiresAt.After(now)
}

func NewToken() (string, error) {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return tokenPrefix + hex.EncodeToString(buffer), nil
}

func BearerToken(header string) string {
	if !strings.HasPrefix(header, "Bearer ") {
		return ""
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	if !strings.HasPrefix(token, tokenPrefix) {
		return ""
	}
	return token
}

func ConstantTimeEqual(left, right string) bool {
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}

func HashPassword(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func VerifyPassword(hash, password string) bool {
	return ConstantTimeEqual(hash, HashPassword(password))
}
