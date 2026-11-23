package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/auth"
)

// Sessions to repozytorium sesji.
type Sessions struct {
	pool *pgxpool.Pool
}

// NewSessions tworzy repozytorium sesji.
func NewSessions(pool *pgxpool.Pool) *Sessions {
	return &Sessions{pool: pool}
}

// Create zapisuje nową sesję.
func (r *Sessions) Create(ctx context.Context, session auth.Session) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "Session" (token, "userId", role, "expiresAt")
		VALUES ($1, $2, $3::"Role", $4)`,
		session.Token, session.UserID, string(session.Role), session.ExpiresAt)
	return err
}

// Find zwraca sesję wraz z użytkownikiem.
func (r *Sessions) Find(ctx context.Context, token string) (auth.Session, int, error) {
	var session auth.Session
	err := r.pool.QueryRow(ctx, `
		SELECT s.token, s."userId", s.role::text, s."expiresAt"
		FROM "Session" s WHERE s.token = $1`, token).
		Scan(&session.Token, &session.UserID, &session.Role, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Session{}, 0, ErrNotFound
	}
	if err != nil {
		return auth.Session{}, 0, err
	}
	return session, 0, nil
}

// Delete usuwa sesję.
func (r *Sessions) Delete(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM "Session" WHERE token = $1`, token)
	return err
}

// DeleteExpired czyści wygasłe sesje.
func (r *Sessions) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM "Session" WHERE "expiresAt" < $1`, now)
	return err
}
