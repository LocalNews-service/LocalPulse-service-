package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/directory"
	"github.com/localpulse/service/internal/model"
)

var ErrBusinessNotFound = errors.New("katalog firm: nie znaleziono firmy")

const (
	businessPageLimit = 24
	businessPageMax   = 60
	reviewLimit       = 50
)

type Directory struct {
	pool *pgxpool.Pool
}

func NewDirectory(pool *pgxpool.Pool) *Directory {
	return &Directory{pool: pool}
}

type BusinessFilters struct {
	Search   string
	Category string
	City     string
	Limit    int
	Offset   int
}

// Published lists the businesses a visitor may see, with their rating and the
// open/closed state computed at one moment.
func (r *Directory) Published(ctx context.Context, filters BusinessFilters) ([]model.DirectoryBusiness, int, error) {
	if filters.Limit <= 0 || filters.Limit > businessPageMax {
		filters.Limit = businessPageLimit
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	conditions := []string{`b.status IN ('APPROVED', 'PUBLISHED')`}
	args := make([]any, 0, 8)
	add := func(format string, values ...any) {
		placeholders := make([]any, 0, len(values))
		for _, value := range values {
			args = append(args, value)
			placeholders = append(placeholders, len(args))
		}
		conditions = append(conditions, fmt.Sprintf(format, placeholders...))
	}

	if filters.Category != "" {
		add(`b.category = $%d`, filters.Category)
	}
	if filters.City != "" {
		add(`(b.address ILIKE '%' || $%d || '%' OR $%d = ANY(string_to_array(b.address, ' ')))`,
			filters.City, filters.City)
	}
	if filters.Search != "" {
		add(`(b.name ILIKE '%' || $%d || '%' OR b.description ILIKE '%' || $%d || '%')`,
			filters.Search, filters.Search)
	}

	where := " WHERE " + strings.Join(conditions, " AND ")
	args = append(args, filters.Limit, filters.Offset)

	rows, err := r.pool.Query(ctx, `
		SELECT b.id, COALESCE(b.slug, b.id), b.name, b.description, b.category, b.address,
			b.phone, b.email, b.website, b.lat, b.lng, b."openingHours", b."isPromoted",
			COALESCE(r.average, 0), COALESCE(r.count, 0)
		FROM "BusinessListing" b
		LEFT JOIN (
			SELECT "businessId", avg(rating)::float8 AS average, count(*) AS count
			FROM "BusinessReview" GROUP BY "businessId"
		) r ON r."businessId" = b.id`+where+`
		ORDER BY b."isPromoted" DESC, b.name ASC
		LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	now := time.Now()
	items := make([]model.DirectoryBusiness, 0, filters.Limit)
	for rows.Next() {
		item, err := scanBusiness(rows, now)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM "BusinessListing" b`+where,
		args[:len(args)-2]...).Scan(&total); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// BySlug is the business page: the card, its opening table and the reviews.
func (r *Directory) BySlug(ctx context.Context, slug, viewerID string) (model.DirectoryBusinessDetail, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT b.id, COALESCE(b.slug, b.id), b.name, b.description, b.category, b.address,
			b.phone, b.email, b.website, b.lat, b.lng, b."openingHours", b."isPromoted",
			COALESCE(r.average, 0), COALESCE(r.count, 0),
			COALESCE((SELECT rating FROM "BusinessReview" WHERE "businessId" = b.id AND "userId" = $2), 0)
		FROM "BusinessListing" b
		LEFT JOIN (
			SELECT "businessId", avg(rating)::float8 AS average, count(*) AS count
			FROM "BusinessReview" GROUP BY "businessId"
		) r ON r."businessId" = b.id
		WHERE (b.slug = $1 OR b.id = $1) AND b.status IN ('APPROVED', 'PUBLISHED')`, slug, viewerID)

	item, mine, err := scanBusinessDetail(row, time.Now())
	if errors.Is(err, pgx.ErrNoRows) {
		return model.DirectoryBusinessDetail{}, ErrBusinessNotFound
	}
	if err != nil {
		return model.DirectoryBusinessDetail{}, err
	}
	item.Rating.Mine = mine

	reviews, err := r.reviews(ctx, item.ID)
	if err != nil {
		return model.DirectoryBusinessDetail{}, err
	}
	item.Reviews = reviews
	return item, nil
}

func (r *Directory) reviews(ctx context.Context, businessID string) ([]model.BusinessReview, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT r.id, r.rating, r.content, r."createdAt", u.id, u.name, u.role
		FROM "BusinessReview" r JOIN "User" u ON u.id = r."userId"
		WHERE r."businessId" = $1
		ORDER BY r."createdAt" DESC LIMIT $2`, businessID, reviewLimit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]model.BusinessReview, 0, reviewLimit)
	for rows.Next() {
		var review model.BusinessReview
		var user model.MarketplaceUser
		var createdAt time.Time
		if err := rows.Scan(&review.ID, &review.Rating, &review.Content, &createdAt,
			&user.ID, &user.Name, &user.Role); err != nil {
			return nil, err
		}
		review.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		review.User = &user
		reviews = append(reviews, review)
	}
	return reviews, rows.Err()
}

// UpsertReview stores one rating per reader per business; a second visit
// overwrites the first, which is what "edytuj ocenę" means.
func (r *Directory) UpsertReview(ctx context.Context, businessID, userID string, rating int, content string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO "BusinessReview" ("id", "businessId", "userId", rating, content, "updatedAt")
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT ("businessId", "userId")
		DO UPDATE SET rating = EXCLUDED.rating, content = EXCLUDED.content, "updatedAt" = CURRENT_TIMESTAMP`,
		businessID, userID, rating, content)
	return err
}

func (r *Directory) BusinessExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM "BusinessListing"
		WHERE (id = $1 OR slug = $1) AND status IN ('APPROVED', 'PUBLISHED'))`, id).Scan(&exists)
	return exists, err
}

// Categories counts the published businesses per category, so the chips show
// how many places each filter would bring.
func (r *Directory) Categories(ctx context.Context) ([]model.DirectoryCategory, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT category, count(*) FROM "BusinessListing"
		WHERE status IN ('APPROVED', 'PUBLISHED')
		GROUP BY category ORDER BY count(*) DESC, category ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.DirectoryCategory, 0, 16)
	for rows.Next() {
		var item model.DirectoryCategory
		if err := rows.Scan(&item.Value, &item.Count); err != nil {
			return nil, err
		}
		item.Label = item.Value
		items = append(items, item)
	}
	return items, rows.Err()
}

// Map returns one point per city with the coordinates the businesses share,
// which is what the clustered map draws first.
func (r *Directory) Map(ctx context.Context) (model.DirectoryMap, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(NULLIF(split_part(b.address, ',', 2), ''), b.address) AS city,
			count(*) AS count, avg(b.lat)::float8, avg(b.lng)::float8
		FROM "BusinessListing" b
		WHERE b.status IN ('APPROVED', 'PUBLISHED') AND b.lat IS NOT NULL AND b.lng IS NOT NULL
		GROUP BY 1 ORDER BY count(*) DESC LIMIT 200`)
	if err != nil {
		return model.DirectoryMap{}, err
	}
	defer rows.Close()

	result := model.DirectoryMap{Cities: make([]model.DirectoryCity, 0, 32)}
	for rows.Next() {
		var city model.DirectoryCity
		if err := rows.Scan(&city.City, &city.Count, &city.Lat, &city.Lng); err != nil {
			return model.DirectoryMap{}, err
		}
		result.Cities = append(result.Cities, city)
		result.Total += city.Count
	}
	return result, rows.Err()
}

func scanBusiness(rows pgx.Rows, now time.Time) (model.DirectoryBusiness, error) {
	var item model.DirectoryBusiness
	var hours []byte
	var lat, lng *float64
	if err := rows.Scan(&item.ID, &item.Slug, &item.Name, &item.Description, &item.Category,
		&item.Address, &item.Phone, &item.Email, &item.Website, &lat, &lng, &hours,
		&item.IsPromoted, &item.Rating.Average, &item.Rating.Count); err != nil {
		return model.DirectoryBusiness{}, err
	}
	item.Lat, item.Lng = lat, lng
	item.City = cityOf(item.Address)
	item.OpeningHours = decodeHours(hours)
	item.IsOpenNow = item.OpeningHours.IsOpen(now)
	return item, nil
}

func scanBusinessDetail(row pgx.Row, now time.Time) (model.DirectoryBusinessDetail, int, error) {
	var item model.DirectoryBusiness
	var hours []byte
	var lat, lng *float64
	var mine int
	err := row.Scan(&item.ID, &item.Slug, &item.Name, &item.Description, &item.Category,
		&item.Address, &item.Phone, &item.Email, &item.Website, &lat, &lng, &hours,
		&item.IsPromoted, &item.Rating.Average, &item.Rating.Count, &mine)
	if err != nil {
		return model.DirectoryBusinessDetail{}, 0, err
	}
	item.Lat, item.Lng = lat, lng
	item.City = cityOf(item.Address)
	item.OpeningHours = decodeHours(hours)
	item.IsOpenNow = item.OpeningHours.IsOpen(now)
	return model.DirectoryBusinessDetail{DirectoryBusiness: item}, mine, nil
}

func decodeHours(raw []byte) *directory.Week {
	if len(raw) == 0 {
		return nil
	}
	var week directory.Week
	if err := json.Unmarshal(raw, &week); err != nil {
		return nil
	}
	return &week
}

// cityOf reads the city from "ul. Kwiatowa 1, 20-001 Kraków": the last comma
// part, without the postal code.
func cityOf(address string) string {
	parts := strings.Split(address, ",")
	city := strings.TrimSpace(parts[len(parts)-1])
	fields := strings.Fields(city)
	if len(fields) > 1 && strings.Contains(fields[0], "-") {
		city = strings.Join(fields[1:], " ")
	}
	return city
}
