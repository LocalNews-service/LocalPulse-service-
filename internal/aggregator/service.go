package aggregator

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/localpulse/service/internal/model"
	"github.com/localpulse/service/internal/repo"
)

const (
	cycleInterval     = 5 * time.Minute
	cycleTimeout      = 4 * time.Minute
	similarityDays    = 3
	sourceWorkers     = 4
	aggregatorCategorySlug = "wiadomosci"
	minLocalityNameLength  = 4
)

// Publisher is the narrow part of the posts repository the pipeline needs.
type Publisher interface {
	Create(ctx context.Context, input repo.CreatePostInput) (string, error)
}

// Settings says whether the cycle may publish on its own and under whose name.
type Settings struct {
	Enabled           bool
	AutoPublish       bool
	AutoPublishTrust  []model.SourceTrust
	AuthorID          string
	DefaultCategoryID string
	DefaultLocality   string
}

// Service pulls every active source, deduplicates what it finds and hands the
// results either to the desk or straight to the site.
type Service struct {
	store     *repo.Aggregator
	posts     Publisher
	content   *repo.Content
	settings  Settings
	client    *http.Client
	mu        sync.Mutex
	running   bool
	lastCycle time.Time
}

func NewService(store *repo.Aggregator, posts Publisher, content *repo.Content, settings Settings) *Service {
	return &Service{
		store:    store,
		posts:    posts,
		content:  content,
		settings: settings,
		client:   &http.Client{Timeout: fetchTimeout},
	}
}

// Start runs the first cycle after a short warm-up and then every five minutes
// until the context ends.
func (s *Service) Start(ctx context.Context) {
	if !s.settings.Enabled {
		log.Printf("agregator: wyłączony (AGGREGATOR_ENABLED=false)")
		return
	}

	go func() {
		timer := time.NewTimer(20 * time.Second)
		defer timer.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				s.RunCycle(ctx)
				timer.Reset(cycleInterval)
			}
		}
	}()
}

// RunCycle is one pass over the sources. A second call while one is running is
// refused, so a slow source never stacks cycles.
func (s *Service) RunCycle(ctx context.Context) model.AggregatorRun {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return model.AggregatorRun{Note: "poprzedni cykl jeszcze trwa"}
	}
	s.running = true
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		s.running = false
		s.lastCycle = time.Now()
		s.mu.Unlock()
	}()

	cycleCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cycleTimeout)
	defer cancel()

	run := model.AggregatorRun{}
	runID, err := s.store.StartRun(cycleCtx)
	if err != nil {
		log.Printf("agregator: nie zapisano startu cyklu: %v", err)
		return run
	}
	run.ID = runID

	sources, err := s.store.DueSources(cycleCtx, 40)
	if err != nil {
		log.Printf("agregator: nie pobrano źródeł: %v", err)
		return run
	}

	recent, err := s.store.RecentTitles(cycleCtx, similarityDays)
	if err != nil {
		recent = nil
	}

	known, err := s.content.Localities(cycleCtx)
	if err != nil {
		log.Printf("agregator: nie wczytano miejscowości: %v", err)
		known = nil
	}

	var mu sync.Mutex
	seen := make([]string, len(recent))
	copy(seen, recent)

	slots := make(chan model.NewsSource)
	workersDone := make(chan struct{})
	var workers sync.WaitGroup
	for index := 0; index < sourceWorkers; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for source := range slots {
				result := s.pullSource(cycleCtx, source, known, &mu, &seen)
				mu.Lock()
				run.Sources++
				run.Fetched += result.fetched
				run.Stored += result.stored
				run.Duplicates += result.duplicates
				run.AutoPublished += result.published
				if result.err != "" {
					run.Errors++
				}
				mu.Unlock()
			}
		}()
	}

	go func() {
		for _, source := range sources {
			slots <- source
		}
		close(slots)
		workers.Wait()
		close(workersDone)
	}()

	select {
	case <-workersDone:
	case <-cycleCtx.Done():
		run.Note = "cykl przerwany po przekroczeniu czasu"
	}

	if err := s.store.FinishRun(context.WithoutCancel(ctx), run); err != nil {
		log.Printf("agregator: nie zapisano cyklu: %v", err)
	}

	log.Printf("agregator: cykl zakończony — źródeł %d, pobrano %d, zapisano %d, duplikatów %d, opublikowano %d, błędów %d, miejscowości %d",
		run.Sources, run.Fetched, run.Stored, run.Duplicates, run.AutoPublished, run.Errors, len(known))
	return run
}

type pullResult struct {
	fetched    int
	stored     int
	duplicates int
	published  int
	err        string
}

func (s *Service) pullSource(ctx context.Context, source model.NewsSource, known []model.Locality,
	mu *sync.Mutex, seen *[]string) pullResult {
	result := pullResult{}
	endpoint := SourceEndpoint{Kind: source.Kind, URL: source.URL, APIKey: source.APIKey}

	entries, err := Fetch(s.client, endpoint, source.MaxPerCycle)
	if err != nil {
		result.err = err.Error()
		_ = s.store.MarkSource(ctx, source.ID, "ERROR", trimError(err.Error()), 0, 0)
		return result
	}
	result.fetched = len(entries)

	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ExternalID)
	}
	existing, err := s.store.ExistingExternal(ctx, source.ID, ids)
	if err != nil {
		result.err = err.Error()
		return result
	}

	for _, entry := range entries {
		if _, ok := existing[entry.ExternalID]; ok {
			if s.settings.AutoPublish && s.canPublish(source.Trust) {
				if id, err := s.store.ItemByExternal(ctx, source.ID, entry.ExternalID); err == nil && id != "" {
					if _, err := s.Publish(ctx, id, "", true); err != nil {
						log.Printf("agregator: nie opublikowano %q ze źródła %s: %v", entry.Title, source.Slug, err)
					} else {
						result.published++
					}
				}
			}
			continue
		}
		if entry.PublishedAt.IsZero() {
			entry.PublishedAt = time.Now().UTC()
		}

		byDesk := IsDeskSource(source)
		mu.Lock()
		verdict := Judge(entry.Title, *seen, byDesk)
		if !verdict.Duplicate {
			*seen = append(*seen, entry.Title)
		}
		mu.Unlock()

		item := model.AggregatedItem{
			SourceID:    source.ID,
			ExternalID:  entry.ExternalID,
			URL:         entry.URL,
			Title:       entry.Title,
			Summary:     entry.Summary,
			Content:     entry.Content,
			ImageURL:    entry.ImageURL,
			PublishedAt: entry.PublishedAt,
			Fingerprint: Fingerprint(entry.Title),
			Similarity:  verdict.Similarity,
			Status:      model.AggregatedPending,
			CategoryID:  source.DefaultCategoryID,
		}
		if source.Trust == model.TrustOwn {
			item.Status = model.AggregatedApproved
		}
		if verdict.Duplicate {
			item.Status = model.AggregatedDuplicate
		}
		if source.DefaultLocalitySlug != nil {
			slug := *source.DefaultLocalitySlug
			item.LocalitySlug = &slug
		}
		if slug := s.namedLocality(known, entry.Title); slug != "" {
			item.LocalitySlug = &slug
		}
		if !source.AllowFullText && source.Trust != model.TrustOwn {
			item.Content = entry.Summary
		}

		id, err := s.store.SaveItem(ctx, item)
		if err != nil {
			result.err = err.Error()
			continue
		}
		if id == "" {
			adopted, err := s.store.ItemByExternal(ctx, source.ID, item.ExternalID)
			if err != nil || adopted == "" {
				continue
			}
			id = adopted
			if s.settings.AutoPublish && s.canPublish(source.Trust) {
				if _, err := s.Publish(ctx, id, "", true); err != nil {
					log.Printf("agregator: nie opublikowano %q ze źródła %s: %v", item.Title, source.Slug, err)
				} else {
					result.published++
				}
			}
			continue
		}
		result.stored++
		log.Printf("agregator: zapisano %q ze źródła %s, status %s", item.Title, source.Slug, item.Status)

		if item.Status == model.AggregatedDuplicate {
			result.duplicates++
			continue
		}
		if s.settings.AutoPublish && s.canPublish(source.Trust) {
			if _, err := s.Publish(ctx, id, "", true); err != nil {
				log.Printf("agregator: nie opublikowano %q ze źródła %s: %v", item.Title, source.Slug, err)
			} else {
				result.published++
			}
		}
	}

	status := "OK"
	_ = s.store.MarkSource(ctx, source.ID, status, "", result.fetched, result.published)
	return result
}

func (s *Service) canPublish(trust model.SourceTrust) bool {
	for _, allowed := range s.settings.AutoPublishTrust {
		if allowed == trust {
			return true
		}
	}
	return false
}

// Publish turns one aggregated article into a post, always linking back to the
// source, which is what the licence asks for.
func (s *Service) Publish(ctx context.Context, itemID, reviewerID string, automatic bool) (string, error) {
	item, err := s.store.Item(ctx, itemID)
	if err != nil {
		return "", err
	}
	if item.PostID != nil && *item.PostID != "" {
		return *item.PostID, nil
	}

	source, err := s.store.SourceByID(ctx, item.SourceID)
	if err != nil {
		return "", err
	}

	categoryID := s.resolveCategory(ctx, item, source)

	summary := item.Summary
	if summary == "" {
		summary = Summarise(item.Content)
	}

	place := s.resolvePlace(ctx, item, source)

	postID, err := s.posts.Create(ctx, repo.CreatePostInput{
		AuthorID:     s.resolveAuthor(ctx),
		Title:        item.Title,
		Summary:      summary,
		Content:      bodyWithSource(item, source),
		CategoryID:   categoryID,
		Severity:     "medium",
		Location:     place.Label,
		Lat:          place.Lat,
		Lng:          place.Lng,
		Timeline:     nil,
		LocalitySlug: place.Slugs,
	})
	if err != nil {
		return "", err
	}

	if err := s.store.MarkPublished(ctx, item.ID, postID, reviewerID); err != nil {
		return postID, err
	}
	if err := s.store.MarkSource(ctx, source.ID, "OK", "", 0, 1); err != nil {
		log.Printf("agregator: nie zaktualizowano licznika źródła: %v", err)
	}
	_ = automatic
	return postID, nil
}

func bodyWithSource(item model.AggregatedItem, source model.NewsSource) string {
	text := strings.TrimSpace(item.Content)
	if text == "" {
		text = strings.TrimSpace(item.Summary)
	}

	credit := "\n\nŹródło: " + source.Name
	if source.Homepage != "" {
		credit += " (" + source.Homepage + ")"
	}
	if item.URL != "" {
		credit += " — " + item.URL
	}
	return text + credit
}

// ErrDeskSource says a source is the newsroom's own record rather than a feed:
// it has no address to fetch, and asking would only produce a failure every cycle.
var ErrDeskSource = errors.New("agregator: to źródło redakcji, nie kanał do pobierania")

// place is where a published article sits on the map: its locality, the label
// the site shows and the coordinates the national map needs.
type place struct {
	Slugs []string
	Label string
	Lat   float64
	Lng   float64
}

// resolvePlace finds the locality of an aggregated article. Feeds rarely carry
// coordinates, so the article takes the town named in its title, then the one
// named in its lead, then the source's own town. An article without any of
// these keeps empty coordinates, which keeps it off the map instead of dropping
// it in a made-up spot.
func (s *Service) resolvePlace(ctx context.Context, item model.AggregatedItem, source model.NewsSource) place {
	known, err := s.content.Localities(ctx)
	if err != nil {
		return place{}
	}

	if slug := s.namedLocality(known, item.Title); slug != "" {
		return placeFor(known, slug)
	}
	if slug := s.namedLocality(known, item.Summary); slug != "" {
		return placeFor(known, slug)
	}

	preferred := make([]string, 0, 3)
	if item.LocalitySlug != nil {
		preferred = append(preferred, *item.LocalitySlug)
	}
	if source.DefaultLocalitySlug != nil {
		preferred = append(preferred, *source.DefaultLocalitySlug)
	}
	preferred = append(preferred, s.settings.DefaultLocality)

	for _, candidate := range preferred {
		if strings.TrimSpace(candidate) == "" {
			continue
		}
		for _, locality := range known {
			if locality.Slug == candidate {
				return placeFor(known, candidate)
			}
		}
	}
	return place{}
}

// namedLocality returns the first locality the text mentions. The portal's own
// localities come first; a bigger site with a full gazetteer can be added to
// model.LocalityCoordinates and the same lookup picks it up.
func (s *Service) namedLocality(known []model.Locality, text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	haystack := " " + strings.ToLower(text) + " "

	for _, locality := range known {
		for _, name := range append([]string{locality.Label}, locality.Aliases...) {
			needle := strings.ToLower(strings.TrimSpace(name))
			if len(needle) < minLocalityNameLength {
				continue
			}
			if mentionsPlace(haystack, needle) {
				return locality.Slug
			}
		}
	}
	return ""
}

// mentionsPlace matches a town name at a word start and then allows the Polish
// endings a real sentence adds: "Biłgoraj", "w Biłgoraju", "pod Frampolem".
// Matching the bare stem would hit "Goraj" inside "Gorajec", so every further
// letter has to belong to a known ending.
func mentionsPlace(haystack, needle string) bool {
	for start := 0; ; {
		index := strings.Index(haystack[start:], " "+needle)
		if index < 0 {
			return false
		}
		rest := haystack[start+index+1+len(needle):]
		if hasLocalityEnding(rest) {
			return true
		}
		start += index + 1
	}
}

// localityEndings are the inflected forms a town name takes in Polish copy.
var localityEndings = []string{
	"", "a", "e", "i", "u", "y", "ia", "iu", "iem", "em", "om", "ach", "ami", "ów", "owa", "owie",
}

func hasLocalityEnding(rest string) bool {
	if rest == "" {
		return true
	}
	if !isLetterRune(firstRune(rest)) {
		return true
	}
	for _, ending := range localityEndings {
		if ending == "" || !strings.HasPrefix(rest, ending) {
			continue
		}
		after := rest[len(ending):]
		if after == "" || !isLetterRune(firstRune(after)) {
			return true
		}
	}
	return false
}

func firstRune(text string) rune {
	for _, value := range text {
		return value
	}
	return 0
}

func isLetterRune(value rune) bool {
	return unicode.IsLetter(value)
}

// placeFor is the map position of one locality, or an empty place when the
// portal has no coordinates for it.
func placeFor(known []model.Locality, slug string) place {
	coords, ok := model.LocalityCoordinates[slug]
	if !ok {
		return place{}
	}
	for _, locality := range known {
		if locality.Slug == slug {
			return place{Slugs: []string{slug}, Label: locality.Label, Lat: coords[0], Lng: coords[1]}
		}
	}
	return place{}
}

// resolveAuthor makes sure the post has a real author, so the article page shows
// a name instead of an empty byline. The configured account wins; otherwise the
// first editor on the site is credited, and the post stays authorless only when
// nobody has an editorial account yet.
func (s *Service) resolveAuthor(ctx context.Context) string {
	if strings.TrimSpace(s.settings.AuthorID) != "" {
		return s.settings.AuthorID
	}

	var id string
	err := s.store.Pool().QueryRow(ctx, `
		SELECT id FROM "User" WHERE role = 'EDITOR' ORDER BY "createdAt" ASC LIMIT 1`).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}

// resolveCategory picks the category for a new post: the item's own, then the
// source's default, then the portal's configured one and, when none of them
// exists, the first category the site has. A missing category must never stop a
// cycle, so the fallback is a real lookup rather than a guess.
func (s *Service) resolveCategory(ctx context.Context, item model.AggregatedItem, source model.NewsSource) string {
	candidates := make([]string, 0, 3)
	if item.CategoryID != nil {
		candidates = append(candidates, *item.CategoryID)
	}
	if source.DefaultCategoryID != nil {
		candidates = append(candidates, *source.DefaultCategoryID)
	}
	candidates = append(candidates, s.settings.DefaultCategoryID)

	categories, err := s.content.Categories(ctx)
	if err != nil {
		return ""
	}

	for _, candidate := range candidates {
		if strings.TrimSpace(candidate) == "" {
			continue
		}
		for _, category := range categories {
			if category.ID == candidate || category.Slug == candidate {
				return category.ID
			}
		}
	}
	if len(categories) > 0 {
		return categories[0].ID
	}
	return ""
}

// TestSource pulls one source without touching the queue, so a redaktor adding a
// channel finds out straight away whether the address and the licence work.
func (s *Service) TestSource(ctx context.Context, sourceID string) (int, string, error) {
	source, err := s.store.SourceByID(ctx, sourceID)
	if err != nil {
		return 0, "", err
	}
	if IsDeskSource(source) {
		return 0, "", ErrDeskSource
	}

	entries, err := Fetch(s.client, SourceEndpoint{Kind: source.Kind, URL: source.URL, APIKey: source.APIKey},
		source.MaxPerCycle)
	if err != nil {
		_ = s.store.MarkSource(ctx, source.ID, "ERROR", trimError(err.Error()), 0, 0)
		return 0, trimError(err.Error()), nil
	}

	sample := ""
	if len(entries) > 0 {
		sample = entries[0].Title
	}
	_ = s.store.MarkSource(ctx, source.ID, "OK", "", 0, 0)
	return len(entries), sample, nil
}

// CheckDesk runs the same deduplication for a piece typed into the panel, so a
// redaktor sees the clash before publishing instead of after.
func (s *Service) CheckDesk(ctx context.Context, title string) (Verdict, error) {
	known, err := s.store.PostTitles(ctx, similarityDays)
	if err != nil {
		return Verdict{}, err
	}
	return Judge(title, known, true), nil
}

// EnsureSources creates the newsroom's own source and the editorial category the
// aggregator publishes into, so a fresh install has somewhere to put material
// without anybody configuring it by hand.
func (s *Service) EnsureSources(ctx context.Context) error {
	if _, err := s.store.DeskSource(ctx); err != nil {
		return err
	}

	var exists bool
	if err := s.store.Pool().QueryRow(ctx, `
		SELECT EXISTS (SELECT 1 FROM "Category" WHERE slug = $1)`, aggregatorCategorySlug).Scan(&exists); err != nil {
		return err
	}
	if exists {
		return nil
	}

	_, err := s.store.Pool().Exec(ctx, `
		INSERT INTO "Category" (id, slug, label, "sortOrder")
		VALUES (gen_random_uuid()::text, $1, 'Wiadomości', 0)
		ON CONFLICT (slug) DO NOTHING`, aggregatorCategorySlug)
	return err
}

// RecordDesk puts a post written in the panel into the queue as an approved
// item, so the next cycle treats it as material the site already has.
func (s *Service) RecordDesk(ctx context.Context, postID, title, summary, content, categoryID, locality string) error {
	source, err := s.store.DeskSource(ctx)
	if err != nil {
		return err
	}

	item := model.AggregatedItem{
		SourceID:    source.ID,
		ExternalID:  postID,
		URL:         "/artykuly/" + postID,
		Title:       title,
		Summary:     Summarise(summary),
		Content:     content,
		PublishedAt: time.Now().UTC(),
		Fingerprint: Fingerprint(title),
		Status:      model.AggregatedApproved,
		PostID:      &postID,
	}
	if categoryID != "" {
		value := categoryID
		item.CategoryID = &value
	}
	if locality != "" {
		value := locality
		item.LocalitySlug = &value
	}

	_, err = s.store.SaveItem(ctx, item)
	return err
}

func trimError(message string) string {
	trimmed := strings.TrimSpace(message)
	if len([]rune(trimmed)) > 300 {
		return string([]rune(trimmed)[:300])
	}
	return trimmed
}
