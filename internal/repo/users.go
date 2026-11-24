package repo

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/model"
)

var ErrNotFound = errors.New("repo: rekord nie istnieje")

func withTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type Users struct {
	pool *pgxpool.Pool
}

func NewUsers(pool *pgxpool.Pool) *Users {
	return &Users{pool: pool}
}

const userColumns = `id, email, name, "passwordHash", role::text, "createdAt"`

func (r *Users) FindByEmail(ctx context.Context, email string) (model.User, error) {
	return r.findOne(ctx, `SELECT `+userColumns+` FROM "User" WHERE email = $1`, strings.ToLower(strings.TrimSpace(email)))
}

func (r *Users) FindByID(ctx context.Context, id string) (model.User, error) {
	return r.findOne(ctx, `SELECT `+userColumns+` FROM "User" WHERE id = $1`, id)
}

func (r *Users) Create(ctx context.Context, name, email, passwordHash string, role auth.Role) (model.User, error) {
	return r.findOne(ctx, `
		INSERT INTO "User" (id, email, name, "passwordHash", role, "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, $3, $4::"Role", now())
		RETURNING `+userColumns, email, name, passwordHash, string(role))
}

func (r *Users) findOne(ctx context.Context, query string, args ...any) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, query, args...).
		Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

type Sessions struct {
	pool *pgxpool.Pool
}

func NewSessions(pool *pgxpool.Pool) *Sessions {
	return &Sessions{pool: pool}
}

func (r *Sessions) Create(ctx context.Context, session auth.Session) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "Session" (token, "userId", role, "expiresAt")
		VALUES ($1, $2, $3::"Role", $4)`,
		session.Token, session.UserID, string(session.Role), session.ExpiresAt)
	return err
}

func (r *Sessions) Find(ctx context.Context, token string) (auth.Session, error) {
	var session auth.Session
	err := r.pool.QueryRow(ctx, `
		SELECT s.token, s."userId", s.role::text, s."expiresAt"
		FROM "Session" s WHERE s.token = $1`, token).
		Scan(&session.Token, &session.UserID, &session.Role, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.Session{}, ErrNotFound
	}
	if err != nil {
		return auth.Session{}, err
	}
	return session, nil
}

func (r *Sessions) Delete(ctx context.Context, token string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM "Session" WHERE token = $1`, token)
	return err
}

func (r *Sessions) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM "Session" WHERE "expiresAt" < $1`, now)
	return err
}
