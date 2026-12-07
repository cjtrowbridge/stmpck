package arcology

import "testing"

func TestHostelAndFoundingOffice(t *testing.T) {
	for _, coop := range []bool{true, false} {
		s := New(coop)
		if s.Rooms[Founding+4] != Office || s.RoomAnchor(Founding+5) != Founding+4 || s.StairEast-s.StairWest != 5 || s.Paid[Founding+4] != 0 || s.Technology().Unlocked(Office) {
			t.Fatal("contributed office or stair spacing")
		}
		site := Founding + 6
		if !coop {
			s.PeakResidents = 199
			if s.Build(site, Hostel) {
				t.Fatal("early hostel")
			}
			s.PeakResidents++
		}
		cash := s.Cash
		if !s.Build(site, Hostel) || s.Cash != cash-1_000_000 || s.RoomAnchor(site+2) != site || !s.Valid() {
			t.Fatal("hostel build", coop)
		}
		if !coop && !s.Build(site+3, Franchise) {
			t.Fatal("outlet")
		}
		for day := 0; day < 42; day++ {
			s.NextDay()
			for i := range s.People {
				s.People[i].Cash = 10000
				if s.People[i].Rent != 10 {
					t.Fatal("nightly charge")
				}
			}
		}
		if len(s.People) != 40 || s.Last.Rent != 400 || s.Replace(site, ThreeBed) {
			t.Fatal("occupancy", len(s.People))
		}
		s.MonthlyHostels = map[int]bool{site: true}
		s.CalendarStart = "2024-01-31"
		s.Day = 0
		total := 0
		for range 29 {
			s.ShopCash = 1_000_000 // Isolate lodging charges from franchise food-import credit.
			s.NextDay()
			total += s.Last.Rent
		}
		if total != 40*300 {
			t.Fatal("February accommodation revenue", total)
		}
		n := s.ExpandSky() * Cols
		if n > 0 && !s.MonthlyHostels[site+n] {
			t.Fatal("rate on expanded map")
		}
		if !s.Replace(site+n, Empty) || len(s.MonthlyHostels) != 0 {
			t.Fatal("removed hostel billing")
		}
	}
}
