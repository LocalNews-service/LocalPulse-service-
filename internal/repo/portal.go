package repo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

type Portal struct {
	pool *pgxpool.Pool
}

func NewPortal(pool *pgxpool.Pool) *Portal {
	return &Portal{pool: pool}
}

const portalSelect = `
	SELECT id, position::text, type::text, title, label, href, "iconKey", payload, "sortOrder", "isActive"
	FROM "PortalBlock"`

func (r *Portal) Blocks(ctx context.Context, activeOnly bool) ([]model.PortalBlock, error) {
	query := portalSelect
	if activeOnly {
		query += ` WHERE "isActive" = true`
	}
	query += ` ORDER BY position ASC, "sortOrder" ASC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	blocks := make([]model.PortalBlock, 0, 16)
	for rows.Next() {
		block, err := scanBlock(rows)
		if err != nil {
			return nil, err
		}
		blocks = append(blocks, block)
	}
	return blocks, rows.Err()
}

func (r *Portal) Block(ctx context.Context, id string) (model.PortalBlock, error) {
	rows, err := r.pool.Query(ctx, portalSelect+` WHERE id = $1`, id)
	if err != nil {
		return model.PortalBlock{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.PortalBlock{}, ErrNotFound
	}
	return scanBlock(rows)
}

func (r *Portal) CreateBlock(ctx context.Context, block model.PortalBlock) (model.PortalBlock, error) {
	payload, err := marshalPayload(block.Payload)
	if err != nil {
		return model.PortalBlock{}, err
	}

	var createdID string
	err = r.pool.QueryRow(ctx, `
		INSERT INTO "PortalBlock" (id, position, type, title, label, href, "iconKey", payload, "sortOrder", "isActive", "updatedAt")
		VALUES (gen_random_uuid(), $1::"PortalBlockPosition", $2::"PortalBlockType", $3, $4, $5, $6, $7, $8, $9, now())
		RETURNING id`,
		strings.ToUpper(block.Position), strings.ToUpper(block.Type), block.Title, block.Label,
		block.Href, block.IconKey, payload, block.SortOrder, block.IsActive).Scan(&createdID)
	if err != nil {
		return model.PortalBlock{}, err
	}
	return r.Block(ctx, createdID)
}

func (r *Portal) UpdateBlock(ctx context.Context, id string, block model.PortalBlock) (model.PortalBlock, error) {
	payload, err := marshalPayload(block.Payload)
	if err != nil {
		return model.PortalBlock{}, err
	}

	tag, err := r.pool.Exec(ctx, `
		UPDATE "PortalBlock" SET
			position = $2::"PortalBlockPosition",
			type = $3::"PortalBlockType",
			title = $4, label = $5, href = $6, "iconKey" = $7, payload = $8,
			"sortOrder" = $9, "isActive" = $10, "updatedAt" = now()
		WHERE id = $1`,
		id, strings.ToUpper(block.Position), strings.ToUpper(block.Type), block.Title, block.Label,
		block.Href, block.IconKey, payload, block.SortOrder, block.IsActive)
	if err != nil {
		return model.PortalBlock{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.PortalBlock{}, ErrNotFound
	}
	return r.Block(ctx, id)
}

func (r *Portal) DeleteBlock(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM "PortalBlock" WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Portal) NotificationConfig(ctx context.Context) (model.NotificationPromptConfig, error) {
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO "NotificationPromptConfig" (id, "updatedAt") VALUES ('default', now())
		ON CONFLICT (id) DO NOTHING`); err != nil {
		return model.NotificationPromptConfig{}, err
	}

	var config model.NotificationPromptConfig
	err := r.pool.QueryRow(ctx, `
		SELECT title, subtitle, "instructionImageUrl", "fabEnabled"
		FROM "NotificationPromptConfig" WHERE id = 'default'`).
		Scan(&config.Title, &config.Subtitle, &config.InstructionImageURL, &config.FabEnabled)
	if err != nil {
		return model.NotificationPromptConfig{}, err
	}
	return config, nil
}

func (r *Portal) UpdateNotificationConfig(ctx context.Context, config model.NotificationPromptConfig) (model.NotificationPromptConfig, error) {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "NotificationPromptConfig" (id, title, subtitle, "instructionImageUrl", "fabEnabled", "updatedAt")
		VALUES ('default', $1, $2, $3, $4, now())
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			subtitle = EXCLUDED.subtitle,
			"instructionImageUrl" = EXCLUDED."instructionImageUrl",
			"fabEnabled" = EXCLUDED."fabEnabled",
			"updatedAt" = now()`,
		config.Title, config.Subtitle, config.InstructionImageURL, config.FabEnabled)
	if err != nil {
		return model.NotificationPromptConfig{}, err
	}
	return r.NotificationConfig(ctx)
}

const sitePageSelect = `SELECT slug, title, description, sections, "isPublished", "updatedAt" FROM "SitePage"`

func (r *Portal) SitePage(ctx context.Context, slug string, publishedOnly bool) (model.SitePage, error) {
	query := sitePageSelect + ` WHERE slug = $1`
	if publishedOnly {
		query += ` AND "isPublished" = true`
	}

	rows, err := r.pool.Query(ctx, query, slug)
	if err != nil {
		return model.SitePage{}, err
	}
	defer rows.Close()
	if !rows.Next() {
		return model.SitePage{}, ErrNotFound
	}
	return scanSitePage(rows)
}

func (r *Portal) SitePages(ctx context.Context) ([]model.SitePage, error) {
	rows, err := r.pool.Query(ctx, sitePageSelect+` ORDER BY slug ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pages := make([]model.SitePage, 0, 16)
	for rows.Next() {
		page, err := scanSitePage(rows)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

func (r *Portal) UpsertSitePage(ctx context.Context, page model.SitePage) (model.SitePage, error) {
	sections, err := json.Marshal(page.Sections)
	if err != nil {
		return model.SitePage{}, err
	}

	_, err = r.pool.Exec(ctx, `
		INSERT INTO "SitePage" (slug, title, description, sections, "isPublished", "updatedAt")
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (slug) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			sections = EXCLUDED.sections,
			"isPublished" = EXCLUDED."isPublished",
			"updatedAt" = now()`,
		page.Slug, page.Title, page.Description, sections, page.IsPublished)
	if err != nil {
		return model.SitePage{}, err
	}
	return r.SitePage(ctx, page.Slug, false)
}

func marshalPayload(payload map[string]any) ([]byte, error) {
	if payload == nil {
		return nil, nil
	}
	return json.Marshal(payload)
}

func scanBlock(row rowScanner) (model.PortalBlock, error) {
	var block model.PortalBlock
	var payload []byte
	if err := row.Scan(&block.ID, &block.Position, &block.Type, &block.Title, &block.Label,
		&block.Href, &block.IconKey, &payload, &block.SortOrder, &block.IsActive); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.PortalBlock{}, ErrNotFound
		}
		return model.PortalBlock{}, err
	}
	block.Position = strings.ToLower(block.Position)
	block.Type = strings.ToLower(block.Type)
	if len(payload) > 0 {
		_ = json.Unmarshal(payload, &block.Payload)
	}
	return block, nil
}

func scanSitePage(row rowScanner) (model.SitePage, error) {
	var page model.SitePage
	var sections []byte
	if err := row.Scan(&page.Slug, &page.Title, &page.Description, &sections, &page.IsPublished, &page.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.SitePage{}, ErrNotFound
		}
		return model.SitePage{}, err
	}
	if len(sections) > 0 {
		_ = json.Unmarshal(sections, &page.Sections)
	}
	if page.Sections == nil {
		page.Sections = []model.SitePageSection{}
	}
	return page, nil
}
