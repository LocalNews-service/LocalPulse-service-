package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

var ErrSeriesNotFound = errors.New("series not found")

type Series struct {
	pool *pgxpool.Pool
}

func NewSeries(pool *pgxpool.Pool) *Series {
	return &Series{pool: pool}
}

// Published lists the active programmes with their episode counts, so the index
// page never runs a query per row.
func (r *Series) Published(ctx context.Context, viewerID string) ([]model.Series, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.slug, s.title, s.description, s.kind::text, s."coverUrl", s."feedUrl", s."isActive",
			s."createdAt",
			(SELECT count(*) FROM "Post" p WHERE p."seriesId" = s.id),
			(SELECT count(*) FROM "SeriesSubscription" sub WHERE sub."seriesId" = s.id),
			EXISTS (SELECT 1 FROM "SeriesSubscription" sub WHERE sub."seriesId" = s.id AND sub."userId" = NULLIF($1, ''))
		FROM "Series" s
		WHERE s."isActive" = true
		ORDER BY s."createdAt" DESC`, viewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Series, 0, 16)
	for rows.Next() {
		item, err := scanSeries(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// BySlug returns one programme with its episodes, newest first.
func (r *Series) BySlug(ctx context.Context, slug, viewerID string) (model.SeriesDetail, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT s.id, s.slug, s.title, s.description, s.kind::text, s."coverUrl", s."feedUrl", s."isActive",
			s."createdAt",
			(SELECT count(*) FROM "Post" p WHERE p."seriesId" = s.id),
			(SELECT count(*) FROM "SeriesSubscription" sub WHERE sub."seriesId" = s.id),
			EXISTS (SELECT 1 FROM "SeriesSubscription" sub WHERE sub."seriesId" = s.id AND sub."userId" = NULLIF($1, ''))
		FROM "Series" s WHERE s.slug = $2`, viewerID, slug)

	item, err := scanSeries(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.SeriesDetail{}, ErrSeriesNotFound
	}
	if err != nil {
		return model.SeriesDetail{}, err
	}

	episodes, err := r.episodes(ctx, item.ID)
	if err != nil {
		return model.SeriesDetail{}, err
	}
	return model.SeriesDetail{Series: item, Episodes: episodes}, nil
}

func (r *Series) episodes(ctx context.Context, seriesID string) ([]model.SeriesEpisode, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, slug, title, summary, COALESCE("mediaUrl", ''), COALESCE("mediaKind"::text, 'AUDIO'),
			COALESCE("mediaDuration", 0), "publishedAt"
		FROM "Post" WHERE "seriesId" = $1
		ORDER BY "publishedAt" DESC LIMIT 100`, seriesID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	episodes := make([]model.SeriesEpisode, 0, 24)
	for rows.Next() {
		var episode model.SeriesEpisode
		var kind string
		if err := rows.Scan(&episode.ID, &episode.Slug, &episode.Title, &episode.Summary,
			&episode.MediaURL, &kind, &episode.MediaDuration, &episode.PublishedAt); err != nil {
			return nil, err
		}
		episode.MediaKind = model.MediaKind(kind)
		episodes = append(episodes, episode)
	}
	return episodes, rows.Err()
}

// Subscribe adds the reader to the programme; a repeat call is not an error.
func (r *Series) Subscribe(ctx context.Context, seriesID, userID, email string) (int, error) {
	var user, mail *string
	if userID != "" {
		user = &userID
	}
	if email != "" {
		mail = &email
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO "SeriesSubscription" (id, "seriesId", "userId", email)
		VALUES (gen_random_uuid()::text, $1, $2, $3)
		ON CONFLICT DO NOTHING`, seriesID, user, mail)
	if err != nil {
		return 0, err
	}
	return r.subscribers(ctx, seriesID)
}

func (r *Series) Unsubscribe(ctx context.Context, seriesID, userID, email string) (int, error) {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM "SeriesSubscription"
		WHERE "seriesId" = $1 AND ("userId" = NULLIF($2, '') OR email = NULLIF($3, ''))`,
		seriesID, userID, email)
	if err != nil {
		return 0, err
	}
	return r.subscribers(ctx, seriesID)
}

func (r *Series) subscribers(ctx context.Context, seriesID string) (int, error) {
	var total int
	err := r.pool.QueryRow(ctx, `SELECT count(*) FROM "SeriesSubscription" WHERE "seriesId" = $1`, seriesID).
		Scan(&total)
	return total, err
}

func (r *Series) IDBySlug(ctx context.Context, slug string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `SELECT id FROM "Series" WHERE slug = $1`, slug).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrSeriesNotFound
	}
	return id, err
}

type seriesScanner interface {
	Scan(dest ...any) error
}

func scanSeries(row seriesScanner) (model.Series, error) {
	var item model.Series
	var createdAt time.Time
	var kind string
	err := row.Scan(&item.ID, &item.Slug, &item.Title, &item.Description, &kind, &item.CoverURL,
		&item.FeedURL, &item.IsActive, &createdAt, &item.EpisodeCount, &item.Subscribers, &item.Subscribed)
	item.Kind = model.MediaKind(kind)
	item.CreatedAt = createdAt.UTC()
	return item, err
}
