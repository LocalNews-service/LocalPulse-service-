package feedsvc

import (
	"encoding/xml"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/localpulse/service/internal/config"
	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/repo"
)

const (
	feedLimit       = 50
	atomContentType = "application/atom+xml; charset=utf-8"
	rssContentType  = "application/rss+xml; charset=utf-8"
	sitemapLimit    = 2000
)

// Handlers serves the feeds and the sitemap built from the database, so a
// crawler reads today's articles instead of a file committed last month.
type Handlers struct {
	content *repo.Feed
	series  *repo.Series
	siteURL string
}

func NewHandlers(content *repo.Feed, series *repo.Series, cfg config.Config) *Handlers {
	return &Handlers{
		content: content,
		series:  series,
		siteURL: strings.TrimSuffix(valueOr(cfg.PublicSiteURL, "https://panoramakraju.pl"), "/"),
	}
}

type rssDocument struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Language    string    `xml:"language"`
	LastBuild   string    `xml:"lastBuildDate"`
	AtomLink    string    `xml:"xmlns:atom,attr,omitempty"`
	SelfLink    string    `xml:"atom:link"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Category    string `xml:"category"`
	Enclosure   *rssEnclosure `xml:"enclosure,omitempty"`
}

type rssEnclosure struct {
	URL    string `xml:"url,attr"`
	Type   string `xml:"type,attr"`
	Length string `xml:"length,attr"`
}

type atomDocument struct {
	XMLName xml.Name    `xml:"feed"`
	Xmlns   string      `xml:"xmlns,attr"`
	ID      string      `xml:"id"`
	Title   string      `xml:"title"`
	Updated string      `xml:"updated"`
	Link    []atomLink  `xml:"link"`
	Author  atomAuthor  `xml:"author"`
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr,omitempty"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

type atomEntry struct {
	ID         string     `xml:"id"`
	Title      string     `xml:"title"`
	Updated    string     `xml:"updated"`
	Published  string     `xml:"published"`
	Link       atomLink   `xml:"link"`
	Summary    string     `xml:"summary"`
	Category   *atomCategory `xml:"category,omitempty"`
	AuthorName string     `xml:"author>name,omitempty"`
}

type atomCategory struct {
	Term string `xml:"term,attr"`
}

type sitemapDocument struct {
	XMLName xml.Name      `xml:"urlset"`
	Xmlns   string        `xml:"xmlns,attr"`
	URLs    []sitemapItem `xml:"url"`
}

type sitemapItem struct {
	Loc        string `xml:"loc"`
	LastMod    string `xml:"lastmod,omitempty"`
	ChangeFreq string `xml:"changefreq,omitempty"`
	Priority   string `xml:"priority,omitempty"`
}

// ArticlesRSS is the classic feed a reader adds to Feedly.
func (h *Handlers) ArticlesRSS(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.content.Posts(r.Context(), limitFrom(r))
	if err != nil {
		return err
	}

	channel := rssChannel{
		Title:       "Panorama Kraju — wiadomości",
		Link:        h.siteURL,
		Description: "Najnowsze wiadomości z całej Polski: lokalne, sprawdzone, bez szumu.",
		Language:    "pl-PL",
		LastBuild:   time.Now().UTC().Format(time.RFC1123Z),
		AtomLink:    "http://www.w3.org/2005/Atom",
		SelfLink:    h.siteURL + "/rss/artykuly.xml",
		Items:       make([]rssItem, 0, len(posts)),
	}
	for _, post := range posts {
		item := rssItem{
			Title:       post.Title,
			Link:        h.siteURL + "/artykuly/" + post.Slug,
			GUID:        h.siteURL + "/artykuly/" + post.Slug,
			Description: post.Summary,
			PubDate:     post.PublishedAt,
			Category:    post.Category,
		}
		if post.ImageURL != "" {
			item.Enclosure = &rssEnclosure{URL: post.ImageURL, Type: "image/jpeg"}
		}
		channel.Items = append(channel.Items, item)
	}

	writeXML(w, rssContentType, rssDocument{Version: "2.0", Channel: channel})
	return nil
}

// ArticlesAtom is the same list in Atom, which keeps the update time per entry.
func (h *Handlers) ArticlesAtom(w http.ResponseWriter, r *http.Request) error {
	posts, err := h.content.Posts(r.Context(), limitFrom(r))
	if err != nil {
		return err
	}

	document := atomDocument{
		Xmlns:   "http://www.w3.org/2005/Atom",
		ID:      h.siteURL + "/",
		Title:   "Panorama Kraju — wiadomości",
		Updated: time.Now().UTC().Format(time.RFC3339),
		Link: []atomLink{
			{Rel: "self", Href: h.siteURL + "/atom/artykuly.xml", Type: atomContentType},
			{Rel: "alternate", Href: h.siteURL, Type: "text/html"},
		},
		Author:  atomAuthor{Name: "Redakcja Panoramy Kraju"},
		Entries: make([]atomEntry, 0, len(posts)),
	}
	for _, post := range posts {
		document.Entries = append(document.Entries, atomEntry{
			ID:         h.siteURL + "/artykuly/" + post.Slug,
			Title:      post.Title,
			Updated:    post.PublishedAt,
			Published:  post.PublishedAt,
			Link:       atomLink{Rel: "alternate", Href: h.siteURL + "/artykuly/" + post.Slug, Type: "text/html"},
			Summary:    post.Summary,
			Category:   &atomCategory{Term: post.Category},
			AuthorName: post.Author,
		})
	}

	writeXML(w, atomContentType, document)
	return nil
}

// OffersRSS is the marketplace feed: the newest active offers.
func (h *Handlers) OffersRSS(w http.ResponseWriter, r *http.Request) error {
	offers, err := h.content.Offers(r.Context(), limitFrom(r))
	if err != nil {
		return err
	}

	channel := rssChannel{
		Title:       "Panorama Kraju — ogłoszenia",
		Link:        h.siteURL + "/ads",
		Description: "Najnowsze ogłoszenia z całej Polski: sprzedam, kupię, oddam.",
		Language:    "pl-PL",
		LastBuild:   time.Now().UTC().Format(time.RFC1123Z),
		AtomLink:    "http://www.w3.org/2005/Atom",
		SelfLink:    h.siteURL + "/rss/ogloszenia.xml",
		Items:       make([]rssItem, 0, len(offers)),
	}
	for _, offer := range offers {
		link := h.siteURL + "/ads/" + offer.ID
		channel.Items = append(channel.Items, rssItem{
			Title:       offer.Title,
			Link:        link,
			GUID:        link,
			Description: offer.Summary,
			PubDate:     offer.CreatedAt,
			Category:    offer.Category,
		})
	}

	writeXML(w, rssContentType, rssDocument{Version: "2.0", Channel: channel})
	return nil
}

type podcastDocument struct {
	XMLName xml.Name      `xml:"rss"`
	Version string        `xml:"version,attr"`
	Xmlns   string        `xml:"xmlns:itunes,attr"`
	Channel podcastChannel `xml:"channel"`
}

type podcastChannel struct {
	Title       string        `xml:"title"`
	Link        string        `xml:"link"`
	Description string        `xml:"description"`
	Language    string        `xml:"language"`
	Image       podcastImage  `xml:"itunes:image"`
	Author      string        `xml:"itunes:author"`
	Category    string        `xml:"itunes:category>itunes:category,attr"`
	Items       []podcastItem `xml:"item"`
}

type podcastImage struct {
	Href string `xml:"href,attr"`
}

type podcastItem struct {
	Title       string      `xml:"title"`
	Description string      `xml:"description"`
	PubDate     string      `xml:"pubDate"`
	GUID        string      `xml:"guid"`
	Duration    int         `xml:"itunes:duration,omitempty"`
	Enclosure   rssEnclosure `xml:"enclosure"`
}

// SeriesRSS is the podcast feed a reader pastes into their podcast app: one
// episode per item, with the audio as the enclosure.
func (h *Handlers) SeriesRSS(w http.ResponseWriter, r *http.Request) error {
	slug := strings.TrimSpace(httpx.PathParam(r, "slug"))
	item, err := h.series.BySlug(r.Context(), slug, "")
	if errors.Is(err, repo.ErrSeriesNotFound) {
		return httpx.NotFound("Nie znaleziono programu")
	}
	if err != nil {
		return err
	}

	link := h.siteURL + "/programy/" + item.Slug
	channel := podcastChannel{
		Title:       item.Title,
		Link:        link,
		Description: item.Description,
		Language:    "pl-PL",
		Author:      "Redakcja Panoramy Kraju",
		Image:       podcastImage{Href: valueOr(deref(item.CoverURL), h.siteURL+"/logo-512.png")},
		Category:    "News",
		Items:       make([]podcastItem, 0, len(item.Episodes)),
	}
	for _, episode := range item.Episodes {
		channel.Items = append(channel.Items, podcastItem{
			Title:       episode.Title,
			Description: episode.Summary,
			PubDate:     episode.PublishedAt.UTC().Format(time.RFC1123Z),
			GUID:        h.siteURL + "/artykuly/" + episode.Slug,
			Duration:    episode.MediaDuration,
			Enclosure: rssEnclosure{
				URL:    episode.MediaURL,
				Type:   enclosureType(string(episode.MediaKind), episode.MediaURL),
				Length: "0",
			},
		})
	}

	writeXML(w, rssContentType, podcastDocument{Version: "2.0", Xmlns: "http://www.itunes.com/dtds/podcast-1.0.dtd", Channel: channel})
	return nil
}

func enclosureType(kind, url string) string {
	switch {
	case kind == "VIDEO":
		return "video/mp4"
	case strings.HasSuffix(url, ".m4a"):
		return "audio/mp4"
	default:
		return "audio/mpeg"
	}
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// Sitemap is built from the database: articles, offers, businesses, authors and
// topics, each with its own last modification.
func (h *Handlers) Sitemap(w http.ResponseWriter, r *http.Request) error {
	entries, err := h.content.SitemapEntries(r.Context(), sitemapLimit)
	if err != nil {
		return err
	}

	document := sitemapDocument{
		Xmlns: "http://www.sitemaps.org/schemas/sitemap/0.9",
		URLs:  make([]sitemapItem, 0, len(entries)+8),
	}
	for _, static := range staticPages {
		document.URLs = append(document.URLs, sitemapItem{
			Loc: h.siteURL + static.path, ChangeFreq: static.changeFreq, Priority: static.priority,
		})
	}
	for _, entry := range entries {
		document.URLs = append(document.URLs, sitemapItem{
			Loc:        h.siteURL + entry.Path,
			LastMod:    entry.LastMod,
			ChangeFreq: entry.ChangeFreq,
			Priority:   entry.Priority,
		})
	}

	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=600")
	_, _ = w.Write([]byte(xml.Header))
	encoder := xml.NewEncoder(w)
	if err := encoder.Encode(document); err != nil {
		return err
	}
	return encoder.Flush()
}

// Robots keeps crawlers out of the panels and points them at the sitemap.
func (h *Handlers) Robots(w http.ResponseWriter, r *http.Request) error {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(`User-agent: *
Allow: /
Disallow: /api/
Disallow: /user
Disallow: /editor
Disallow: /red
Disallow: /newsletter/

Sitemap: ` + h.siteURL + `/sitemap.xml
Host: ` + h.siteURL + `
`))
	return nil
}

type staticPage struct {
	path       string
	changeFreq string
	priority   string
}

var staticPages = []staticPage{
	{"/", "hourly", "1.0"},
	{"/ads", "hourly", "0.9"},
	{"/katalog-firm", "daily", "0.8"},
	{"/wydarzenia", "daily", "0.7"},
	{"/programy", "daily", "0.7"},
	{"/wideo", "daily", "0.7"},
	{"/mapa", "hourly", "0.7"},
	{"/categories", "weekly", "0.6"},
	{"/o-nas", "monthly", "0.4"},
	{"/kontakt", "monthly", "0.4"},
	{"/regulamin", "monthly", "0.3"},
	{"/polityka-prywatnosci", "monthly", "0.3"},
}

func writeXML(w http.ResponseWriter, contentType string, document any) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(xml.Header))
	encoder := xml.NewEncoder(w)
	encoder.Indent("", "  ")
	if err := encoder.Encode(document); err == nil {
		_ = encoder.Flush()
	}
}

// limitFrom reads ?limit=, keeping it inside the feed bounds.
func limitFrom(r *http.Request) int {
	value, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("limit")))
	if err != nil || value <= 0 {
		return feedLimit
	}
	if value > feedLimit {
		return feedLimit
	}
	return value
}

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}
