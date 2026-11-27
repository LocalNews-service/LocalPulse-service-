package repo

import "testing"

func TestFormatPrice(t *testing.T) {
	cases := map[float64]string{
		0:     "Za darmo",
		450:   "450 zł",
		1299:  "1299 zł",
		19.99: "19.99 zł",
		5.5:   "5.5 zł",
	}

	for price, want := range cases {
		if got := formatPrice(price); got != want {
			t.Fatalf("formatPrice(%v) = %q, chcę %q", price, got, want)
		}
	}
}

func TestPhraseNormalisation(t *testing.T) {
	if got := NormalizePhrase("  rower   warszawa  "); got != "rower warszawa" {
		t.Fatalf("NormalizePhrase = %q", got)
	}
	if SearchablePhrase(" a ") {
		t.Fatal("jednoznakowe hasło nie jest wyszukiwalne")
	}
	if !SearchablePhrase("ab") {
		t.Fatal("dwuznakowe hasło powinno być wyszukiwalne")
	}
}
