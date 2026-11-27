package model

import "time"

type SourceKind string

const (
	SourceRSS    SourceKind = "RSS"
	SourceAPI    SourceKind = "API"
	SourceAgency SourceKind = "AGENCY"
	SourcePartner SourceKind = "PARTNER"
	SourceOwn    SourceKind = "OWN"
)

type SourceTrust string

const (
	TrustLicensed  SourceTrust = "LICENSED"
	TrustPartner   SourceTrust = "PARTNER"
	TrustPublicRSS SourceTrust = "PUBLIC_RSS"
	SourcePublicRSS SourceTrust = TrustPublicRSS
	TrustOwn       SourceTrust = "OWN"
)

type AggregatedStatus string

const (
	AggregatedPending   AggregatedStatus = "PENDING"
	AggregatedApproved  AggregatedStatus = "APPROVED"
	AggregatedRejected  AggregatedStatus = "REJECTED"
	AggregatedDuplicate AggregatedStatus = "DUPLICATE"
)

// NewsSource is one feed of information the newsroom pulls from: a public RSS
// channel, an official news API, a licensed agency wire, a partner redakcja or
// the portal's own materials.
type NewsSource struct {
	ID                  string      `json:"id"`
	Slug                string      `json:"slug"`
	Name                string      `json:"name"`
	Kind                SourceKind  `json:"kind"`
	Trust               SourceTrust `json:"trust"`
	URL                 string      `json:"url"`
	APIKey              string      `json:"-"`
	Homepage            string      `json:"homepage"`
	DefaultCategoryID   *string     `json:"defaultCategoryId"`
	DefaultLocalitySlug *string     `json:"defaultLocalitySlug"`
	IsActive            bool        `json:"isActive"`
	AllowFullText       bool        `json:"allowFullText"`
	MaxPerCycle         int         `json:"maxPerCycle"`
	LastFetchedAt       *time.Time  `json:"lastFetchedAt"`
	LastStatus          string      `json:"lastStatus"`
	LastError           string      `json:"lastError"`
	FetchedCount        int         `json:"fetchedCount"`
	PublishedCount      int         `json:"publishedCount"`
	CreatedAt           time.Time   `json:"createdAt"`
}

// AggregatedItem is one article pulled from a source and waiting for the desk.
type AggregatedItem struct {
	ID           string           `json:"id"`
	SourceID     string           `json:"sourceId"`
	SourceName   string           `json:"sourceName"`
	ExternalID   string           `json:"externalId"`
	URL          string           `json:"url"`
	Title        string           `json:"title"`
	Summary      string           `json:"summary"`
	Content      string           `json:"content"`
	ImageURL     string           `json:"imageUrl,omitempty"`
	PublishedAt  time.Time        `json:"publishedAt"`
	FetchedAt    time.Time        `json:"fetchedAt"`
	Status       AggregatedStatus `json:"status"`
	Fingerprint  string           `json:"-"`
	Similarity   float64          `json:"similarity"`
	CategoryID   *string          `json:"categoryId"`
	LocalitySlug *string          `json:"localitySlug"`
	PostID       *string          `json:"postId"`
	DuplicateOf  *string          `json:"duplicateOfId"`
	ReviewedBy   *string          `json:"reviewedBy"`
}

// AggregatedEntry is what a source gives us before it reaches the database.
type AggregatedEntry struct {
	ExternalID  string
	URL         string
	Title       string
	Summary     string
	Content     string
	ImageURL    string
	PublishedAt time.Time
}

// AggregatorRun is the log line of one five-minute cycle.
type AggregatorRun struct {
	ID            string     `json:"id"`
	StartedAt     time.Time  `json:"startedAt"`
	FinishedAt    *time.Time `json:"finishedAt"`
	Sources       int        `json:"sources"`
	Fetched       int        `json:"fetched"`
	Stored        int        `json:"stored"`
	Duplicates    int        `json:"duplicates"`
	AutoPublished int        `json:"autoPublished"`
	Errors        int        `json:"errors"`
	Note          string     `json:"note"`
}

// AggregatorReport is the editor's dashboard: the queue and the recent cycles.
type AggregatorReport struct {
	Pending     int             `json:"pending"`
	Sources     int             `json:"sources"`
	ActiveSources int           `json:"activeSources"`
	Published7d int             `json:"published7d"`
	Runs        []AggregatorRun `json:"runs"`
}
