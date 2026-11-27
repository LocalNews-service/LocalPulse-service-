package model

import (
	"math"
	"strings"
	"unicode"
)

const (
	ReactionLike  = "LIKE"
	ReactionLove  = "LOVE"
	ReactionSad   = "SAD"
	ReactionAngry = "ANGRY"
)

var reactionTypes = []string{ReactionLike, ReactionLove, ReactionSad, ReactionAngry}

// NormalizeReaction maps a client value onto one of the supported reactions.
func NormalizeReaction(raw string) (string, bool) {
	value := strings.ToUpper(strings.TrimSpace(raw))
	for _, reaction := range reactionTypes {
		if reaction == value {
			return reaction, true
		}
	}
	return "", false
}

// ReactionTypes lists the reactions a client may send, in display order.
func ReactionTypes() []string {
	return append([]string(nil), reactionTypes...)
}

const maxSlugLength = 80

// Slugify builds a URL segment from a label: "Żółć i spółka" becomes
// "zolc-i-spolka". Letters outside Latin are dropped, digits kept.
func Slugify(value string) string {
	var builder strings.Builder
	builder.Grow(len(value))
	lastDash := true

	for _, letter := range strings.ToLower(strings.TrimSpace(value)) {
		if plain, ok := polishLetters[letter]; ok {
			letter = plain
		}
		switch {
		case unicode.IsLetter(letter) && letter < unicode.MaxASCII, unicode.IsDigit(letter):
			builder.WriteRune(letter)
			lastDash = false
		case !lastDash:
			builder.WriteByte('-')
			lastDash = true
		}
		if builder.Len() >= maxSlugLength {
			break
		}
	}

	slug := strings.Trim(builder.String(), "-")
	if slug == "" {
		return "temat"
	}
	return slug
}

var polishLetters = map[rune]rune{
	'ą': 'a', 'ć': 'c', 'ę': 'e', 'ł': 'l', 'ń': 'n',
	'ó': 'o', 'ś': 's', 'ź': 'z', 'ż': 'z',
}

// InitialsOf returns up to two uppercase initials of a display name.
func InitialsOf(name string) string {
	initials := make([]rune, 0, 2)
	for _, field := range strings.Fields(name) {
		if runes := []rune(field); len(runes) > 0 {
			initials = append(initials, unicode.ToUpper(runes[0]))
		}
		if len(initials) == 2 {
			break
		}
	}
	if len(initials) == 0 {
		return "PK"
	}
	return string(initials)
}

// RoundKm keeps a distance to one decimal without trailing zeros.
func RoundKm(value float64) float64 {
	return math.Round(value*10) / 10
}
