package repo

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const mapPostsLimit = 500

type Content struct {
	pool *pgxpool.Pool
}

func NewContent(pool *pgxpool.Pool) *Content {
	return &Content{pool: pool}
}

const postSelect = `
	SELECT p.id, p.slug, p.title, p.summary, p.content, p."categoryId", c.slug,
		p.severity::text, p.location, p.lat, p.lng, p."publishedAt",
		COALESCE(p."imageUrl", ''), p."isBreaking", p."isLive", p.views,
		(SELECT count(*) FROM "PostComment" pc WHERE pc."postId" = p.id),
		COALESCE(u.name, 'Redakcja'), COALESCE(p."mediaUrl", ''), COALESCE(p."mediaKind"::text, ''),
		COALESCE(p."mediaDuration", 0)
	FROM "Post" p
	JOIN "Category" c ON c.id = p."categoryId"
	LEFT JOIN "User" u ON u.id = p."authorId"`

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

func (r *Content) Localities(ctx context.Context) ([]model.Locality, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, slug, label, aliases, "sortOrder" FROM "Locality" ORDER BY "sortOrder" ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	localities := make([]model.Locality, 0, 32)
	for rows.Next() {
		locality, err := scanLocality(rows)
		if err != nil {
			return nil, err
		}
		localities = append(localities, locality)
	}
	return localities, rows.Err()
}

func (r *Content) Locality(ctx context.Context, slug string) (model.Locality, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, slug, label, aliases, "sortOrder" FROM "Locality" WHERE slug = $1`, slug)
	if err != nil {
		return model.Locality{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.Locality{}, ErrNotFound
	}
	return scanLocality(rows)
}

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

// MapPosts returns the published articles that carry coordinates, newest first,
// so the national map shows the whole country rather than the seeded sample.
func (r *Content) MapPosts(ctx context.Context, limit int) ([]model.Post, error) {
	if limit <= 0 || limit > mapPostsLimit {
		limit = mapPostsLimit
	}
	return r.scanPosts(ctx, postSelect+` WHERE p.lat <> 0 AND p.lng <> 0
		ORDER BY p."publishedAt" DESC LIMIT $1`, limit)
}

func (r *Content) Search(ctx context.Context, phrase string, limit int) ([]model.Post, error) {
	pattern := "%" + strings.TrimSpace(phrase) + "%"
	return r.scanPosts(ctx, postSelect+`
		WHERE p.title ILIKE $1 OR p.summary ILIKE $1 OR p.location ILIKE $1 OR p.content ILIKE $1
		ORDER BY p."publishedAt" DESC LIMIT $2`, pattern, limit)
}

func (r *Content) Post(ctx context.Context, slug string) (model.Post, error) {
	return r.postOne(ctx, postSelect+` WHERE p.slug = $1`, slug)
}

func (r *Content) PostByID(ctx context.Context, id string) (model.Post, error) {
	return r.postOne(ctx, postSelect+` WHERE p.id = $1`, id)
}

func (r *Content) IncrementViews(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE "Post" SET views = views + 1, "updatedAt" = now() WHERE id = $1`, id)
	return err
}

func (r *Content) Related(ctx context.Context, postID, categorySlug string, limit int) ([]model.Post, error) {
	return r.scanPosts(ctx, postSelect+` WHERE p.id <> $1 AND c.slug = $2 ORDER BY p."publishedAt" DESC LIMIT $3`,
		postID, categorySlug, limit)
}

func (r *Content) Trending(ctx context.Context, limit int) ([]model.Post, error) {
	return r.scanPosts(ctx, postSelect+` ORDER BY p.views DESC LIMIT $1`, limit)
}

func (r *Content) postOne(ctx context.Context, query string, args ...any) (model.Post, error) {
	posts, err := r.scanPosts(ctx, query, args...)
	if err != nil {
		return model.Post{}, err
	}
	if len(posts) == 0 {
		return model.Post{}, ErrNotFound
	}
	return posts[0], nil
}

func (r *Content) scanPosts(ctx context.Context, query string, args ...any) ([]model.Post, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]model.Post, 0, 32)
	ids := make([]string, 0, 32)
	for rows.Next() {
		var post model.Post
		var author string
		if err := rows.Scan(
			&post.ID, &post.Slug, &post.Title, &post.Summary, &post.Content,
			&post.Category, &post.CategorySlug, &post.Severity, &post.Location,
			&post.Coordinates.Lat, &post.Coordinates.Lng, &post.Timestamp,
			&post.ImageURL, &post.IsBreaking, &post.IsLive, &post.Views, &post.Comments, &author,
			&post.MediaURL, &post.MediaKind, &post.MediaDuration,
		); err != nil {
			return nil, err
		}
		post.Author = model.NewPostAuthor(author)
		posts = append(posts, post)
		ids = append(ids, post.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(posts) == 0 {
		return posts, nil
	}

	tags, err := r.localityTags(ctx, ids)
	if err != nil {
		return nil, err
	}
	timeline, err := r.timeline(ctx, ids)
	if err != nil {
		return nil, err
	}

	for index := range posts {
		postTags := tags[posts[index].ID]
		posts[index].LocalityTags = postTags
		slugs := make([]string, 0, len(postTags))
		for _, tag := range postTags {
			slugs = append(slugs, tag.Slug)
		}
		posts[index].LocalitySlug = slugs
		posts[index].Timeline = timeline[posts[index].ID]
	}
	return posts, nil
}

func (r *Content) localityTags(ctx context.Context, postIDs []string) (map[string][]model.LocalityTag, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT pl."postId", l.slug, l.label FROM "PostLocality" pl
		JOIN "Locality" l ON l.id = pl."localityId"
		WHERE pl."postId" = ANY($1) ORDER BY l."sortOrder" ASC`, postIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := make(map[string][]model.LocalityTag, len(postIDs))
	for rows.Next() {
		var postID string
		var tag model.LocalityTag
		if err := rows.Scan(&postID, &tag.Slug, &tag.Label); err != nil {
			return nil, err
		}
		tags[postID] = append(tags[postID], tag)
	}
	return tags, rows.Err()
}

func (r *Content) timeline(ctx context.Context, postIDs []string) (map[string][]model.TimelineEntry, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT "postId", time, description FROM "PostTimeline"
		WHERE "postId" = ANY($1) ORDER BY "sortOrder" ASC`, postIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := make(map[string][]model.TimelineEntry, len(postIDs))
	for rows.Next() {
		var postID string
		var entry model.TimelineEntry
		if err := rows.Scan(&postID, &entry.Time, &entry.Description); err != nil {
			return nil, err
		}
		entries[postID] = append(entries[postID], entry)
	}
	return entries, rows.Err()
}

func (r *Content) CategoriesByID(ctx context.Context) (map[string]model.Category, error) {
	categories, err := r.Categories(ctx)
	if err != nil {
		return nil, err
	}
	indexed := make(map[string]model.Category, len(categories))
	for _, category := range categories {
		indexed[category.ID] = category
	}
	return indexed, nil
}

func scanLocality(row rowScanner) (model.Locality, error) {
	var locality model.Locality
	if err := row.Scan(&locality.ID, &locality.Slug, &locality.Label, &locality.Aliases, &locality.SortOrder); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Locality{}, ErrNotFound
		}
		return model.Locality{}, err
	}
	if locality.Aliases == nil {
		locality.Aliases = []string{}
	}
	return locality, nil
}
