package authsvc

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

type Service struct {
	users    *repo.Users
	sessions *repo.Sessions
	ttl      time.Duration
	now      func() time.Time
}

func NewService(users *repo.Users, sessions *repo.Sessions, ttl time.Duration) *Service {
	return &Service{users: users, sessions: sessions, ttl: ttl, now: time.Now}
}

func (s *Service) WithClock(clock func() time.Time) *Service {
	s.now = clock
	return s
}

var (
	ErrEmailExists        = errors.New("auth: email już istnieje")
	ErrInvalidCredentials = errors.New("auth: nieprawidłowe dane")
	ErrNotEditor          = errors.New("auth: brak uprawnień redaktora")
	ErrEditorKeyRequired  = errors.New("auth: brak klucza redakcji")
	ErrEditorKeyInvalid   = errors.New("auth: nieprawidłowy klucz redakcji")
)

// IsEditorKeyProblem reports whether a registration failed because of the
// editorial key rather than the data the person typed.
func IsEditorKeyProblem(err error) bool {
	return errors.Is(err, ErrEditorKeyRequired) || errors.Is(err, ErrEditorKeyInvalid)
}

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

// RegisterEditor creates an editorial account only when the redakcja's own key
// is presented, so a public form cannot hand out moderation rights.
func (s *Service) RegisterEditor(ctx context.Context, name, email, password, key, expected string) (model.User, auth.Session, error) {
	if strings.TrimSpace(expected) == "" {
		return model.User{}, auth.Session{}, ErrEditorKeyRequired
	}
	if !secureEqual(strings.TrimSpace(key), expected) {
		return model.User{}, auth.Session{}, ErrEditorKeyInvalid
	}
	return s.Register(ctx, name, email, password, auth.RoleEditor)
}

// secureEqual compares two secrets in constant time.
func secureEqual(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	var diff byte
	for index := 0; index < len(left); index++ {
		diff |= left[index] ^ right[index]
	}
	return diff == 0
}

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

func (s *Service) Authenticate(ctx context.Context, token string) (auth.Session, model.User, error) {
	session, err := s.sessions.Find(ctx, token)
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

func (s *Service) UserByID(ctx context.Context, id string) (model.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.sessions.Delete(ctx, token)
}

func (s *Service) PurgeExpired(ctx context.Context) error {
	return s.sessions.DeleteExpired(ctx, s.now())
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
