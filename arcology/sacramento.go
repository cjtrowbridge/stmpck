package arcology

import "time"

const SacramentoRent = 1193 // December 2016 Sacramento average apartment rent (Yardi Matrix).
func (s *Settlement) civilDate() time.Time {
	start, err := time.Parse(time.DateOnly, s.CalendarStart)
	if err != nil {
		start = time.Date(2016, 12, 1, 0, 0, 0, 0, time.UTC)
	}
	return start.AddDate(0, 0, s.Day)
}

// California general industry hourly minimum, in cents. Keep the last
// published floor in simulated years beyond the bundled schedule.
func wageFloor(date time.Time, workers int) int {
	year := date.Year()
	if year < 2016 {
		if year < 2014 || year == 2014 && date.Month() < 7 {
			return 800
		}
		return 900
	}
	small := [...]int{1000, 1000, 1050, 1100, 1200, 1300, 1400, 1550, 1600, 1650, 1690, 1740}
	large := [...]int{1000, 1050, 1100, 1200, 1300, 1400, 1500, 1550, 1600, 1650, 1690, 1740}
	i := min(year-2016, len(small)-1)
	if workers >= 26 {
		return large[i]
	}
	return small[i]
}
func (s *Settlement) employerSize() int {
	growers, shops, cooks := 0, 0, 0
	for _, r := range s.Rooms {
		if r == Beds {
			growers += FarmJobs
		}
		if r == Kitchen {
			cooks += cafeteriaJobs
		}
		if r == Franchise {
			shops += franchiseJobs
		}
	}
	staff := len(s.People)
	if s.Coop {
		return min(staff, growers+cooks)
	}
	growers = min(staff, growers)
	staff = max(growers, min(staff-growers, shops))
	return staff
}
func (s *Settlement) MinimumWage() int {
	return wageFloor(s.civilDate(), s.employerSize())
}

// Independent office tenants use the co-op base at either charter.
func (s *Settlement) TenantHourlyPay(r Room) int {
	if r == Office && !s.Coop {
		return 2 * max(1450, s.MinimumWage())
	}
	return 2 * s.WageRate()
}
func (s *Settlement) WageRate() int {
	rate := s.HourlyCents
	if rate == 0 {
		rate = 1450
		if !s.Coop {
			rate = 1800
		}
	}
	return max(s.MinimumWage(), rate)
}
func (s *Settlement) RentRate() int {
	if s.RentSet {
		return s.MonthlyRent
	}
	if s.Coop {
		return SacramentoRent + 500 // Co-op meals are included.
	}
	return SacramentoRent
}
func (s *Settlement) CommercialRentRate() int { return 2 * s.RentRate() }
func (s *Settlement) SetWage(rate int)        { s.HourlyCents = max(s.MinimumWage(), rate) }
func (s *Settlement) SetRent(rate int)        { s.MonthlyRent = max(0, rate); s.RentSet = true }
