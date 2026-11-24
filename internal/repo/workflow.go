package repo

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

type Workflow struct {
	pool *pgxpool.Pool
}

func NewWorkflow(pool *pgxpool.Pool) *Workflow {
	return &Workflow{pool: pool}
}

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

func (r *Workflow) Record(ctx context.Context, event ModerationEvent) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "ModerationEvent"
			(id, entity, action, "userId", "editorId", "submissionId", "classifiedId", "businessListingId", "postId", note)
		VALUES (gen_random_uuid(), $1::"ModerationEntity", $2::"ModerationAction", $3, $4, $5, $6, $7, $8, $9)`,
		event.Entity, event.Action, event.UserID, event.EditorID,
		event.SubmissionID, event.ClassifiedID, event.BusinessListingID, event.PostID, event.Note)
	return err
}

const insertNotification = `
	INSERT INTO "Notification"
		(id, "userId", "actorId", type, title, message, link, "submissionId", "classifiedId", "businessListingId", "postId")`

type Notifier struct {
	pool *pgxpool.Pool
}

func NewNotifier(pool *pgxpool.Pool) *Notifier {
	return &Notifier{pool: pool}
}

func (r *Notifier) Notify(ctx context.Context, userID string, payload model.NotificationPayload) (string, error) {
	if userID == "" {
		return "", nil
	}
	actorID := payload.ActorID
	if actorID != nil && *actorID == userID {
		actorID = nil
	}

	var id string
	err := r.pool.QueryRow(ctx, insertNotification+`
		VALUES (gen_random_uuid(), $1, $2, $3::"NotificationType", $4, $5, $6, $7, $8, $9, $10)
		RETURNING id`,
		userID, actorID, payload.Type, payload.Title, payload.Message, payload.Link,
		payload.Refs.SubmissionID, payload.Refs.ClassifiedID, payload.Refs.BusinessListingID, payload.Refs.PostID).
		Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *Notifier) NotifyEditors(ctx context.Context, payload model.NotificationPayload) (int64, error) {
	tag, err := r.pool.Exec(ctx, insertNotification+`
		SELECT gen_random_uuid(), u.id, $1, $2::"NotificationType", $3, $4, $5, $6, $7, $8, $9
		FROM "User" u
		LEFT JOIN "EditorSettings" s ON s."userId" = u.id
		WHERE u.role = 'EDITOR' AND COALESCE(s."notifyOnSubmission", true) = true`,
		payload.ActorID, payload.Type, payload.Title, payload.Message, payload.Link,
		payload.Refs.SubmissionID, payload.Refs.ClassifiedID, payload.Refs.BusinessListingID, payload.Refs.PostID)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
