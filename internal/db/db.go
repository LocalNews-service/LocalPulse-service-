package db

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxConnections    = 12
	minConnections    = 1
	maxConnLifetime   = time.Hour
	maxConnIdleTime   = 15 * time.Minute
	healthCheckTimout = 2 * time.Second
)

type Pool struct {
	*pgxpool.Pool
}

func Open(ctx context.Context, dsn string) (*Pool, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, errors.New("db: brak DATABASE_URL")
	}

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("db: nieprawidłowy DATABASE_URL: %w", err)
	}
	config.MaxConns = maxConnections
	config.MinConns = minConnections
	config.MaxConnLifetime = maxConnLifetime
	config.MaxConnIdleTime = maxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("db: nie udało się utworzyć puli: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: brak połączenia: %w", err)
	}
	return &Pool{Pool: pool}, nil
}

const migrationsTable = `CREATE TABLE IF NOT EXISTS schema_migrations (
	name text PRIMARY KEY,
	applied_at timestamptz NOT NULL DEFAULT now()
)`

func (p *Pool) Migrate(ctx context.Context, dir string) error {
	if _, err := p.Exec(ctx, migrationsTable); err != nil {
		return fmt.Errorf("db: nie udało się utworzyć tabeli migracji: %w", err)
	}

	names, err := migrationFiles(dir)
	if err != nil {
		return err
	}

	for _, name := range names {
		applied, err := p.isApplied(ctx, name)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		script, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("db: nie udało się odczytać migracji %s: %w", name, err)
		}
		if err := p.runMigration(ctx, name, string(script)); err != nil {
			return err
		}
	}
	return nil
}

func migrationFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("db: nie udało się odczytać katalogu migracji: %w", err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names, nil
}

func (p *Pool) isApplied(ctx context.Context, name string) (bool, error) {
	var exists bool
	err := p.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`, name).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("db: błąd sprawdzania migracji %s: %w", name, err)
	}
	return exists, nil
}

func (p *Pool) runMigration(ctx context.Context, name, script string) error {
	tx, err := p.Begin(ctx)
	if err != nil {
		return fmt.Errorf("db: nie udało się rozpocząć transakcji: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, script); err != nil {
		return fmt.Errorf("db: migracja %s nie powiodła się: %w", name, err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name); err != nil {
		return fmt.Errorf("db: nie udało się zapisać migracji %s: %w", name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: nie udało się zatwierdzić migracji %s: %w", name, err)
	}
	return nil
}

func (p *Pool) WithTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := p.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *Pool) Healthy(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, healthCheckTimout)
	defer cancel()
	return p.Ping(ctx) == nil
}
