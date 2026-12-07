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
			site := Founding + 4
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
			if loaded.People[0].MonthlyLeisure != fee || loaded.People[0].Cash != 100-fee || loaded.Destination(&loaded.People[0]) != home || !loaded.Sleeping() {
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
		home := Founding + 4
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
