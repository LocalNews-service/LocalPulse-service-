// Package validate zawiera lekkie reguły walidacji wejścia bez zewnętrznych zależności.
package validate

import (
	"net/mail"
	"net/url"
	"strings"
	"unicode"
)

// Errors gromadzi błędy pól formularza.
type Errors struct {
	items []Item
}

// Item to pojedynczy błąd pola.
type Item struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Add dopisuje błąd pola.
func (e *Errors) Add(field, message string) {
	e.items = append(e.items, Item{Field: field, Message: message})
}

// Empty informuje, czy nie ma błędów.
func (e *Errors) Empty() bool {
	return len(e.items) == 0
}

// Items zwraca listę błędów.
func (e *Errors) Items() []Item {
	return e.items
}

// Required sprawdza minimalną długość po przycięciu białych znaków.
func (e *Errors) Required(field, value string, minLength int, message string) {
	if len(strings.TrimSpace(value)) < minLength {
		e.Add(field, message)
	}
}

// MaxLength sprawdza maksymalną długość.
func (e *Errors) MaxLength(field, value string, maxLength int, message string) {
	if len([]rune(value)) > maxLength {
		e.Add(field, message)
	}
}

// Email sprawdza poprawność adresu e-mail.
func (e *Errors) Email(field, value string) {
	if _, err := mail.ParseAddress(strings.TrimSpace(value)); err != nil {
		e.Add(field, "Podaj poprawny adres email")
	}
}

// URL sprawdza poprawność adresu URL (pusty jest dozwolony).
func (e *Errors) URL(field, value string) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		e.Add(field, "Podaj poprawny adres URL")
	}
}

// OneOf sprawdza przynależność do listy dozwolonych wartości.
func (e *Errors) OneOf(field, value string, allowed []string, message string) {
	if value == "" {
		return
	}
	for _, candidate := range allowed {
		if candidate == value {
			return
		}
	}
	e.Add(field, message)
}

// PasswordStrength wymusza politykę hasła rejestracji.
func (e *Errors) PasswordStrength(field, value string) {
	if len(value) < 12 {
		e.Add(field, "Hasło musi mieć minimum 12 znaków")
		return
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range value {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}
	if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
		e.Add(field, "Hasło musi zawierać wielką literę, małą literę, cyfrę i znak specjalny")
	}
}

// Contains reports whether allowed contains value.
func Contains(allowed []string, value string) bool {
	for _, candidate := range allowed {
		if candidate == value {
			return true
		}
	}
	return false
}
