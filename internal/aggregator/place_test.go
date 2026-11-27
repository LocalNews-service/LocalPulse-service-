package aggregator

import (
	"testing"

	"github.com/localpulse/service/internal/model"
)

var testLocalities = []model.Locality{
	{Slug: "bilgoraj", Label: "Biłgoraj", Aliases: []string{"Bilgoraj"}},
	{Slug: "frampol", Label: "Frampol"},
	{Slug: "jozefow", Label: "Józefów", Aliases: []string{"Jozefow"}},
}

func TestNamedLocalityFromTitle(t *testing.T) {
	service := &Service{}

	if got := service.namedLocality(testLocalities, "Pożar w Biłgoraju: ewakuacja szkoły"); got != "bilgoraj" {
		t.Fatalf("got %q, want bilgoraj", got)
	}
	if got := service.namedLocality(testLocalities, "Wypadek pod Frampolem"); got != "frampol" {
		t.Fatalf("got %q, want frampol", got)
	}
}

func TestNamedLocalityAcceptsAliasWithoutDiacritics(t *testing.T) {
	service := &Service{}

	if got := service.namedLocality(testLocalities, "Nowe inwestycje w Jozefowie"); got != "jozefow" {
		t.Fatalf("got %q, want jozefow", got)
	}
}

func TestNamedLocalityIgnoresUnknownAndEmptyText(t *testing.T) {
	service := &Service{}

	if got := service.namedLocality(testLocalities, "Budżet państwa przyjęty przez Sejm"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
	if got := service.namedLocality(testLocalities, "   "); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}

func TestPlaceForGivesCoordinates(t *testing.T) {
	got := placeFor(testLocalities, "bilgoraj")
	if got.Label != "Biłgoraj" {
		t.Fatalf("label = %q, want Biłgoraj", got.Label)
	}
	if got.Lat == 0 || got.Lng == 0 {
		t.Fatalf("coordinates = %v, %v, want real values", got.Lat, got.Lng)
	}
	if len(got.Slugs) != 1 || got.Slugs[0] != "bilgoraj" {
		t.Fatalf("slugs = %v, want [bilgoraj]", got.Slugs)
	}
}

func TestPlaceForUnknownLocalityStaysEmpty(t *testing.T) {
	got := placeFor(testLocalities, "warszawa")
	if got.Lat != 0 || got.Lng != 0 || len(got.Slugs) != 0 {
		t.Fatalf("got %+v, want an empty place", got)
	}
}

func TestNamedLocalityMatchesInflectedForms(t *testing.T) {
	service := &Service{}

	cases := map[string]string{
		"Pożar w Biłgoraju: ewakuowano szkołę": "bilgoraj",
		"Wypadek pod Frampolem":                "frampol",
		"Remont drogi do Józefowa":             "jozefow",
		"Uwaga na dziki w Biłgoraj":            "bilgoraj",
	}
	for text, want := range cases {
		if got := service.namedLocality(testLocalities, text); got != want {
			t.Fatalf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestNamedLocalityDoesNotMatchLongerWord(t *testing.T) {
	service := &Service{}

	if got := service.namedLocality(testLocalities, "Przetarg w Gorajcu rozstrzygnięty"); got != "" {
		t.Fatalf("got %q, want empty", got)
	}
}
