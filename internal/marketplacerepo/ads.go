package marketplacerepo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/localpulse/service/internal/model"
)

var ErrNotFound = errors.New("marketplace: rekord nie istnieje")

const (
	defaultCategoryName = "Społeczność"
	defaultLimit        = 60
	mapPointsLimit      = 500
	maxImages           = 10
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var DefaultCategories = [][2]string{
	{"Elektronika", "Smartphone"},
	{"Motoryzacja", "Car"},
	{"Dom i ogród", "Home"},
	{"Sport i hobby", "Bike"},
	{"Moda", "Shirt"},
	{"Dla dzieci", "Baby"},
	{"Nieruchomości", "Building"},
	{"Praca i usługi", "Briefcase"},
	{"Zaginione i znalezione", "Search"},
	{"Wymiana", "Repeat"},
	{"Społeczność", "Users"},
	{"Oddam za darmo", "Gift"},
}

func (r *Repo) EnsureCategories(ctx context.Context) error {
	for index, entry := range DefaultCategories {
		if _, err := r.pool.Exec(ctx, `
			INSERT INTO "MarketplaceCategory" (id, name, icon, "sortOrder", "updatedAt")
			VALUES (gen_random_uuid(), $1, $2, $3, now())
			ON CONFLICT (name) DO NOTHING`, entry[0], entry[1], index); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) Categories(ctx context.Context) ([]model.MarketplaceCategory, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id, c.name, c.icon,
			(SELECT count(*) FROM "MarketplaceAd" a WHERE a."categoryId" = c.id AND a.status = 'ACTIVE')
		FROM "MarketplaceCategory" c ORDER BY c."sortOrder" ASC, c.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.MarketplaceCategory, 0, 16)
	for rows.Next() {
		var category model.MarketplaceCategory
		if err := rows.Scan(&category.ID, &category.Name, &category.Icon, &category.AdsCount); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, rows.Err()
}

func (r *Repo) CreateCategory(ctx context.Context, name, icon string) (model.MarketplaceCategory, error) {
	var category model.MarketplaceCategory
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceCategory" (id, name, icon, "sortOrder", "updatedAt")
		VALUES (gen_random_uuid(), $1, $2, 999, now())
		RETURNING id, name, icon`, name, icon).Scan(&category.ID, &category.Name, &category.Icon)
	if err != nil {
		return model.MarketplaceCategory{}, err
	}
	return category, nil
}

func (r *Repo) ResolveCategory(ctx context.Context, categoryID, categoryName string) (string, error) {
	if categoryID != "" {
		var id string
		err := r.pool.QueryRow(ctx, `SELECT id FROM "MarketplaceCategory" WHERE id = $1`, categoryID).Scan(&id)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}

	name := strings.TrimSpace(categoryName)
	if name == "" {
		name = defaultCategoryName
	}

	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO "MarketplaceCategory" (id, name, icon, "sortOrder", "updatedAt")
		VALUES (gen_random_uuid(), $1, 'Tag', 999, now())
		ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, name).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

const adSelect = `
	SELECT a.id, a.title, a.description, a.price, a."isNegotiable", a.condition::text, a.city, a.lat, a.lng,
		a."categoryId", a.subcategory, a."userId", a.type::text, a.status::text, a."videoUrl",
		a."pickupPersonal", a."shippingAvailable", a.tags, a."isPromoted", a."promotedUntil", a."promotionPlan",
		a.views, a."createdAt", a."updatedAt",
		c.id, c.name, c.icon,
		u.id, u.name, u.email, u.role::text, u."createdAt",
		(SELECT count(*) FROM "MarketplaceFavorite" f WHERE f."adId" = a.id),
		(SELECT count(*) FROM "MarketplaceMessage" m WHERE m."adId" = a.id),
		(SELECT count(*) FROM "MarketplaceAdReaction" r WHERE r."adId" = a.id),
		(SELECT count(*) FROM "MarketplaceAdComment" cm WHERE cm."adId" = a.id),
		(SELECT count(*) FROM "MarketplaceReport" rp WHERE rp."adId" = a.id)
	FROM "MarketplaceAd" a
	JOIN "MarketplaceCategory" c ON c.id = a."categoryId"
	JOIN "User" u ON u.id = a."userId"`

type Filters struct {
	Status      string
	Type        string
	CategoryID  string
	City        string
	Condition   string
	MinPrice    *float64
	MaxPrice    *float64
	Search      string
	HasImage    bool
	SortBy      string
	Limit       int
	Offset      int
	UserLat     *float64
	UserLng     *float64
	Radius      *float64
	OwnerUserID string
}

func (r *Repo) List(ctx context.Context, filters Filters) ([]model.MarketplaceAd, int, error) {
	conditions := make([]string, 0, 10)
	args := make([]any, 0, 12)

	add := func(format string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(format, len(args)))
	}

	switch {
	case filters.OwnerUserID != "":
		add(`a."userId" = $%d`, filters.OwnerUserID)
	case filters.Status != "":
		add(`a.status = $%d::"MarketplaceAdStatus"`, filters.Status)
	default:
		conditions = append(conditions, `a.status IN ('ACTIVE', 'RESERVED', 'SOLD')`)
	}
	if filters.Type != "" {
		add(`a.type = $%d::"MarketplaceAdType"`, filters.Type)
	}
	if filters.CategoryID != "" {
		args = append(args, filters.CategoryID)
		idIndex := len(args)
		args = append(args, strings.ToLower(strings.TrimSpace(filters.CategoryID)))
		nameIndex := len(args)
		conditions = append(conditions, fmt.Sprintf(
			`(a."categoryId" = $%d OR c.name = $%d OR lower(c.name) = $%d)`,
			idIndex, idIndex, nameIndex))
	}
	if filters.City != "" {
		add(`a.city ILIKE '%%' || $%d || '%%'`, filters.City)
	}
	if filters.Condition != "" {
		add(`a.condition = $%d::"MarketplaceProductCondition"`, filters.Condition)
	}
	if filters.MinPrice != nil {
		add(`a.price >= $%d`, *filters.MinPrice)
	}
	if filters.MaxPrice != nil {
		add(`a.price <= $%d`, *filters.MaxPrice)
	}
	if filters.HasImage {
		conditions = append(conditions, `EXISTS (SELECT 1 FROM "MarketplaceAdImage" i WHERE i."adId" = a.id)`)
	}
	if filters.Search != "" {
		args = append(args, "%"+filters.Search+"%")
		index := len(args)
		args = append(args, "#"+strings.ToLower(filters.Search))
		tagIndex := len(args)
		conditions = append(conditions, fmt.Sprintf(
			`(a.title ILIKE $%d OR a.description ILIKE $%d OR a.city ILIKE $%d OR $%d = ANY(a.tags))`,
			index, index, index, tagIndex))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	order := ` ORDER BY a."isPromoted" DESC, a."createdAt" DESC`
	switch filters.SortBy {
	case "cheapest":
		order = ` ORDER BY a."isPromoted" DESC, a.price ASC`
	case "most_expensive":
		order = ` ORDER BY a."isPromoted" DESC, a.price DESC`
	case "views":
		order = ` ORDER BY a."isPromoted" DESC, a.views DESC`
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM "MarketplaceAd" a
		JOIN "MarketplaceCategory" c ON c.id = a."categoryId"`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filters.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	args = append(args, limit, filters.Offset)
	query := adSelect + where + order + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	ads, err := r.scanAds(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}

	applyDistance(ads, filters)
	return ads, total, nil
}

func applyDistance(ads []model.MarketplaceAd, filters Filters) {
	if filters.UserLat == nil || filters.UserLng == nil {
		return
	}
	for index := range ads {
		if ads[index].Lat == nil || ads[index].Lng == nil {
			continue
		}
		distance := model.DistanceTo(*filters.UserLat, *filters.UserLng, *ads[index].Lat, *ads[index].Lng)
		ads[index].DistanceKm = &distance
	}
}

func (r *Repo) ByID(ctx context.Context, id string) (model.MarketplaceAd, error) {
	ads, err := r.scanAds(ctx, adSelect+` WHERE a.id = $1`, id)
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	if len(ads) == 0 {
		return model.MarketplaceAd{}, ErrNotFound
	}
	return ads[0], nil
}

func (r *Repo) Similar(ctx context.Context, adID, categoryID string, limit int) ([]model.MarketplaceAd, error) {
	return r.scanAds(ctx, adSelect+`
		WHERE a.id <> $1 AND a."categoryId" = $2 AND a.status = 'ACTIVE'
		ORDER BY a."isPromoted" DESC, a."createdAt" DESC LIMIT $3`, adID, categoryID, limit)
}

func (r *Repo) IncrementViews(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE "MarketplaceAd" SET views = views + 1, "updatedAt" = now() WHERE id = $1`, id)
	return err
}

type CreateInput struct {
	UserID            string
	Title             string
	Description       string
	Price             float64
	IsNegotiable      bool
	Condition         string
	City              string
	Lat               *float64
	Lng               *float64
	CategoryID        string
	Subcategory       *string
	Type              string
	VideoURL          *string
	PickupPersonal    bool
	ShippingAvailable bool
	Tags              []string
	IsPromoted        bool
	PromotionPlan     *string
	PromotedUntil     *time.Time
	Images            []string
}

func (r *Repo) Create(ctx context.Context, input CreateInput) (model.MarketplaceAd, error) {
	var id string
	err := withTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO "MarketplaceAd" (id, title, description, price, "isNegotiable", condition, city, lat, lng,
				"categoryId", subcategory, "userId", type, "videoUrl", "pickupPersonal", "shippingAvailable",
				tags, "isPromoted", "promotionPlan", "promotedUntil", "updatedAt")
			VALUES (gen_random_uuid(), $1, $2, $3, $4, $5::"MarketplaceProductCondition", $6, $7, $8,
				$9, $10, $11, $12::"MarketplaceAdType", $13, $14, $15, $16, $17, $18, $19, now())
			RETURNING id`,
			input.Title, input.Description, input.Price, input.IsNegotiable, input.Condition, input.City,
			input.Lat, input.Lng, input.CategoryID, input.Subcategory, input.UserID, input.Type,
			input.VideoURL, input.PickupPersonal, input.ShippingAvailable, input.Tags,
			input.IsPromoted, input.PromotionPlan, input.PromotedUntil).Scan(&id); err != nil {
			return err
		}
		return replaceImages(ctx, tx, id, input.Images)
	})
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	return r.ByID(ctx, id)
}

type UpdateInput struct {
	Title             *string
	Description       *string
	Price             *float64
	IsNegotiable      *bool
	Condition         *string
	City              *string
	Lat               *float64
	Lng               *float64
	CategoryID        *string
	Subcategory       *string
	Type              *string
	Status            *string
	VideoURL          *string
	PickupPersonal    *bool
	ShippingAvailable *bool
	Tags              []string
	IsPromoted        *bool
	Images            []string
	ReplaceImages     bool
}

func (r *Repo) Update(ctx context.Context, id string, input UpdateInput) (model.MarketplaceAd, error) {
	sets := make([]string, 0, 16)
	args := make([]any, 0, 20)
	args = append(args, id)

	add := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	addEnum := func(column, enumType string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf(`%s = $%d::%q`, column, len(args), enumType))
	}

	if input.Title != nil {
		add("title", *input.Title)
	}
	if input.Description != nil {
		add("description", *input.Description)
	}
	if input.Price != nil {
		add("price", *input.Price)
	}
	if input.IsNegotiable != nil {
		add(`"isNegotiable"`, *input.IsNegotiable)
	}
	if input.Condition != nil {
		addEnum("condition", "MarketplaceProductCondition", *input.Condition)
	}
	if input.City != nil {
		add("city", *input.City)
	}
	if input.Lat != nil {
		add("lat", *input.Lat)
	}
	if input.Lng != nil {
		add("lng", *input.Lng)
	}
	if input.CategoryID != nil {
		add(`"categoryId"`, *input.CategoryID)
	}
	if input.Subcategory != nil {
		add("subcategory", *input.Subcategory)
	}
	if input.Type != nil {
		addEnum("type", "MarketplaceAdType", *input.Type)
	}
	if input.Status != nil {
		addEnum("status", "MarketplaceAdStatus", *input.Status)
	}
	if input.VideoURL != nil {
		add(`"videoUrl"`, *input.VideoURL)
	}
	if input.PickupPersonal != nil {
		add(`"pickupPersonal"`, *input.PickupPersonal)
	}
	if input.ShippingAvailable != nil {
		add(`"shippingAvailable"`, *input.ShippingAvailable)
	}
	if input.Tags != nil {
		add("tags", input.Tags)
	}
	if input.IsPromoted != nil {
		add(`"isPromoted"`, *input.IsPromoted)
	}
	sets = append(sets, `"updatedAt" = now()`)

	err := withTx(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE "MarketplaceAd" SET `+strings.Join(sets, ", ")+` WHERE id = $1`, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		if input.ReplaceImages {
			return replaceImages(ctx, tx, id, input.Images)
		}
		return nil
	})
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	return r.ByID(ctx, id)
}

func (r *Repo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM "MarketplaceAd" WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) SetStatus(ctx context.Context, id, status string) (model.MarketplaceAd, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "MarketplaceAd" SET status = $2::"MarketplaceAdStatus", "updatedAt" = now() WHERE id = $1`, id, status)
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.MarketplaceAd{}, ErrNotFound
	}
	return r.ByID(ctx, id)
}

func (r *Repo) Reserve(ctx context.Context, id string) (model.MarketplaceAd, error) {
	ad, err := r.ByID(ctx, id)
	if err != nil {
		return model.MarketplaceAd{}, err
	}

	next := "RESERVED"
	if ad.Status == "RESERVED" {
		next = "ACTIVE"
	}
	return r.SetStatus(ctx, id, next)
}

func (r *Repo) SetPromotion(ctx context.Context, id, plan string, until time.Time) (model.MarketplaceAd, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE "MarketplaceAd" SET "isPromoted" = true, "promotionPlan" = $2, "promotedUntil" = $3, "updatedAt" = now()
		WHERE id = $1`, id, plan, until)
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.MarketplaceAd{}, ErrNotFound
	}
	return r.ByID(ctx, id)
}

func withTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func replaceImages(ctx context.Context, tx pgx.Tx, adID string, images []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM "MarketplaceAdImage" WHERE "adId" = $1`, adID); err != nil {
		return err
	}
	for index, url := range images {
		if index >= maxImages {
			break
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO "MarketplaceAdImage" (id, "adId", url, "sortOrder")
			VALUES (gen_random_uuid(), $1, $2, $3)`, adID, url, index); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repo) scanAds(ctx context.Context, query string, args ...any) ([]model.MarketplaceAd, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ads := make([]model.MarketplaceAd, 0, 32)
	for rows.Next() {
		ad, err := r.scanAd(rows)
		if err != nil {
			return nil, err
		}
		ads = append(ads, ad)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return r.attachImages(ctx, ads)
}

func (r *Repo) scanAd(rows pgx.Rows) (model.MarketplaceAd, error) {
	var ad model.MarketplaceAd
	var price float64
	var categoryID, categoryName, categoryIcon string
	var userID, userName, userEmail, userRole string
	var userCreated time.Time
	var promotedUntil *time.Time
	var createdAt, updatedAt time.Time

	if err := rows.Scan(&ad.ID, &ad.Title, &ad.Description, &price, &ad.IsNegotiable, &ad.Condition,
		&ad.City, &ad.Lat, &ad.Lng, &ad.CategoryID, &ad.Subcategory, &ad.UserID, &ad.Type, &ad.Status,
		&ad.VideoURL, &ad.PickupPersonal, &ad.ShippingAvailable, &ad.Tags, &ad.IsPromoted,
		&promotedUntil, &ad.PromotionPlan, &ad.Views, &createdAt, &updatedAt,
		&categoryID, &categoryName, &categoryIcon,
		&userID, &userName, &userEmail, &userRole, &userCreated,
		&ad.Counts.Favorites, &ad.Counts.Messages, &ad.Counts.Reactions, &ad.Counts.Comments, &ad.Counts.Reports); err != nil {
		return model.MarketplaceAd{}, err
	}

	ad.Price = price
	ad.CreatedAt = createdAt.UTC().Format(time.RFC3339)
	updated := updatedAt.UTC().Format(time.RFC3339)
	ad.UpdatedAt = &updated
	if promotedUntil != nil {
		formatted := promotedUntil.UTC().Format(time.RFC3339)
		ad.PromotedUntil = &formatted
	}
	if ad.Tags == nil {
		ad.Tags = []string{}
	}
	ad.Category = &model.MarketplaceCategory{ID: categoryID, Name: categoryName, Icon: categoryIcon}
	ad.User = &model.MarketplaceUser{
		ID: userID, Name: userName, Email: userEmail, Role: clientRole(userRole),
		CreatedAt: userCreated.UTC().Format(time.RFC3339),
	}
	return ad, nil
}

func (r *Repo) attachImages(ctx context.Context, ads []model.MarketplaceAd) ([]model.MarketplaceAd, error) {
	if len(ads) == 0 {
		return ads, nil
	}

	ids := make([]string, 0, len(ads))
	for _, ad := range ads {
		ids = append(ids, ad.ID)
	}

	images, err := r.images(ctx, ids)
	if err != nil {
		return nil, err
	}
	for index := range ads {
		ads[index].Images = images[ads[index].ID]
	}
	return ads, nil
}

func (r *Repo) images(ctx context.Context, adIDs []string) (map[string][]model.MarketplaceImage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT "adId", id, url, "sortOrder" FROM "MarketplaceAdImage"
		WHERE "adId" = ANY($1) ORDER BY "sortOrder" ASC`, adIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make(map[string][]model.MarketplaceImage, len(adIDs))
	for rows.Next() {
		var adID string
		var image model.MarketplaceImage
		if err := rows.Scan(&adID, &image.ID, &image.URL, &image.SortOrder); err != nil {
			return nil, err
		}
		images[adID] = append(images[adID], image)
	}
	return images, rows.Err()
}

func clientRole(role string) string {
	if role == "EDITOR" {
		return "editor"
	}
	return "user"
}

func buildUser(id, name, email, role string, createdAt time.Time) *model.MarketplaceUser {
	return &model.MarketplaceUser{
		ID: id, Name: name, Email: email, Role: clientRole(role),
		CreatedAt: createdAt.UTC().Format(time.RFC3339),
	}
}

// MapPoints returns the active offers that carry coordinates, so the national
// map can draw them next to the events.
func (r *Repo) MapPoints(ctx context.Context, limit int) ([]model.MarketplaceAd, error) {
	if limit <= 0 || limit > mapPointsLimit {
		limit = mapPointsLimit
	}

	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.title, a.city, a.lat, a.lng, a.price, a.type::text, c.name
		FROM "MarketplaceAd" a
		JOIN "MarketplaceCategory" c ON c.id = a."categoryId"
		WHERE a.status = 'ACTIVE' AND a.lat IS NOT NULL AND a.lng IS NOT NULL
		ORDER BY a."isPromoted" DESC, a."createdAt" DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]model.MarketplaceAd, 0, limit)
	for rows.Next() {
		var point model.MarketplaceAd
		var kind, category string
		if err := rows.Scan(&point.ID, &point.Title, &point.City, &point.Lat, &point.Lng,
			&point.Price, &kind, &category); err != nil {
			return nil, err
		}
		point.Type = kind
		point.Tags = []string{category}
		points = append(points, point)
	}
	return points, rows.Err()
}
