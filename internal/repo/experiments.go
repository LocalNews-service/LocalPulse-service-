package repo

import (
	"context"
	"encoding/json"
	"errors"
	"hash/fnv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

var ErrExperimentNotFound = errors.New("experiment not found")

const (
	clickEvent   = "click"
	exposeEvent  = "exposure"
	maxVariantID = 24
)

type Experiments struct {
	pool *pgxpool.Pool
}

func NewExperiments(pool *pgxpool.Pool) *Experiments {
	return &Experiments{pool: pool}
}

// Assign returns the variant a visitor sees. The choice is a hash of the
// experiment key and the visitor, so the same browser always sees the same
// variant and nobody has to be remembered on the server.
func (r *Experiments) Assign(ctx context.Context, key, visitorID string) (model.AbExperiment, string, error) {
	var experiment model.AbExperiment
	var raw []byte

	err := r.pool.QueryRow(ctx, `
		SELECT id, key, name, surface, variants, "trafficPercent", "isActive"
		FROM "AbExperiment" WHERE key = $1 AND "isActive" = true`, key).
		Scan(&experiment.ID, &experiment.Key, &experiment.Name, &experiment.Surface, &raw,
			&experiment.TrafficPercent, &experiment.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AbExperiment{}, "", ErrExperimentNotFound
	}
	if err != nil {
		return model.AbExperiment{}, "", err
	}
	if err := json.Unmarshal(raw, &experiment.Variants); err != nil {
		return model.AbExperiment{}, "", err
	}
	if len(experiment.Variants) == 0 {
		return model.AbExperiment{}, "", ErrExperimentNotFound
	}

	variant := pickVariant(experiment, visitorID)
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO "AbAssignment" (id, "experimentId", "visitorId", variant)
		VALUES (gen_random_uuid()::text, $1, $2, $3)
		ON CONFLICT ("experimentId", "visitorId") DO NOTHING`,
		experiment.ID, visitorID, variant); err != nil {
		return model.AbExperiment{}, "", err
	}
	return experiment, variant, nil
}

// Record stores an exposure or a click for the variant the visitor saw.
func (r *Experiments) Record(ctx context.Context, key, visitorID, variant, event string) error {
	if event != clickEvent && event != exposeEvent {
		return nil
	}

	experimentID, err := r.idByKey(ctx, key)
	if err != nil {
		return err
	}
	if variant == "" {
		if err := r.pool.QueryRow(ctx, `
			SELECT variant FROM "AbAssignment" WHERE "experimentId" = $1 AND "visitorId" = $2`,
			experimentID, visitorID).Scan(&variant); err != nil {
			return err
		}
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO "AbEvent" (id, "experimentId", variant, "visitorId", event)
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4)`, experimentID, variant, visitorID, event)
	return err
}

// Results counts exposures and clicks per variant over the whole run.
func (r *Experiments) Results(ctx context.Context, key string) (model.AbResult, error) {
	var experiment model.AbExperiment
	var raw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT id, key, name, surface, variants, "trafficPercent", "isActive"
		FROM "AbExperiment" WHERE key = $1`, key).
		Scan(&experiment.ID, &experiment.Key, &experiment.Name, &experiment.Surface, &raw,
			&experiment.TrafficPercent, &experiment.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AbResult{}, ErrExperimentNotFound
	}
	if err != nil {
		return model.AbResult{}, err
	}
	if err := json.Unmarshal(raw, &experiment.Variants); err != nil {
		return model.AbResult{}, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT variant,
			count(*) FILTER (WHERE event = 'exposure'),
			count(*) FILTER (WHERE event = 'click')
		FROM "AbEvent" WHERE "experimentId" = $1
		GROUP BY variant`, experiment.ID)
	if err != nil {
		return model.AbResult{}, err
	}
	defer rows.Close()

	stats := make(map[string]model.AbVariantStats, len(experiment.Variants))
	for rows.Next() {
		var item model.AbVariantStats
		if err := rows.Scan(&item.Variant, &item.Exposures, &item.Clicks); err != nil {
			return model.AbResult{}, err
		}
		if item.Exposures > 0 {
			item.ClickRate = float64(item.Clicks) / float64(item.Exposures)
		}
		stats[item.Variant] = item
	}
	if err := rows.Err(); err != nil {
		return model.AbResult{}, err
	}

	result := model.AbResult{Experiment: experiment, Variants: make([]model.AbVariantStats, 0, len(experiment.Variants))}
	for _, variant := range experiment.Variants {
		if item, ok := stats[variant]; ok {
			result.Variants = append(result.Variants, item)
			continue
		}
		result.Variants = append(result.Variants, model.AbVariantStats{Variant: variant})
	}
	return result, nil
}

func (r *Experiments) idByKey(ctx context.Context, key string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `SELECT id FROM "AbExperiment" WHERE key = $1`, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrExperimentNotFound
	}
	return id, err
}

// pickVariant keeps the choice stable per visitor and honours the traffic share,
// so a paused rollout sends the rest of the readers to the first variant.
func pickVariant(experiment model.AbExperiment, visitorID string) string {
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(experiment.Key + "|" + visitorID))
	bucket := int(hash.Sum32() % 100)

	if bucket >= experiment.TrafficPercent {
		return experiment.Variants[0]
	}
	return experiment.Variants[bucket%len(experiment.Variants)]
}
