package repo

import "testing"

func TestCityOfReadsTheLastAddressPart(t *testing.T) {
	cases := map[string]string{
		"ul. Kwiatowa 1, 20-001 Lublin":     "Lublin",
		"Rynek 5, Kraków":                   "Kraków",
		"Kraków":                            "Kraków",
		"al. Jerozolimskie 1, 00-001 Warszawa": "Warszawa",
	}
	for address, want := range cases {
		if got := cityOf(address); got != want {
			t.Errorf("cityOf(%q) = %q, chcę %q", address, got, want)
		}
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Anna@Example.COM "); got != "anna@example.com" {
		t.Fatalf("chcę małe litery bez spacji, mam %q", got)
	}
}
