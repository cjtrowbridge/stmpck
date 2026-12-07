package arcology

import "time"

// Found on the local civil date. Use UTC for simulated days so daylight-saving
// transitions cannot move the displayed date. Clamp leap day to February 28.
func (s *Settlement) StartCalendar(now time.Time) {
	if s.CalendarStart != "" {
		if len(s.Months) == 0 {
			s.accounts()
		}
		return
	}
	y, m, d := now.Date()
	last := time.Date(y-10, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
	s.CalendarStart = time.Date(y-10, m, min(d, last), 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	s.accounts()
}

func (s *Settlement) CalendarDate() string {
	epoch, err := time.Parse(time.DateOnly, s.CalendarStart)
	if err != nil {
		return ""
	}
	return epoch.AddDate(0, 0, s.Day).Format("02 Jan 2006")
}

var Speeds = [...]int{1, 2, 5, 10, 25, 50, 100, 1000}

func (s *Settlement) Rate() int {
	for _, rate := range Speeds {
		if s.Speed == rate {
			return rate
		}
	}
	return 1
}
