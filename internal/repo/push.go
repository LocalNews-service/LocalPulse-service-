package repo

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

var ErrSubscriptionNotFound = errors.New("push subscription not found")

type Push struct {
	pool *pgxpool.Pool
}

func NewPush(pool *pgxpool.Pool) *Push {
	return &Push{pool: pool}
}

// Subscribe stores a browser subscription with the reader's area, replacing an
// older record for the same endpoint so a re-registration stays one row.
func (r *Push) Subscribe(ctx context.Context, userID string, input model.PushSubscriptionInput) error {
	radius := input.RadiusKm
	if radius <= 0 || radius > 100 {
		radius = 15
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO "PushSubscription" (id, "userId", endpoint, p256dh, auth, lat, lng, "radiusKm")
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (endpoint) DO UPDATE SET
			"userId" = EXCLUDED."userId",
			p256dh = EXCLUDED.p256dh,
			auth = EXCLUDED.auth,
			lat = EXCLUDED.lat,
			lng = EXCLUDED.lng,
			"radiusKm" = EXCLUDED."radiusKm",
			"lastSeenAt" = CURRENT_TIMESTAMP`,
		userID, strings.TrimSpace(input.Endpoint), input.P256DH, input.Auth, input.Lat, input.Lng, radius)
	return err
}

func (r *Push) Unsubscribe(ctx context.Context, userID, endpoint string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM "PushSubscription" WHERE "userId" = $1 AND endpoint = $2`, userID, endpoint)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSubscriptionNotFound
	}
	return nil
}

// Nearby returns the subscriptions whose centre lies within their own radius of
// the event, which is what "coś się dzieje w pobliżu" means for that reader.
func (r *Push) Nearby(ctx context.Context, lat, lng, radiusKm float64) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT endpoint FROM "PushSubscription"
		WHERE lat IS NOT NULL AND lng IS NOT NULL
			AND 6371 * 2 * asin(sqrt(
				power(sin(radians(lat - $1) / 2), 2) +
				cos(radians($1)) * cos(radians(lat)) * power(sin(radians(lng - $2) / 2), 2)
			)) <= LEAST("radiusKm", $3)`, lat, lng, radiusKm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	endpoints := make([]string, 0, 64)
	for rows.Next() {
		var endpoint string
		if err := rows.Scan(&endpoint); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints, rows.Err()
}

// All returns every subscription, for an editorial push to the whole audience.
func (r *Push) All(ctx context.Context, limit int) ([]string, error) {
	if limit <= 0 || limit > 5000 {
		limit = 5000
	}

	rows, err := r.pool.Query(ctx, `
		SELECT endpoint FROM "PushSubscription" ORDER BY "lastSeenAt" DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	endpoints := make([]string, 0, limit)
	for rows.Next() {
		var endpoint string
		if err := rows.Scan(&endpoint); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints, rows.Err()
}

// Drop removes endpoints the push service reported as gone.
func (r *Push) Drop(ctx context.Context, endpoints []string) error {
	if len(endpoints) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM "PushSubscription" WHERE endpoint = ANY($1)`, endpoints)
	return err
}
