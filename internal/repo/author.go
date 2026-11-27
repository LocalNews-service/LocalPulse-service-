package repo

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// Author is the public profile of a redaktor: its own slug, bio and post feed.
type Author struct {
	pool *pgxpool.Pool
}

func NewAuthor(pool *pgxpool.Pool) *Author {
	return &Author{pool: pool}
}

const authorSelect = `
	SELECT a.id, a.slug, a."displayName", a.bio, a.role, COALESCE(a."avatarUrl", ''), a."createdAt",
		(SELECT count(*) FROM "Post" p WHERE p."authorId" = a."userId")
	FROM "Author" a`

const (
	authorPostLimit = 60
	tagPostLimit    = 60
	slugAttempts    = 50
)

// BySlug reads an author profile; a post author without a profile row still
// gets a page built from their user account.
func (r *Author) BySlug(ctx context.Context, slug string) (model.ContentAuthor, error) {
	author, err := r.scanOne(ctx, authorSelect+` WHERE a.slug = $1`, slug)
	if err == nil {
		return author, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return model.ContentAuthor{}, err
	}
	return r.byUserSlug(ctx, slug)
}

func (r *Author) ByUserID(ctx context.Context, userID string) (model.ContentAuthor, error) {
	author, err := r.scanOne(ctx, authorSelect+` WHERE a."userId" = $1`, userID)
	if err == nil {
		return author, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return model.ContentAuthor{}, err
	}

	var name string
	var createdAt time.Time
	if err := r.pool.QueryRow(ctx, `SELECT name, "createdAt" FROM "User" WHERE id = $1`, userID).
		Scan(&name, &createdAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ContentAuthor{}, ErrNotFound
		}
		return model.ContentAuthor{}, err
	}
	return model.ContentAuthor{
		ID:       userID,
		Slug:     model.Slugify(name),
		Name:     name,
		Initials: model.InitialsOf(name),
		Role:     "Redakcja",
		JoinedAt: createdAt.UTC().Format(time.RFC3339),
	}, nil
}

// Upsert keeps the profile in step with the account it belongs to and makes
// sure its slug is unique.
func (r *Author) Upsert(ctx context.Context, userID, displayName, bio, role string, avatarURL *string) (model.ContentAuthor, error) {
	slug, err := r.uniqueSlug(ctx, model.Slugify(displayName), userID)
	if err != nil {
		return model.ContentAuthor{}, err
	}
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO "Author" (id, "userId", slug, "displayName", bio, role, "avatarUrl", "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, now())
		ON CONFLICT ("userId") DO UPDATE SET
			slug = EXCLUDED.slug, "displayName" = EXCLUDED."displayName", bio = EXCLUDED.bio,
			role = EXCLUDED.role, "avatarUrl" = EXCLUDED."avatarUrl", "updatedAt" = now()`,
		userID, slug, displayName, bio, role, avatarURL); err != nil {
		return model.ContentAuthor{}, err
	}
	return r.ByUserID(ctx, userID)
}

func (r *Author) byUserSlug(ctx context.Context, slug string) (model.ContentAuthor, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, "createdAt" FROM "User" ORDER BY "createdAt" ASC`)
	if err != nil {
		return model.ContentAuthor{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var id, name string
		var createdAt time.Time
		if err := rows.Scan(&id, &name, &createdAt); err != nil {
			return model.ContentAuthor{}, err
		}
		if model.Slugify(name) != slug {
			continue
		}
		return model.ContentAuthor{
			ID:       id,
			Slug:     slug,
			Name:     name,
			Initials: model.InitialsOf(name),
			Role:     "Redakcja",
			JoinedAt: createdAt.UTC().Format(time.RFC3339),
		}, nil
	}
	return model.ContentAuthor{}, ErrNotFound
}

func (r *Author) uniqueSlug(ctx context.Context, base, userID string) (string, error) {
	for attempt := 0; attempt < slugAttempts; attempt++ {
		candidate := base
		if attempt > 0 {
			candidate = base + "-" + strconv.Itoa(attempt+1)
		}
		var owner string
		err := r.pool.QueryRow(ctx, `SELECT "userId" FROM "Author" WHERE slug = $1`, candidate).Scan(&owner)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return candidate, nil
		case err != nil:
			return "", err
		case owner == userID:
			return candidate, nil
		}
	}
	return base + "-" + userID, nil
}

func (r *Author) scanOne(ctx context.Context, query string, args ...any) (model.ContentAuthor, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return model.ContentAuthor{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.ContentAuthor{}, ErrNotFound
	}

	var author model.ContentAuthor
	var createdAt time.Time
	if err := rows.Scan(&author.ID, &author.Slug, &author.Name, &author.Bio, &author.Role,
		&author.AvatarURL, &createdAt, &author.PostsCount); err != nil {
		return model.ContentAuthor{}, err
	}
	author.Initials = model.InitialsOf(author.Name)
	author.JoinedAt = createdAt.UTC().Format(time.RFC3339)
	return author, rows.Err()
}

// Posts is the author's feed, newest first.
func (r *Author) Posts(ctx context.Context, userID string, limit int) ([]model.Post, error) {
	if limit <= 0 {
		limit = authorPostLimit
	}
	return NewContent(r.pool).scanPosts(ctx, postSelect+`
		WHERE p."authorId" = $1 ORDER BY p."publishedAt" DESC LIMIT $2`, userID, limit)
}

// AttachAuthorIDs fills the author profile of the posts in one query, so a
// post card can link to its author page without an extra request per post.
func (r *Author) AttachAuthorIDs(ctx context.Context, posts []model.Post) error {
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
		SELECT p.id, COALESCE(a.slug, ''), COALESCE(u.id, '')
		FROM "Post" p
		LEFT JOIN "User" u ON u.id = p."authorId"
		LEFT JOIN "Author" a ON a."userId" = p."authorId"
		WHERE p.id = ANY($1)`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var postID, slug, userID string
		if err := rows.Scan(&postID, &slug, &userID); err != nil {
			return err
		}
		position, ok := index[postID]
		if !ok {
			continue
		}
		posts[position].Author.ID = userID
		posts[position].Author.Slug = slug
	}
	return rows.Err()
}

// EnsureForAccounts creates a profile for every redaktor that has none yet.
func (r *Author) EnsureForAccounts(ctx context.Context) error {
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.name FROM "User" u
		WHERE NOT EXISTS (SELECT 1 FROM "Author" a WHERE a."userId" = u.id)
		ORDER BY u."createdAt" ASC`)
	if err != nil {
		return err
	}
	defer rows.Close()

	type account struct{ id, name string }
	accounts := make([]account, 0, 8)
	for rows.Next() {
		var item account
		if err := rows.Scan(&item.id, &item.name); err != nil {
			return err
		}
		accounts = append(accounts, item)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, item := range accounts {
		if _, err := r.Upsert(ctx, item.id, item.name, "", "Redakcja", nil); err != nil {
			return err
		}
	}
	return nil
}

// TrimText trims a user text field and caps it at max runes.
func TrimText(value string, max int) string {
	trimmed := strings.TrimSpace(value)
	runes := []rune(trimmed)
	if len(runes) > max {
		return strings.TrimSpace(string(runes[:max]))
	}
	return trimmed
}
