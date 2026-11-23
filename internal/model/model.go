// Package model zawiera typy domenowe wspólne dla usług LocalPulse oraz ich
// serializację do formatu oczekiwanego przez frontend.
package model

import "time"

// User to konto użytkownika lub redaktora.
type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Name         string    `json:"name"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"-"`
	CreatedAt    time.Time `json:"-"`
}

// ClientUser to publiczna reprezentacja użytkownika.
type ClientUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}

// ToClient konwertuje użytkownika do formatu klienta.
func (u User) ToClient() ClientUser {
	role := "user"
	if u.Role == "EDITOR" {
		role = "editor"
	}
	return ClientUser{ID: u.ID, Email: u.Email, Name: u.Name, Role: role}
}

// Category to kategoria treści.
type Category struct {
	ID        string `json:"id"`
	Slug      string `json:"slug"`
	Label     string `json:"label"`
	SortOrder int    `json:"-"`
}

// Locality to miejscowość powiatu biłgorajskiego.
type Locality struct {
	ID        string   `json:"id"`
	Slug      string   `json:"slug"`
	Label     string   `json:"label"`
	Aliases   []string `json:"aliases"`
	SortOrder int      `json:"-"`
}

// LocalityTag to etykieta miejscowości przy poście.
type LocalityTag struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
}

// TimelineEntry to wpis osi czasu zdarzenia.
type TimelineEntry struct {
	Time        string `json:"time"`
	Description string `json:"description"`
}

// Coordinates to współrzędne geograficzne zdarzenia.
type Coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Post to opublikowany artykuł.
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
}

// Submission to zgłoszenie zdarzenia przez użytkownika.
type Submission struct {
	ID            string    `json:"id"`
	Status        string    `json:"status"`
	StatusCode    string    `json:"statusCode"`
	Date          string    `json:"date"`
	Time          string    `json:"time"`
	LocationName  string    `json:"locationName"`
	Description   string    `json:"description"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Phone         string    `json:"phone"`
	Lat           float64   `json:"lat"`
	Lng           float64   `json:"lng"`
	Images        []string  `json:"images"`
	ArticleLink   string    `json:"articleLink,omitempty"`
	RejectionNote string    `json:"rejectionNote,omitempty"`
	UserID        string    `json:"userId"`
	CreatedAt     time.Time `json:"createdAt"`
	User          *ClientUser `json:"user,omitempty"`
}

// SubmissionStatusLabels mapuje statusy zgłoszeń na etykiety polskie.
var SubmissionStatusLabels = map[string]string{
	"PENDING":   "czeka na realizację",
	"APPROVED":  "zatwierdzone",
	"REJECTED":  "odrzucone",
	"PUBLISHED": "wrzucone na serwis",
}

// ModerationStatusLabels mapuje statusy moderowanych treści na etykiety polskie.
var ModerationStatusLabels = map[string]string{
	"PENDING":   "czeka na realizację",
	"APPROVED":  "zatwierdzone",
	"REJECTED":  "odrzucone",
	"PUBLISHED": "opublikowane",
}
