package model

import "time"

type ContentAuthor struct {
	ID          string `json:"id"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Initials    string `json:"initials"`
	Bio         string `json:"bio"`
	Role        string `json:"role"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
	PostsCount  int    `json:"postsCount"`
	JoinedAt    string `json:"joinedAt"`
}

type Tag struct {
	Slug       string `json:"slug"`
	Label      string `json:"label"`
	PostsCount int    `json:"postsCount"`
}

type TagDetail struct {
	Tag
	Description string `json:"description"`
}

type ContentComment struct {
	ID        string           `json:"id"`
	Content   string           `json:"content"`
	CreatedAt string           `json:"createdAt"`
	User      *MarketplaceUser `json:"user"`
}

type ContentReactionSummary struct {
	Like    int    `json:"like"`
	Love    int    `json:"love"`
	Sad     int    `json:"sad"`
	Angry   int    `json:"angry"`
	Total   int    `json:"total"`
	Mine    string `json:"mine,omitempty"`
	Enabled bool   `json:"enabled"`
}

type ContentCommunity struct {
	Reactions ContentReactionSummary `json:"reactions"`
	Comments  []ContentComment       `json:"comments"`
	Count     int                    `json:"count"`
}

type ContentAuthorPage struct {
	Author ContentAuthor `json:"author"`
	Posts  []Post        `json:"posts"`
}

type ContentTagPage struct {
	Tag   TagDetail `json:"tag"`
	Posts []Post    `json:"posts"`
}

type SavedSearch struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Query          string     `json:"query"`
	Notify         bool       `json:"notify"`
	NewCount       int        `json:"newCount"`
	LastSeenAt     string     `json:"lastSeenAt"`
	CreatedAt      string     `json:"createdAt"`
	LastNotifiedAt *time.Time `json:"lastNotifiedAt,omitempty"`
}

type AdFacet struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

type AdFacets struct {
	Cities     []AdFacet `json:"cities"`
	Categories []AdFacet `json:"categories"`
	Types      []AdFacet `json:"types"`
	Conditions []AdFacet `json:"conditions"`
	Total      int       `json:"total"`
}

type NewOffer struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Price     float64 `json:"price"`
	City      string  `json:"city"`
	Category  string  `json:"category"`
	ImageURL  string  `json:"imageUrl,omitempty"`
	CreatedAt string  `json:"createdAt"`
}
