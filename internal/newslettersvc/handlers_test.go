package newslettersvc

import "testing"

func TestValidEmail(t *testing.T) {
	valid := []string{"anna@example.com", "jan.kowalski+news@poczta.pl"}
	for _, value := range valid {
		if !validEmail(value) {
			t.Fatalf("%q powinien być poprawny", value)
		}
	}

	invalid := []string{"", "anna", "anna@", "@example.com", "Anna <anna@example.com>", "anna@localhost"}
	for _, value := range invalid {
		if validEmail(value) {
			t.Fatalf("%q nie powinien być poprawny", value)
		}
	}
}

func TestCleanTopics(t *testing.T) {
	topics := cleanTopics([]string{" Kraków ", "kraków", "", "Sport", "sport", "Polityka"})
	if len(topics) != 3 {
		t.Fatalf("chcę 3 unikalne tematy, mam %v", topics)
	}
	if topics[0] != "kraków" || topics[2] != "polityka" {
		t.Fatalf("tematy powinny być znormalizowane, mam %v", topics)
	}
}

func TestNewTokenIsUnique(t *testing.T) {
	first, err := newToken()
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	second, err := newToken()
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if first == second || len(first) < 20 {
		t.Fatalf("tokeny powinny być losowe i długie: %q %q", first, second)
	}
}
