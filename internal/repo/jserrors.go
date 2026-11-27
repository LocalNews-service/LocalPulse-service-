package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const errorWindowDays = 7

type JsErrors struct {
	pool *pgxpool.Pool
}

func NewJsErrors(pool *pgxpool.Pool) *JsErrors {
	return &JsErrors{pool: pool}
}

// Record stores one uncaught error from a reader's browser.
func (r *JsErrors) Record(ctx context.Context, sample model.JsError) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "JsError" (id, message, source, stack, path, "deviceType", "sessionId")
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6)`,
		sample.Message, sample.Source, sample.Stack, sample.Path, sample.DeviceType, sample.SessionID)
	return err
}

// Rate is the share of sessions that hit at least one error, against the
// sessions the site actually saw, which is the number the quality budget
// watches: under half a percent.
func (r *JsErrors) Rate(ctx context.Context) (model.JsErrorRate, error) {
	result := model.JsErrorRate{Window: "7d"}

	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM "SiteSession"
				WHERE "startedAt" > CURRENT_TIMESTAMP - make_interval(days => $1)),
			(SELECT count(DISTINCT "sessionId") FROM "JsError"
				WHERE "createdAt" > CURRENT_TIMESTAMP - make_interval(days => $1))`,
		errorWindowDays).Scan(&result.Sessions, &result.ErrorSessions)
	if err != nil {
		return model.JsErrorRate{}, err
	}

	if result.Sessions > 0 {
		result.Rate = float64(result.ErrorSessions) / float64(result.Sessions)
	}
	return result, nil
}
