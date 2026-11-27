package model

import "time"

type ModerationItem struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	StatusCode    string     `json:"statusCode"`
	RejectionNote *string    `json:"rejectionNote"`
	CreatedAt     time.Time  `json:"createdAt"`
	PublishedAt   *time.Time `json:"publishedAt"`
}

type Classified struct {
	ModerationItem
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Category     string      `json:"category"`
	Price        *string     `json:"price"`
	Location     string      `json:"location"`
	ContactPhone *string     `json:"contactPhone"`
	ContactEmail *string     `json:"contactEmail"`
	IsFeatured   bool        `json:"isFeatured"`
	User         *ClientUser `json:"user,omitempty"`
	UserID       string      `json:"-"`
}

type BusinessListing struct {
	ModerationItem
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Category    string      `json:"category"`
	Address     string      `json:"address"`
	Phone       *string     `json:"phone"`
	Email       *string     `json:"email"`
	Website     *string     `json:"website"`
	IsPromoted  bool        `json:"isPromoted"`
	User        *ClientUser `json:"user,omitempty"`
	UserID      string      `json:"-"`
}

type Notification struct {
	ID        string             `json:"id"`
	Type      string             `json:"type"`
	Title     string             `json:"title"`
	Message   string             `json:"message"`
	Link      *string            `json:"link"`
	IsRead    bool               `json:"isRead"`
	ReadAt    *time.Time         `json:"readAt"`
	CreatedAt time.Time          `json:"createdAt"`
	Actor     *NotificationActor `json:"actor"`
	Refs      NotificationRefs   `json:"refs"`
}

type NotificationActor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type NotificationRefs struct {
	SubmissionID      *string `json:"submissionId"`
	ClassifiedID      *string `json:"classifiedId"`
	BusinessListingID *string `json:"businessListingId"`
	PostID            *string `json:"postId"`
}

type NotificationPayload struct {
	Type    string
	Title   string
	Message string
	Link    *string
	Refs    NotificationRefs
	ActorID *string
}

type NotificationList struct {
	UnreadCount int            `json:"unreadCount"`
	Items       []Notification `json:"items"`
}

type PortalBlock struct {
	ID        string         `json:"id"`
	Position  string         `json:"position"`
	Type      string         `json:"type"`
	Title     *string        `json:"title"`
	Label     string         `json:"label"`
	Href      *string        `json:"href"`
	IconKey   *string        `json:"iconKey"`
	Payload   map[string]any `json:"payload"`
	SortOrder int            `json:"sortOrder"`
	IsActive  bool           `json:"isActive"`
}

type NotificationPromptConfig struct {
	Title               string  `json:"title"`
	Subtitle            string  `json:"subtitle"`
	InstructionImageURL *string `json:"instructionImageUrl"`
	FabEnabled          bool    `json:"fabEnabled"`
}

type SitePageSection struct {
	Heading    string   `json:"heading,omitempty"`
	Paragraphs []string `json:"paragraphs"`
	List       []string `json:"list,omitempty"`
}

type SitePage struct {
	Slug        string            `json:"slug"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Sections    []SitePageSection `json:"sections"`
	IsPublished bool              `json:"isPublished"`
	UpdatedAt   time.Time         `json:"updatedAt"`
}

type EditorSettings struct {
	DisplayName        *string `json:"displayName"`
	NotifyOnSubmission bool    `json:"notifyOnSubmission"`
	DefaultCategoryID  *string `json:"defaultCategoryId"`
	EmailSignature     *string `json:"emailSignature"`
}

type EditorOverview struct {
	Pending            int `json:"pending"`
	Approved           int `json:"approved"`
	Published          int `json:"published"`
	Users              int `json:"users"`
	Posts              int `json:"posts"`
	ClassifiedsPending int `json:"classifiedsPending"`
	BusinessPending    int `json:"businessPending"`
	AggregatedPending  int `json:"aggregatedPending"`
}

type EditorUser struct {
	ID                string       `json:"id"`
	Email             string       `json:"email"`
	Name              string       `json:"name"`
	Role              string       `json:"role"`
	SubmissionsCount  int          `json:"submissionsCount"`
	RecentSubmissions []Submission `json:"recentSubmissions"`
}

type PostDraft struct {
	Title      string   `json:"title"`
	Summary    string   `json:"summary"`
	Content    string   `json:"content"`
	CategoryID string   `json:"categoryId"`
	Category   string   `json:"category"`
	Severity   string   `json:"severity"`
	Location   string   `json:"location"`
	Lat        float64  `json:"lat"`
	Lng        float64  `json:"lng"`
	ImageURL   *string  `json:"imageUrl"`
	Images     []string `json:"images"`
}

type PostDraftResponse struct {
	Submission    Submission `json:"submission"`
	SuggestedPost PostDraft  `json:"suggestedPost"`
}
