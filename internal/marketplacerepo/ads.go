package marketplacerepo

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/localpulse/service/internal/model"
)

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

// Filters opisuje filtry listy ogłoszeń.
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

// List zwraca stronę ogłoszeń wraz z liczbą wszystkich wyników.
func (r *Repo) List(ctx context.Context, filters Filters) ([]model.MarketplaceAd, int, error) {
	conditions := make([]string, 0, 10)
	args := make([]any, 0, 12)

	add := func(format string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(format, len(args)))
	}

	if filters.OwnerUserID != "" {
		add(`a."userId" = $%d`, filters.OwnerUserID)
	} else if filters.Status != "" {
		add(`a.status = $%d::"MarketplaceAdStatus"`, filters.Status)
	} else {
		conditions = append(conditions, `a.status IN ('ACTIVE', 'RESERVED', 'SOLD')`)
	}
	if filters.Type != "" {
		add(`a.type = $%d::"MarketplaceAdType"`, filters.Type)
	}
	if filters.CategoryID != "" {
		add(`a."categoryId" = $%d`, filters.CategoryID)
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
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM "MarketplaceAd" a`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filters.Limit
	if limit <= 0 {
		limit = 60
	}
	args = append(args, limit, filters.Offset)
	query := adSelect + where + order + fmt.Sprintf(` LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	ads, err := r.scanAds(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}

	if filters.UserLat != nil && filters.UserLng != nil {
		for index := range ads {
			if ads[index].Lat == nil || ads[index].Lng == nil {
				continue
			}
			distance := model.DistanceTo(*filters.UserLat, *filters.UserLng, *ads[index].Lat, *ads[index].Lng)
			ads[index].DistanceKm = &distance
		}
		if filters.Radius != nil {
			filtered := ads[:0]
			for _, ad := range ads {
				if ad.DistanceKm == nil || *ad.DistanceKm <= *filters.Radius {
					filtered = append(filtered, ad)
				}
			}
			ads = filtered
		}
	}

	return ads, total, nil
}

// ByID zwraca ogłoszenie po identyfikatorze.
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

// Similar zwraca podobne ogłoszenia z tej samej kategorii.
func (r *Repo) Similar(ctx context.Context, adID, categoryID string, limit int) ([]model.MarketplaceAd, error) {
	return r.scanAds(ctx, adSelect+`
		WHERE a.id <> $1 AND a."categoryId" = $2 AND a.status = 'ACTIVE'
		ORDER BY a."isPromoted" DESC, a."createdAt" DESC LIMIT $3`, adID, categoryID, limit)
}

// IncrementViews zwiększa licznik odsłon.
func (r *Repo) IncrementViews(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE "MarketplaceAd" SET views = views + 1, "updatedAt" now() WHERE id = $1`, id)
	if err != nil {
		_, err = r.pool.Exec(ctx, `UPDATE "MarketplaceAd" SET views = views + 1 WHERE id = $1`, id)
	}
	return err
}

// CreateInput to dane nowego ogłoszenia.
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

// Create zapisuje ogłoszenie.
func (r *Repo) Create(ctx context.Context, input CreateInput) (model.MarketplaceAd, error) {
	var id string
	err := r.pool.WithTx(ctx, func(tx pgx.Tx) error {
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
		return r.replaceImages(ctx, tx, id, input.Images)
	})
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	return r.ByID(ctx, id)
}

// UpdateInput to dane aktualizacji ogłoszenia.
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

// Update aktualizuje ogłoszenie.
func (r *Repo) Update(ctx context.Context, id string, input UpdateInput) (model.MarketplaceAd, error) {
	sets := make([]string, 0, 16)
	args := make([]any, 0, 20)
	args = append(args, id)

	add := func(column string, value any) {
		args = append(args, value)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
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
		args = append(args, *input.Condition)
		sets = append(sets, fmt.Sprintf(`condition = $%d::"MarketplaceProductCondition"`, len(args)))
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
		args = append(args, *input.Type)
		sets = append(sets, fmt.Sprintf(`type = $%d::"MarketplaceAdType"`, len(args)))
	}
	if input.Status != nil {
		args = append(args, *input.Status)
		sets = append(sets, fmt.Sprintf(`status = $%d::"MarketplaceAdStatus"`, len(args)))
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

	err := r.pool.WithTx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE "MarketplaceAd" SET `+strings.Join(sets, ", ")+` WHERE id = $1`, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		if input.ReplaceImages {
			return r.replaceImages(ctx, tx, id, input.Images)
		}
		return nil
	})
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	return r.ByID(ctx, id)
}

// Delete usuwa ogłoszenie.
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

// SetStatus zmienia status ogłoszenia.
func (r *Repo) SetStatus(ctx context.Context, id, status string) (model.MarketplaceAd, error) {
	tag, err := r.pool.Exec(ctx, `UPDATE "MarketplaceAd" SET status = $2::"MarketplaceAdStatus", "updatedAt" = now() WHERE id = $1`, id, status)
	if err != nil {
		return model.MarketplaceAd{}, err
	}
	if tag.RowsAffected() == 0 {
		return model.MarketplaceAd{}, ErrNotFound
	}
	return r.ByID(ctx, id)
}

// SetPromotion oznacza ogłoszenie jako promowane.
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

func (r *Repo) replaceImages(ctx context.Context, tx pgx.Tx, adID string, images []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM "MarketplaceAdImage" WHERE "adId" = $1`, adID); err != nil {
		return err
	}
	for index, url := range images {
		if index >= 10 {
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
			return nil, err
		}

		ad.Price = price
		ad.IsNegotiableSnake = ad.IsNegotiable
		ad.CategoryIDSnake = ad.CategoryID
		ad.UserIDSnake = ad.UserID
		ad.VideoURLSnake = ad.VideoURL
		ad.PickupSnake = ad.PickupPersonal
		ad.ShippingSnake = ad.ShippingAvailable
		ad.IsPromotedSnake = ad.IsPromoted
		ad.PromotionPlanSnake = ad.PromotionPlan
		ad.CreatedAt = createdAt.UTC().Format(time.RFC3339)
		ad.CreatedAtSnake = ad.CreatedAt
		updated := updatedAt.UTC().Format(time.RFC3339)
		ad.UpdatedAt = &updated
		ad.UpdatedAtSnake = ad.UpdatedAt
		if promotedUntil != nil {
			formatted := promotedUntil.UTC().Format(time.RFC3339)
			ad.PromotedUntil = &formatted
			ad.PromotedUntilSnake = ad.PromotedUntil
		}
		if ad.Tags == nil {
			ad.Tags = []string{}
		}

		ad.Category = &model.MarketplaceCategory{ID: categoryID, Name: categoryName, Icon: categoryIcon}
		role := "user"
		if userRole == "EDITOR" {
			role = "editor"
		}
		ad.User = &model.MarketplaceUser{
			ID: userID, Name: userName, Email: userEmail, Role: role,
			CreatedAt: userCreated.UTC().Format(time.RFC3339),
		}

		images, err := r.images(ctx, ad.ID)
		if err != nil {
			return nil, err
		}
		ad.Images = images
		ads = append(ads, ad)
	}
	return ads, rows.Err()
}

func (r *Repo) images(ctx context.Context, adID string) ([]model.MarketplaceImage, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, url, "sortOrder" FROM "MarketplaceAdImage" WHERE "adId" = $1 ORDER BY "sortOrder" ASC`, adID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make([]model.MarketplaceImage, 0, 4)
	for rows.Next() {
		var image model.MarketplaceImage
		if err := rows.Scan(&image.ID, &image.URL, &image.SortOrder); err != nil {
			return nil, err
		}
		images = append(images, image)
	}
	return images, rows.Err()
}

// ErrNoRows zwraca informację o braku wyniku.
func ErrNoRows(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
