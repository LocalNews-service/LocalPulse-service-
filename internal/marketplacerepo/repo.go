// Package marketplacerepo zawiera zapytania SQL dla ogłoszeń lokalnych.
package marketplacerepo

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// ErrNotFound oznacza brak rekordu.
var ErrNotFound = errors.New("marketplace: rekord nie istnieje")

// Repo to repozytorium ogłoszeń lokalnych.
type Repo struct {
	pool *pgxpool.Pool
}

// New tworzy repozytorium ogłoszeń.
func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// DefaultCategories to kategorie zakładane przy pierwszym uruchomieniu.
var DefaultCategories = [][2]string{
	{"Elektronika", "Smartphone"},
	{"Motoryzacja", "Car"},
	{"Dom i ogród", "Home"},
	{"Sport i hobby", "Bike"},
	{"Moda", "Shirt"},
	{"Dla dzieci", "Baby"},
	{"Nieruchomości", "Building"},
	{"Praca i usługi", "Briefcase"},
	{"Zaginione i znalezione", "Search"},
	{"Wymiana", "Repeat"},
	{"Społeczność", "Users"},
	{"Oddam za darmo", "Gift"},
}

// EnsureCategories zakłada domyślne kategorie, jeśli ich brak.
func (r *Repo) EnsureCategories(ctx context.Context) error {
	for index, entry := range DefaultCategories {
		if _, err := r.pool.Exec(ctx, `
			INSERT INTO "MarketplaceCategory" (id, name, icon, "sortOrder", "updatedAt")
			VALUES (gen_random_uuid(), $1, $2, $3, now())
			ON CONFLICT (name) DO NOTHING`, entry[0], entry[1], index); err != nil {
			return err
		}
	}
	return nil
}

// Categories zwraca kategorie z liczbą aktywnych ogłoszeń.
func (r *Repo) Categories(ctx context.Context) ([]model.MarketplaceCategory, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.name, c.icon,
			(SELECT count(*) FROM "MarketplaceAd" a WHERE a."categoryId" = c.id AND a.status = 'ACTIVE')
		FROM "MarketplaceCategory" c ORDER BY c."sortOrder" ASC, c.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.MarketplaceCategory, 0, 16)
	for rows.Next() {
		var category model.MarketplaceCategory
		if err := rows.Scan(&category.ID, &category.Name, &category.Icon, &category.AdsCount); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

// CreateCategory dodaje kategorię ogłoszeń.
func (r *Repo) CreateCategory(ctx context.Context, name, icon string) (model.MarketplaceCategory, error) {
	var category model.MarketplaceCategory
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceCategory" (id, name, icon, "sortOrder", "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, 999, now())
		RETURNING id, name, icon`, name, icon).Scan(&category.ID, &category.Name, &category.Icon)
	if err != nil {
		return model.MarketplaceCategory{}, err
	}
	return category, nil
}

// ResolveCategory zwraca identyfikator kategorii po id lub nazwie.
func (r *Repo) ResolveCategory(ctx context.Context, categoryID, categoryName string) (string, error) {
	if categoryID != "" {
		var id string
		err := r.pool.QueryRow(ctx, `SELECT id FROM "MarketplaceCategory" WHERE id = $1`, categoryID).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}

	name := categoryName
	if strings.TrimSpace(name) == "" {
		name = "Społeczność"
	}
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceCategory" (id, name, icon, "sortOrder", "updatedAt")
		VALUES (gen_random_uuid(), $1, 'Tag', 999, now())
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, name).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}
