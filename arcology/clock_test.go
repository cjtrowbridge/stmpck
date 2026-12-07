package arcology

import (
	"testing"
	"time"
)

func TestCalendarFoundingDate(t *testing.T) {
	for _, example := range []struct{ start, want, next string }{{"2026-12-31", "31 Dec 2016", "01 Jan 2017"}, {"2024-02-29", "28 Feb 2014", "01 Mar 2014"}} {
		now, _ := time.Parse(time.DateOnly, example.start)
		s := New(true)
		s.StartCalendar(now)
		if got := s.CalendarDate(); got != example.want {
			t.Fatal(got)
		}
		s.Day++
		s.StartCalendar(now.AddDate(1, 0, 0))
		if got := s.CalendarDate(); got != example.next {
			t.Fatal(got)
		}
	}
}
