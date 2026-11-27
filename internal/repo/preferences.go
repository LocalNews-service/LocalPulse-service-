package repo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const (
	preferenceBoost = 3
	preferenceCap   = 20
	preferenceLimit = 5
)

type Preferences struct {
	pool *pgxpool.Pool
}

func NewPreferences(pool *pgxpool.Pool) *Preferences {
	return &Preferences{pool: pool}
}

// Track records that a reader opened a category. It keeps a small counter per
// reader and category and never stores an address, a device or anything that
// follows the reader to another site.
func (r *Preferences) Track(ctx context.Context, userID, visitorID, categorySlug string) error {
	if categorySlug == "" || (userID == "" && visitorID == "") {
		return nil
	}

	var user, visitor *string
	if userID != "" {
		user = &userID
	}
	if visitorID != "" {
		visitor = &visitorID
	}

	if user != nil {
		if _, err := r.pool.Exec(ctx, `
			INSERT INTO "ReaderPreference" (id, "userId", "categorySlug", weight)
			VALUES (gen_random_uuid()::text, $1, $2, 1)
			ON CONFLICT ("userId", "categorySlug") WHERE "userId" IS NOT NULL
			DO UPDATE SET weight = LEAST("ReaderPreference".weight + 1, $3), "updatedAt" = CURRENT_TIMESTAMP`,
			*user, categorySlug, preferenceCap); err != nil {
			return err
		}
	}

	if visitor == nil {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "ReaderPreference" (id, "visitorId", "categorySlug", weight)
		VALUES (gen_random_uuid()::text, $1, $2, 1)
		ON CONFLICT ("visitorId", "categorySlug") WHERE "visitorId" IS NOT NULL
		DO UPDATE SET weight = LEAST("ReaderPreference".weight + 1, $3), "updatedAt" = CURRENT_TIMESTAMP`,
		*visitor, categorySlug, preferenceCap)
	return err
}

// TopCategories returns the categories this reader reads most, strongest first.
func (r *Preferences) TopCategories(ctx context.Context, userID, visitorID string, limit int) ([]string, error) {
	if limit <= 0 || limit > preferenceLimit {
		limit = preferenceLimit
	}

	rows, err := r.pool.Query(ctx, `
		SELECT "categorySlug" FROM "ReaderPreference"
		WHERE "userId" = NULLIF($1, '') OR "visitorId" = NULLIF($2, '')
		GROUP BY "categorySlug"
		ORDER BY max(weight) DESC, max("updatedAt") DESC
		LIMIT $3`, userID, visitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	slugs := make([]string, 0, limit)
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, err
		}
		slugs = append(slugs, slug)
	}
	return slugs, rows.Err()
}

// ForYou builds the reader's front page: their strongest categories first, then
// the freshest articles of those categories, and nothing older than a month.
func (r *Preferences) ForYou(ctx context.Context, slugs []string) ([]model.FeedPost, error) {
	if len(slugs) == 0 {
		return []model.FeedPost{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT p.slug, p.title, p.summary, c.label, COALESCE(u.name, 'Redakcja'),
			COALESCE(p."imageUrl", ''), p."publishedAt", c.slug
		FROM "Post" p
		JOIN "Category" c ON c.id = p."categoryId"
		LEFT JOIN "User" u ON u.id = p."authorId"
		WHERE c.slug = ANY($1) AND p."publishedAt" > CURRENT_TIMESTAMP - INTERVAL '30 days'
		ORDER BY p."publishedAt" DESC
		LIMIT 40`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]model.FeedPost, 0, 40)
	for rows.Next() {
		var post model.FeedPost
		var published time.Time
		if err := rows.Scan(&post.Slug, &post.Title, &post.Summary, &post.Category, &post.Author,
			&post.ImageURL, &published, &post.CategorySlug); err != nil {
			return nil, err
		}
		post.PublishedAt = published.UTC().Format(time.RFC3339)
		posts = append(posts, post)
	}
	return posts, rows.Err()
}

// CategoryLabels returns the display names of the categories, in the order asked.
func (r *Preferences) CategoryLabels(ctx context.Context, slugs []string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT slug, label FROM "Category" WHERE slug = ANY($1)`, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bySlug := make(map[string]string, len(slugs))
	for rows.Next() {
		var slug, label string
		if err := rows.Scan(&slug, &label); err != nil {
			return nil, err
		}
		bySlug[slug] = label
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	labels := make([]string, 0, len(slugs))
	for _, slug := range slugs {
		if label, ok := bySlug[slug]; ok {
			labels = append(labels, label)
		}
	}
	return labels, nil
}

// Reset forgets every category this reader opened.
func (r *Preferences) Reset(ctx context.Context, userID, visitorID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM "ReaderPreference"
		WHERE "userId" = NULLIF($1, '') OR "visitorId" = NULLIF($2, '')`, userID, visitorID)
	return err
}
