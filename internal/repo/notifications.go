package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// Notifications to repozytorium powiadomień użytkownika.
type Notifications struct {
	pool *pgxpool.Pool
}

// NewNotifications tworzy repozytorium powiadomień.
func NewNotifications(pool *pgxpool.Pool) *Notifications {
	return &Notifications{pool: pool}
}

const notificationSelect = `
	SELECT n.id, n.type::text, n.title, n.message, n.link, n."isRead", n."readAt", n."createdAt",
		a.id, a.name, a.role::text,
		n."submissionId", n."classifiedId", n."businessListingId", n."postId"
	FROM "Notification" n LEFT JOIN "User" a ON a.id = n."actorId"`

// List zwraca powiadomienia użytkownika oraz liczbę nieprzeczytanych.
func (r *Notifications) List(ctx context.Context, userID string, unreadOnly bool, limit int) (model.NotificationList, error) {
	query := notificationSelect + ` WHERE n."userId" = $1`
	if unreadOnly {
		query += ` AND n."isRead" = false`
	}
	query += ` ORDER BY n."createdAt" DESC LIMIT $2`

	rows, err := r.pool.Query(ctx, query, userID, limit)
	if err != nil {
		return model.NotificationList{}, err
	}
	defer rows.Close()

	items := make([]model.Notification, 0, limit)
	for rows.Next() {
		item, err := scanNotification(rows)
		if err != nil {
			return model.NotificationList{}, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return model.NotificationList{}, err
	}

	var unread int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM "Notification" WHERE "userId" = $1 AND "isRead" = false`, userID).Scan(&unread); err != nil {
		return model.NotificationList{}, err
	}
	return model.NotificationList{UnreadCount: unread, Items: items}, nil
}

// MarkRead oznacza powiadomienie jako przeczytane.
func (r *Notifications) MarkRead(ctx context.Context, userID, id string) (model.Notification, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "Notification" SET "isRead" = true, "readAt" = now()
		WHERE id = $1 AND "userId" = $2`, id, userID)
	if err != nil {
		return model.Notification{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.Notification{}, ErrNotFound
	}

	rows, err := r.pool.Query(ctx, notificationSelect+` WHERE n.id = $1`, id)
	if err != nil {
		return model.Notification{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.Notification{}, ErrNotFound
	}
	return scanNotification(rows)
}

// MarkAllRead oznacza wszystkie powiadomienia jako przeczytane.
func (r *Notifications) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE "Notification" SET "isRead" = true, "readAt" = now()
		WHERE "userId" = $1 AND "isRead" = false`, userID)
	return err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNotification(row rowScanner) (model.Notification, error) {
	var item model.Notification
	var actorID, actorName, actorRole *string
	var readAt *time.Time
	if err := row.Scan(&item.ID, &item.Type, &item.Title, &item.Message, &item.Link, &item.IsRead,
		&readAt, &item.CreatedAt, &actorID, &actorName, &actorRole,
		&item.Refs.SubmissionID, &item.Refs.ClassifiedID, &item.Refs.BusinessListingID, &item.Refs.PostID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Notification{}, ErrNotFound
		}
		return model.Notification{}, err
	}
	item.ReadAt = readAt
	if actorID != nil {
		role := "user"
		if actorRole != nil && *actorRole == "EDITOR" {
			role = "editor"
		}
		item.Actor = &model.NotificationActor{ID: *actorID, Name: deref(actorName), Role: role}
	}
	return item, nil
}
