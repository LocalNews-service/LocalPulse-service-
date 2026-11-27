package newsletter

import (
	"strings"
	"testing"

	"github.com/localpulse/service/internal/config"
)

func testSettings() settings {
	return settings{
		fromName:        "Panorama Kraju",
		fromEmail:       "newsletter@panoramakraju.pl",
		siteURL:         "https://panoramakraju.pl",
		confirmPath:     "/newsletter/potwierdz",
		unsubscribePath: "/newsletter/wypisz",
	}
}

func TestConfirmationMessageCarriesTheToken(t *testing.T) {
	message := testSettings().confirmationMessage("anna@example.com", "Anna", "abc123")

	if message.To != "anna@example.com" {
		t.Fatalf("chcę adres odbiorcy, mam %q", message.To)
	}
	if !strings.Contains(message.HTML, "https://panoramakraju.pl/newsletter/potwierdz?token=abc123") {
		t.Fatalf("brak linku potwierdzającego w HTML: %q", message.HTML)
	}
	if !strings.Contains(message.Text, "abc123") {
		t.Fatalf("brak linku potwierdzającego w tekście: %q", message.Text)
	}
	if !strings.Contains(message.Text, "Anna") {
		t.Fatalf("brak imienia w treści: %q", message.Text)
	}
}

func TestConfirmationMessageEscapesTheName(t *testing.T) {
	message := testSettings().confirmationMessage("anna@example.com", "<script>", "abc123")
	if strings.Contains(message.HTML, "<script>") {
		t.Fatal("imię nie może trafić do HTML bez escapowania")
	}
}

func TestNewPicksTheTransport(t *testing.T) {
	if name := New(config.Config{}).Name(); name != "log" {
		t.Fatalf("bez kluczy chcę sender log, mam %q", name)
	}
	if name := New(config.Config{ResendAPIKey: "re_test"}).Name(); name != "resend" {
		t.Fatalf("z kluczem Resend chcę resend, mam %q", name)
	}
	if name := New(config.Config{SMTPHost: "smtp.example.com"}).Name(); name != "smtp" {
		t.Fatalf("z hostem SMTP chcę smtp, mam %q", name)
	}
}
