package model

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"
)

type MarketplaceCategory struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Icon      string  `json:"icon"`
	AdsCount  int     `json:"adsCount"`
	CreatedAt *string `json:"createdAt,omitempty"`
}

type MarketplaceImage struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	SortOrder int    `json:"sortOrder"`
}

type MarketplaceCounts struct {
	Favorites int `json:"favorites"`
	Messages  int `json:"messages"`
	Reactions int `json:"reactions"`
	Comments  int `json:"comments"`
	Reports   int `json:"reports"`
}

type MarketplaceUser struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Avatar    any    `json:"avatar"`
	Phone     any    `json:"phone"`
	Role      string `json:"role"`
	CreatedAt any    `json:"createdAt"`
}

type MarketplaceComment struct {
	ID        string           `json:"id"`
	Content   string           `json:"content"`
	CreatedAt string           `json:"createdAt"`
	User      *MarketplaceUser `json:"user"`
}

type MarketplaceReaction struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	AdID      string `json:"adId"`
	Type      string `json:"type"`
	CreatedAt string `json:"createdAt"`
}

type MarketplaceAd struct {
	ID                 string                `json:"id"`
	Title              string                `json:"title"`
	Description        string                `json:"description"`
	Price              float64               `json:"price"`
	IsNegotiable       bool                  `json:"isNegotiable"`
	Condition          string                `json:"condition"`
	City               string                `json:"city"`
	Lat                *float64              `json:"lat"`
	Lng                *float64              `json:"lng"`
	CategoryID         string                `json:"categoryId"`
	Subcategory        *string               `json:"subcategory"`
	UserID             string                `json:"userId"`
	Type               string                `json:"type"`
	Status             string                `json:"status"`
	VideoURL           *string               `json:"videoUrl"`
	PickupPersonal     bool                  `json:"pickupPersonal"`
	ShippingAvailable  bool                  `json:"shippingAvailable"`
	Tags               []string              `json:"tags"`
	IsPromoted         bool                  `json:"isPromoted"`
	PromotedUntil      *string               `json:"promotedUntil"`
	PromotionPlan      *string               `json:"promotionPlan"`
	Views              int                   `json:"views"`
	CreatedAt          string                `json:"createdAt"`
	UpdatedAt          *string               `json:"updatedAt"`
	Category           *MarketplaceCategory  `json:"category"`
	User               *MarketplaceUser      `json:"user"`
	Images             []MarketplaceImage    `json:"images"`
	Counts             MarketplaceCounts     `json:"_count"`
	DistanceKm         *float64              `json:"distanceKm,omitempty"`
	Comments           []MarketplaceComment  `json:"comments,omitempty"`
	Reactions          []MarketplaceReaction `json:"reactions,omitempty"`
}

func (ad *MarketplaceAd) UnmarshalJSON(data []byte) error {
	type plain MarketplaceAd
	aux := struct {
		*plain
		Price json.RawMessage `json:"price"`
	}{plain: (*plain)(ad)}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	ad.Price = parseAmount(aux.Price)
	return nil
}

type MarketplacePagination struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"totalPages"`
}

type MarketplaceAdList struct {
	Data       []MarketplaceAd       `json:"data"`
	Pagination MarketplacePagination `json:"pagination"`
}

type MarketplaceAdDetail struct {
	Data       MarketplaceAd   `json:"data"`
	SimilarAds []MarketplaceAd `json:"similarAds"`
}

type MarketplaceMessage struct {
	ID        string           `json:"id"`
	Message   string           `json:"message"`
	ImageURL  *string          `json:"imageUrl,omitempty"`
	IsRead    bool             `json:"isRead"`
	CreatedAt string           `json:"createdAt"`
	Sender    *MarketplaceUser `json:"sender"`
	Receiver  *MarketplaceUser `json:"receiver"`
	AdID      *string          `json:"adId,omitempty"`
}

type MarketplaceConversation struct {
	UserID      string           `json:"userId"`
	User        *MarketplaceUser `json:"user"`
	LastMessage string           `json:"lastMessage"`
	CreatedAt   string           `json:"createdAt"`
	UnreadCount int              `json:"unreadCount"`
	Ad          *MarketplaceAd   `json:"ad"`
}

type MarketplaceReview struct {
	ID        string           `json:"id"`
	Rating    int              `json:"rating"`
	Comment   *string          `json:"comment"`
	CreatedAt string           `json:"createdAt"`
	Reviewer  *MarketplaceUser `json:"reviewer"`
}

type MarketplaceSellerReviews struct {
	Average float64             `json:"average"`
	Data    []MarketplaceReview `json:"data"`
}

type MarketplaceReport struct {
	ID        string           `json:"id"`
	Reason    string           `json:"reason"`
	Status    string           `json:"status"`
	Note      *string          `json:"note"`
	CreatedAt string           `json:"createdAt"`
	User      *MarketplaceUser `json:"user"`
	Ad        *MarketplaceAd   `json:"ad"`
}

func parseAmount(raw json.RawMessage) float64 {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return 0
	}
	if trimmed[0] == '"' {
		unquoted, err := strconv.Unquote(trimmed)
		if err != nil {
			return 0
		}
		trimmed = unquoted
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(trimmed), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

const earthRadiusKm = 6371.0

func DistanceTo(lat1, lon1, lat2, lon2 float64) float64 {
	deltaLat := toRadians(lat2 - lat1)
	deltaLon := toRadians(lon2 - lon1)
	left := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(toRadians(lat1))*math.Cos(toRadians(lat2))*math.Sin(deltaLon/2)*math.Sin(deltaLon/2)
	angle := 2 * math.Atan2(math.Sqrt(left), math.Sqrt(1-left))
	return math.Round(earthRadiusKm*angle*10) / 10
}

func toRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}

func CoordinatesForCity(city string) (float64, float64) {
	normalized := strings.ToLower(strings.TrimSpace(city))
	switch {
	case strings.Contains(normalized, "bilgor") || strings.Contains(normalized, "biłgor"):
		return 50.541, 22.722
	case strings.Contains(normalized, "frampol"):
		return 50.675, 22.67
	case strings.Contains(normalized, "tarnogr"):
		return 50.361, 22.742
	case strings.Contains(normalized, "jozef") || strings.Contains(normalized, "józef"):
		return 50.481, 23.055
	case strings.Contains(normalized, "lublin"):
		return 51.2465, 22.5684
	case strings.Contains(normalized, "warsz"):
		return 52.2297, 21.0122
	case strings.Contains(normalized, "krak"):
		return 50.0647, 19.945
	default:
		return 50.541, 22.722
	}
}

func PromotionEnd(plan string, now time.Time) time.Time {
	days := 7
	if plan == "VIP_30D" {
		days = 30
	}
	return now.AddDate(0, 0, days)
}
