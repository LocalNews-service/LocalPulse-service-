package model

import "testing"

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Żółć i spółka":   "zolc-i-spolka",
		"Wiadomości 24/7": "wiadomosci-24-7",
		"  Kraków  ":      "krakow",
		"":                "temat",
		"###":             "temat",
		"Łódź":            "lodz",
	}
	for input, want := range cases {
		if got := Slugify(input); got != want {
			t.Errorf("Slugify(%q) = %q, chcę %q", input, got, want)
		}
	}
}

func TestSlugifyCapsLength(t *testing.T) {
	long := "aaa"
	for len(long) < 200 {
		long += "-bbb"
	}
	if got := len(Slugify(long)); got > maxSlugLength {
		t.Fatalf("slug ma %d znaków, limit to %d", got, maxSlugLength)
	}
}

func TestNormalizeReaction(t *testing.T) {
	if reaction, ok := NormalizeReaction(" love "); !ok || reaction != ReactionLove {
		t.Fatalf("chcę LOVE, mam %q (%v)", reaction, ok)
	}
	if _, ok := NormalizeReaction("clap"); ok {
		t.Fatal("nieznana reakcja została przyjęta")
	}
}

func TestInitialsOf(t *testing.T) {
	if got := InitialsOf("Jan Kowalski"); got != "JK" {
		t.Fatalf("chcę JK, mam %q", got)
	}
	if got := InitialsOf(""); got != "PK" {
		t.Fatalf("pusta nazwa powinna dać PK, mam %q", got)
	}
}
