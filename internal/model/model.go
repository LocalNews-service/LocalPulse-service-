package model

import (
	"strings"
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"-"`
	CreatedAt    time.Time `json:"-"`
}

type ClientUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

func (u User) ToClient() ClientUser {
	role := "user"
	if u.Role == "EDITOR" {
		role = "editor"
	}
	return ClientUser{ID: u.ID, Email: u.Email, Name: u.Name, Role: role}
}

type Category struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Label     string `json:"label"`
	SortOrder int    `json:"-"`
}

type Locality struct {
	ID        string   `json:"id"`
	Slug      string   `json:"slug"`
	Label     string   `json:"label"`
	Aliases   []string `json:"aliases"`
	SortOrder int      `json:"-"`
}

type LocalityTag struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

type TimelineEntry struct {
	Time        string `json:"time"`
	Description string `json:"description"`
}

type Coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type PostAuthor struct {
	Name     string `json:"name"`
	Initials string `json:"initials"`
	ID       string `json:"id,omitempty"`
	Slug     string `json:"slug,omitempty"`
}

func NewPostAuthor(name string) PostAuthor {
	fields := strings.Fields(name)
	initials := make([]rune, 0, 2)
	for _, field := range fields {
		runes := []rune(field)
		if len(runes) > 0 {
			initials = append(initials, runes[0])
		}
		if len(initials) == 2 {
			break
		}
	}
	return PostAuthor{Name: name, Initials: strings.ToUpper(string(initials))}
}

type Post struct {
	ID           string          `json:"id"`
	Slug         string          `json:"slug"`
	Title        string          `json:"title"`
	Summary      string          `json:"summary"`
	Content      string          `json:"content"`
	Category     string          `json:"category"`
	CategorySlug string          `json:"categorySlug"`
	LocalityTags []LocalityTag   `json:"localityTags"`
	LocalitySlug []string        `json:"localitySlugs"`
	Severity     string          `json:"severity"`
	Location     string          `json:"location"`
	Coordinates  Coordinates     `json:"coordinates"`
	Timestamp    time.Time       `json:"timestamp"`
	ImageURL     string          `json:"imageUrl"`
	IsBreaking   bool            `json:"isBreaking"`
	IsLive       bool            `json:"isLive"`
	Views        int             `json:"views"`
	Comments     int             `json:"comments"`
	Timeline     []TimelineEntry `json:"timeline"`
	Author       PostAuthor      `json:"author"`
	Tags         []Tag           `json:"tags"`
	MediaURL     string          `json:"mediaUrl,omitempty"`
	MediaKind    string          `json:"mediaKind,omitempty"`
	MediaDuration int            `json:"mediaDuration,omitempty"`
}

type Submission struct {
	ID            string      `json:"id"`
	Status        string      `json:"status"`
	StatusCode    string      `json:"statusCode"`
	Date          string      `json:"date"`
	Time          string      `json:"time"`
	LocationName  string      `json:"locationName"`
	Description   string      `json:"description"`
	Name          string      `json:"name"`
	Email         string      `json:"email"`
	Phone         string      `json:"phone"`
	Lat           float64     `json:"lat"`
	Lng           float64     `json:"lng"`
	Images        []string    `json:"images"`
	ArticleLink   string      `json:"articleLink,omitempty"`
	RejectionNote *string     `json:"rejectionNote"`
	UserID        string      `json:"userId"`
	CreatedAt     time.Time   `json:"createdAt"`
	User          *ClientUser `json:"user,omitempty"`
}

var SubmissionStatusLabels = map[string]string{
	"PENDING":   "czeka na realizację",
	"APPROVED":  "zatwierdzone",
	"REJECTED":  "odrzucone",
	"PUBLISHED": "wrzucone na serwis",
}

var ModerationStatusLabels = map[string]string{
	"PENDING":   "czeka na realizację",
	"APPROVED":  "zatwierdzone",
	"REJECTED":  "odrzucone",
	"PUBLISHED": "opublikowane",
}
