package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

type Moderation struct {
	pool *pgxpool.Pool
}

func NewModeration(pool *pgxpool.Pool) *Moderation {
	return &Moderation{pool: pool}
}

const classifiedSelect = `
	SELECT c.id, c.status::text, c."rejectionNote", c."createdAt", c."publishedAt",
		c.title, c.description, c.category, c.price, c.location, c."contactPhone", c."contactEmail",
		c."isFeatured", c."userId", u.id, u.name, u.email, u.role::text
	FROM "Classified" c LEFT JOIN "User" u ON u.id = c."userId"`

const businessSelect = `
	SELECT b.id, b.status::text, b."rejectionNote", b."createdAt", b."publishedAt",
		b.name, b.description, b.category, b.address, b.phone, b.email, b.website,
		b."isPromoted", b."userId", u.id, u.name, u.email, u.role::text
	FROM "BusinessListing" b LEFT JOIN "User" u ON u.id = b."userId"`

type CreateClassifiedInput struct {
	UserID       string
	Title        string
	Description  string
	Category     string
	Price        *string
	Location     string
	ContactPhone *string
	ContactEmail *string
}

func (r *Moderation) CreateClassified(ctx context.Context, input CreateClassifiedInput) (model.Classified, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "Classified" (id, "userId", title, description, category, price, location, "contactPhone", "contactEmail", "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, now())
		RETURNING id`,
		input.UserID, input.Title, input.Description, input.Category, input.Price,
		input.Location, input.ContactPhone, input.ContactEmail).Scan(&id)
	if err != nil {
		return model.Classified{}, err
	}
	return r.ClassifiedByID(ctx, id)
}

func (r *Moderation) ClassifiedByID(ctx context.Context, id string) (model.Classified, error) {
	items, err := r.scanClassifieds(ctx, classifiedSelect+` WHERE c.id = $1`, id)
	if err != nil {
		return model.Classified{}, err
	}
	if len(items) == 0 {
		return model.Classified{}, ErrNotFound
	}
	return items[0], nil
}

func (r *Moderation) Classifieds(ctx context.Context, status string, publishedOnly bool, limit int) ([]model.Classified, error) {
	query := classifiedSelect
	args := []any{}
	switch {
	case publishedOnly:
		query += ` WHERE c.status = 'PUBLISHED' ORDER BY c."publishedAt" DESC`
		if limit > 0 {
			query += ` LIMIT $1`
			args = append(args, limit)
		}
	case status != "":
		query += ` WHERE c.status = $1::"ModerationStatus" ORDER BY c."createdAt" DESC`
		args = append(args, status)
	default:
		query += ` ORDER BY c."createdAt" DESC`
	}
	return r.scanClassifieds(ctx, query, args...)
}

func (r *Moderation) ClassifiedsByUser(ctx context.Context, userID string) ([]model.Classified, error) {
	return r.scanClassifieds(ctx, classifiedSelect+` WHERE c."userId" = $1 ORDER BY c."createdAt" DESC`, userID)
}

const (
	statusRejected  = "REJECTED"
	statusPublished = "PUBLISHED"
)

func reviewStatus(approve bool) string {
	if approve {
		return statusPublished
	}
	return statusRejected
}

func reviewNote(approve bool, note *string) *string {
	if approve {
		return nil
	}
	if note != nil {
		return note
	}
	fallback := defaultRejectionNote
	return &fallback
}

func (r *Moderation) ReviewClassified(ctx context.Context, id string, approve bool, note *string, reviewerID string) (model.Classified, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "Classified" SET status = $2::"ModerationStatus", "rejectionNote" = $3,
			"reviewedById" = $4, "reviewedAt" = now(),
			"publishedAt" = CASE WHEN $2 = 'PUBLISHED' THEN now() ELSE "publishedAt" END,
			"updatedAt" = now()
		WHERE id = $1`, id, reviewStatus(approve), reviewNote(approve, note), reviewerID)
	if err != nil {
		return model.Classified{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.Classified{}, ErrNotFound
	}
	return r.ClassifiedByID(ctx, id)
}

func (r *Moderation) SetClassifiedFeatured(ctx context.Context, id string, featured bool) (model.Classified, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "Classified" SET "isFeatured" = $2, "updatedAt" = now() WHERE id = $1`, id, featured)
	if err != nil {
		return model.Classified{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.Classified{}, ErrNotFound
	}
	return r.ClassifiedByID(ctx, id)
}

type CreateBusinessInput struct {
	UserID      string
	Name        string
	Description string
	Category    string
	Address     string
	Phone       *string
	Email       *string
	Website     *string
}

func (r *Moderation) CreateBusiness(ctx context.Context, input CreateBusinessInput) (model.BusinessListing, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "BusinessListing" (id, "userId", name, slug, description, category, address, phone, email, website, "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6, $7, $8, $9, now())
		RETURNING id`,
		input.UserID, input.Name, model.Slugify(input.Name), input.Description, input.Category,
		input.Address, input.Phone, input.Email, input.Website).Scan(&id)
	if err != nil {
		return model.BusinessListing{}, err
	}
	return r.BusinessByID(ctx, id)
}

func (r *Moderation) BusinessByID(ctx context.Context, id string) (model.BusinessListing, error) {
	items, err := r.scanBusinesses(ctx, businessSelect+` WHERE b.id = $1`, id)
	if err != nil {
		return model.BusinessListing{}, err
	}
	if len(items) == 0 {
		return model.BusinessListing{}, ErrNotFound
	}
	return items[0], nil
}

func (r *Moderation) Businesses(ctx context.Context, status string, publishedOnly bool, limit int) ([]model.BusinessListing, error) {
	query := businessSelect
	args := []any{}
	switch {
	case publishedOnly:
		query += ` WHERE b.status = 'PUBLISHED' ORDER BY b."publishedAt" DESC`
		if limit > 0 {
			query += ` LIMIT $1`
			args = append(args, limit)
		}
	case status != "":
		query += ` WHERE b.status = $1::"ModerationStatus" ORDER BY b."createdAt" DESC`
		args = append(args, status)
	default:
		query += ` ORDER BY b."createdAt" DESC`
	}
	return r.scanBusinesses(ctx, query, args...)
}

func (r *Moderation) BusinessesByUser(ctx context.Context, userID string) ([]model.BusinessListing, error) {
	return r.scanBusinesses(ctx, businessSelect+` WHERE b."userId" = $1 ORDER BY b."createdAt" DESC`, userID)
}

func (r *Moderation) ReviewBusiness(ctx context.Context, id string, approve bool, note *string, reviewerID string) (model.BusinessListing, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "BusinessListing" SET status = $2::"ModerationStatus", "rejectionNote" = $3,
			"reviewedById" = $4, "reviewedAt" = now(),
			"publishedAt" = CASE WHEN $2 = 'PUBLISHED' THEN now() ELSE "publishedAt" END,
			"updatedAt" = now()
		WHERE id = $1`, id, reviewStatus(approve), reviewNote(approve, note), reviewerID)
	if err != nil {
		return model.BusinessListing{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.BusinessListing{}, ErrNotFound
	}
	return r.BusinessByID(ctx, id)
}

func (r *Moderation) SetBusinessPromoted(ctx context.Context, id string, promoted bool) (model.BusinessListing, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "BusinessListing" SET "isPromoted" = $2, "updatedAt" = now() WHERE id = $1`, id, promoted)
	if err != nil {
		return model.BusinessListing{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.BusinessListing{}, ErrNotFound
	}
	return r.BusinessByID(ctx, id)
}

func (r *Moderation) Overview(ctx context.Context) (model.EditorOverview, error) {
	var overview model.EditorOverview
	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM "Submission" WHERE status = 'PENDING'),
			(SELECT count(*) FROM "Submission" WHERE status = 'APPROVED'),
			(SELECT count(*) FROM "Submission" WHERE status = 'PUBLISHED'),
			(SELECT count(*) FROM "User" WHERE role = 'USER'),
			(SELECT count(*) FROM "Post"),
			(SELECT count(*) FROM "Classified" WHERE status = 'PENDING'),
			(SELECT count(*) FROM "BusinessListing" WHERE status = 'PENDING'),
			(SELECT count(*) FROM "AggregatedItem" WHERE status = 'PENDING')`).
		Scan(&overview.Pending, &overview.Approved, &overview.Published,
			&overview.Users, &overview.Posts, &overview.ClassifiedsPending, &overview.BusinessPending,
			&overview.AggregatedPending)
	if err != nil {
		return model.EditorOverview{}, err
	}
	return overview, nil
}

const recentSubmissionsLimit = 3

func (r *Moderation) EditorUsers(ctx context.Context, submissions *Submissions) ([]model.EditorUser, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.email, u.name,
			(SELECT count(*) FROM "Submission" s WHERE s."userId" = u.id)
		FROM "User" u WHERE u.role = 'USER' ORDER BY u."createdAt" DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.EditorUser, 0, 16)
	for rows.Next() {
		var user model.EditorUser
		if err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.SubmissionsCount); err != nil {
			return nil, err
		}
		user.Role = "user"
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for index := range users {
		recent, err := submissions.ByUser(ctx, users[index].ID)
		if err != nil {
			return nil, err
		}
		if len(recent) > recentSubmissionsLimit {
			recent = recent[:recentSubmissionsLimit]
		}
		users[index].RecentSubmissions = recent
	}
	return users, nil
}

type EditorSettingsInput struct {
	UserID             string
	DisplayName        *string
	NotifyOnSubmission *bool
	DefaultCategoryID  *string
	EmailSignature     *string
}

func (r *Moderation) EditorSettings(ctx context.Context, userID string) (model.EditorSettings, error) {
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO "EditorSettings" (id, "userId", "updatedAt") VALUES (gen_random_uuid(), $1, now())
		ON CONFLICT ("userId") DO NOTHING`, userID); err != nil {
		return model.EditorSettings{}, err
	}

	var settings model.EditorSettings
	err := r.pool.QueryRow(ctx, `
		SELECT "displayName", "notifyOnSubmission", "defaultCategoryId", "emailSignature"
		FROM "EditorSettings" WHERE "userId" = $1`, userID).
		Scan(&settings.DisplayName, &settings.NotifyOnSubmission, &settings.DefaultCategoryID, &settings.EmailSignature)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.EditorSettings{}, ErrNotFound
	}
	if err != nil {
		return model.EditorSettings{}, err
	}
	return settings, nil
}

func (r *Moderation) UpdateEditorSettings(ctx context.Context, input EditorSettingsInput) (model.EditorSettings, error) {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "EditorSettings" (id, "userId", "displayName", "notifyOnSubmission", "defaultCategoryId", "emailSignature", "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, COALESCE($3, true), $4, $5, now())
		ON CONFLICT ("userId") DO UPDATE SET
			"displayName" = COALESCE(EXCLUDED."displayName", "EditorSettings"."displayName"),
			"notifyOnSubmission" = COALESCE($3, "EditorSettings"."notifyOnSubmission"),
			"defaultCategoryId" = COALESCE(EXCLUDED."defaultCategoryId", "EditorSettings"."defaultCategoryId"),
			"emailSignature" = COALESCE(EXCLUDED."emailSignature", "EditorSettings"."emailSignature"),
			"updatedAt" = now()`,
		input.UserID, input.DisplayName, input.NotifyOnSubmission, input.DefaultCategoryID, input.EmailSignature)
	if err != nil {
		return model.EditorSettings{}, err
	}
	return r.EditorSettings(ctx, input.UserID)
}

func (r *Moderation) scanClassifieds(ctx context.Context, query string, args ...any) ([]model.Classified, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.Classified, 0, 16)
	for rows.Next() {
		var item model.Classified
		var publishedAt *time.Time
		var userID, userName, userEmail, userRole *string
		if err := rows.Scan(&item.ID, &item.StatusCode, &item.RejectionNote, &item.CreatedAt, &publishedAt,
			&item.Title, &item.Description, &item.Category, &item.Price, &item.Location,
			&item.ContactPhone, &item.ContactEmail, &item.IsFeatured, &item.UserID,
			&userID, &userName, &userEmail, &userRole); err != nil {
			return nil, err
		}
		item.Status = model.ModerationStatusLabels[item.StatusCode]
		item.PublishedAt = publishedAt
		item.User = clientUser(userID, userName, userEmail, userRole)
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Moderation) scanBusinesses(ctx context.Context, query string, args ...any) ([]model.BusinessListing, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.BusinessListing, 0, 16)
	for rows.Next() {
		var item model.BusinessListing
		var publishedAt *time.Time
		var userID, userName, userEmail, userRole *string
		if err := rows.Scan(&item.ID, &item.StatusCode, &item.RejectionNote, &item.CreatedAt, &publishedAt,
			&item.Name, &item.Description, &item.Category, &item.Address, &item.Phone, &item.Email,
			&item.Website, &item.IsPromoted, &item.UserID,
			&userID, &userName, &userEmail, &userRole); err != nil {
			return nil, err
		}
		item.Status = model.ModerationStatusLabels[item.StatusCode]
		item.PublishedAt = publishedAt
		item.User = clientUser(userID, userName, userEmail, userRole)
		items = append(items, item)
	}
	return items, rows.Err()
}

func clientUser(id, name, email, role *string) *model.ClientUser {
	if id == nil {
		return nil
	}
	return &model.ClientUser{ID: *id, Name: deref(name), Email: deref(email), Role: clientRole(role)}
}

func clientRole(role *string) string {
	if role != nil && *role == "EDITOR" {
		return "editor"
	}
	return "user"
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
