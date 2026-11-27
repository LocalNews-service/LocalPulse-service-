package seed

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/repo"
)

type category struct {
	ID        string
	Slug      string
	Label     string
	SortOrder int
}

type locality struct {
	Slug      string
	Label     string
	Aliases   []string
	SortOrder int
}

type portalBlock struct {
	Position  string
	Type      string
	Title     string
	Label     string
	Href      string
	IconKey   string
	Payload   map[string]any
	SortOrder int
}

type sitePage struct {
	Slug        string
	Title       string
	Description string
	Sections    []map[string]any
}

var categories = []category{
	{ID: "accident", Slug: "wypadki", Label: "Wypadki", SortOrder: 1},
	{ID: "fire", Slug: "pozary", Label: "Pożary", SortOrder: 2},
	{ID: "police", Slug: "policja", Label: "Policja", SortOrder: 3},
	{ID: "emergency", Slug: "ratunkowe", Label: "Ratunkowe", SortOrder: 4},
	{ID: "weather", Slug: "pogoda", Label: "Pogoda", SortOrder: 5},
	{ID: "crime", Slug: "przestepstwa", Label: "Przestępstwa", SortOrder: 6},
}

var localities = []locality{
	{Slug: "bilgoraj", Label: "Biłgoraj", Aliases: []string{"Bilgoraj", "biłgoraj"}, SortOrder: 1},
	{Slug: "tereszpol", Label: "Tereszpol", Aliases: []string{"tereszpol"}, SortOrder: 2},
	{Slug: "jozefow", Label: "Józefów", Aliases: []string{"Jozefow", "józefów"}, SortOrder: 3},
	{Slug: "tarnogrod", Label: "Tarnogród", Aliases: []string{"Tarnogrod"}, SortOrder: 4},
	{Slug: "turobin", Label: "Turobin", Aliases: []string{}, SortOrder: 5},
	{Slug: "aleksandrow", Label: "Aleksandrów", Aliases: []string{"Aleksandrow"}, SortOrder: 6},
	{Slug: "biszcza", Label: "Biszcza", Aliases: []string{}, SortOrder: 7},
	{Slug: "lukowa", Label: "Łukowa", Aliases: []string{"Lukowa"}, SortOrder: 8},
	{Slug: "goraj", Label: "Goraj", Aliases: []string{}, SortOrder: 9},
	{Slug: "ksiezpol", Label: "Księżpol", Aliases: []string{"Ksiezpol"}, SortOrder: 10},
	{Slug: "obsza", Label: "Obsza", Aliases: []string{}, SortOrder: 11},
	{Slug: "potok-gorny", Label: "Potok Górny", Aliases: []string{"Potok Gorny"}, SortOrder: 12},
	{Slug: "frampol", Label: "Frampol", Aliases: []string{}, SortOrder: 13},
}

var portalBlocks = []portalBlock{
	{Position: "LEFT", Type: "NAV_LINK", Label: "Wiadomości", Href: "/", IconKey: "newspaper", SortOrder: 1},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Sport", Href: "/kategoria/sport", IconKey: "trophy", SortOrder: 2},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Kultura", Href: "/kategoria/kultura", IconKey: "palette", SortOrder: 3},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Ogłoszenia", Href: "/sekcje", IconKey: "megaphone", SortOrder: 4},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Katalog firm", Href: "/sekcje", IconKey: "building", SortOrder: 5},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Pogoda", Href: "/sekcje", IconKey: "cloud", SortOrder: 6},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Nekrologi", Href: "/sekcje", IconKey: "flower", SortOrder: 7},
	{Position: "LEFT", Type: "NAV_LINK", Label: "Foto/Wideo", Href: "/sekcje", IconKey: "camera", SortOrder: 8},
	{
		Position: "RIGHT", Type: "WIDGET_WEATHER", Title: "Pogoda", Label: "Biłgoraj",
		Payload: map[string]any{"temp": "12°C", "condition": "Pochmurno"}, SortOrder: 1,
	},
	{
		Position: "RIGHT", Type: "WIDGET_MOST_READ", Title: "Najczęściej czytane", Label: "Top artykuły",
		Payload: map[string]any{"items": []any{}}, SortOrder: 2,
	},
	{
		Position: "RIGHT", Type: "WIDGET_EVENTS", Title: "Kalendarz imprez", Label: "Nadchodzące wydarzenia",
		Payload: map[string]any{"items": []any{}}, SortOrder: 3,
	},
	{
		Position: "RIGHT", Type: "WIDGET_POLL", Title: "Sonda", Label: "Czy korzystasz z powiadomień?",
		Payload: map[string]any{
			"question": "Czy korzystasz z powiadomień push?",
			"options":  []any{"Tak", "Nie", "Jeszcze nie"},
		}, SortOrder: 4,
	},
	{
		Position: "RIGHT", Type: "MAGAZINE_COVER", Title: "Tygodniki lokalne", Label: "Tygodnik Siedlecki",
		Href: "#", Payload: map[string]any{"imageUrl": "/images/event1.jpg"}, SortOrder: 5,
	},
}

var sitePages = []sitePage{
	{
		Slug:        "o-nas",
		Title:       "O nas",
		Description: "Biłgorajska — lokalny serwis informacyjny o zdarzeniach, wiadomościach i życiu społeczności w regionie.",
		Sections: []map[string]any{{
			"paragraphs": []string{"Biłgorajska.pl to platforma łącząca mieszkańców powiatu biłgorajskiego z aktualnymi informacjami."},
		}},
	},
	{
		Slug:        "redakcja",
		Title:       "Redakcja",
		Description: "Zespół redakcyjny Biłgorajskiej.",
		Sections: []map[string]any{{
			"paragraphs": []string{"Materiały przechodzą weryfikację redakcyjną przed publikacją."},
		}},
	},
	{
		Slug:        "reklama",
		Title:       "Reklama",
		Description: "Promocja na Biłgorajskiej.",
		Sections: []map[string]any{{
			"paragraphs": []string{"Oferta reklamowa: reklama@112bilgoraj.pl"},
		}},
	},
	{
		Slug:        "kontakt",
		Title:       "Kontakt",
		Description: "Kontakt z redakcją.",
		Sections: []map[string]any{{
			"paragraphs": []string{"Tel. 533 188 100", "redakcja@112bilgoraj.pl", "23-400 Biłgoraj"},
		}},
	},
	{
		Slug:        "polityka-prywatnosci",
		Title:       "Polityka prywatności",
		Description: "RODO i pliki cookie.",
		Sections: []map[string]any{{
			"paragraphs": []string{"Zgodność z TCF IAB, ID platformy: 300."},
		}},
	},
	{
		Slug:        "regulamin",
		Title:       "Regulamin",
		Description: "Warunki korzystania z serwisu.",
		Sections: []map[string]any{{
			"paragraphs": []string{"Regulamin portalu Biłgorajska.pl."},
		}},
	},
}

func Run(ctx context.Context, pool *pgxpool.Pool) error {
	if err := seedCategories(ctx, pool); err != nil {
		return err
	}
	if err := seedLocalities(ctx, pool); err != nil {
		return err
	}
	if err := seedPortal(ctx, pool); err != nil {
		return err
	}
	if err := seedTopics(ctx, pool); err != nil {
		return err
	}
	return seedSitePages(ctx, pool)
}

// seedTopics gives every locality its topic page and every account its public
// author profile, so "Wiadomości Biłgoraj" and the byline under an article
// lead somewhere from the first start.
func seedTopics(ctx context.Context, pool *pgxpool.Pool) error {
	if err := repo.NewTags(pool).EnsureFromLocality(ctx); err != nil {
		return fmt.Errorf("tematy miejscowości: %w", err)
	}
	if err := repo.NewAuthor(pool).EnsureForAccounts(ctx); err != nil {
		return fmt.Errorf("profile autorów: %w", err)
	}
	return nil
}

func seedCategories(ctx context.Context, pool *pgxpool.Pool) error {
	for _, item := range categories {
		if _, err := pool.Exec(ctx, `
			INSERT INTO "Category" (id, slug, label, "sortOrder") VALUES (gen_random_uuid(), $1, $2, $3)
			ON CONFLICT (slug) DO UPDATE SET slug = EXCLUDED.slug, label = EXCLUDED.label, "sortOrder" = EXCLUDED."sortOrder"`,
			item.Slug, item.Label, item.SortOrder); err != nil {
			return fmt.Errorf("kategoria %s: %w", item.ID, err)
		}
	}
	return nil
}

func seedLocalities(ctx context.Context, pool *pgxpool.Pool) error {
	for _, item := range localities {
		if _, err := pool.Exec(ctx, `
			INSERT INTO "Locality" (id, slug, label, aliases, "sortOrder") VALUES (gen_random_uuid(), $1, $2, $3, $4)
			ON CONFLICT (slug) DO UPDATE SET label = EXCLUDED.label, aliases = EXCLUDED.aliases, "sortOrder" = EXCLUDED."sortOrder"`,
			item.Slug, item.Label, item.Aliases, item.SortOrder); err != nil {
			return fmt.Errorf("lokalizacja %s: %w", item.Slug, err)
		}
	}
	return nil
}

func seedPortal(ctx context.Context, pool *pgxpool.Pool) error {
	var count int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM "PortalBlock"`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	for _, block := range portalBlocks {
		payload, err := json.Marshal(block.Payload)
		if err != nil {
			return err
		}
		if block.Payload == nil {
			payload = []byte("{}")
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO "PortalBlock" (id, position, type, title, label, href, "iconKey", payload, "sortOrder", "isActive", "updatedAt")
			VALUES (gen_random_uuid(), $1::"PortalBlockPosition", $2::"PortalBlockType", $3, $4, $5, $6, $7, $8, true, now())`,
			block.Position, block.Type, block.Title, block.Label, block.Href, block.IconKey, payload, block.SortOrder); err != nil {
			return fmt.Errorf("sekcja portalu %s: %w", block.Label, err)
		}
	}

	_, err := pool.Exec(ctx, `
		INSERT INTO "NotificationPromptConfig" (id, "updatedAt") VALUES ('default', now())
		ON CONFLICT (id) DO NOTHING`)
	return err
}

func seedSitePages(ctx context.Context, pool *pgxpool.Pool) error {
	for _, page := range sitePages {
		sections, err := json.Marshal(page.Sections)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO "SitePage" (slug, title, description, sections, "isPublished", "updatedAt")
			VALUES ($1, $2, $3, $4, true, now())
			ON CONFLICT (slug) DO UPDATE SET
				title = EXCLUDED.title, description = EXCLUDED.description, sections = EXCLUDED.sections`,
			page.Slug, page.Title, page.Description, sections); err != nil {
			return fmt.Errorf("strona %s: %w", page.Slug, err)
		}
	}
	return nil
}
