package model

import "time"

type OpeningHours struct {
	Open  string `json:"open"`
	Close string `json:"close"`
	Closed bool  `json:"closed"`
}

type WeekOpeningHours struct {
	Monday    OpeningHours `json:"monday"`
	Tuesday   OpeningHours `json:"tuesday"`
	Wednesday OpeningHours `json:"wednesday"`
	Thursday  OpeningHours `json:"thursday"`
	Friday    OpeningHours `json:"friday"`
	Saturday  OpeningHours `json:"saturday"`
	Sunday    OpeningHours `json:"sunday"`
}

type BusinessReview struct {
	ID        string  `json:"id"`
	Rating    int     `json:"rating"`
	Content   string  `json:"content"`
	CreatedAt string  `json:"createdAt"`
	User      *MarketplaceUser `json:"user"`
}

type BusinessRating struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
	Mine    int     `json:"mine"`
}

type DirectoryBusiness struct {
	ID           string          `json:"id"`
	Slug         string          `json:"slug"`
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	Category     string          `json:"category"`
	Address      string          `json:"address"`
	City         string          `json:"city"`
	Phone        *string         `json:"phone"`
	Email        *string         `json:"email"`
	Website      *string         `json:"website"`
	Lat          *float64        `json:"lat"`
	Lng          *float64        `json:"lng"`
	OpeningHours *WeekOpeningHours `json:"openingHours,omitempty"`
	IsOpenNow    bool            `json:"isOpenNow"`
	IsPromoted   bool            `json:"isPromoted"`
	Rating       BusinessRating  `json:"rating"`
}

type DirectoryBusinessDetail struct {
	DirectoryBusiness
	Reviews []BusinessReview `json:"reviews"`
}

type DirectoryCategory struct {
	Value     string `json:"value"`
	Label     string `json:"label"`
	Count     int    `json:"count"`
}

type DirectoryCity struct {
	City  string  `json:"city"`
	Count int     `json:"count"`
	Lat   float64 `json:"lat"`
	Lng   float64 `json:"lng"`
}

type DirectoryMap struct {
	Cities []DirectoryCity `json:"cities"`
	Total  int             `json:"total"`
}

type CookieConsent struct {
	ID            string         `json:"id"`
	VisitorID     string         `json:"visitorId"`
	Purposes      map[string]bool `json:"purposes"`
	PolicyVersion string         `json:"policyVersion"`
	CreatedAt     time.Time      `json:"createdAt"`
}

type NewsletterSubscriber struct {
	ID         string   `json:"id"`
	Email      string   `json:"email"`
	Name       string   `json:"name"`
	City       string   `json:"city"`
	Topics     []string `json:"topics"`
	Status     string   `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
	ConfirmedAt *time.Time `json:"confirmedAt,omitempty"`
}

type NewsletterStats struct {
	Pending   int `json:"pending"`
	Confirmed int `json:"confirmed"`
	Unsubscribed int `json:"unsubscribed"`
}
