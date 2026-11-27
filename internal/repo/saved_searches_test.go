package repo

import (
	"net/url"
	"testing"
)

func TestTrimTextCapsRunes(t *testing.T) {
	if got := TrimText("  Łódź  ", 10); got != "Łódź" {
		t.Fatalf("chcę przyciętą wartość, mam %q", got)
	}
	if got := []rune(TrimText("ąćęłńóśźż", 4)); len(got) != 4 {
		t.Fatalf("chcę 4 znaki, mam %q", string(got))
	}
}

func TestSavedSearchQueryKeepsFilters(t *testing.T) {
	query := url.Values{"city": {"Kraków"}, "type": {"SELL"}, "page": {"2"}}
	query.Del("page")

	encoded := query.Encode()
	if encoded != "city=Krak%C3%B3w&type=SELL" {
		t.Fatalf("nieoczekiwany zapis filtrów: %q", encoded)
	}
}
