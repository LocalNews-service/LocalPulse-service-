package aggregator

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/localpulse/service/internal/model"
)

// apiEnvelope covers the wrappers news APIs like to put around their list:
// a bare array, {"articles": [...]}, {"items": [...]}, {"data": [...]}.
type apiEnvelope struct {
	Articles []apiArticle `json:"articles"`
	Items    []apiArticle `json:"items"`
	Data     []apiArticle `json:"data"`
	Results  []apiArticle `json:"results"`
}

type apiArticle struct {
	ID          string          `json:"id"`
	UUID        string          `json:"uuid"`
	URL         string          `json:"url"`
	Link        string          `json:"link"`
	Title       string          `json:"title"`
	Headline    string          `json:"headline"`
	Summary     string          `json:"summary"`
	Description string          `json:"description"`
	Content     string          `json:"content"`
	Body        string          `json:"body"`
	Text        string          `json:"text"`
	ImageURL    string          `json:"imageUrl"`
	Image       string          `json:"image"`
	PublishedAt string          `json:"publishedAt"`
	Published   string          `json:"published"`
	Date        string          `json:"date"`
	Raw         json.RawMessage `json:"published_at"`
}

func decodeJSONItems(payload []byte) ([]model.AggregatedEntry, error) {
	trimmed := payload
	for len(trimmed) > 0 && (trimmed[0] == ' ' || trimmed[0] == '\n' || trimmed[0] == '\r' || trimmed[0] == '\t') {
		trimmed = trimmed[1:]
	}
	if len(trimmed) == 0 {
		return nil, errors.New("aggregator: puste ciało odpowiedzi API")
	}

	if trimmed[0] == '[' {
		var list []apiArticle
		if err := json.Unmarshal(trimmed, &list); err != nil {
			return nil, err
		}
		return toEntries(list), nil
	}

	var envelope apiEnvelope
	if err := json.Unmarshal(trimmed, &envelope); err != nil {
		return nil, err
	}

	list := envelope.Articles
	if len(list) == 0 {
		list = envelope.Items
	}
	if len(list) == 0 {
		list = envelope.Data
	}
	if len(list) == 0 {
		list = envelope.Results
	}
	return toEntries(list), nil
}

func toEntries(list []apiArticle) []model.AggregatedEntry {
	entries := make([]model.AggregatedEntry, 0, len(list))
	for _, article := range list {
		link := firstNonEmpty(article.URL, article.Link)
		title := CleanText(firstNonEmpty(article.Title, article.Headline))
		if title == "" || link == "" {
			continue
		}

		body := firstNonEmpty(article.Content, article.Body, article.Text, article.Summary, article.Description)
		entries = append(entries, model.AggregatedEntry{
			ExternalID:  firstNonEmpty(article.ID, article.UUID, link),
			URL:         link,
			Title:       title,
			Summary:     Summarise(firstNonEmpty(article.Summary, article.Description, body)),
			Content:     CleanText(body),
			ImageURL:    firstNonEmpty(article.ImageURL, article.Image),
			PublishedAt: parseTime(firstNonEmpty(article.PublishedAt, article.Published, article.Date, rawString(article.Raw))),
		})
	}
	return entries
}

func rawString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text
	}
	var stamp time.Time
	if err := json.Unmarshal(raw, &stamp); err == nil {
		return stamp.Format(time.RFC3339)
	}
	return ""
}
