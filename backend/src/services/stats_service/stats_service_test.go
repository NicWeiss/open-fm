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
