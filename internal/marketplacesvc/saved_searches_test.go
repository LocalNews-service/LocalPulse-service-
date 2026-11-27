package marketplacerepo

import (
	"strconv"
	"strings"
	"testing"

	"github.com/localpulse/service/internal/model"
)

func TestFacetWhereSkipsEmptyFilters(t *testing.T) {
	where, args := facetWhere(Filters{})
	if where != "" || len(args) != 0 {
		t.Fatalf("bez filtrów chcę puste warunki, mam %q %v", where, args)
	}
}

func TestFacetWhereBindsEveryValue(t *testing.T) {
	minPrice := 10.0
	where, args := facetWhere(Filters{
		Type:      "SELL",
		CategoryID: "Elektronika",
		City:      "Kraków",
		Condition: "NEW",
		MinPrice:  &minPrice,
		Search:    "rower",
	})

	if len(args) != 6 {
		t.Fatalf("chcę 6 argumentów, mam %d (%v)", len(args), args)
	}
	for index, value := range args {
		if !strings.Contains(where, "$"+strconv.Itoa(index+1)) {
			t.Fatalf("warunek %q nie używa argumentu %d", where, index+1)
		}
		if value == nil {
			t.Fatalf("argument %d jest pusty", index+1)
		}
	}
}

func TestOfferMessageNamesFirstOffers(t *testing.T) {
	offers := []model.NewOffer{
		{Title: "Rower górski"},
		{Title: "Kanapa"},
		{Title: "Laptop"},
		{Title: "Pralka"},
	}

	message := offerMessage(offers)
	if !strings.Contains(message, "Rower górski") || !strings.Contains(message, "Laptop") {
		t.Fatalf("komunikat bez nazw ofert: %q", message)
	}
	if strings.Contains(message, "Pralka") {
		t.Fatalf("komunikat wymienia za dużo ofert: %q", message)
	}
	if !strings.Contains(message, "1 więcej") {
		t.Fatalf("komunikat nie liczy reszty ofert: %q", message)
	}
}
