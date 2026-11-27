package validate

import (
	"net/mail"
	"net/url"
	"strings"
	"unicode"
)

type Errors struct {
	items []Item
}

type Item struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e *Errors) Add(field, message string) {
	e.items = append(e.items, Item{Field: field, Message: message})
}

func (e *Errors) Empty() bool {
	return len(e.items) == 0
}

func (e *Errors) Items() []Item {
	return e.items
}

func (e *Errors) Required(field, value string, minLength int, message string) {
	if len(strings.TrimSpace(value)) < minLength {
		e.Add(field, message)
	}
}

func (e *Errors) MaxLength(field, value string, maxLength int, message string) {
	if len([]rune(value)) > maxLength {
		e.Add(field, message)
	}
}

func (e *Errors) Email(field, value string) {
	if _, err := mail.ParseAddress(strings.TrimSpace(value)); err != nil {
		e.Add(field, "Podaj poprawny adres email")
	}
}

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

func (e *Errors) OneOf(field, value string, allowed []string, message string) {
	if value == "" {
		return
	}
	if !Contains(allowed, value) {
		e.Add(field, message)
	}
}

// PasswordRule is the password policy a client shows before submitting, so the
// form and the server cannot disagree about what a valid password is.
const PasswordRule = "min. 12 znaków, wielka i mała litera, cyfra i znak specjalny"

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

func Contains(allowed []string, value string) bool {
	for _, candidate := range allowed {
		if candidate == value {
			return true
		}
	}
	return false
}
