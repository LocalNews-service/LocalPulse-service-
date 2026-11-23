package repo

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// Content to repozytorium treści publicznych.
type Content struct {
	pool *pgxpool.Pool
}

// NewContent tworzy repozytorium treści.
func NewContent(pool *pgxpool.Pool) *Content {
	return &Content{pool: pool}
}

const postSelect = `
	SELECT p.id, p.slug, p.title, p.summary, p.content, p."categoryId", c.slug,
		p.severity::text, p.location, p.lat, p.lng, p."publishedAt",
		COALESCE(p."imageUrl", ''), p."isBreaking", p."isLive", p.views, p.comments
	FROM "Post" p
	JOIN "Category" c ON c.id = p."categoryId"`

// Categories zwraca listę kategorii posortowaną według kolejności.
func (r *Content) Categories(ctx context.Context) ([]model.Category, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, slug, label, "sortOrder" FROM "Category" ORDER BY "sortOrder" ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.Category, 0, 16)
	for rows.Next() {
		var category model.Category
		if err := rows.Scan(&category.ID, &category.Slug, &category.Label, &category.SortOrder); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

// Localities zwraca listę miejscowości.
func (r *Content) Localities(ctx context.Context) ([]model.Locality, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, slug, label, aliases, "sortOrder" FROM "Locality" ORDER BY "sortOrder" ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	localities := make([]model.Locality, 0, 32)
	for rows.Next() {
		var locality model.Locality
		if err := rows.Scan(&locality.ID, &locality.Slug, &locality.Label, &locality.Aliases, &locality.SortOrder); err != nil {
			return nil, err
		}
		if locality.Aliases == nil {
			locality.Aliases = []string{}
		}
		localities = append(localities, locality)
	}
	return localities, rows.Err()
}

// Locality zwraca miejscowość o podanym slug.
func (r *Content) Locality(ctx context.Context, slug string) (model.Locality, error) {
	var locality model.Locality
	err := r.pool.QueryRow(ctx, `SELECT id, slug, label, aliases, "sortOrder" FROM "Locality" WHERE slug = $1`, slug).
		Scan(&locality.ID, &locality.Slug, &locality.Label, &locality.Aliases, &locality.SortOrder)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Locality{}, ErrNotFound
	}
	if err != nil {
		return model.Locality{}, err
	}
	if locality.Aliases == nil {
		locality.Aliases = []string{}
	}
	return locality, nil
}

// Posts zwraca posty z opcjonalnym filtrem kategorii lub miejscowości.
func (r *Content) Posts(ctx context.Context, category, locality string) ([]model.Post, error) {
	query := postSelect
	args := []any{}
	switch {
	case locality != "":
		query += ` WHERE p.id IN (
			SELECT pl."postId" FROM "PostLocality" pl
			JOIN "Locality" l ON l.id = pl."localityId" WHERE l.slug = $1)`
		args = append(args, locality)
	case category != "" && category != "all":
		query += ` WHERE p."categoryId" = $1 OR c.slug = $1`
		args = append(args, category)
	}
	query += ` ORDER BY p."publishedAt" DESC`

	return r.scanPosts(ctx, query, args...)
}

// Post zwraca pojedynczy post po slug.
func (r *Content) Post(ctx context.Context, slug string) (model.Post, error) {
	posts, err := r.scanPosts(ctx, postSelect+` WHERE p.slug = $1`, slug)
	if err != nil {
		return model.Post{}, err
	}
	if len(posts) == 0 {
		return model.Post{}, ErrNotFound
	}
	return posts[0], nil
}

// IncrementViews zwiększa licznik odsłon posta.
func (r *Content) IncrementViews(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE "Post" SET views = views + 1, "updatedAt" = now() WHERE id = $1`, id)
	return err
}

// Trending zwraca najczęściej czytane posty.
func (r *Content) Trending(ctx context.Context, limit int) ([]model.Post, error) {
	return r.scanPosts(ctx, postSelect+` ORDER BY p.views DESC LIMIT $1`, limit)
}

func (r *Content) scanPosts(ctx context.Context, query string, args ...any) ([]model.Post, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]model.Post, 0, 32)
	for rows.Next() {
		var post model.Post
		if err := rows.Scan(
			&post.ID, &post.Slug, &post.Title, &post.Summary, &post.Content,
			&post.Category, &post.CategorySlug, &post.Severity, &post.Location,
			&post.Coordinates.Lat, &post.Coordinates.Lng, &post.Timestamp,
			&post.ImageURL, &post.IsBreaking, &post.IsLive, &post.Views, &post.Comments,
		); err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for index := range posts {
		tags, err := r.localityTags(ctx, posts[index].ID)
		if err != nil {
			return nil, err
		}
		posts[index].LocalityTags = tags
		slugs := make([]string, 0, len(tags))
		for _, tag := range tags {
			slugs = append(slugs, tag.Slug)
		}
		posts[index].LocalitySlug = slugs

		timeline, err := r.timeline(ctx, posts[index].ID)
		if err != nil {
			return nil, err
		}
		posts[index].Timeline = timeline
	}
	return posts, nil
}

func (r *Content) localityTags(ctx context.Context, postID string) ([]model.LocalityTag, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT l.slug, l.label FROM "PostLocality" pl
		JOIN "Locality" l ON l.id = pl."localityId"
		WHERE pl."postId" = $1 ORDER BY l."sortOrder" ASC`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make([]model.LocalityTag, 0, 4)
	for rows.Next() {
		var tag model.LocalityTag
		if err := rows.Scan(&tag.Slug, &tag.Label); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

func (r *Content) timeline(ctx context.Context, postID string) ([]model.TimelineEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT time, description FROM "PostTimeline"
		WHERE "postId" = $1 ORDER BY "sortOrder" ASC`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make([]model.TimelineEntry, 0, 4)
	for rows.Next() {
		var entry model.TimelineEntry
		if err := rows.Scan(&entry.Time, &entry.Description); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// PostByID zwraca pojedynczy post po identyfikatorze.
func (r *Content) PostByID(ctx context.Context, id string) (model.Post, error) {
	posts, err := r.scanPosts(ctx, postSelect+` WHERE p.id = $1`, id)
	if err != nil {
		return model.Post{}, err
	}
	if len(posts) == 0 {
		return model.Post{}, ErrNotFound
	}
	return posts[0], nil
}
