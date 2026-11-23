// Package authsvc implementuje mikroserwis uwierzytelniania.
package authsvc

import (
	"context"
	"errors"
	"time"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

// Service realizuje logikę rejestracji, logowania i sesji.
type Service struct {
	users    *repo.Users
	sessions *repo.Sessions
	ttl      time.Duration
	now      func() time.Time
}

// NewService tworzy serwis uwierzytelniania.
func NewService(users *repo.Users, sessions *repo.Sessions, ttl time.Duration) *Service {
	return &Service{users: users, sessions: sessions, ttl: ttl, now: time.Now}
}

// WithClock podmienia zegar (używane w testach).
func (s *Service) WithClock(clock func() time.Time) *Service {
	s.now = clock
	return s
}

// ErrEmailExists oznacza zajęty adres e-mail.
var ErrEmailExists = errors.New("auth: email już istnieje")

// ErrInvalidCredentials oznacza błędne dane logowania.
var ErrInvalidCredentials = errors.New("auth: nieprawidłowe dane")

// ErrNotEditor oznacza konto bez uprawnień redaktora.
var ErrNotEditor = errors.New("auth: brak uprawnień redaktora")

// Register tworzy konto i sesję.
func (s *Service) Register(ctx context.Context, name, email, password string, role auth.Role) (model.User, auth.Session, error) {
	if _, err := s.users.FindByEmail(ctx, email); err == nil {
		return model.User{}, auth.Session{}, ErrEmailExists
	} else if !errors.Is(err, repo.ErrNotFound) {
		return model.User{}, auth.Session{}, err
	}

	user, err := s.users.Create(ctx, name, email, auth.HashPassword(password), role)
	if err != nil {
		return model.User{}, auth.Session{}, err
	}

	session, err := s.issue(ctx, user)
	if err != nil {
		return model.User{}, auth.Session{}, err
	}
	return user, session, nil
}

// Login weryfikuje dane i tworzy sesję.
func (s *Service) Login(ctx context.Context, email, password string, requireEditor bool) (model.User, auth.Session, error) {
	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, repo.ErrNotFound) {
		return model.User{}, auth.Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return model.User{}, auth.Session{}, err
	}
	if !auth.VerifyPassword(user.PasswordHash, password) {
		return model.User{}, auth.Session{}, ErrInvalidCredentials
	}
	if requireEditor && user.Role != string(auth.RoleEditor) {
		return model.User{}, auth.Session{}, ErrNotEditor
	}

	session, err := s.issue(ctx, user)
	if err != nil {
		return model.User{}, auth.Session{}, err
	}
	return user, session, nil
}

// Authenticate zwraca sesję dla tokenu, usuwając wygasłe wpisy.
func (s *Service) Authenticate(ctx context.Context, token string) (auth.Session, model.User, error) {
	session, _, err := s.sessions.Find(ctx, token)
	if errors.Is(err, repo.ErrNotFound) {
		return auth.Session{}, model.User{}, repo.ErrNotFound
	}
	if err != nil {
		return auth.Session{}, model.User{}, err
	}

	if session.Expired(s.now()) {
		_ = s.sessions.Delete(ctx, token)
		return auth.Session{}, model.User{}, repo.ErrNotFound
	}

	user, err := s.users.FindByID(ctx, session.UserID)
	if err != nil {
		return auth.Session{}, model.User{}, err
	}
	return session, user, nil
}

// Logout usuwa sesję.
func (s *Service) Logout(ctx context.Context, token string) error {
	return s.sessions.Delete(ctx, token)
}

func (s *Service) issue(ctx context.Context, user model.User) (auth.Session, error) {
	token, err := auth.NewToken()
	if err != nil {
		return auth.Session{}, err
	}

	session := auth.Session{
		Token:     token,
		UserID:    user.ID,
		Role:      auth.Role(user.Role),
		ExpiresAt: s.now().Add(s.ttl),
	}
	if err := s.sessions.Create(ctx, session); err != nil {
		return auth.Session{}, err
	}
	return session, nil
}
