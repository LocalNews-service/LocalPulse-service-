package repo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

var ErrSubscriberExists = errors.New("newsletter: adres już zapisany")
var ErrSubscriberNotFound = errors.New("newsletter: nie znaleziono adresu")

const subscriberColumns = `id, email, "emailNormalized", name, city, topics, status, "createdAt", "confirmedAt"`

type Newsletter struct {
	pool *pgxpool.Pool
}

func NewNewsletter(pool *pgxpool.Pool) *Newsletter {
	return &Newsletter{pool: pool}
}

type SubscribeInput struct {
	Email       string
	Name        string
	City        string
	Topics      []string
	ConsentText string
	Source      string
	ConfirmToken string
	UnsubscribeToken string
}

// Subscribe stores a new address as PENDING and returns it with its tokens.
// A repeated address answers ErrSubscriberExists, so the API can answer "check
// your inbox" without revealing who is on the list.
func (r *Newsletter) Subscribe(ctx context.Context, input SubscribeInput) (model.NewsletterSubscriber, string, error) {
	var subscriber model.NewsletterSubscriber
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "NewsletterSubscriber"
			(email, "emailNormalized", name, city, topics, "consentText", source, "confirmToken", "unsubscribeToken", "confirmSentAt", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT ("emailNormalized") DO NOTHING
		RETURNING `+subscriberColumns,
		strings.TrimSpace(input.Email), NormalizeEmail(input.Email), strings.TrimSpace(input.Name),
		strings.TrimSpace(input.City), input.Topics, input.ConsentText, input.Source,
		input.ConfirmToken, input.UnsubscribeToken).
		Scan(&subscriber.ID, &subscriber.Email, new(string), &subscriber.Name, &subscriber.City,
			&subscriber.Topics, &subscriber.Status, &subscriber.CreatedAt, &subscriber.ConfirmedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.NewsletterSubscriber{}, "", ErrSubscriberExists
	}
	if err != nil {
		return model.NewsletterSubscriber{}, "", err
	}
	return subscriber, input.ConfirmToken, nil
}

// Confirm marks an address confirmed and returns it with its unsubscribe token.
func (r *Newsletter) Confirm(ctx context.Context, token string) (model.NewsletterSubscriber, string, error) {
	var subscriber model.NewsletterSubscriber
	var unsubscribeToken string
	err := r.pool.QueryRow(ctx, `
		UPDATE "NewsletterSubscriber"
		SET status = 'CONFIRMED', "confirmedAt" = COALESCE("confirmedAt", CURRENT_TIMESTAMP),
			"updatedAt" = CURRENT_TIMESTAMP
		WHERE "confirmToken" = $1
		RETURNING `+subscriberColumns+`, "unsubscribeToken"`, strings.TrimSpace(token)).
		Scan(&subscriber.ID, &subscriber.Email, new(string), &subscriber.Name, &subscriber.City,
			&subscriber.Topics, &subscriber.Status, &subscriber.CreatedAt, &subscriber.ConfirmedAt, &unsubscribeToken)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.NewsletterSubscriber{}, "", ErrSubscriberNotFound
	}
	if err != nil {
		return model.NewsletterSubscriber{}, "", err
	}
	return subscriber, unsubscribeToken, nil
}

// Unsubscribe closes an address for good; the token stays valid so a repeated
// click is not an error.
func (r *Newsletter) Unsubscribe(ctx context.Context, token string) (model.NewsletterSubscriber, error) {
	var subscriber model.NewsletterSubscriber
	err := r.pool.QueryRow(ctx, `
		UPDATE "NewsletterSubscriber"
		SET status = 'UNSUBSCRIBED', "unsubscribedAt" = COALESCE("unsubscribedAt", CURRENT_TIMESTAMP),
			"updatedAt" = CURRENT_TIMESTAMP
		WHERE "unsubscribeToken" = $1
		RETURNING `+subscriberColumns, strings.TrimSpace(token)).
		Scan(&subscriber.ID, &subscriber.Email, new(string), &subscriber.Name, &subscriber.City,
			&subscriber.Topics, &subscriber.Status, &subscriber.CreatedAt, &subscriber.ConfirmedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.NewsletterSubscriber{}, ErrSubscriberNotFound
	}
	if err != nil {
		return model.NewsletterSubscriber{}, err
	}
	return subscriber, nil
}

// RefreshPending issues a fresh confirmation token for an address that is still
// waiting, so a resend does not need a new row.
func (r *Newsletter) RefreshPending(ctx context.Context, email, token string) (model.NewsletterSubscriber, error) {
	var subscriber model.NewsletterSubscriber
	err := r.pool.QueryRow(ctx, `
		UPDATE "NewsletterSubscriber"
		SET "confirmToken" = $2, "confirmSentAt" = CURRENT_TIMESTAMP, "updatedAt" = CURRENT_TIMESTAMP
		WHERE "emailNormalized" = $1 AND status = 'PENDING'
		RETURNING `+subscriberColumns, NormalizeEmail(email), token).
		Scan(&subscriber.ID, &subscriber.Email, new(string), &subscriber.Name, &subscriber.City,
			&subscriber.Topics, &subscriber.Status, &subscriber.CreatedAt, &subscriber.ConfirmedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.NewsletterSubscriber{}, ErrSubscriberNotFound
	}
	if err != nil {
		return model.NewsletterSubscriber{}, err
	}
	return subscriber, nil
}

// RecentAttempts counts how often an address or a visitor asked to subscribe in
// the last hour; the API uses it as a cheap anti-abuse gate.
func (r *Newsletter) RecentAttempts(ctx context.Context, emailNormalized string, since time.Time) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT count(*) FROM "NewsletterSubscriber"
		WHERE "emailNormalized" = $1 AND "createdAt" > $2`, emailNormalized, since).Scan(&count)
	return count, err
}

func (r *Newsletter) RecordDelivery(ctx context.Context, subscriberID, subject, provider, providerID string, sendErr error) error {
	status, message := "SENT", ""
	if sendErr != nil {
		status, message = "FAILED", sendErr.Error()
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "NewsletterDelivery" ("subscriberId", subject, provider, "providerId", status, error)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6)`,
		subscriberID, subject, provider, providerID, status, message)
	if err != nil {
		return err
	}
	if sendErr != nil {
		return nil
	}
	_, err = r.pool.Exec(ctx, `UPDATE "NewsletterSubscriber" SET "lastSentAt" = CURRENT_TIMESTAMP WHERE id = $1`, subscriberID)
	return err
}

// StatusFor answers the state of one address, or an empty string when it is not
// on the list at all.
func (r *Newsletter) StatusFor(ctx context.Context, emailNormalized string) (string, error) {
	var status string
	err := r.pool.QueryRow(ctx, `
		SELECT status FROM "NewsletterSubscriber" WHERE "emailNormalized" = $1`, emailNormalized).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

func (r *Newsletter) Stats(ctx context.Context) (model.NewsletterStats, error) {
	var stats model.NewsletterStats
	err := r.pool.QueryRow(ctx, `
		SELECT
			count(*) FILTER (WHERE status = 'PENDING'),
			count(*) FILTER (WHERE status = 'CONFIRMED'),
			count(*) FILTER (WHERE status = 'UNSUBSCRIBED')
		FROM "NewsletterSubscriber"`).Scan(&stats.Pending, &stats.Confirmed, &stats.Unsubscribed)
	return stats, err
}

func (r *Newsletter) List(ctx context.Context, limit, offset int) ([]model.NewsletterSubscriber, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+subscriberColumns+` FROM "NewsletterSubscriber"
		ORDER BY "createdAt" DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.NewsletterSubscriber, 0, limit)
	for rows.Next() {
		var subscriber model.NewsletterSubscriber
		if err := rows.Scan(&subscriber.ID, &subscriber.Email, new(string), &subscriber.Name,
			&subscriber.City, &subscriber.Topics, &subscriber.Status, &subscriber.CreatedAt,
			&subscriber.ConfirmedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, subscriber)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM "NewsletterSubscriber"`).Scan(&total); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// NormalizeEmail is the key the list is unique on: trimmed and lowercased.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (r *Newsletter) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM "NewsletterSubscriber" WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("newsletter: %w", ErrSubscriberNotFound)
	}
	return nil
}
