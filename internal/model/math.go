package model

import (
	"math"
	"strings"
)

func sin2(value float64) float64 { return math.Sin(value) * math.Sin(value) }
func cos(value float64) float64  { return math.Cos(value) }
func sqrt(value float64) float64 { return math.Sqrt(value) }
func atan2(y, x float64) float64 { return math.Atan2(y, x) }

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func normalizeCity(city string) string {
	return strings.ToLower(strings.TrimSpace(city))
}

func contains(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
