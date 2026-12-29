package stats_service

import (
	"testing"
	"time"
)

func TestWeekStartIsMonday(t *testing.T) {
	location, _ := time.LoadLocation("Europe/Samara")

	// sunday 23:30 local time is still the week of the 14th
	moment := time.Date(2026, 12, 20, 23, 30, 0, 0, location)
	start := WeekStart(moment, location)
	if start.Format("2006-01-02 15:04") != "2026-12-14 00:00" {
		t.Fatalf("got %v", start)
	}

	// the same moment in UTC is already monday for Samara
	start = WeekStart(time.Date(2026, 12, 20, 21, 0, 0, 0, time.UTC), location)
	if start.Format("2006-01-02") != "2026-12-21" {
		t.Fatalf("got %v", start)
	}
}

func TestParseWeekDefaultsToLastCompleteWeek(t *testing.T) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

	start, err := ParseWeek("", time.UTC, now)
	if err != nil || start.Format("2006-01-02") != "2026-12-14" {
		t.Fatalf("got %v %v", start, err)
	}

	start, err = ParseWeek("2026-12-03", time.UTC, now)
	if err != nil || start.Format("2006-01-02") != "2026-11-30" {
		t.Fatalf("got %v %v", start, err)
	}

	if _, err = ParseWeek("03.12.2026", time.UTC, now); err == nil {
		t.Fatal("bad date is accepted")
	}
}

func TestPeriodStart(t *testing.T) {
	now := time.Now()
	if from, _ := PeriodStart("overall", now); !from.IsZero() {
		t.Fatal("overall must not be limited")
	}
	if from, _ := PeriodStart("7day", now); now.Sub(from) != 7*24*time.Hour {
		t.Fatal("bad 7day")
	}
	if _, err := PeriodStart("week", now); err == nil {
		t.Fatal("unknown period is accepted")
	}
}

func TestParseYear(t *testing.T) {
	location := time.UTC

	december := time.Date(2026, time.December, 28, 12, 0, 0, 0, location)
	if year, _ := ParseYear("", location, december); year != 2026 {
		t.Errorf("default year in december: %d", year)
	}

	january := time.Date(2027, time.January, 5, 12, 0, 0, 0, location)
	if year, _ := ParseYear("", location, january); year != 2026 {
		t.Errorf("default year in january: %d", year)
	}

	if year, err := ParseYear("2019", location, december); err != nil || year != 2019 {
		t.Errorf("explicit year: %d %v", year, err)
	}

	for _, bad := range []string{"2027", "abc", "1800"} {
		if _, err := ParseYear(bad, location, december); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestDateIndexAcrossDST(t *testing.T) {
	location, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("no tzdata")
	}

	start := time.Date(2026, time.January, 1, 0, 0, 0, 0, location)
	end := start.AddDate(1, 0, 0)
	if days := dateIndex(end, start, location); days != 365 {
		t.Errorf("days in 2026: %d", days)
	}

	late := time.Date(2026, time.December, 31, 23, 59, 0, 0, location)
	if index := dateIndex(late, start, location); index != 364 {
		t.Errorf("index of the last day: %d", index)
	}
}
