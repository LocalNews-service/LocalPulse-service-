package newsletter

import (
	"errors"
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/localpulse/service/internal/config"
)

var ErrNotConfigured = errors.New("newsletter: brak skonfigurowanej wysyłki")

const (
	DefaultFromName  = "Panorama Kraju"
	DefaultFromEmail = "newsletter@panoramakraju.pl"
	DefaultSiteURL   = "https://panoramakraju.pl"
)

type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

type Sender interface {
	Send(message Message) (string, error)
	Name() string
}

type settings struct {
	fromName        string
	fromEmail       string
	siteURL         string
	confirmPath     string
	unsubscribePath string
}

func newSettings(cfg config.Config) settings {
	confirm := cfg.NewsletterConfirmPath
	if confirm == "" {
		confirm = "/newsletter/potwierdz"
	}
	unsubscribe := cfg.NewsletterUnsubscribePath
	if unsubscribe == "" {
		unsubscribe = "/newsletter/wypisz"
	}
	return settings{
		fromName:        valueOr(cfg.NewsletterFromName, DefaultFromName),
		fromEmail:       valueOr(cfg.NewsletterFromEmail, DefaultFromEmail),
		siteURL:         strings.TrimSuffix(valueOr(cfg.PublicSiteURL, DefaultSiteURL), "/"),
		confirmPath:     confirm,
		unsubscribePath: unsubscribe,
	}
}

// New picks the transport: Resend when a key is set, SMTP when a host is set,
// and a recording sender otherwise so the flow stays testable without keys.
func New(cfg config.Config) Sender {
	options := newSettings(cfg)
	switch {
	case strings.TrimSpace(cfg.ResendAPIKey) != "":
		return &resendSender{apiKey: cfg.ResendAPIKey, options: options, client: newHTTPClient()}
	case strings.TrimSpace(cfg.SMTPHost) != "":
		return &smtpSender{
			host:     cfg.SMTPHost,
			port:     cfg.SMTPPort,
			username: cfg.SMTPUsername,
			password: cfg.SMTPPassword,
			options:  options,
		}
	default:
		return &logSender{options: options}
	}
}

func (s settings) confirmURL(token string) string {
	return s.siteURL + s.confirmPath + "?token=" + url.QueryEscape(token)
}

func (s settings) unsubscribeURL(token string) string {
	return s.siteURL + s.unsubscribePath + "?token=" + url.QueryEscape(token)
}

// ConfirmationMessage is the double opt-in e-mail: one button, one link, and
// the address it was sent to.
func (s settings) confirmationMessage(to, name, token string) Message {
	greeting := "Dzień dobry"
	if strings.TrimSpace(name) != "" {
		greeting = "Dzień dobry, " + strings.TrimSpace(name)
	}
	link := s.confirmURL(token)
	text := fmt.Sprintf(`%s

Potwierdź zapis do newslettera Panoramy Kraju:
%s

Jeśli to nie Ty, zignoruj tę wiadomość — adres nie zostanie dodany.

%s`, greeting, link, s.fromName)

	return Message{
		To:      to,
		Subject: "Potwierdź zapis do newslettera Panoramy Kraju",
		Text:    text,
		HTML: fmt.Sprintf(`<div style="font-family:system-ui,sans-serif;line-height:1.6;color:#111">
  <p>%s</p>
  <p>Potwierdź zapis do newslettera <strong>Panoramy Kraju</strong>:</p>
  <p><a href="%s" style="display:inline-block;padding:12px 20px;border-radius:12px;background:#0f2c74;color:#fff;text-decoration:none;font-weight:700">Potwierdzam zapis</a></p>
  <p style="font-size:13px;color:#555">Jeśli przycisk nie działa: <a href="%s">%s</a></p>
  <p style="font-size:13px;color:#555">Jeśli to nie Ty, zignoruj tę wiadomość — adres nie zostanie dodany.</p>
</div>`, html.EscapeString(greeting), html.EscapeString(link), html.EscapeString(link), html.EscapeString(link)),
	}
}

func (s settings) welcomeMessage(to, name, unsubscribeToken string) Message {
	greeting := "Witaj"
	if strings.TrimSpace(name) != "" {
		greeting = "Witaj, " + strings.TrimSpace(name)
	}
	link := s.unsubscribeURL(unsubscribeToken)
	return Message{
		To:      to,
		Subject: "Zapis potwierdzony — newsletter Panoramy Kraju",
		Text: fmt.Sprintf(`%s

Twój adres jest potwierdzony. Najważniejsze wiadomości z całej Polski
będą przychodzić rano, od poniedziałku do piątku.

Wypisz się jednym kliknięciem: %s`, greeting, link),
		HTML: fmt.Sprintf(`<div style="font-family:system-ui,sans-serif;line-height:1.6;color:#111">
  <p>%s</p>
  <p>Twój adres jest potwierdzony. Najważniejsze wiadomości z całej Polski będę przychodzić rano, od poniedziałku do piątku.</p>
  <p style="font-size:13px;color:#555"><a href="%s">Wypisz się</a></p>
</div>`, html.EscapeString(greeting), html.EscapeString(link)),
	}
}

// ConfirmationMessage is the double opt-in e-mail the newsletter service sends
// for a new subscriber; the settings come from the site's own configuration.
func ConfirmationMessage(cfg config.Config, to, name, token string) Message {
	return newSettings(cfg).confirmationMessage(to, name, token)
}

// WelcomeMessage is sent once the address is confirmed.
func WelcomeMessage(cfg config.Config, to, name, unsubscribeToken string) Message {
	return newSettings(cfg).welcomeMessage(to, name, unsubscribeToken)
}

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return strings.TrimSpace(value)
}

// SendBulk delivers one message to many readers, one address at a time so a
// single failure does not stop the rest. It reports how many went out.
func SendBulk(sender Sender, to []string, subject, html string) (int, error) {
	sent := 0
	for _, address := range to {
		message := Message{To: address, Subject: subject, HTML: html, Text: html}
		if _, err := sender.Send(message); err != nil {
			continue
		}
		sent++
	}
	return sent, nil
}
