package main

import (
	"strings"
	"testing"
	"time"
)

func mustParse(t *testing.T, expr string) *Schedule {
	t.Helper()
	s, err := Parse(expr)
	if err != nil {
		t.Fatalf("Parse(%q): %v", expr, err)
	}
	return s
}

func TestParseListExpansion(t *testing.T) {
	s := mustParse(t, "0,15,30,45 * * * *")
	for _, m := range []int{0, 15, 30, 45} {
		if !s.Minute.Set[m] {
			t.Errorf("minute %d missing from set", m)
		}
	}
	if len(s.Minute.Set) != 4 {
		t.Errorf("got %d minutes, want 4", len(s.Minute.Set))
	}
}

func TestParseStepAndRange(t *testing.T) {
	s := mustParse(t, "*/20 9-11 * * *")
	if !s.Minute.Set[40] || s.Minute.Set[45] {
		t.Errorf("step expansion wrong: %v", s.Minute.Set)
	}
	if len(s.Hour.Set) != 3 || !s.Hour.Set[10] {
		t.Errorf("range expansion wrong: %v", s.Hour.Set)
	}
}

func TestParseRejectsBadInput(t *testing.T) {
	cases := []string{"", "* * * *", "60 * * * *", "* * 0 * *", "a * * * *", "*/0 * * * *"}
	for _, expr := range cases {
		if _, err := Parse(expr); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", expr)
		}
	}
}

func TestNextQuarterHours(t *testing.T) {
	s := mustParse(t, "0,15,30,45 * * * *")
	anchor := time.Date(2024, 3, 1, 10, 7, 0, 0, time.UTC)
	want := []string{"10:15", "10:30", "10:45"}
	got := s.NextN(anchor, 3)
	if len(got) != len(want) {
		t.Fatalf("got %d runs, want %d", len(got), len(want))
	}
	for i, at := range got {
		if at.Format("15:04") != want[i] {
			t.Errorf("run %d = %s, want %s", i, at.Format("15:04"), want[i])
		}
	}
}

func TestNextSkipsToMatchingWeekday(t *testing.T) {
	s := mustParse(t, "30 2 * * 1")
	anchor := time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
	next := s.Next(anchor)
	if next.Weekday() != time.Monday || next.Hour() != 2 || next.Minute() != 30 {
		t.Errorf("next = %s, want a Monday at 02:30", next.Format(time.RFC3339))
	}
}

func TestDayOfMonthOrWeekday(t *testing.T) {
	s := mustParse(t, "0 0 13 * 5")
	anchor := time.Date(2024, 3, 1, 6, 0, 0, 0, time.UTC)
	next := s.Next(anchor)
	if next.Day() != 8 || next.Weekday() != time.Friday {
		t.Errorf("next = %s, want Friday 2024-03-08", next.Format(time.RFC3339))
	}
}

func TestScanExpressions(t *testing.T) {
	got, err := scanExpressions(strings.NewReader("0 * * * *\n\n# nightly export\n*/5 * * * *\n"))
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(got) != 2 || got[1] != "*/5 * * * *" {
		t.Errorf("got %v", got)
	}
}
