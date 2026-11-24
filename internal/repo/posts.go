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

type Posts struct {
	pool *pgxpool.Pool
}

func NewPosts(pool *pgxpool.Pool) *Posts {
	return &Posts{pool: pool}
}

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

func (r *Posts) Create(ctx context.Context, input CreatePostInput) (string, error) {
	slug, err := r.uniqueSlug(ctx, input.Title)
	if err != nil {
		return "", err
	}

	var postID string
	err = withTx(ctx, r.pool, func(tx pgx.Tx) error {
		var categoryID string
		if err := tx.QueryRow(ctx, `
			SELECT id FROM "Category" WHERE id = $1 OR slug = $1 LIMIT 1`, input.CategoryID).Scan(&categoryID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO "Post" (id, slug, title, summary, content, "categoryId", severity, location, lat, lng,
				"imageUrl", "isBreaking", "isLive", "authorId", "submissionId", "updatedAt")
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5, $6::"IncidentSeverity", $7, $8, $9, $10, $11, $12, $13, $14, now())
			RETURNING id`,
			slug, input.Title, input.Summary, input.Content, categoryID, input.Severity,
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

func (r *Posts) TagLocalities(ctx context.Context, postID string, localities []model.Locality, text string) error {
	matched := DetectLocalities(text, localities)
	if len(matched) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "PostLocality" ("postId", "localityId")
		SELECT $1, unnest($2::text[])
		ON CONFLICT DO NOTHING`, postID, matched)
	return err
}

func DetectLocalities(text string, localities []model.Locality) []string {
	haystack := Slugify(text)
	if haystack == "" {
		return nil
	}

	ordered := make([]model.Locality, len(localities))
	copy(ordered, localities)
	sortByWeight(ordered)

	matched := make([]string, 0, 4)
	seen := make(map[string]struct{}, 4)
	for _, locality := range ordered {
		needles := append([]string{locality.Slug, Slugify(locality.Label)}, slugifyAll(locality.Aliases)...)
		if containsAnyNeedle(haystack, needles) {
			if _, ok := seen[locality.ID]; !ok {
				seen[locality.ID] = struct{}{}
				matched = append(matched, locality.ID)
			}
		}
	}
	return matched
}

func sortByWeight(localities []model.Locality) {
	for i := 1; i < len(localities); i++ {
		for j := i; j > 0 && localityWeight(localities[j]) > localityWeight(localities[j-1]); j-- {
			localities[j], localities[j-1] = localities[j-1], localities[j]
		}
	}
}

func containsAnyNeedle(haystack string, needles []string) bool {
	for _, needle := range needles {
		if len(needle) >= 3 && strings.Contains(haystack, needle) {
			return true
		}
	}
	return false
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
		result = append(result, Slugify(value))
	}
	return result
}

const (
	maxSlugLength   = 120
	maxSlugAttempts = 500
)

func (r *Posts) uniqueSlug(ctx context.Context, title string) (string, error) {
	base := Slugify(title)
	if base == "" {
		base = "wpis"
	}
	candidate := base
	for index := 2; index <= maxSlugAttempts; index++ {
		var exists bool
		if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM "Post" WHERE slug = $1)`, candidate).Scan(&exists); err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
		candidate = base + "-" + strconv.Itoa(index)
	}
	return "", errors.New("repo: nie udało się wygenerować unikalnego slug")
}

var slugReplacer = strings.NewReplacer(
	"ą", "a", "ć", "c", "ę", "e", "ł", "l", "ń", "n", "ó", "o", "ś", "s", "ź", "z", "ż", "z",
)

func Slugify(text string) string {
	normalized := slugReplacer.Replace(strings.ToLower(text))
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
	if len(result) > maxSlugLength {
		result = result[:maxSlugLength]
	}
	return result
}
