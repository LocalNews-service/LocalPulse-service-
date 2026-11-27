package repo

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// Tags are the topics of the portal: every tag has a page listing its posts.
type Tags struct {
	pool *pgxpool.Pool
}

func NewTags(pool *pgxpool.Pool) *Tags {
	return &Tags{pool: pool}
}

const (
	tagCloudLimit = 24
	tagSlugRetry  = 20
)

// Cloud lists the most used tags, which is what the header and the article
// footer show as "Popularne tematy".
func (r *Tags) Cloud(ctx context.Context, limit int) ([]model.Tag, error) {
	if limit <= 0 {
		limit = tagCloudLimit
	}

	rows, err := r.pool.Query(ctx, `
		SELECT t.slug, t.label, count(pt."postId") AS posts
		FROM "Tag" t
		LEFT JOIN "PostTag" pt ON pt."tagId" = t.id
		GROUP BY t.id, t.slug, t.label
		ORDER BY posts DESC, t.label ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]model.Tag, 0, limit)
	for rows.Next() {
		var tag model.Tag
		if err := rows.Scan(&tag.Slug, &tag.Label, &tag.PostsCount); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func (r *Tags) BySlug(ctx context.Context, slug string) (model.TagDetail, error) {
	var tag model.TagDetail
	err := r.pool.QueryRow(ctx, `
		SELECT t.slug, t.label, t.description, (SELECT count(*) FROM "PostTag" pt WHERE pt."tagId" = t.id)
		FROM "Tag" t WHERE t.slug = $1`, slug).
		Scan(&tag.Slug, &tag.Label, &tag.Description, &tag.PostsCount)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.TagDetail{}, ErrNotFound
	}
	return tag, err
}

func (r *Tags) Posts(ctx context.Context, slug string, limit int) ([]model.Post, error) {
	if limit <= 0 {
		limit = tagPostLimit
	}
	return NewContent(r.pool).scanPosts(ctx, postSelect+`
		WHERE p.id IN (
			SELECT pt."postId" FROM "PostTag" pt JOIN "Tag" t ON t.id = pt."tagId" WHERE t.slug = $1)
		ORDER BY p."publishedAt" DESC LIMIT $2`, slug, limit)
}

// Ensure creates a tag for the label when it is missing and returns it.
func (r *Tags) Ensure(ctx context.Context, label, description string) (model.TagDetail, error) {
	trimmed := TrimText(label, 60)
	if trimmed == "" {
		return model.TagDetail{}, ErrNotFound
	}

	base := model.Slugify(trimmed)
	for attempt := 0; attempt < tagSlugRetry; attempt++ {
		slug := base
		if attempt > 0 {
			slug = base + "-" + strconv.Itoa(attempt+1)
		}

		var existing model.TagDetail
		err := r.pool.QueryRow(ctx, `
			SELECT slug, label, description FROM "Tag" WHERE slug = $1`, slug).
			Scan(&existing.Slug, &existing.Label, &existing.Description)
		switch {
		case err == nil:
			if existing.Label == trimmed {
				return existing, nil
			}
			continue
		case !errors.Is(err, pgx.ErrNoRows):
			return model.TagDetail{}, err
		}

		if _, err := r.pool.Exec(ctx, `
			INSERT INTO "Tag" (id, slug, label, description) VALUES (gen_random_uuid(), $1, $2, $3)`,
			slug, trimmed, TrimText(description, 400)); err != nil {
			return model.TagDetail{}, err
		}
		return r.BySlug(ctx, slug)
	}
	return model.TagDetail{}, ErrNotFound
}

// Attach links tags to a post, creating the missing ones.
func (r *Tags) Attach(ctx context.Context, postID string, labels []string) error {
	seen := make(map[string]struct{}, len(labels))
	for _, label := range labels {
		trimmed := TrimText(label, 60)
		if trimmed == "" {
			continue
		}
		key := model.Slugify(trimmed)
		if _, done := seen[key]; done {
			continue
		}
		seen[key] = struct{}{}

		tag, err := r.Ensure(ctx, trimmed, "")
		if err != nil {
			return err
		}
		if _, err := r.pool.Exec(ctx, `
			INSERT INTO "PostTag" ("postId", "tagId")
			SELECT $1, id FROM "Tag" WHERE slug = $2
			ON CONFLICT DO NOTHING`, postID, tag.Slug); err != nil {
			return err
		}
	}
	return nil
}

// AttachToPosts fills the tag list of every post in a single query.
func (r *Tags) AttachToPosts(ctx context.Context, posts []model.Post) error {
	if len(posts) == 0 {
		return nil
	}

	ids := make([]string, 0, len(posts))
	index := make(map[string]int, len(posts))
	for position := range posts {
		ids = append(ids, posts[position].ID)
		index[posts[position].ID] = position
	}

	rows, err := r.pool.Query(ctx, `
		SELECT pt."postId", t.slug, t.label
		FROM "PostTag" pt JOIN "Tag" t ON t.id = pt."tagId"
		WHERE pt."postId" = ANY($1)
		ORDER BY t.label ASC`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var postID string
		var tag model.Tag
		if err := rows.Scan(&postID, &tag.Slug, &tag.Label); err != nil {
			return err
		}
		position, ok := index[postID]
		if !ok {
			continue
		}
		posts[position].Tags = append(posts[position].Tags, tag)
	}
	return rows.Err()
}

// EnsureFromLocality gives every locality its topic page, so "Wiadomości
// Biłgoraj" is a tag like any other.
func (r *Tags) EnsureFromLocality(ctx context.Context) error {
	rows, err := r.pool.Query(ctx, `SELECT slug, label FROM "Locality" ORDER BY "sortOrder" ASC`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type locality struct{ slug, label string }
	items := make([]locality, 0, 16)
	for rows.Next() {
		var item locality
		if err := rows.Scan(&item.slug, &item.label); err != nil {
			return err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, item := range items {
		if _, err := r.pool.Exec(ctx, `
			INSERT INTO "Tag" (id, slug, label, description)
			VALUES (gen_random_uuid(), $1, $2, $3)
			ON CONFLICT (slug) DO NOTHING`, item.slug, item.label, "Wiadomości i wydarzenia — "+item.label); err != nil {
			return err
		}
	}
	return nil
}
