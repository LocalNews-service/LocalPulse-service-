package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const maxSubmissionImages = 5

type Submissions struct {
	pool *pgxpool.Pool
}

func NewSubmissions(pool *pgxpool.Pool) *Submissions {
	return &Submissions{pool: pool}
}

const submissionSelect = `
	SELECT s.id, s.status::text, s."occurredAt", s."locationName", s.description,
		s.name, s.email, s.phone, s.lat, s.lng, s."rejectionNote",
		s."userId", s."createdAt", p.slug
	FROM "Submission" s
	LEFT JOIN "Post" p ON p."submissionId" = s.id`

type CreateInput struct {
	UserID       string
	Name         string
	Email        string
	Phone        string
	LocationName string
	Lat          float64
	Lng          float64
	Description  string
	OccurredAt   time.Time
	Images       []string
}

func (r *Submissions) Create(ctx context.Context, input CreateInput) (model.Submission, error) {
	var submissionID string
	err := withTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO "Submission" (id, "userId", name, email, phone, "locationName", lat, lng, description, "occurredAt", "updatedAt")
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, now())
			RETURNING id`,
			input.UserID, input.Name, input.Email, input.Phone, input.LocationName,
			input.Lat, input.Lng, input.Description, input.OccurredAt).Scan(&submissionID); err != nil {
			return err
		}

		images := input.Images
		if len(images) > maxSubmissionImages {
			images = images[:maxSubmissionImages]
		}
		for index, url := range images {
			if _, err := tx.Exec(ctx, `
				INSERT INTO "SubmissionImage" (id, "submissionId", url, "sortOrder")
				VALUES (gen_random_uuid(), $1, $2, $3)`, submissionID, url, index); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return model.Submission{}, err
	}
	return r.ByID(ctx, submissionID)
}

func (r *Submissions) ByID(ctx context.Context, id string) (model.Submission, error) {
	submissions, err := r.scan(ctx, submissionSelect+` WHERE s.id = $1`, id)
	if err != nil {
		return model.Submission{}, err
	}
	if len(submissions) == 0 {
		return model.Submission{}, ErrNotFound
	}
	return submissions[0], nil
}

func (r *Submissions) ByUser(ctx context.Context, userID string) ([]model.Submission, error) {
	return r.scan(ctx, submissionSelect+` WHERE s."userId" = $1 ORDER BY s."createdAt" DESC`, userID)
}

func (r *Submissions) ByStatus(ctx context.Context, status string) ([]model.Submission, error) {
	if status == "" {
		return r.scan(ctx, submissionSelect+` ORDER BY s."createdAt" DESC`)
	}
	return r.scan(ctx, submissionSelect+` WHERE s.status = $1::"SubmissionStatus" ORDER BY s."createdAt" DESC`, status)
}

type ReviewInput struct {
	ID            string
	Approve       bool
	RejectionNote *string
	ReviewerID    string
}

const defaultRejectionNote = "Odrzucone przez redakcję"

func (r *Submissions) Review(ctx context.Context, input ReviewInput) (model.Submission, error) {
	status := "REJECTED"
	note := input.RejectionNote
	if input.Approve {
		status = "APPROVED"
		note = nil
	} else if note == nil {
		fallback := defaultRejectionNote
		note = &fallback
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE "Submission" SET status = $2::"SubmissionStatus", "rejectionNote" = $3,
			"reviewedById" = $4, "reviewedAt" = now(), "updatedAt" = now()
		WHERE id = $1 AND status = 'PENDING'`, input.ID, status, note, input.ReviewerID)
	if err != nil {
		return model.Submission{}, err
	}
	if tag.RowsAffected() == 0 {
		if _, err := r.ByID(ctx, input.ID); err != nil {
			return model.Submission{}, err
		}
		return model.Submission{}, ErrAlreadyReviewed
	}
	return r.ByID(ctx, input.ID)
}

func (r *Submissions) MarkPublished(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE "Submission" SET status = 'PUBLISHED', "updatedAt" = now() WHERE id = $1`, id)
	return err
}

var ErrAlreadyReviewed = errors.New("repo: zgłoszenie zostało już rozpatrzone")

func (r *Submissions) scan(ctx context.Context, query string, args ...any) ([]model.Submission, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	submissions := make([]model.Submission, 0, 16)
	ids := make([]string, 0, 16)
	for rows.Next() {
		var submission model.Submission
		var occurredAt time.Time
		var slug *string
		if err := rows.Scan(&submission.ID, &submission.StatusCode, &occurredAt, &submission.LocationName,
			&submission.Description, &submission.Name, &submission.Email, &submission.Phone,
			&submission.Lat, &submission.Lng, &submission.RejectionNote, &submission.UserID,
			&submission.CreatedAt, &slug); err != nil {
			return nil, err
		}
		submission.Status = model.SubmissionStatusLabels[submission.StatusCode]
		submission.Date = occurredAt.Format("2006-01-02")
		submission.Time = occurredAt.Format("15:04")
		if slug != nil {
			submission.ArticleLink = "/artykuly/" + *slug
		}
		submissions = append(submissions, submission)
		ids = append(ids, submission.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(submissions) == 0 {
		return submissions, nil
	}

	images, err := r.images(ctx, ids)
	if err != nil {
		return nil, err
	}
	for index := range submissions {
		submissions[index].Images = images[submissions[index].ID]
	}
	return submissions, nil
}

func (r *Submissions) images(ctx context.Context, submissionIDs []string) (map[string][]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT "submissionId", url FROM "SubmissionImage"
		WHERE "submissionId" = ANY($1) ORDER BY "sortOrder" ASC`, submissionIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make(map[string][]string, len(submissionIDs))
	for rows.Next() {
		var submissionID, url string
		if err := rows.Scan(&submissionID, &url); err != nil {
			return nil, err
		}
		images[submissionID] = append(images[submissionID], url)
	}
	return images, rows.Err()
}
