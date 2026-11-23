package model

import "time"

// MarketplaceCategory to kategoria ogłoszeń lokalnych.
type MarketplaceCategory struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Icon      string  `json:"icon"`
	AdsCount  int     `json:"adsCount"`
	CreatedAt *string `json:"createdAt,omitempty"`
}

// MarketplaceImage to zdjęcie ogłoszenia.
type MarketplaceImage struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	SortOrder int    `json:"sortOrder"`
}

// MarketplaceCounts to liczniki powiązań ogłoszenia.
type MarketplaceCounts struct {
	Favorites int `json:"favorites"`
	Messages  int `json:"messages"`
	Reactions int `json:"reactions"`
	Comments  int `json:"comments"`
	Reports   int `json:"reports"`
}

// MarketplaceUser to publiczny profil właściciela ogłoszenia.
type MarketplaceUser struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Avatar    any    `json:"avatar"`
	Phone     any    `json:"phone"`
	Role      string `json:"role"`
	CreatedAt any    `json:"createdAt"`
}

// MarketplaceComment to komentarz pod ogłoszeniem.
type MarketplaceComment struct {
	ID        string           `json:"id"`
	Content   string           `json:"content"`
	CreatedAt string           `json:"createdAt"`
	User      *MarketplaceUser `json:"user"`
}

// MarketplaceReaction to reakcja na ogłoszenie.
type MarketplaceReaction struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	AdID      string `json:"adId"`
	Type      string `json:"type"`
	CreatedAt string `json:"createdAt"`
}

// MarketplaceAd to ogłoszenie lokalne.
type MarketplaceAd struct {
	ID                string               `json:"id"`
	Title             string               `json:"title"`
	Description       string               `json:"description"`
	Price             float64              `json:"price"`
	IsNegotiable      bool                 `json:"isNegotiable"`
	IsNegotiableSnake bool                 `json:"is_negotiable"`
	Condition         string               `json:"condition"`
	City              string               `json:"city"`
	Lat               *float64             `json:"lat"`
	Lng               *float64             `json:"lng"`
	CategoryID        string               `json:"categoryId"`
	CategoryIDSnake   string               `json:"category_id"`
	Subcategory       *string              `json:"subcategory"`
	UserID            string               `json:"userId"`
	UserIDSnake       string               `json:"user_id"`
	Type              string               `json:"type"`
	Status            string               `json:"status"`
	VideoURL          *string              `json:"videoUrl"`
	VideoURLSnake     *string              `json:"video_url"`
	PickupPersonal    bool                 `json:"pickupPersonal"`
	PickupSnake       bool                 `json:"pickup_personal"`
	ShippingAvailable bool                 `json:"shippingAvailable"`
	ShippingSnake     bool                 `json:"shipping_available"`
	Tags              []string             `json:"tags"`
	IsPromoted        bool                 `json:"isPromoted"`
	IsPromotedSnake   bool                 `json:"is_promoted"`
	PromotedUntil     *string              `json:"promotedUntil"`
	PromotedUntilSnake *string             `json:"promoted_until"`
	PromotionPlan     *string              `json:"promotionPlan"`
	PromotionPlanSnake *string             `json:"promotion_plan"`
	Views             int                  `json:"views"`
	CreatedAt         string               `json:"createdAt"`
	CreatedAtSnake    string               `json:"created_at"`
	UpdatedAt         *string              `json:"updatedAt"`
	UpdatedAtSnake    *string              `json:"updated_at"`
	Category          *MarketplaceCategory `json:"category"`
	User              *MarketplaceUser     `json:"user"`
	Images            []MarketplaceImage   `json:"images"`
	Counts            MarketplaceCounts    `json:"_count"`
	DistanceKm        *float64             `json:"distanceKm,omitempty"`
	Comments          []MarketplaceComment `json:"comments,omitempty"`
	Reactions         []MarketplaceReaction `json:"reactions,omitempty"`
}

// MarketplacePagination to metadane stronicowania.
type MarketplacePagination struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"totalPages"`
}

// MarketplaceAdList to odpowiedź listy ogłoszeń.
type MarketplaceAdList struct {
	Data       []MarketplaceAd       `json:"data"`
	Pagination MarketplacePagination `json:"pagination"`
}

// MarketplaceAdDetail to odpowiedź szczegółów ogłoszenia.
type MarketplaceAdDetail struct {
	Data       MarketplaceAd   `json:"data"`
	SimilarAds []MarketplaceAd `json:"similarAds"`
}

// MarketplaceMessage to wiadomość między użytkownikami.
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

// MarketplaceConversation to skrót rozmowy.
type MarketplaceConversation struct {
	User        *MarketplaceUser `json:"user"`
	LastMessage string           `json:"lastMessage"`
	CreatedAt   string           `json:"createdAt"`
	Ad          *MarketplaceAd   `json:"ad"`
}

// MarketplaceReview to opinia o sprzedawcy.
type MarketplaceReview struct {
	ID        string           `json:"id"`
	Rating    int              `json:"rating"`
	Comment   *string          `json:"comment"`
	CreatedAt string           `json:"createdAt"`
	Reviewer  *MarketplaceUser `json:"reviewer"`
}

// MarketplaceSellerReviews to odpowiedź listy opinii.
type MarketplaceSellerReviews struct {
	Average float64             `json:"average"`
	Data    []MarketplaceReview `json:"data"`
}

// MarketplaceReport to zgłoszenie naruszenia.
type MarketplaceReport struct {
	ID        string           `json:"id"`
	Reason    string           `json:"reason"`
	Status    string           `json:"status"`
	Note      *string          `json:"note"`
	CreatedAt string           `json:"createdAt"`
	User      *MarketplaceUser `json:"user"`
	Ad        *MarketplaceAd   `json:"ad"`
}

// DistanceTo liczy odległość w kilometrach między dwoma punktami.
func DistanceTo(lat1, lon1, lat2, lon2 float64) float64 {
	const earthRadius = 6371.0
	dLat := (lat2 - lat1) * 3.141592653589793 / 180
	dLon := (lon2 - lon1) * 3.141592653589793 / 180
	a := sin2(dLat/2) + cos(lat1*3.141592653589793/180)*cos(lat2*3.141592653589793/180)*sin2(dLon/2)
	c := 2 * atan2(sqrt(a), sqrt(1-a))
	return round1(earthRadius * c)
}

// CoordinatesForCity zwraca przybliżone współrzędne dla znanych miejscowości.
func CoordinatesForCity(city string) (float64, float64) {
	normalized := normalizeCity(city)
	switch {
	case contains(normalized, "bilgor") || contains(normalized, "biłgor"):
		return 50.541, 22.722
	case contains(normalized, "frampol"):
		return 50.675, 22.67
	case contains(normalized, "tarnogr"):
		return 50.361, 22.742
	case contains(normalized, "jozef") || contains(normalized, "józef"):
		return 50.481, 23.055
	case contains(normalized, "lublin"):
		return 51.2465, 22.5684
	case contains(normalized, "warsz"):
		return 52.2297, 21.0122
	case contains(normalized, "krak"):
		return 50.0647, 19.945
	default:
		return 50.541, 22.722
	}
}

// PromotionEnd liczy datę końca promowania ogłoszenia.
func PromotionEnd(plan string, now time.Time) time.Time {
	days := 7
	if plan == "VIP_30D" {
		days = 30
	}
	return now.AddDate(0, 0, days)
}
