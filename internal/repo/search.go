package repo

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const (
	searchLimitPerGroup = 10
	searchMinPhrase     = 2
)

type Search struct {
	pool *pgxpool.Pool
}

func NewSearch(pool *pgxpool.Pool) *Search {
	return &Search{pool: pool}
}

func (s *Search) Posts(ctx context.Context, phrase string, limit int) ([]model.SearchHit, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.title, p.summary, p.slug, p."imageUrl", c.label, p."publishedAt"
		FROM "Post" p LEFT JOIN "Category" c ON c.id = p."categoryId"
		WHERE p.title ILIKE '%' || $1 || '%' OR p.summary ILIKE '%' || $1 || '%' OR p.content ILIKE '%' || $1 || '%'
		ORDER BY p."publishedAt" DESC LIMIT $2`, phrase, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hits := make([]model.SearchHit, 0, limit)
	for rows.Next() {
		var hit model.SearchHit
		var slug, image, category string
		var published time.Time
		if err := rows.Scan(&hit.ID, &hit.Title, &hit.Description, &slug, &image, &category, &published); err != nil {
			return nil, err
		}
		hit.Type = "post"
		hit.Subtitle = category
		hit.ImageURL = image
		hit.URL = "/artykuly/" + slug
		hit.CreatedAt = published.UTC().Format(time.RFC3339)
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}

func (s *Search) Businesses(ctx context.Context, phrase string, limit int) ([]model.SearchHit, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT b.id, b.name, b.description, b.category, b.address
		FROM "BusinessListing" b
		WHERE b.status = 'PUBLISHED'
			AND (b.name ILIKE '%' || $1 || '%' OR b.description ILIKE '%' || $1 || '%'
				OR b.category ILIKE '%' || $1 || '%' OR b.address ILIKE '%' || $1 || '%')
		ORDER BY b."isPromoted" DESC, b."publishedAt" DESC LIMIT $2`, phrase, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hits := make([]model.SearchHit, 0, limit)
	for rows.Next() {
		var hit model.SearchHit
		var category, address string
		if err := rows.Scan(&hit.ID, &hit.Title, &hit.Description, &category, &address); err != nil {
			return nil, err
		}
		hit.Type = "business"
		hit.Subtitle = category
		hit.City = address
		hit.URL = "/katalog-firm/" + hit.ID
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}

func (s *Search) Cities(ctx context.Context, phrase string, limit int) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT city, count(*) AS total FROM "MarketplaceAd"
		WHERE status = 'ACTIVE' AND city ILIKE '%' || $1 || '%'
		GROUP BY city ORDER BY total DESC LIMIT $2`, phrase, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cities := make([]string, 0, limit)
	for rows.Next() {
		var city string
		var total int
		if err := rows.Scan(&city, &total); err != nil {
			return nil, err
		}
		cities = append(cities, city)
	}
	return cities, rows.Err()
}

func (s *Search) Ads(ctx context.Context, phrase string, limit int) ([]model.SearchHit, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.title, a.description, a.city, a.price, a."createdAt", c.name
		FROM "MarketplaceAd" a LEFT JOIN "MarketplaceCategory" c ON c.id = a."categoryId"
		WHERE a.status = 'ACTIVE'
			AND (a.title ILIKE '%' || $1 || '%' OR a.description ILIKE '%' || $1 || '%'
				OR a.city ILIKE '%' || $1 || '%' OR $2 = ANY(a.tags))
		ORDER BY a."isPromoted" DESC, a."createdAt" DESC LIMIT $3`,
		phrase, "#"+strings.ToLower(phrase), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hits := make([]model.SearchHit, 0, limit)
	for rows.Next() {
		var hit model.SearchHit
		var description, city, category string
		var price float64
		var created time.Time
		if err := rows.Scan(&hit.ID, &hit.Title, &description, &city, &price, &created, &category); err != nil {
			return nil, err
		}
		hit.Type = "ad"
		hit.Description = description
		hit.Subtitle = category
		hit.City = city
		hit.Price = formatPrice(price)
		hit.URL = "/ads/" + hit.ID
		hit.CreatedAt = created.UTC().Format(time.RFC3339)
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}

func formatPrice(value float64) string {
	if value <= 0 {
		return "Za darmo"
	}
	if value == math.Trunc(value) {
		return fmt.Sprintf("%.0f zł", value)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.2f", value), "0") + " zł"
}

func NormalizePhrase(phrase string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(phrase)), " ")
}

func SearchablePhrase(phrase string) bool {
	return len([]rune(NormalizePhrase(phrase))) >= searchMinPhrase
}
