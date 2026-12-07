package arcology

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestLeisureMilestonesAndAdmissions(t *testing.T) {
	for _, coop := range []bool{true, false} {
		for _, venue := range []Room{Pub, Theater} {
			s := New(coop)
			site := Founding + 6
			threshold := 15
			if venue == Theater {
				threshold = 20
			}
			s.PeakResidents = threshold - 1
			if slices.Contains(s.Options(site), venue) {
				t.Fatal("early unlock", venue)
			}
			s.PeakResidents++
			if !s.Build(site, venue) || s.RoomAnchor(site+2) != site || !s.Valid() {
				t.Fatal("venue footprint", venue)
			}
			home := Founding - 1
			if !s.Build(home, Apartment) {
				t.Fatal("home")
			}
			job := Founding + 2
			jobName := "Cafeteria crew"
			if !coop {
				job = site + 3
				if !s.Build(job, Franchise) {
					t.Fatal("job")
				}
				jobName = "Franchise crew"
			}
			s.People = []Resident{{ID: 1, Home: home, Job: jobName, WorkBay: job + 1, Shift: DayShift, Cash: 100, Travel: Passenger{Level: -1}}, {ID: 2, Home: home, Job: jobName, WorkBay: job + 1, Shift: DayShift, Cash: 5, Travel: Passenger{Level: -1}}}
			s.DayTick = shiftEnd - 1
			if s.Destination(&s.People[0]) != job {
				t.Fatal("daytime workplace")
			}
			cash := s.Cash
			s.Tick()
			s.Tick()
			fee := venue.EntryFee()
			if !s.People[0].Admitted || s.People[0].Cash != 100-fee || s.People[1].Admitted || s.Destination(&s.People[0]) != site {
				t.Fatal("admission", s.People)
			}
			raw, _ := json.Marshal(s)
			var loaded Settlement
			if err := json.Unmarshal(raw, &loaded); err != nil || !loaded.Valid() {
				t.Fatal("visit save", err)
			}
			for loaded.DayTick < bedtime {
				loaded.Tick()
			}
			if loaded.People[0].MonthlyLeisurePoints != 2 || loaded.People[0].MonthlyLeisure != fee || loaded.People[0].Cash != 100-fee || loaded.Destination(&loaded.People[0]) != home || !loaded.Sleeping() {
				t.Fatal("return to bed or duplicate fee")
			}
			if coop && (loaded.Cash != cash+fee || loaded.accounts().Admissions != cents(fee)) || !coop && (loaded.Cash != cash || loaded.LeisureCoopCash != fee) {
				t.Fatal("co-op receipts")
			}
		}
	}
}

func TestHousingCurveAndVacancies(t *testing.T) {
	for j, r := range []Room{Apartment, OneBed, TwoBed, ThreeBed} {
		s := New(true)
		home := Founding + 6
		places := []int{3, 3, 6, 9}[j]
		price := []int{400000, 450000, 625000, 800000}[j]
		if s.Quote(r) != price || !s.Build(home, r) {
			t.Fatal(r.Name())
		}
		for n := 0; n < places+2; n++ {
			s.NextDay()
		}
		if len(s.People) != places || !s.Valid() {
			t.Fatal("admissions", r, len(s.People))
		}
		if places > 3 && s.Replace(home, Apartment) {
			t.Fatal("downsized occupied unit beyond capacity")
		}
	}
}

func TestEveningOnAnotherFloor(t *testing.T) {
	s := New(true)
	s.PeakResidents = 15
	home, venue := Founding-1, Founding-Cols
	if !s.Build(home, Apartment) || !s.Build(venue, Pub) {
		t.Fatal("construction")
	}
	s.People = []Resident{{ID: 1, Home: home, Job: "Cafeteria crew", WorkBay: Founding + 3, Shift: DayShift, Cash: 75, Travel: Passenger{Level: -1}}}
	s.DayTick = shiftEnd
	s.Tick()
	p := &s.People[0]
	if p.VisitBay != venue+1 || p.Travel.StairTick == 0 || p.Admitted || p.Cash != 75 {
		t.Fatal("charge before arrival or missing trip", p)
	}
	for s.DayTick < bedtime {
		s.Tick()
	}
	if !p.Admitted || p.Cash != 67 || p.Travel.Level != -1 || p.Travel.StairTick != 0 || s.Destination(p) != home {
		t.Fatal("late or missing return", p)
	}
}

func TestLibraryRewardAndAccess(t *testing.T) {
	s := New(true)
	i := Founding + 6
	s.PeakResidents = 14
	if s.Build(i, Library) {
		t.Fatal("early library")
	}
	s.PeakResidents = 15
	if !s.Build(i, Library) || s.RoomAnchor(i+1) != i {
		t.Fatal("library footprint")
	}
	s.People = []Resident{{Home: Founding - 1, Travel: Passenger{Level: -1}, Rent: 20}}
	s.DayTick = shiftEnd
	s.Tick()
	s.Tick()
	p := s.People[0]
	if !p.Admitted || p.Cash != 0 || p.MonthlyLeisure != 0 || p.MonthlyLeisurePoints != 1 || s.Destination(&p) != i || s.accounts().Admissions != 0 {
		t.Fatal("free visit", p)
	}
}
func TestEmploymentTenants(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		if !s.Replace(Founding+4, Empty) {
			t.Fatal("clear starting office for tenant payroll test")
		}
		s.SetWage(1950)
		s.SetRent(3100)
		i := Founding + 6
		s.PeakResidents = 74
		if s.Build(i, ArtistStudio) || s.Build(i, Office) {
			t.Fatal("early tenants")
		}
		s.PeakResidents++
		if !s.Build(i, ArtistStudio) || !s.Build(i+2, Office) || s.RoomAnchor(i+1) != i || s.RoomAnchor(i+3) != i+2 {
			t.Fatal("tenant construction")
		}
		s.Build(Founding-1, Apartment)
		for n := 1; n <= 22; n++ {
			s.People = append(s.People, Resident{ID: n, Home: Founding - 1, Cash: 300})
		}
		s.NextDay()
		artists, staff := 0, 0
		for _, p := range s.People {
			switch p.Job {
			case "Artist":
				artists++
				if s.Workplace(&p) != i || p.Wage != 312 {
					t.Fatal("artist pay or workplace", p)
				}
			case "Office worker":
				staff++
				want := 232
				if coop {
					want = 312
				}
				if s.Workplace(&p) != i+2 || p.Wage != want {
					t.Fatal("office pay or workplace", p)
				}
			}
		}
		if artists != 5 || staff != 10 || !s.Valid() {
			t.Fatal("staff caps", artists, staff)
		}
		m := s.accounts()
		if coop && (m.CommercialRent != 40000 || m.Payroll != cents(4*156)) || !coop && (s.LeisureCoopCash != 400 || m.CommercialRent != 0 || m.Payroll != 0) {
			t.Fatal("rent or payroll", m, s.LeisureCoopCash)
		}
	}
}

func TestLifetimePatrons(t *testing.T) {
	for _, r := range []Room{Cafe, Library, Pub, Theater} {
		s := New(true)
		s.PeakResidents = 30
		site := Founding + 6
		if !s.Build(site, r) {
			t.Fatal(r)
		}
		p := Resident{Cash: 100}
		s.admit(&p, site)
		s.admit(&p, site)
		if s.Patrons[site] != 1 {
			t.Fatal("duplicate admission", r)
		}
		if r.EntryFee() > 0 {
			s.admit(&Resident{}, site)
			if s.Patrons[site] != 1 {
				t.Fatal("failed admission counted")
			}
		}
		raw, _ := json.Marshal(s)
		var saved Settlement
		if json.Unmarshal(raw, &saved) != nil || !saved.Valid() || saved.Patrons[site] != 1 {
			t.Fatal("lost venue history")
		}
		if !saved.Replace(site, Empty) || !saved.Build(site, r) || saved.Patrons[site] != 0 {
			t.Fatal("new establishment inherited history")
		}
	}
	for _, coop := range []bool{true, false} {
		s := New(coop)
		s.Build(Founding-1, Apartment)
		if !coop {
			s.Build(Founding+6, Franchise)
			s.Build(Founding+7, Franchise)
		}
		for range 6 {
			s.NextDay()
		}
		var total uint64
		for _, n := range s.Patrons {
			total += n
		}
		if total != 15 || (coop && s.Patrons[Founding+2] != 15) || (!coop && (s.Patrons[Founding+6] == 0 || s.Patrons[Founding+7] == 0)) {
			t.Fatal("meal attribution", s.Patrons)
		}
	}
}
