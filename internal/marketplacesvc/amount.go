package marketplacesvc

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"
)

var nowFunc = time.Now

func amountOf(raw any) float64 {
	value, ok := parseAmountValue(raw)
	if !ok {
		return 0
	}
	return value
}

func amountPointer(raw any) *float64 {
	if raw == nil {
		return nil
	}
	value, ok := parseAmountValue(raw)
	if !ok {
		return nil
	}
	return &value
}

func parseAmountValue(raw any) (float64, bool) {
	switch typed := raw.(type) {
	case nil:
		return 0, false
	case float64:
		return finite(typed)
	case float32:
		return finite(float64(typed))
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	case json.Number:
		value, err := typed.Float64()
		if err != nil {
			return 0, false
		}
		return finite(value)
	case string:
		return parseAmountString(typed)
	default:
		return 0, false
	}
}

func parseAmountString(raw string) (float64, bool) {
	cleaned := strings.NewReplacer(" ", "", "\u00a0", "", ",", ".").Replace(strings.TrimSpace(raw))
	if cleaned == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, false
	}
	return finite(value)
}

func finite(value float64) (float64, bool) {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return value, true
}
