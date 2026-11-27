package directory

import (
	"testing"
	"time"
)

func at(hour, minute int, day time.Weekday) time.Time {
	return time.Date(2025, time.May, 12, hour, minute, 0, 0, time.UTC).AddDate(0, 0, int(day)-int(time.Monday))
}

func weekday(hours OpeningHours) Week {
	return Week{
		Monday: hours, Tuesday: hours, Wednesday: hours, Thursday: hours,
		Friday: hours, Saturday: hours, Sunday: hours,
	}
}

func TestIsOpenInsideTheDay(t *testing.T) {
	week := weekday(OpeningHours{Open: "09:00", Close: "17:00"})
	if !week.IsOpen(at(12, 0, time.Monday)) {
		t.Fatal("o 12:00 firma powinna być otwarta")
	}
	if week.IsOpen(at(8, 59, time.Monday)) {
		t.Fatal("przed otwarciem firma jest zamknięta")
	}
	if week.IsOpen(at(17, 0, time.Monday)) {
		t.Fatal("minuta zamknięcia jest już po godzinach")
	}
}

func TestIsOpenAcrossMidnight(t *testing.T) {
	week := weekday(OpeningHours{Open: "22:00", Close: "02:00"})
	if !week.IsOpen(at(23, 30, time.Friday)) {
		t.Fatal("o 23:30 firma powinna być otwarta")
	}
	if !week.IsOpen(at(1, 0, time.Friday)) {
		t.Fatal("po północy firma wciąż jest otwarta")
	}
	if week.IsOpen(at(3, 0, time.Friday)) {
		t.Fatal("o 3:00 firma jest zamknięta")
	}
}

func TestIsOpenClosedDayAndMissingHours(t *testing.T) {
	closed := Week{Sunday: OpeningHours{Closed: true}}
	if closed.IsOpen(at(12, 0, time.Sunday)) {
		t.Fatal("dzień zamknięty nie może być otwarty")
	}

	var unknown *Week
	if !unknown.IsOpen(at(12, 0, time.Sunday)) {
		t.Fatal("brak godzin traktujemy jako otwarte")
	}

	broken := weekday(OpeningHours{Open: "9:0", Close: "17:00"})
	if broken.IsOpen(at(12, 0, time.Monday)) {
		t.Fatal("nieprawidłowe godziny nie mogą otwierać firmy")
	}
}

func TestDayName(t *testing.T) {
	if DayName(time.Wednesday) != "środa" {
		t.Fatalf("chcę środa, mam %q", DayName(time.Wednesday))
	}
}
