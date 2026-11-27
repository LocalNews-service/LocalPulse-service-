package directory

import (
	"strings"
	"time"
)

// OpeningHours is one day of the week; Closed wins over the times.
type OpeningHours struct {
	Open   string `json:"open"`
	Close  string `json:"close"`
	Closed bool   `json:"closed"`
}

// Week is the opening table a business keeps, in the order a reader reads it.
type Week struct {
	Monday    OpeningHours `json:"monday"`
	Tuesday   OpeningHours `json:"tuesday"`
	Wednesday OpeningHours `json:"wednesday"`
	Thursday  OpeningHours `json:"thursday"`
	Friday    OpeningHours `json:"friday"`
	Saturday  OpeningHours `json:"saturday"`
	Sunday    OpeningHours `json:"sunday"`
}

var dayNames = []string{"niedziela", "poniedziałek", "wtorek", "środa", "czwartek", "piątek", "sobota"}

// For returns the hours of a weekday, Sunday first as time.Weekday has it.
func (w Week) For(day time.Weekday) OpeningHours {
	switch day {
	case time.Monday:
		return w.Monday
	case time.Tuesday:
		return w.Tuesday
	case time.Wednesday:
		return w.Wednesday
	case time.Thursday:
		return w.Thursday
	case time.Friday:
		return w.Friday
	case time.Saturday:
		return w.Saturday
	default:
		return w.Sunday
	}
}

// IsOpen reports whether the business is open at the given moment. A place
// without an opening table is treated as always open, which is how a directory
// shows "brak danych o godzinach".
func (w *Week) IsOpen(at time.Time) bool {
	if w == nil {
		return true
	}
	hours := w.For(at.Weekday())
	if hours.Closed || hours.Open == "" || hours.Close == "" {
		return false
	}

	open, okOpen := minutesOfDay(hours.Open)
	close, okClose := minutesOfDay(hours.Close)
	if !okOpen || !okClose {
		return false
	}

	now := at.Hour()*60 + at.Minute()
	if close < open {
		return now >= open || now < close
	}
	return now >= open && now < close
}

// DayName is the Polish name of a weekday, used in the JSON-LD and the labels.
func DayName(day time.Weekday) string {
	return dayNames[int(day)%len(dayNames)]
}

func minutesOfDay(value string) (int, bool) {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) != 5 || trimmed[2] != ':' {
		return 0, false
	}
	hour, okHour := twoDigits(trimmed[0:2])
	minute, okMinute := twoDigits(trimmed[3:5])
	if !okHour || !okMinute || hour > 23 || minute > 59 {
		return 0, false
	}
	return hour*60 + minute, true
}

func twoDigits(value string) (int, bool) {
	if value[0] < '0' || value[0] > '9' || value[1] < '0' || value[1] > '9' {
		return 0, false
	}
	return int(value[0]-'0')*10 + int(value[1]-'0'), true
}
