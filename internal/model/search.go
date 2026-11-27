package model

type SearchHit struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl,omitempty"`
	URL         string `json:"url"`
	City        string `json:"city,omitempty"`
	Price       string `json:"price,omitempty"`
	CreatedAt   string `json:"createdAt,omitempty"`
}

type SearchResult struct {
	Query      string      `json:"query"`
	Total      int         `json:"total"`
	Posts      []SearchHit `json:"posts"`
	Ads        []SearchHit `json:"ads"`
	Businesses []SearchHit `json:"businesses"`
	Cities     []string    `json:"cities"`
}
