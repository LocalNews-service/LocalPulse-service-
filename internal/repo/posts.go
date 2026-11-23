package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

// Posts to repozytorium zapisu artykułów redakcji.
type Posts struct {
	pool *pgxpool.Pool
}

// NewPosts tworzy repozytorium artykułów.
func NewPosts(pool *pgxpool.Pool) *Posts {
	return &Posts{pool: pool}
}

// CreatePostInput to dane nowego artykułu.
type CreatePostInput struct {
	AuthorID     string
	SubmissionID *string
	Title        string
	Summary      string
	Content      string
	CategoryID   string
	Severity     string
	Location     string
	Lat          float64
	Lng          float64
	ImageURL     *string
	IsBreaking   bool
	IsLive       bool
	Timeline     []model.TimelineEntry
	LocalitySlug []string
}

// Create zapisuje artykuł wraz z osią czasu i miejscowościami.
func (r *Posts) Create(ctx context.Context, input CreatePostInput) (string, error) {
	slug, err := r.uniqueSlug(ctx, input.Title)
	if err != nil {
		return "", err
	}

	var postID string
	err = r.pool.WithTx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO "Post" (id, slug, title, summary, content, "categoryId", severity, location, lat, lng,
				"imageUrl", "isBreaking", "isLive", "authorId", "submissionId", "updatedAt")
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6::"IncidentSeverity", $7, $8, $9, $10, $11, $12, $13, $14, now())
			RETURNING id`,
			slug, input.Title, input.Summary, input.Content, input.CategoryID, input.Severity,
			input.Location, input.Lat, input.Lng, input.ImageURL, input.IsBreaking, input.IsLive,
			input.AuthorID, input.SubmissionID).Scan(&postID); err != nil {
			return err
		}

		for index, entry := range input.Timeline {
			if _, err := tx.Exec(ctx, `
				INSERT INTO "PostTimeline" (id, "postId", time, description, "sortOrder")
				VALUES (gen_random_uuid(), $1, $2, $3, $4)`, postID, entry.Time, entry.Description, index); err != nil {
				return err
			}
		}

		if len(input.LocalitySlug) > 0 {
			if _, err := tx.Exec(ctx, `
				INSERT INTO "PostLocality" ("postId", "localityId")
				SELECT $1, l.id FROM "Locality" l WHERE l.slug = ANY($2)
				ON CONFLICT DO NOTHING`, postID, input.LocalitySlug); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return "", err
	}
	return postID, nil
}

// TagLocalities dopisuje miejscowości wykryte w treści artykułu.
func (r *Posts) TagLocalities(ctx context.Context, postID string, localities []model.Locality, text string) error {
	matched := DetectLocalities(text, localities)
	if len(matched) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "PostLocality" ("postId", "localityId")
		SELECT $1, unnest($2::uuid[])
		ON CONFLICT DO NOTHING`, postID, matched)
	return err
}

// DetectLocalities zwraca identyfikatory miejscowości występujących w tekście.
func DetectLocalities(text string, localities []model.Locality) []string {
	haystack := slugify(text)
	if haystack == "" {
		return nil
	}

	sorted := make([]model.Locality, len(localities))
	copy(sorted, localities)
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if localityWeight(sorted[j]) > localityWeight(sorted[i]) {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	matched := make([]string, 0, 4)
	seen := make(map[string]struct{}, 4)
	for _, locality := range sorted {
		needles := append([]string{locality.Slug, slugify(locality.Label)}, slugifyAll(locality.Aliases)...)
		for _, needle := range needles {
			if len(needle) < 3 {
				continue
			}
			if strings.Contains(haystack, needle) {
				if _, ok := seen[locality.ID]; !ok {
					seen[locality.ID] = struct{}{}
					matched = append(matched, locality.ID)
				}
				break
			}
		}
	}
	return matched
}

func localityWeight(locality model.Locality) int {
	weight := len(locality.Slug)
	if len(locality.Label) > weight {
		weight = len(locality.Label)
	}
	for _, alias := range locality.Aliases {
		if len(alias) > weight {
			weight = len(alias)
		}
	}
	return weight
}

func slugifyAll(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, slugify(value))
	}
	return result
}

func (r *Posts) uniqueSlug(ctx context.Context, title string) (string, error) {
	base := slugify(title)
	if base == "" {
		base = "wpis"
	}
	candidate := base
	for index := 2; index <= 500; index++ {
		var exists bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM "Post" WHERE slug = $1)`, candidate).Scan(&exists); err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, index)
	}
	return "", fmt.Errorf("repo: nie udało się wygenerować unikalnego slug")
}

func slugify(text string) string {
	replacer := strings.NewReplacer(
		"ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z",
	)
	normalized := replacer.Replace(strings.ToLower(text))
	var builder strings.Builder
	previousDash := false
	for _, char := range normalized {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			builder.WriteRune(char)
			previousDash = false
		default:
			if !previousDash && builder.Len() > 0 {
				builder.WriteByte('-')
				previousDash = true
			}
		}
	}
	result := strings.Trim(builder.String(), "-")
	if len(result) > 120 {
		result = result[:120]
	}
	return result
}
