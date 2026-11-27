package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

type Consents struct {
	pool *pgxpool.Pool
}

func NewConsents(pool *pgxpool.Pool) *Consents {
	return &Consents{pool: pool}
}

type ConsentInput struct {
	VisitorID     string
	UserID        string
	Purposes      map[string]bool
	PolicyVersion string
	UserAgent     string
	IPHash        string
}

// Save appends one consent decision; the history is never overwritten, because
// a consent is proven by what was agreed and when.
func (r *Consents) Save(ctx context.Context, input ConsentInput) (model.CookieConsent, error) {
	purposes, err := json.Marshal(input.Purposes)
	if err != nil {
		return model.CookieConsent{}, err
	}

	var record model.CookieConsent
	var stored []byte
	var userID *string
	if input.UserID != "" {
		userID = &input.UserID
	}

	err = r.pool.QueryRow(ctx, `
		INSERT INTO "CookieConsent" ("id", "visitorId", "userId", purposes, "policyVersion", "userAgent", "ipHash")
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6)
		RETURNING id, "visitorId", purposes, "policyVersion", "createdAt"`,
		input.VisitorID, userID, purposes, input.PolicyVersion, input.UserAgent, input.IPHash).
		Scan(&record.ID, &record.VisitorID, &stored, &record.PolicyVersion, &record.CreatedAt)
	if err != nil {
		return model.CookieConsent{}, err
	}
	record.Purposes = input.Purposes
	return record, nil
}

// History lists the decisions of one browser, newest first.
func (r *Consents) History(ctx context.Context, visitorID string, limit int) ([]model.CookieConsent, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, "visitorId", purposes, "policyVersion", "createdAt"
		FROM "CookieConsent" WHERE "visitorId" = $1
		ORDER BY "createdAt" DESC LIMIT $2`, visitorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.CookieConsent, 0, limit)
	for rows.Next() {
		var record model.CookieConsent
		var stored []byte
		var createdAt time.Time
		if err := rows.Scan(&record.ID, &record.VisitorID, &stored, &record.PolicyVersion, &createdAt); err != nil {
			return nil, err
		}
		record.CreatedAt = createdAt.UTC()
		if err := json.Unmarshal(stored, &record.Purposes); err != nil {
			record.Purposes = map[string]bool{}
		}
		items = append(items, record)
	}
	return items, rows.Err()
}
