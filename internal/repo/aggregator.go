package repo

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

const (
	deskSourceSlug     = "redakcja"
	sourceDefaultLimit = 10
	sourceMaxLimit     = 50
)

type Aggregator struct {
	pool *pgxpool.Pool
}

func NewAggregator(pool *pgxpool.Pool) *Aggregator {
	return &Aggregator{pool: pool}
}

// Pool exposes the connection for the few lookups the service makes on its own.
func (r *Aggregator) Pool() *pgxpool.Pool {
	return r.pool
}

const sourceSelect = `
	SELECT id, slug, name, kind::text, trust::text, url, COALESCE("apiKey", ''), COALESCE(homepage, ''),
		"defaultCategoryId", "defaultLocalitySlug", "isActive", "allowFullText", "maxPerCycle",
		"lastFetchedAt", "lastStatus", "lastError", "fetchedCount", "publishedCount", "createdAt"
	FROM "NewsSource"`

func (r *Aggregator) Sources(ctx context.Context, activeOnly bool) ([]model.NewsSource, error) {
	query := sourceSelect
	if activeOnly {
		query += ` WHERE "isActive" = true`
	}
	query += ` ORDER BY name ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sources := make([]model.NewsSource, 0, 16)
	for rows.Next() {
		source, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	return sources, rows.Err()
}

func scanSource(row pgx.Row) (model.NewsSource, error) {
	var source model.NewsSource
	var kind, trust string
	err := row.Scan(&source.ID, &source.Slug, &source.Name, &kind, &trust, &source.URL, &source.APIKey,
		&source.Homepage, &source.DefaultCategoryID, &source.DefaultLocalitySlug, &source.IsActive,
		&source.AllowFullText, &source.MaxPerCycle, &source.LastFetchedAt, &source.LastStatus,
		&source.LastError, &source.FetchedCount, &source.PublishedCount, &source.CreatedAt)
	if err != nil {
		return model.NewsSource{}, err
	}
	source.Kind = model.SourceKind(kind)
	source.Trust = model.SourceTrust(trust)
	return source, nil
}

// UpsertSource creates or updates a source by its slug, which is what the
// editor's form posts.
func (r *Aggregator) UpsertSource(ctx context.Context, source model.NewsSource) (model.NewsSource, error) {
	if source.MaxPerCycle <= 0 || source.MaxPerCycle > sourceMaxLimit {
		source.MaxPerCycle = sourceDefaultLimit
	}
	if source.Kind == "" {
		source.Kind = model.SourceRSS
	}
	if source.Trust == "" {
		source.Trust = model.SourcePublicRSS
	}

	category := ""
	if source.DefaultCategoryID != nil {
		category = strings.TrimSpace(*source.DefaultCategoryID)
	}

	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "NewsSource" (id, slug, name, kind, trust, url, "apiKey", homepage,
			"defaultCategoryId", "defaultLocalitySlug", "isActive", "allowFullText", "maxPerCycle", "updatedAt")
		VALUES (gen_random_uuid()::text, $1, $2, $3::"SourceKind", $4::"SourceTrust", $5, NULLIF($6, ''),
			NULLIF($7, ''), $8, NULLIF($9, ''), $10, $11, $12, now())
		ON CONFLICT (slug) DO UPDATE SET
			name = EXCLUDED.name, kind = EXCLUDED.kind, trust = EXCLUDED.trust, url = EXCLUDED.url,
			"apiKey" = EXCLUDED."apiKey", homepage = EXCLUDED.homepage,
			"defaultCategoryId" = EXCLUDED."defaultCategoryId",
			"defaultLocalitySlug" = EXCLUDED."defaultLocalitySlug",
			"isActive" = EXCLUDED."isActive", "allowFullText" = EXCLUDED."allowFullText",
			"maxPerCycle" = EXCLUDED."maxPerCycle", "updatedAt" = now()
		RETURNING id`,
		source.Slug, source.Name, string(source.Kind), string(source.Trust), source.URL, source.APIKey,
		source.Homepage, category, aggregatorDeref(source.DefaultLocalitySlug),
		source.IsActive, source.AllowFullText, source.MaxPerCycle).Scan(&id)
	if err != nil {
		return model.NewsSource{}, err
	}
	return r.SourceByID(ctx, id)
}

func (r *Aggregator) SourceByID(ctx context.Context, id string) (model.NewsSource, error) {
	rows, err := r.pool.Query(ctx, sourceSelect+` WHERE id = $1`, id)
	if err != nil {
		return model.NewsSource{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.NewsSource{}, ErrNotFound
	}
	return scanSource(rows)
}

func (r *Aggregator) DeleteSource(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM "NewsSource" WHERE id = $1`, id)
	return err
}

func (r *Aggregator) MarkSource(ctx context.Context, id, status, message string, fetched, published int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE "NewsSource"
		SET "lastFetchedAt" = now(), "lastStatus" = $2, "lastError" = $3,
			"fetchedCount" = "fetchedCount" + $4, "publishedCount" = "publishedCount" + $5, "updatedAt" = now()
		WHERE id = $1`, id, status, message, fetched, published)
	return err
}

// ExistingExternal reports which of the source's own ids are already stored, so
// a cycle does not touch rows it has seen before.
func (r *Aggregator) ExistingExternal(ctx context.Context, sourceID string, ids []string) (map[string]struct{}, error) {
	found := make(map[string]struct{}, len(ids))
	if len(ids) == 0 {
		return found, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT "externalId" FROM "AggregatedItem" WHERE "sourceId" = $1 AND "externalId" = ANY($2)`,
		sourceID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		found[id] = struct{}{}
	}
	return found, rows.Err()
}

// RecentTitles returns the titles the desk has seen in the last few days, both
// aggregated and published, to compare against.
func (r *Aggregator) RecentTitles(ctx context.Context, days int) ([]string, error) {
	if days <= 0 {
		days = 3
	}

	rows, err := r.pool.Query(ctx, `
		SELECT title FROM "AggregatedItem"
		WHERE "fetchedAt" > now() - make_interval(days => $1) AND status <> 'REJECTED'
		UNION ALL
		SELECT title FROM "Post" WHERE "createdAt" > now() - make_interval(days => $1)`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	titles := make([]string, 0, 256)
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		titles = append(titles, title)
	}
	return titles, rows.Err()
}

// SaveItem stores one aggregated article and returns its id.
func (r *Aggregator) SaveItem(ctx context.Context, item model.AggregatedItem) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "AggregatedItem" (id, "sourceId", "externalId", url, title, summary, content, "imageUrl",
			"publishedAt", "fingerprint", similarity, status, "duplicateOfId", "categoryId", "localitySlug")
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9, $10,
			$11::"AggregatedStatus", $12, NULLIF($13, ''), NULLIF($14, ''))
		ON CONFLICT ("sourceId", "externalId") DO NOTHING
		RETURNING id`,
		item.SourceID, item.ExternalID, item.URL, item.Title, item.Summary, item.Content, item.ImageURL,
		item.PublishedAt, item.Fingerprint, item.Similarity, string(item.Status), item.DuplicateOf,
		aggregatorDeref(item.CategoryID), aggregatorDeref(item.LocalitySlug)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// ItemByExternal finds a queued article by the address it came from, so a cycle
// can pick up an item that is already waiting instead of skipping it forever.
func (r *Aggregator) ItemByExternal(ctx context.Context, sourceID, externalID string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		SELECT id FROM "AggregatedItem" WHERE "sourceId" = $1 AND "externalId" = $2`,
		sourceID, externalID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

const itemSelect = `
	SELECT i.id, i."sourceId", s.name, i."externalId", i.url, i.title, i.summary, i.content,
		COALESCE(i."imageUrl", ''), i."publishedAt", i."fetchedAt", i.status::text, i.similarity,
		i."categoryId", i."localitySlug", i."postId", i."duplicateOfId", i."reviewedBy"
	FROM "AggregatedItem" i
	JOIN "NewsSource" s ON s.id = i."sourceId"`

func (r *Aggregator) Items(ctx context.Context, status string, limit int) ([]model.AggregatedItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	query := itemSelect
	args := make([]any, 0, 2)
	if strings.TrimSpace(status) != "" {
		args = append(args, status)
		query += ` WHERE i.status = $1::"AggregatedStatus"`
	}
	args = append(args, limit)
	query += ` ORDER BY i."publishedAt" DESC LIMIT $` + itoa(len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.AggregatedItem, 0, limit)
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanItem(row pgx.Row) (model.AggregatedItem, error) {
	var item model.AggregatedItem
	var status string
	err := row.Scan(&item.ID, &item.SourceID, &item.SourceName, &item.ExternalID, &item.URL, &item.Title,
		&item.Summary, &item.Content, &item.ImageURL, &item.PublishedAt, &item.FetchedAt, &status,
		&item.Similarity, &item.CategoryID, &item.LocalitySlug, &item.PostID, &item.DuplicateOf, &item.ReviewedBy)
	if err != nil {
		return model.AggregatedItem{}, err
	}
	item.Status = model.AggregatedStatus(status)
	return item, nil
}

func (r *Aggregator) Item(ctx context.Context, id string) (model.AggregatedItem, error) {
	rows, err := r.pool.Query(ctx, itemSelect+` WHERE i.id = $1`, id)
	if err != nil {
		return model.AggregatedItem{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.AggregatedItem{}, ErrNotFound
	}
	return scanItem(rows)
}

func (r *Aggregator) Review(ctx context.Context, id, status, reviewerID string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "AggregatedItem" SET status = $2::"AggregatedStatus", "reviewedBy" = $3, "reviewedAt" = now()
		WHERE id = $1`, id, status, reviewerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Aggregator) MarkPublished(ctx context.Context, id, postID, reviewerID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE "AggregatedItem" SET status = 'APPROVED', "postId" = $2, "reviewedBy" = $3, "reviewedAt" = now()
		WHERE id = $1`, id, postID, reviewerID)
	return err
}

func (r *Aggregator) StartRun(ctx context.Context) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "AggregatorRun" (id) VALUES (gen_random_uuid()::text) RETURNING id`).Scan(&id)
	return id, err
}

func (r *Aggregator) FinishRun(ctx context.Context, run model.AggregatorRun) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE "AggregatorRun"
		SET "finishedAt" = now(), sources = $2, fetched = $3, stored = $4, duplicates = $5,
			"autoPublished" = $6, errors = $7, note = $8
		WHERE id = $1`,
		run.ID, run.Sources, run.Fetched, run.Stored, run.Duplicates, run.AutoPublished, run.Errors, run.Note)
	return err
}

func (r *Aggregator) Runs(ctx context.Context, limit int) ([]model.AggregatorRun, error) {
	if limit <= 0 || limit > 50 {
		limit = 12
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, "startedAt", "finishedAt", sources, fetched, stored, duplicates, "autoPublished", errors, note
		FROM "AggregatorRun" ORDER BY "startedAt" DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	runs := make([]model.AggregatorRun, 0, limit)
	for rows.Next() {
		var run model.AggregatorRun
		if err := rows.Scan(&run.ID, &run.StartedAt, &run.FinishedAt, &run.Sources, &run.Fetched,
			&run.Stored, &run.Duplicates, &run.AutoPublished, &run.Errors, &run.Note); err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}

func (r *Aggregator) Report(ctx context.Context) (model.AggregatorReport, error) {
	var report model.AggregatorReport
	err := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM "AggregatedItem" WHERE status = 'PENDING'),
			(SELECT count(*) FROM "NewsSource"),
			(SELECT count(*) FROM "NewsSource" WHERE "isActive" = true),
			(SELECT count(*) FROM "AggregatedItem" WHERE status = 'APPROVED' AND "fetchedAt" > now() - interval '7 days')`).
		Scan(&report.Pending, &report.Sources, &report.ActiveSources, &report.Published7d)
	if err != nil {
		return model.AggregatorReport{}, err
	}

	report.Runs, err = r.Runs(ctx, 12)
	return report, err
}

// DueSources lists the sources a cycle should visit: all active ones, oldest
// first, so a slow source cannot starve the rest.
func (r *Aggregator) DueSources(ctx context.Context, limit int) ([]model.NewsSource, error) {
	if limit <= 0 || limit > 100 {
		limit = 40
	}

	rows, err := r.pool.Query(ctx, sourceSelect+`
		WHERE "isActive" = true AND kind <> 'OWN' AND trust <> 'OWN'
		ORDER BY "lastFetchedAt" ASC NULLS FIRST
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sources := make([]model.NewsSource, 0, limit)
	for rows.Next() {
		source, err := scanSource(rows)
		if err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	return sources, rows.Err()
}

// DropDesk removes the newsroom's own record of a post, so a deleted article
// stops blocking a fresh one with a similar title.
func (r *Aggregator) DropDesk(ctx context.Context, postID string) error {
	_, err := r.pool.Exec(ctx, `
		DELETE FROM "AggregatedItem" i
		USING "NewsSource" s
		WHERE i."sourceId" = s.id AND s.slug = $1 AND i."externalId" = $2`, deskSourceSlug, postID)
	return err
}

// PostTitles lists the titles published in the last days, for comparing what a
// redaktor types in the panel against the site's own archive.
func (r *Aggregator) PostTitles(ctx context.Context, days int) ([]string, error) {
	if days <= 0 {
		days = 3
	}

	rows, err := r.pool.Query(ctx, `
		SELECT title FROM "Post" WHERE "createdAt" > now() - make_interval(days => $1)`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	titles := make([]string, 0, 128)
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		titles = append(titles, title)
	}
	return titles, rows.Err()
}

// DeskSource returns the newsroom's own source, creating it the first time so a
// hand-written post has a place to live in the queue.
func (r *Aggregator) DeskSource(ctx context.Context) (model.NewsSource, error) {
	rows, err := r.pool.Query(ctx, sourceSelect+` WHERE slug = $1`, deskSourceSlug)
	if err != nil {
		return model.NewsSource{}, err
	}
	if rows.Next() {
		source, err := scanSource(rows)
		rows.Close()
		return source, err
	}
	rows.Close()

	var id string
	err = r.pool.QueryRow(ctx, `
		INSERT INTO "NewsSource" (id, slug, name, kind, trust, url, "isActive", "allowFullText", "maxPerCycle", "updatedAt")
		VALUES (gen_random_uuid()::text, $1, 'Materiały redakcji', 'OWN', 'OWN', 'panel', true, true, 0, now())
		ON CONFLICT (slug) DO UPDATE SET "updatedAt" = now()
		RETURNING id`, deskSourceSlug).Scan(&id)
	if err != nil {
		return model.NewsSource{}, err
	}
	return r.SourceByID(ctx, id)
}

func aggregatorDeref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
