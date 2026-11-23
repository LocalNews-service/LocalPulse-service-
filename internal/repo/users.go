// Package repo zawiera zapytania SQL do bazy PostgreSQL.
package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/auth"
	"github.com/localpulse/service/internal/model"
)

// ErrNotFound zwracane, gdy rekord nie istnieje.
var ErrNotFound = errors.New("repo: rekord nie istnieje")

// Users to repozytorium kont użytkowników.
type Users struct {
	pool *pgxpool.Pool
}

// NewUsers tworzy repozytorium użytkowników.
func NewUsers(pool *pgxpool.Pool) *Users {
	return &Users{pool: pool}
}

const userColumns = `id, email, name, "passwordHash", role::text, "createdAt"`

// FindByEmail zwraca użytkownika o podanym adresie e-mail.
func (r *Users) FindByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM "User" WHERE email = $1`, email).
		Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// FindByID zwraca użytkownika o podanym identyfikatorze.
func (r *Users) FindByID(ctx context.Context, id string) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM "User" WHERE id = $1`, id).
		Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}

// Create dodaje nowe konto.
func (r *Users) Create(ctx context.Context, name, email, passwordHash string, role auth.Role) (model.User, error) {
	var user model.User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "User" (id, email, name, "passwordHash", role, "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, $3, $4::"Role", now())
		RETURNING `+userColumns, email, name, passwordHash, string(role)).
		Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		return model.User{}, err
	}
	return user, nil
}
