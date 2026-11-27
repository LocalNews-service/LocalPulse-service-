package aggregator

import (
	"strings"

	"github.com/localpulse/service/internal/model"
)

// SimilarityLimit is how close two titles have to be before one of them counts
// as the same story.
const SimilarityLimit = 0.6

// DedupeThreshold is the bar an item must clear to be held back as a duplicate.
// Material written or uploaded by the desk gets a higher bar, so a redaktor can
// always publish their own piece even when it resembles a wire story.
const (
	DedupeThreshold  = SimilarityLimit
	ManualThreshold = 0.9
)

// Verdict is the deduplication decision for one item.
type Verdict struct {
	Duplicate  bool
	Similarity float64
	Twin       string
	Threshold  float64
}

// ThresholdFor picks the bar for one item: material entered by hand in the panel
// gets the higher one, so a redaktor's own piece is not swallowed by a similar
// wire story, while feeds are held to the normal bar.
func ThresholdFor(byDesk bool) float64 {
	if byDesk {
		return ManualThreshold
	}
	return DedupeThreshold
}

// Judge compares one title against what the desk already knows.
func Judge(title string, known []string, byDesk bool) Verdict {
	verdict := Verdict{Threshold: ThresholdFor(byDesk)}

	for _, candidate := range known {
		score := Similarity(title, candidate)
		if score > verdict.Similarity {
			verdict.Similarity = score
			verdict.Twin = candidate
		}
	}

	verdict.Duplicate = verdict.Similarity >= verdict.Threshold && verdict.Twin != ""
	return verdict
}

// IsDeskSource reports whether a source is the newsroom's own: its own
// materials, anything typed into the panel by hand, or the record of what the
// desk published. That record is written back into the queue after every
// publication, and pulling it would fail every cycle, so it is never fetched.
func IsDeskSource(source model.NewsSource) bool {
	return source.Trust == model.TrustOwn || source.Kind == model.SourceOwn || source.Slug == DeskSourceSlug
}

// DeskSourceSlug is the slug of the newsroom's own source.
const DeskSourceSlug = "redakcja"

// NormTitle is the comparable form of a title: lowercase, no punctuation, no
// doubled spaces.
func NormTitle(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(CleanText(title))), " ")
}
