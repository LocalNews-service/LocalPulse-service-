package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Workflow zapisuje zdarzenia moderacji i powiadomienia.
type Workflow struct {
	pool *pgxpool.Pool
}

// NewWorkflow tworzy repozytorium workflow.
func NewWorkflow(pool *pgxpool.Pool) *Workflow {
	return &Workflow{pool: pool}
}

// ModerationEvent opisuje zdarzenie moderacji do zapisania.
type ModerationEvent struct {
	Entity            string
	Action            string
	UserID            *string
	EditorID          *string
	SubmissionID      *string
	ClassifiedID      *string
	BusinessListingID *string
	PostID            *string
	Note              *string
}

// Record zapisuje zdarzenie moderacji.
func (r *Workflow) Record(ctx context.Context, event ModerationEvent) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "ModerationEvent"
			(id, entity, action, "userId", "editorId", "submissionId", "classifiedId", "businessListingId", "postId", note)
		VALUES (gen_random_uuid(), $1::"ModerationEntity", $2::"ModerationAction", $3, $4, $5, $6, $7, $8, $9)`,
		event.Entity, event.Action, event.UserID, event.EditorID,
		event.SubmissionID, event.ClassifiedID, event.BusinessListingID, event.PostID, event.Note)
	return err
}

// Notification opisuje powiadomienie do zapisania.
type Notification struct {
	UserID            string
	ActorID           *string
	Type              string
	Title             string
	Message           string
	Link              *string
	SubmissionID      *string
	ClassifiedID      *string
	BusinessListingID *string
	PostID            *string
}

// Notify zapisuje powiadomienie dla użytkownika.
func (r *Workflow) Notify(ctx context.Context, notification Notification) error {
	if notification.UserID == "" {
		return nil
	}
	actorID := notification.ActorID
	if actorID != nil && *actorID == notification.UserID {
		actorID = nil
	}

	_, err := r.pool.Exec(ctx, `
		INSERT INTO "Notification"
			(id, "userId", "actorId", type, title, message, link, "submissionId", "classifiedId", "businessListingId", "postId")
		VALUES (gen_random_uuid(), $1, $2, $3::"NotificationType", $4, $5, $6, $7, $8, $9, $10)`,
		notification.UserID, actorID, notification.Type, notification.Title, notification.Message, notification.Link,
		notification.SubmissionID, notification.ClassifiedID, notification.BusinessListingID, notification.PostID)
	return err
}

// NotifyEditors wysyła powiadomienie do redaktorów z włączonymi alertami.
func (r *Workflow) NotifyEditors(ctx context.Context, notification Notification) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "Notification"
			(id, "userId", "actorId", type, title, message, link, "submissionId", "classifiedId", "businessListingId", "postId")
		SELECT gen_random_uuid(), u.id, $1, $2::"NotificationType", $3, $4, $5, $6, $7, $8, $9
		FROM "User" u
		LEFT JOIN "EditorSettings" s ON s."userId" = u.id
		WHERE u.role = 'EDITOR' AND COALESCE(s."notifyOnSubmission", true) = true`,
		notification.ActorID, notification.Type, notification.Title, notification.Message, notification.Link,
		notification.SubmissionID, notification.ClassifiedID, notification.BusinessListingID, notification.PostID)
	return err
}
