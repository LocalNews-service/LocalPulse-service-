package model

import "time"

type MediaKind string

const (
	MediaVideo MediaKind = "VIDEO"
	MediaAudio MediaKind = "AUDIO"
)

// Series is an editorial programme: a podcast or a video cycle with its own
// page, its own feed and its own subscribers.
type Series struct {
	ID           string    `json:"id"`
	Slug         string    `json:"slug"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Kind         MediaKind `json:"kind"`
	CoverURL     *string   `json:"coverUrl"`
	FeedURL      *string   `json:"feedUrl"`
	IsActive     bool      `json:"isActive"`
	EpisodeCount int       `json:"episodeCount"`
	Subscribers  int       `json:"subscribers"`
	Subscribed   bool      `json:"subscribed"`
	CreatedAt    time.Time `json:"createdAt"`
}

type SeriesEpisode struct {
	ID            string    `json:"id"`
	Slug          string    `json:"slug"`
	Title         string    `json:"title"`
	Summary       string    `json:"summary"`
	MediaURL      string    `json:"mediaUrl"`
	MediaKind     MediaKind `json:"mediaKind"`
	MediaDuration int       `json:"mediaDuration"`
	PublishedAt   time.Time `json:"publishedAt"`
}

type SeriesDetail struct {
	Series
	Episodes []SeriesEpisode `json:"episodes"`
}

type PushSubscriptionInput struct {
	Endpoint string
	P256DH   string
	Auth     string
	Lat      *float64
	Lng      *float64
	RadiusKm float64
}

type WebVital struct {
	Metric     string    `json:"metric"`
	Value      float64   `json:"value"`
	Rating     string    `json:"rating"`
	Path       string    `json:"path"`
	DeviceType string    `json:"deviceType"`
	Connection string    `json:"connection"`
	VisitorID  string    `json:"visitorId"`
	CreatedAt  time.Time `json:"createdAt"`
}

type WebVitalSummary struct {
	Metric string  `json:"metric"`
	Path   string  `json:"path,omitempty"`
	P75    float64 `json:"p75"`
	Good   int     `json:"good"`
	Poor   int     `json:"poor"`
	Total  int     `json:"total"`
}

type AbExperiment struct {
	ID             string   `json:"id"`
	Key            string   `json:"key"`
	Name           string   `json:"name"`
	Surface        string   `json:"surface"`
	Variants       []string `json:"variants"`
	TrafficPercent int      `json:"trafficPercent"`
	IsActive       bool     `json:"isActive"`
}

type AbVariantStats struct {
	Variant    string  `json:"variant"`
	Exposures  int     `json:"exposures"`
	Clicks     int     `json:"clicks"`
	ClickRate  float64 `json:"clickRate"`
}

type AbResult struct {
	Experiment AbExperiment    `json:"experiment"`
	Variants   []AbVariantStats `json:"variants"`
}

type JsError struct {
	Message    string `json:"message"`
	Source     string `json:"source"`
	Stack      string `json:"stack"`
	Path       string `json:"path"`
	DeviceType string `json:"deviceType"`
	SessionID  string `json:"sessionId"`
}

type JsErrorRate struct {
	Sessions      int     `json:"sessions"`
	ErrorSessions int     `json:"errorSessions"`
	Rate          float64 `json:"rate"`
	Window        string  `json:"window"`
}
