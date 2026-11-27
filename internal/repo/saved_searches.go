package repo

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// SavedSearches are the offer filters a reader keeps, together with the
// moment they last looked at the results.
type SavedSearches struct {
	pool *pgxpool.Pool
}

func NewSavedSearches(pool *pgxpool.Pool) *SavedSearches {
	return &SavedSearches{pool: pool}
}

const (
	savedSearchLimit  = 20
	savedSearchMaxLen = 120
)

func (r *SavedSearches) List(ctx context.Context, userID string) ([]model.SavedSearch, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, query, notify, "lastSeenAt", "lastNotifiedAt", "createdAt"
		FROM "SavedSearch" WHERE "userId" = $1
		ORDER BY "createdAt" DESC LIMIT $2`, userID, savedSearchLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.SavedSearch, 0, savedSearchLimit)
	for rows.Next() {
		item, err := scanSavedSearch(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Create stores the filters a reader wants to watch. The query is kept as the
// URL the listing page uses, so the same link opens the saved results.
func (r *SavedSearches) Create(ctx context.Context, userID, name string, query url.Values, notify bool) (model.SavedSearch, error) {
	var id string
	var createdAt time.Time
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "SavedSearch" (id, "userId", name, query, notify, "lastSeenAt")
		VALUES (gen_random_uuid(), $1, $2, $3, $4, now())
		RETURNING id, "createdAt"`, userID,
		TrimText(name, savedSearchMaxLen), query.Encode(), notify).Scan(&id, &createdAt)
	if err != nil {
		return model.SavedSearch{}, err
	}
	return model.SavedSearch{
		ID: id, Name: TrimText(name, savedSearchMaxLen), Query: query.Encode(), Notify: notify,
		LastSeenAt: createdAt.UTC().Format(time.RFC3339), CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}, nil
}

// Update changes the notification flag and the name of one saved search.
func (r *SavedSearches) Update(ctx context.Context, userID, id string, name *string, notify *bool) (model.SavedSearch, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "SavedSearch" SET
			name = COALESCE($3, name),
			notify = COALESCE($4, notify)
		WHERE id = $1 AND "userId" = $2`, id, userID, name, notify)
	if err != nil {
		return model.SavedSearch{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.SavedSearch{}, ErrNotFound
	}
	return r.one(ctx, userID, id)
}

func (r *SavedSearches) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM "SavedSearch" WHERE id = $1 AND "userId" = $2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// MarkSeen records that the reader opened the saved results now.
func (r *SavedSearches) MarkSeen(ctx context.Context, userID, id string) (model.SavedSearch, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "SavedSearch" SET "lastSeenAt" = now() WHERE id = $1 AND "userId" = $2`, id, userID)
	if err != nil {
		return model.SavedSearch{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.SavedSearch{}, ErrNotFound
	}
	return r.one(ctx, userID, id)
}

// Watching lists every saved search that still wants notifications, across
// users: the routine walks them and notifies the owner.
func (r *SavedSearches) Watching(ctx context.Context) ([]SavedSearchOwner, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, "userId", name, query, notify, "lastSeenAt", "lastNotifiedAt", "createdAt"
		FROM "SavedSearch" WHERE notify = true
		ORDER BY "lastNotifiedAt" ASC NULLS FIRST LIMIT $1`, savedSearchLimit*5)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	owners := make([]SavedSearchOwner, 0, savedSearchLimit)
	for rows.Next() {
		var owner SavedSearchOwner
		item, err := scanSavedSearchRow(rows, &owner.UserID)
		if err != nil {
			return nil, err
		}
		owner.Search = item
		owners = append(owners, owner)
	}
	return owners, rows.Err()
}

// MarkNotified moves the notification watermark of a saved search forward.
func (r *SavedSearches) MarkNotified(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE "SavedSearch" SET "lastNotifiedAt" = now(), "lastSeenAt" = now() WHERE id = $1`, id)
	return err
}

// SavedSearchOwner pairs a saved search with the reader who keeps it.
type SavedSearchOwner struct {
	UserID string
	Search model.SavedSearch
}

func (r *SavedSearches) one(ctx context.Context, userID, id string) (model.SavedSearch, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, query, notify, "lastSeenAt", "lastNotifiedAt", "createdAt"
		FROM "SavedSearch" WHERE id = $1 AND "userId" = $2`, id, userID)
	if err != nil {
		return model.SavedSearch{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.SavedSearch{}, ErrNotFound
	}
	return scanSavedSearch(rows)
}

func scanSavedSearch(rows pgx.Rows) (model.SavedSearch, error) {
	return scanSavedSearchRow(rows, nil)
}

func scanSavedSearchRow(rows pgx.Rows, userID *string) (model.SavedSearch, error) {
	var item model.SavedSearch
	var lastSeen, created time.Time
	var lastNotified *time.Time

	targets := []any{&item.ID}
	if userID != nil {
		targets = append(targets, userID)
	}
	targets = append(targets, &item.Name, &item.Query, &item.Notify, &lastSeen, &lastNotified, &created)

	if err := rows.Scan(targets...); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.SavedSearch{}, ErrNotFound
		}
		return model.SavedSearch{}, err
	}

	item.LastSeenAt = lastSeen.UTC().Format(time.RFC3339)
	item.CreatedAt = created.UTC().Format(time.RFC3339)
	item.LastNotifiedAt = lastNotified
	return item, nil
}
