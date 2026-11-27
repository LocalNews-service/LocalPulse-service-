package repo

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	feedDefaultLimit = 50
	sitemapDefaultLimit = 2000
)

type FeedPost struct {
	Slug         string
	Title        string
	Summary      string
	Category     string
	Author       string
	ImageURL     string
	PublishedAt  string
	CategorySlug string
}

type FeedOffer struct {
	ID        string
	Title     string
	Summary   string
	Category  string
	CreatedAt string
}

type SitemapEntry struct {
	Path       string
	LastMod    string
	ChangeFreq string
	Priority   string
}

type Feed struct {
	pool *pgxpool.Pool
}

func NewFeed(pool *pgxpool.Pool) *Feed {
	return &Feed{pool: pool}
}

// Posts returns the newest published articles, newest first.
func (r *Feed) Posts(ctx context.Context, limit int) ([]FeedPost, error) {
	if limit <= 0 || limit > feedDefaultLimit {
		limit = feedDefaultLimit
	}

	rows, err := r.pool.Query(ctx, `
		SELECT p.slug, p.title, p.summary, c.label, COALESCE(u.name, 'Redakcja'),
			COALESCE(p."imageUrl", ''), p."publishedAt"
		FROM "Post" p
		JOIN "Category" c ON c.id = p."categoryId"
		LEFT JOIN "User" u ON u.id = p."authorId"
		ORDER BY p."publishedAt" DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	posts := make([]FeedPost, 0, limit)
	for rows.Next() {
		var post FeedPost
		var published time.Time
		if err := rows.Scan(&post.Slug, &post.Title, &post.Summary, &post.Category,
			&post.Author, &post.ImageURL, &published); err != nil {
			return nil, err
		}
		post.PublishedAt = published.UTC().Format(time.RFC1123Z)
		posts = append(posts, post)
	}
	return posts, rows.Err()
}

// Offers returns the newest active offers with a one-line description.
func (r *Feed) Offers(ctx context.Context, limit int) ([]FeedOffer, error) {
	if limit <= 0 || limit > feedDefaultLimit {
		limit = feedDefaultLimit
	}

	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.title, left(a.description, 240), c.name, a."createdAt"
		FROM "MarketplaceAd" a JOIN "MarketplaceCategory" c ON c.id = a."categoryId"
		WHERE a.status = 'ACTIVE'
		ORDER BY a."createdAt" DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	offers := make([]FeedOffer, 0, limit)
	for rows.Next() {
		var offer FeedOffer
		var createdAt time.Time
		if err := rows.Scan(&offer.ID, &offer.Title, &offer.Summary, &offer.Category, &createdAt); err != nil {
			return nil, err
		}
		offer.CreatedAt = createdAt.UTC().Format(time.RFC1123Z)
		offers = append(offers, offer)
	}
	return offers, rows.Err()
}

// SitemapEntries lists every public detail page with its modification time:
// articles, offers, businesses, authors and topics.
func (r *Feed) SitemapEntries(ctx context.Context, limit int) ([]SitemapEntry, error) {
	if limit <= 0 || limit > sitemapDefaultLimit {
		limit = sitemapDefaultLimit
	}

	entries := make([]SitemapEntry, 0, limit)
	queries := []struct {
		sql        string
		changeFreq string
		priority   string
	}{
		{`SELECT '/artykuly/' || slug, "updatedAt" FROM "Post"
			ORDER BY "publishedAt" DESC LIMIT $1`, "daily", "0.9"},
		{`SELECT '/ads/' || id, "updatedAt" FROM "MarketplaceAd"
			WHERE status = 'ACTIVE' ORDER BY "createdAt" DESC LIMIT $1`, "daily", "0.7"},
		{`SELECT '/firma/' || COALESCE(slug, id), "updatedAt" FROM "BusinessListing"
			WHERE status IN ('APPROVED', 'PUBLISHED') ORDER BY "updatedAt" DESC LIMIT $1`, "weekly", "0.6"},
		{`SELECT '/autor/' || slug, "updatedAt" FROM "Author" LIMIT $1`, "weekly", "0.5"},
		{`SELECT '/temat/' || slug, "createdAt" FROM "Tag" LIMIT $1`, "weekly", "0.5"},
	}

	remaining := limit
	for _, item := range queries {
		if remaining <= 0 {
			break
		}
		rows, err := r.pool.Query(ctx, item.sql, remaining)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var entry SitemapEntry
			var modified time.Time
			if err := rows.Scan(&entry.Path, &modified); err != nil {
				rows.Close()
				return nil, err
			}
			entry.LastMod = modified.UTC().Format("2006-01-02")
			entry.ChangeFreq = item.changeFreq
			entry.Priority = item.priority
			entries = append(entries, entry)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		remaining = limit - len(entries)
	}
	return entries, nil
}
