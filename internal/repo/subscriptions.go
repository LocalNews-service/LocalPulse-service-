package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Subscriptions struct {
	pool *pgxpool.Pool
}

func NewSubscriptions(pool *pgxpool.Pool) *Subscriptions {
	return &Subscriptions{pool: pool}
}

// NewEpisode lists the readers of a programme who want an email when an
// episode appears, so the newsroom can send one message to everyone at once.
func (r *Subscriptions) NewEpisode(ctx context.Context, seriesSlug string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT sub.email
		FROM "SeriesSubscription" sub
		JOIN "Series" s ON s.id = sub."seriesId"
		WHERE s.slug = $1 AND sub.email IS NOT NULL AND sub.email <> ''`, seriesSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	emails := make([]string, 0, 64)
	for rows.Next() {
		var email string
		if err := rows.Scan(&email); err != nil {
			return nil, err
		}
		emails = append(emails, email)
	}
	return emails, rows.Err()
}
