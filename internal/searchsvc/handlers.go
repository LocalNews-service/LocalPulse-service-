package searchsvc

import (
	"net/http"
	"strings"

	"github.com/localpulse/service/internal/httpx"
	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	groupLimit   = 10
	cityLimit    = 8
	suggestLimit = 8
)

type Handlers struct {
	search *repo.Search
}

func NewHandlers(search *repo.Search) *Handlers {
	return &Handlers{search: search}
}

func (h *Handlers) Search(w http.ResponseWriter, r *http.Request) error {
	phrase := repo.NormalizePhrase(r.URL.Query().Get("q"))
	result := model.SearchResult{
		Query:      phrase,
		Posts:      []model.SearchHit{},
		Ads:        []model.SearchHit{},
		Businesses: []model.SearchHit{},
		Cities:     []string{},
	}
	if !repo.SearchablePhrase(phrase) {
		httpx.WriteJSON(w, http.StatusOK, result)
		return nil
	}

	var firstErr error
	if posts, err := h.search.Posts(r.Context(), phrase, groupLimit); err != nil {
		firstErr = err
	} else {
		result.Posts = posts
	}
	if ads, err := h.search.Ads(r.Context(), phrase, groupLimit); err != nil && firstErr == nil {
		firstErr = err
	} else if err == nil {
		result.Ads = ads
	}
	if businesses, err := h.search.Businesses(r.Context(), phrase, groupLimit); err != nil && firstErr == nil {
		firstErr = err
	} else if err == nil {
		result.Businesses = businesses
	}
	if cities, err := h.search.Cities(r.Context(), phrase, cityLimit); err != nil && firstErr == nil {
		firstErr = err
	} else if err == nil {
		result.Cities = cities
	}
	if firstErr != nil {
		return firstErr
	}

	result.Total = len(result.Posts) + len(result.Ads) + len(result.Businesses)
	httpx.WriteJSON(w, http.StatusOK, result)
	return nil
}

func (h *Handlers) Suggest(w http.ResponseWriter, r *http.Request) error {
	phrase := repo.NormalizePhrase(r.URL.Query().Get("q"))
	if !repo.SearchablePhrase(phrase) {
		httpx.WriteJSON(w, http.StatusOK, []string{})
		return nil
	}

	suggestions := make([]string, 0, suggestLimit)
	seen := make(map[string]struct{}, suggestLimit)
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" || len(suggestions) >= suggestLimit {
			return
		}
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		suggestions = append(suggestions, value)
	}

	cities, err := h.search.Cities(r.Context(), phrase, cityLimit)
	if err != nil {
		return err
	}
	for _, city := range cities {
		add(city)
	}
	posts, err := h.search.Posts(r.Context(), phrase, suggestLimit)
	if err != nil {
		return err
	}
	for _, post := range posts {
		add(post.Title)
	}
	ads, err := h.search.Ads(r.Context(), phrase, suggestLimit)
	if err != nil {
		return err
	}
	for _, ad := range ads {
		add(ad.Title)
	}

	httpx.WriteJSON(w, http.StatusOK, suggestions)
	return nil
}
