package main

import "time"

// Next returns the first activation strictly after the given instant. It
// walks minute by minute but skips whole months, days and hours whenever the
// current one cannot possibly match, so sparse schedules stay cheap.
func (s *Schedule) Next(after time.Time) time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		if !s.Month.Set[int(t.Month())] {
			t = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location()).AddDate(0, 1, 0)
			continue
		}
		if !s.dayMatches(t) {
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).AddDate(0, 0, 1)
			continue
		}
		if !s.Hour.Set[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location()).Add(time.Hour)
			continue
		}
		if !s.Minute.Set[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	return time.Time{}
}

// dayMatches applies the classic cron rule for the two day fields: when both
// are restricted, a match on either one is enough; when only one is
// restricted, that one decides.
func (s *Schedule) dayMatches(t time.Time) bool {
	dom := s.Dom.Set[t.Day()]
	dow := s.Dow.Set[int(t.Weekday())]
	switch {
	case s.Dom.Any && s.Dow.Any:
		return true
	case s.Dom.Any:
		return dow
	case s.Dow.Any:
		return dom
	default:
		return dom || dow
	}
}

// NextN collects up to count activations after the anchor. It stops early
// when the search window is exhausted.
func (s *Schedule) NextN(after time.Time, count int) []time.Time {
	out := make([]time.Time, 0, count)
	cursor := after
	for len(out) < count {
		next := s.Next(cursor)
		if next.IsZero() {
			break
		}
		out = append(out, next)
		cursor = next
	}
	return out
}
