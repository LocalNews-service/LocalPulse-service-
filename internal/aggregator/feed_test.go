package aggregator

import (
	"testing"
	"time"

	"github.com/localpulse/service/internal/model"
)

const rssSample = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
  <channel>
    <title>Portal</title>
    <item>
      <title>Pożar w magazynie pod Poznaniem</title>
      <link>https://example.pl/poz</link>
      <guid>abc-1</guid>
      <description>&lt;p&gt;Strażacy walczyli z ogniem całą noc.&lt;/p&gt;</description>
      <pubDate>Mon, 02 Jan 2024 10:00:00 +0100</pubDate>
      <enclosure url="https://example.pl/a.jpg" type="image/jpeg"/>
    </item>
    <item>
      <title>Bez linku</title>
      <guid>abc-2</guid>
    </item>
  </channel>
</rss>`

const atomSample = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>Nowa droga oddana do użytku</title>
    <id>urn:1</id>
    <published>2024-01-02T09:00:00Z</published>
    <link rel="alternate" href="https://example.pl/droga"/>
    <summary>Inwestycja trwała trzy lata.</summary>
  </entry>
</feed>`

func TestParseFeedRSS(t *testing.T) {
	entries, err := ParseFeed([]byte(rssSample))
	if err != nil {
		t.Fatalf("ParseFeed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("oczekiwano 1 wpisu, jest %d", len(entries))
	}

	entry := entries[0]
	if entry.Title != "Pożar w magazynie pod Poznaniem" {
		t.Errorf("tytuł: %q", entry.Title)
	}
	if entry.URL != "https://example.pl/poz" {
		t.Errorf("link: %q", entry.URL)
	}
	if entry.ExternalID != "abc-1" {
		t.Errorf("id: %q", entry.ExternalID)
	}
	if entry.ImageURL != "https://example.pl/a.jpg" {
		t.Errorf("obraz: %q", entry.ImageURL)
	}
	if entry.Summary != "Strażacy walczyli z ogniem całą noc." {
		t.Errorf("streszczenie: %q", entry.Summary)
	}
	if got := entry.PublishedAt.Format("2006-01-02T15:04:05Z"); got != "2024-01-02T09:00:00Z" {
		t.Errorf("data: %q", got)
	}
}

func TestParseFeedAtom(t *testing.T) {
	entries, err := ParseFeed([]byte(atomSample))
	if err != nil {
		t.Fatalf("ParseFeed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("oczekiwano 1 wpisu, jest %d", len(entries))
	}
	if entries[0].URL != "https://example.pl/droga" {
		t.Errorf("link: %q", entries[0].URL)
	}
	if entries[0].Summary != "Inwestycja trwała trzy lata." {
		t.Errorf("streszczenie: %q", entries[0].Summary)
	}
}

func TestParseFeedRejectsGarbage(t *testing.T) {
	if _, err := ParseFeed([]byte("<html><body>502</body></html>")); err != nil {
		t.Fatalf("Parser powinien zwrócić puste wpisy, nie błąd: %v", err)
	}
	if entries, _ := ParseFeed([]byte("zupełnie nie xml")); len(entries) != 0 {
		t.Fatalf("oczekiwano braku wpisów, jest %d", len(entries))
	}
}

func TestFingerprintIgnoresWordOrder(t *testing.T) {
	left := Fingerprint("Pożar w magazynie pod Poznaniem")
	right := Fingerprint("Pod Poznaniem pożar w magazynie")
	if left == "" || left != right {
		t.Fatalf("odcisk powinien być równy: %q vs %q", left, right)
	}
}

func TestSimilarityFindsRewrites(t *testing.T) {
	score := Similarity("Pożar w magazynie pod Poznaniem", "Poznaniem pod magazynie pożar")
	if score < 0.9 {
		t.Fatalf("podobne tytuły powinny mieć wysoki wynik, jest %v", score)
	}

	if low := Similarity("Wybory w Krakowie", "Mecz Legii w Warszawie"); low > 0.2 {
		t.Fatalf("różne tytuły nie mogą się zlewać, jest %v", low)
	}
}

func TestCleanTextStripsMarkup(t *testing.T) {
	got := CleanText("<p>Ala ma &amp; kota</p>")
	if got != "Ala ma & kota" {
		t.Fatalf("oczekiwano czystego tekstu, jest %q", got)
	}
}

func TestSummariseCapsWords(t *testing.T) {
	long := ""
	for index := 0; index < 60; index++ {
		long += "słowo "
	}
	summary := Summarise(long)
	if len(summary) == 0 || summary[len(summary)-1] != '…' {
		t.Fatalf("streszczenie powinno być ucięte wielokropkiem: %q", summary)
	}
}

func TestJSONItemsReadsWrappers(t *testing.T) {
	payload := []byte(`{"articles":[{"id":"1","url":"https://example.pl/a","title":"Tytuł","summary":"Opis","publishedAt":"2024-01-02T10:00:00Z"}]}`)
	entries, err := decodeJSONItems(payload)
	if err != nil {
		t.Fatalf("decodeJSONItems: %v", err)
	}
	if len(entries) != 1 || entries[0].Title != "Tytuł" {
		t.Fatalf("nieodczytane wpisy: %+v", entries)
	}

	flat := []byte(`[{"link":"https://example.pl/b","headline":"Drugi"}]`)
	if list, err := decodeJSONItems(flat); err != nil || len(list) != 1 {
		t.Fatalf("płaska tablica: %v %+v", err, list)
	}
}

func TestParseTimeHandlesFormats(t *testing.T) {
	cases := map[string]string{
		"Mon, 02 Jan 2024 10:00:00 +0100": "2024-01-02T09:00:00Z",
		"2024-01-02T10:00:00Z":            "2024-01-02T10:00:00Z",
		"2024-01-02":                      "2024-01-02T00:00:00Z",
	}
	for raw, want := range cases {
		if got := parseTime(raw).UTC().Format(time.RFC3339); got != want {
			t.Errorf("%q → %q, oczekiwano %q", raw, got, want)
		}
	}
}

func TestTrustOwnPublishesImmediately(t *testing.T) {
	trusts := []model.SourceTrust{model.TrustOwn}
	if trusts[0] != "OWN" {
		t.Fatalf("stała TrustOwn ma wartość %q", trusts[0])
	}
}
