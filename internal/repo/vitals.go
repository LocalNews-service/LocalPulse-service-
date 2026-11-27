package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const (
	vitalWindowDays = 7
	vitalLimit      = 20
)

type Vitals struct {
	pool *pgxpool.Pool
}

func NewVitals(pool *pgxpool.Pool) *Vitals {
	return &Vitals{pool: pool}
}

// Record stores one Core Web Vitals sample sent by a reader's browser.
func (r *Vitals) Record(ctx context.Context, vital model.WebVital) error {
	var visitor *string
	if vital.VisitorID != "" {
		visitor = &vital.VisitorID
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO "WebVital" (id, metric, value, rating, path, "deviceType", connection, "visitorId")
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7)`,
		vital.Metric, vital.Value, vital.Rating, vital.Path, vital.DeviceType, vital.Connection, visitor)
	return err
}

// Summary reports the 75th percentile per metric over the last week, which is
// the number Google judges a page by.
func (r *Vitals) Summary(ctx context.Context) ([]model.WebVitalSummary, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT metric,
			percentile_cont(0.75) WITHIN GROUP (ORDER BY value) AS p75,
			count(*) FILTER (WHERE rating = 'good'),
			count(*) FILTER (WHERE rating = 'poor'),
			count(*)
		FROM "WebVital"
		WHERE "createdAt" > CURRENT_TIMESTAMP - make_interval(days => $1)
		GROUP BY metric
		ORDER BY metric`, vitalWindowDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.WebVitalSummary, 0, 6)
	for rows.Next() {
		var item model.WebVitalSummary
		if err := rows.Scan(&item.Metric, &item.P75, &item.Good, &item.Poor, &item.Total); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// ByPath lists the slowest pages, so a redactor knows which template to fix.
func (r *Vitals) ByPath(ctx context.Context, metric string, limit int) ([]model.WebVitalSummary, error) {
	if limit <= 0 || limit > vitalLimit {
		limit = vitalLimit
	}

	rows, err := r.pool.Query(ctx, `
		SELECT path,
			percentile_cont(0.75) WITHIN GROUP (ORDER BY value),
			count(*) FILTER (WHERE rating = 'good'),
			count(*) FILTER (WHERE rating = 'poor'),
			count(*)
		FROM "WebVital"
		WHERE metric = $1 AND "createdAt" > CURRENT_TIMESTAMP - make_interval(days => $2)
		GROUP BY path
		ORDER BY 2 DESC
		LIMIT $3`, metric, vitalWindowDays, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.WebVitalSummary, 0, limit)
	for rows.Next() {
		var item model.WebVitalSummary
		item.Metric = metric
		if err := rows.Scan(&item.Path, &item.P75, &item.Good, &item.Poor, &item.Total); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// StartSession records a browser session once, so the error rate has a
// denominator that does not depend on anybody opting into analytics.
func (r *Vitals) StartSession(ctx context.Context, sessionID, deviceType string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "SiteSession" (id, "deviceType") VALUES ($1, $2)
		ON CONFLICT (id) DO NOTHING`, sessionID, deviceType)
	return err
}
