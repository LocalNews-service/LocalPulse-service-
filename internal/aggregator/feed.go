package aggregator

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/localpulse/service/internal/model"
)

const (
	fetchTimeout   = 20 * time.Second
	maxBodyBytes   = 4 << 20
	maxSummaryRune = 400
	summaryWords   = 40
)

var (
	tagRe       = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRe     = regexp.MustCompile(`\s+`)
	wordRe      = regexp.MustCompile(`[\p{L}\p{N}]+`)
	nonRuneRe   = regexp.MustCompile(`[^\p{L}\p{N}\s]+`)
	htmlEntity  = regexp.MustCompile(`&(amp|lt|gt|quot|apos|nbsp|#\d+);`)
	entityNames = map[string]string{
		"amp": "&", "lt": "<", "gt": ">", "quot": `"`, "apos": "'", "nbsp": " ",
	}
)

// Feed is the shape shared by RSS 2.0, RSS 1.0 and Atom, so one decoder covers
// every channel a source can hand over.
type Feed struct {
	XMLName xml.Name  `xml:"-"`
	Channel *rssBody  `xml:"channel"`
	Entries []rssItem `xml:"item"`
	Atom    []atomEntry `xml:"entry"`
}

type rssBody struct {
	Title string    `xml:"title"`
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string   `xml:"title"`
	Link        string   `xml:"link"`
	GUID        string   `xml:"guid"`
	Description string   `xml:"description"`
	Encoded     string   `xml:"encoded"`
	PubDate     string   `xml:"pubDate"`
	Date        string   `xml:"date"`
	Published   string   `xml:"published"`
	Updated     string   `xml:"updated"`
	Enclosure   *struct {
		URL  string `xml:"url,attr"`
		Type string `xml:"type,attr"`
	} `xml:"enclosure"`
	Media *struct {
		URL string `xml:"url,attr"`
	} `xml:"thumbnail"`
}

type atomEntry struct {
	Title     string `xml:"title"`
	Summary   string `xml:"summary"`
	Content   string `xml:"content"`
	ID        string `xml:"id"`
	Published string `xml:"published"`
	Updated   string `xml:"updated"`
	Link      []struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr"`
	} `xml:"link"`
}

// ParseFeed turns an RSS or Atom document into entries the aggregator can store.
func ParseFeed(body []byte) ([]model.AggregatedEntry, error) {
	var parsed Feed
	if err := xml.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("aggregator: nieczytelny kanał: %w", err)
	}

	items := parsed.Entries
	if parsed.Channel != nil && len(parsed.Channel.Items) > 0 {
		items = parsed.Channel.Items
	}

	entries := make([]model.AggregatedEntry, 0, len(items)+len(parsed.Atom))
	for _, item := range items {
		entries = append(entries, rssEntry(item))
	}
	for _, entry := range parsed.Atom {
		entries = append(entries, atomItem(entry))
	}

	filtered := entries[:0]
	for _, entry := range entries {
		if entry.Title != "" && entry.URL != "" {
			filtered = append(filtered, entry)
		}
	}
	return filtered, nil
}

func rssEntry(item rssItem) model.AggregatedEntry {
	link := strings.TrimSpace(item.Link)
	if link == "" {
		link = strings.TrimSpace(item.GUID)
	}

	body := firstNonEmpty(item.Encoded, item.Description)
	image := ""
	if item.Enclosure != nil && strings.HasPrefix(item.Enclosure.Type, "image/") {
		image = item.Enclosure.URL
	}
	if image == "" && item.Media != nil {
		image = item.Media.URL
	}

	return model.AggregatedEntry{
		ExternalID:  firstNonEmpty(strings.TrimSpace(item.GUID), link),
		URL:         link,
		Title:       CleanText(item.Title),
		Summary:     Summarise(body),
		Content:     CleanText(body),
		ImageURL:    image,
		PublishedAt: parseTime(firstNonEmpty(item.PubDate, item.Published, item.Updated, item.Date)),
	}
}

func atomItem(entry atomEntry) model.AggregatedEntry {
	link := ""
	for _, candidate := range entry.Link {
		if candidate.Rel == "" || candidate.Rel == "alternate" {
			link = candidate.Href
			break
		}
	}
	if link == "" && len(entry.Link) > 0 {
		link = entry.Link[0].Href
	}

	body := firstNonEmpty(entry.Content, entry.Summary)
	return model.AggregatedEntry{
		ExternalID:  firstNonEmpty(strings.TrimSpace(entry.ID), link),
		URL:         link,
		Title:       CleanText(entry.Title),
		Summary:     Summarise(body),
		Content:     CleanText(body),
		PublishedAt: parseTime(firstNonEmpty(entry.Published, entry.Updated)),
	}
}

// Summarise strips markup and keeps the first sentences, so a card never shows
// a wall of HTML.
func Summarise(raw string) string {
	text := CleanText(raw)
	if text == "" {
		return ""
	}

	words := strings.Fields(text)
	if len(words) > summaryWords {
		text = strings.Join(words[:summaryWords], " ") + "…"
	}
	if len([]rune(text)) > maxSummaryRune {
		text = string([]rune(text)[:maxSummaryRune]) + "…"
	}
	return text
}

// CleanText removes tags, entities and repeated whitespace from a feed string.
func CleanText(raw string) string {
	if raw == "" {
		return ""
	}
	text := tagRe.ReplaceAllString(raw, " ")
	text = htmlEntity.ReplaceAllStringFunc(text, func(match string) string {
		name := strings.TrimSuffix(strings.TrimPrefix(match, "&"), ";")
		if replacement, ok := entityNames[name]; ok {
			return replacement
		}
		return " "
	})
	text = strings.NewReplacer("\u00a0", " ", "\r", " ", "\n", " ", "\t", " ").Replace(text)
	return strings.TrimSpace(spaceRe.ReplaceAllString(text, " "))
}

// Fingerprint is the title reduced to its words in alphabetical order, so the
// same story rewritten by two portals lands on one key.
func Fingerprint(title string) string {
	words := tokenize(title)
	if len(words) == 0 {
		return ""
	}
	sort.Strings(words)
	sum := sha1.Sum([]byte(strings.Join(words, " ")))
	return hex.EncodeToString(sum[:])
}

// Similarity is the Jaccard overlap of two titles, 0 to 1.
func Similarity(left, right string) float64 {
	a := uniqueTokens(left)
	b := uniqueTokens(right)
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	shared := 0
	for word := range a {
		if _, ok := b[word]; ok {
			shared++
		}
	}
	union := len(a) + len(b) - shared
	if union == 0 {
		return 0
	}
	return math.Round(float64(shared)/float64(union)*1000) / 1000
}

func uniqueTokens(text string) map[string]struct{} {
	tokens := tokenize(text)
	set := make(map[string]struct{}, len(tokens))
	for _, token := range tokens {
		set[token] = struct{}{}
	}
	return set
}

var stopWords = map[string]struct{}{
	"a": {}, "i": {}, "w": {}, "we": {}, "z": {}, "ze": {}, "na": {}, "do": {}, "o": {}, "od": {},
	"po": {}, "za": {}, "przez": {}, "nie": {}, "to": {}, "się": {}, "jest": {}, "są": {}, "oraz": {},
	"dla": {}, "jak": {}, "ale": {}, "że": {}, "już": {}, "tak": {}, "the": {}, "and": {}, "of": {},
	"in": {}, "on": {},
}

func tokenize(text string) []string {
	lowered := strings.ToLower(nonRuneRe.ReplaceAllString(CleanText(text), " "))
	raw := wordRe.FindAllString(lowered, -1)
	words := make([]string, 0, len(raw))
	for _, word := range raw {
		if len([]rune(word)) < 3 {
			continue
		}
		if _, skip := stopWords[word]; skip {
			continue
		}
		words = append(words, word)
	}
	return words
}

func parseTime(raw string) time.Time {
	value := strings.TrimSpace(raw)
	if value == "" {
		return time.Now().UTC()
	}

	layouts := []string{
		time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822,
		time.RFC3339, "2006-01-02T15:04:05Z0700", "2006-01-02 15:04:05",
		"Mon, 2 Jan 2006 15:04:05 -0700", "2006-01-02",
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC()
		}
	}
	return time.Now().UTC()
}

// SourceEndpoint is what a fetcher needs: where to go and what it may take.
type SourceEndpoint struct {
	Kind    model.SourceKind
	URL     string
	APIKey  string
	Headers map[string]string
}

// Fetch downloads one source and returns its entries, capped by the source's
// own per-cycle limit.
func Fetch(client *http.Client, endpoint SourceEndpoint, limit int) ([]model.AggregatedEntry, error) {
	if strings.TrimSpace(endpoint.URL) == "" {
		return nil, errors.New("aggregator: źródło bez adresu")
	}
	if client == nil {
		client = &http.Client{Timeout: fetchTimeout}
	}

	request, err := http.NewRequest(http.MethodGet, endpoint.URL, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "PanoramaKraju-Aggregator/1.0 (+https://panoramakraju.pl)")
	request.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, application/json;q=0.9, */*;q=0.5")
	if endpoint.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+endpoint.APIKey)
	}
	for name, value := range endpoint.Headers {
		request.Header.Set(name, value)
	}

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	if response.StatusCode >= 400 {
		return nil, fmt.Errorf("aggregator: %s odpowiedział %d", endpoint.URL, response.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes))
	if err != nil {
		return nil, err
	}

	var entries []model.AggregatedEntry
	if endpoint.Kind == model.SourceAPI {
		entries, err = decodeJSONItems(body)
	} else {
		entries, err = ParseFeed(body)
	}
	if err != nil {
		return nil, err
	}

	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}
