package marketplacerepo

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/localpulse/service/internal/model"
)

const (
	facetCityLimit     = 24
	facetCategoryLimit = 20
	facetTypeLimit     = 8
	facetCondLimit     = 8
	newOffersLimit     = 50
	// searchSnippetRunes keeps an offer readable inside a notification.
	searchSnippetRunes = 80
)

// Facets counts the offers behind each filter value, so the filter panel can
// show "Kraków (128)" instead of an empty list. The counters respect every
// active filter, so a reader sees how many offers each option would still
// bring after narrowing the list.
func (r *Repo) Facets(ctx context.Context, filters Filters) (model.AdFacets, error) {
	where, args := facetWhere(filters)

	base := `
		FROM "MarketplaceAd" a JOIN "MarketplaceCategory" c ON c.id = a."categoryId"
		WHERE a.status IN ('ACTIVE', 'RESERVED', 'SOLD')`

	cities, err := r.facetRows(ctx, `
		SELECT a.city, count(*)`+base+where+`
		GROUP BY a.city ORDER BY count(*) DESC, a.city ASC LIMIT $`+strconv.Itoa(len(args)+1),
		append(args, facetCityLimit)...)
	if err != nil {
		return model.AdFacets{}, err
	}

	categories, err := r.facetRows(ctx, `
		SELECT c.name, count(*)`+base+where+`
		GROUP BY c.name ORDER BY count(*) DESC, c.name ASC LIMIT $`+strconv.Itoa(len(args)+1),
		append(args, facetCategoryLimit)...)
	if err != nil {
		return model.AdFacets{}, err
	}

	types, err := r.facetRows(ctx, `
		SELECT a.type::text, count(*)`+base+where+`
		GROUP BY a.type ORDER BY count(*) DESC LIMIT $`+strconv.Itoa(len(args)+1),
		append(args, facetTypeLimit)...)
	if err != nil {
		return model.AdFacets{}, err
	}

	conditions, err := r.facetRows(ctx, `
		SELECT a.condition::text, count(*)`+base+where+`
		GROUP BY a.condition ORDER BY count(*) DESC LIMIT $`+strconv.Itoa(len(args)+1),
		append(args, facetCondLimit)...)
	if err != nil {
		return model.AdFacets{}, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*)`+base+where, args...).Scan(&total); err != nil {
		return model.AdFacets{}, err
	}

	return model.AdFacets{
		Cities:     cities,
		Categories: categories,
		Types:      types,
		Conditions: conditions,
		Total:      total,
	}, nil
}

func (r *Repo) facetRows(ctx context.Context, query string, args ...any) ([]model.AdFacet, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	facets := make([]model.AdFacet, 0, facetCityLimit)
	for rows.Next() {
		var facet model.AdFacet
		if err := rows.Scan(&facet.Value, &facet.Count); err != nil {
			return nil, err
		}
		facet.Label = facet.Value
		facets = append(facets, facet)
	}
	return facets, rows.Err()
}

// facetWhere mirrors the listing filters a facet must respect: everything the
// reader selected.
func facetWhere(filters Filters) (string, []any) {
	conditions := make([]string, 0, 6)
	args := make([]any, 0, 8)

	add := func(format string, values ...any) {
		placeholders := make([]any, 0, len(values))
		for _, value := range values {
			args = append(args, value)
			placeholders = append(placeholders, len(args))
		}
		conditions = append(conditions, fmt.Sprintf(format, placeholders...))
	}

	if filters.Type != "" {
		add(`a.type = $%d::"MarketplaceAdType"`, filters.Type)
	}
	if filters.CategoryID != "" {
		add(`(a."categoryId" = $%d OR c.name = $%d)`, filters.CategoryID, filters.CategoryID)
	}
	if filters.City != "" {
		add(`a.city ILIKE '%' || $%d || '%'`, filters.City)
	}
	if filters.Condition != "" {
		add(`a.condition = $%d::"MarketplaceProductCondition"`, filters.Condition)
	}
	if filters.MinPrice != nil {
		add(`a.price >= $%d`, *filters.MinPrice)
	}
	if filters.MaxPrice != nil {
		add(`a.price <= $%d`, *filters.MaxPrice)
	}
	if filters.Search != "" {
		add(`(a.title ILIKE '%' || $%d || '%' OR a.description ILIKE '%' || $%d || '%')`,
			filters.Search, filters.Search)
	}

	if len(conditions) == 0 {
		return "", args
	}
	return " AND " + strings.Join(conditions, " AND "), args
}

// NewSince lists the active offers published after a moment, newest first.
// It feeds the notification a saved search sends when it finds something new.
func (r *Repo) NewSince(ctx context.Context, filters Filters, since string, limit int) ([]model.NewOffer, error) {
	if limit <= 0 || limit > newOffersLimit {
		limit = newOffersLimit
	}

	conditions := []string{`a.status = 'ACTIVE'`, `a."createdAt" > $1::timestamptz`}
	args := []any{since}

	add := func(format string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(format, len(args)))
	}

	if filters.Type != "" {
		add(`a.type = $%d::"MarketplaceAdType"`, filters.Type)
	}
	if filters.CategoryID != "" {
		add(`(a."categoryId" = $%d OR c.name = $%d)`, filters.CategoryID, filters.CategoryID)
	}
	if filters.City != "" {
		add(`a.city ILIKE '%' || $%d || '%'`, filters.City)
	}
	if filters.Condition != "" {
		add(`a.condition = $%d::"MarketplaceProductCondition"`, filters.Condition)
	}
	if filters.MinPrice != nil {
		add(`a.price >= $%d`, *filters.MinPrice)
	}
	if filters.MaxPrice != nil {
		add(`a.price <= $%d`, *filters.MaxPrice)
	}
	if filters.Search != "" {
		add(`(a.title ILIKE '%' || $%d || '%' OR a.description ILIKE '%' || $%d || '%' OR $%d = ANY(a.tags))`,
			filters.Search, filters.Search, "#"+strings.ToLower(filters.Search))
	}

	args = append(args, limit)
	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.title, a.price, a.city, c.name,
			COALESCE((SELECT i.url FROM "MarketplaceAdImage" i WHERE i."adId" = a.id ORDER BY i."sortOrder" ASC LIMIT 1), ''),
			a."createdAt"
		FROM "MarketplaceAd" a JOIN "MarketplaceCategory" c ON c.id = a."categoryId"
		WHERE `+strings.Join(conditions, " AND ")+`
		ORDER BY a."createdAt" DESC LIMIT $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	offers := make([]model.NewOffer, 0, limit)
	for rows.Next() {
		var offer model.NewOffer
		var createdAt string
		if err := rows.Scan(&offer.ID, &offer.Title, &offer.Price, &offer.City, &offer.Category,
			&offer.ImageURL, &createdAt); err != nil {
			return nil, err
		}
		offer.CreatedAt = createdAt
		offers = append(offers, offer)
	}
	return offers, rows.Err()
}
