package arcology

import (
	"encoding/json"
	"testing"
)

func TestCharterAIProduction(t *testing.T) {
	for _, coop := range []bool{true, false} {
		s := New(coop)
		facility, other := CommunityAILab, Datacenter
		if !coop {
			facility, other = other, facility
		}
		site := (Street-1)*Cols + s.East + 1
		s.PeakResidents = 99
		if s.Build(site, facility) {
			t.Fatal("early AI facility")
		}
		s.PeakResidents = 100
		if s.Build(site, other) || !s.Build(site, facility) || s.Build(site+4, facility) {
			t.Fatal("charter or duplicate facility", coop)
		}
		for k := 0; k < 4; k++ {
			if s.RoomAnchor(site+k) != site {
				t.Fatal("footprint")
			}
		}
		if !s.Valid() {
			t.Fatal("invalid facility")
		}
		for day := 0; day < 20; day++ {
			for kind := AIFood; kind <= AIPower; kind++ {
				s.aiProduction(kind, 1, 1)
			}
			if day == 8 {
				raw, _ := json.Marshal(s)
				if err := json.Unmarshal(raw, &s); err != nil {
					t.Fatal(err)
				}
			}
		}
		fee := 9
		if coop {
			fee = 0
		}
		for _, v := range s.Last.AI[:AIPower+1] {
			if v.Bonus != 10 || v.Fee != fee {
				t.Fatal(v, coop)
			}
		}
		s.Build((Street+1)*Cols+FirstCol, Well)
		s.Rooms[FirstCol] = Tank
		s.Rooms[FirstCol+1] = Recycler
		s.Garbage = 15
		s.GardenPower[FirstCol+2] = 3
		s.NextDay()
		if s.Last.AI[AIWater].Bonus == 0 || s.Last.AI[AIPower].Bonus == 0 || s.Last.Recovered < 6 || s.Last.AI[AIRecycling].Bonus != 3 {
			t.Fatal(s.Last)
		}
		if s.Water != s.Last.Pumped+s.Last.Rain || s.Water > 24+TankUnits || s.Drawn < s.Last.Pumped {
			t.Fatal("water balance")
		}
		if !s.Replace(site, Empty) {
			t.Fatal("remove facility")
		}
		s.NextDay()
		if s.Last.AI != [AIKinds]AIOutput{} {
			t.Fatal("bonus after removal")
		}
	}
}

func TestAIHarvestReachesGrowers(t *testing.T) {
	for _, coop := range []bool{true, false} {
		s := New(coop)
		if !s.Build(Founding-Cols, Beds) || !s.Build(Founding-1, Apartment) {
			t.Fatal("farm setup")
		}
		if !coop && !s.Build(Founding+6, Franchise) {
			t.Fatal("franchise")
		}
		facility, base := Datacenter, 225
		if coop {
			facility, base = CommunityAILab, 375
		}
		s.PeakResidents = 100
		if !s.Build((Street-1)*Cols+s.East+1, facility) {
			t.Fatal("facility")
		}
		local, bonus, fee := 0, 0, 0
		for day := 0; day < 64; day++ {
			s.People = nil
			s.NextDay()
			report := s.Last.AI[AIFood]
			local += s.Last.Harvest
			bonus += report.Bonus
			fee += report.Fee
			if s.People[0].Delivery.Amount != s.Last.Harvest || s.RoofStock != 0 {
				t.Fatal("undelivered harvest")
			}
		}
		expectedFee := 0
		if !coop {
			expectedFee = base * 9 / 10
		}
		if bonus != base || fee != expectedFee || local != 3*base-expectedFee {
			t.Fatal(coop, local, bonus, fee)
		}
	}
}

func TestCommunityLabIntensiveBatches(t *testing.T) {
	for _, tc := range []struct {
		farm          Room
		without, with int
	}{
		{Mycoculture, 60, 90}, {Hydroponics, 80, 120}, {Aquaculture, 100, 150}, {Spirulina, 70, 105},
	} {
		for _, lab := range []bool{false, true} {
			s := New(true)
			s.PeakResidents = 200
			s.Cash = 20000000
			s.ExpandSky()
			farm := (s.LobbyRow()-1)*Cols + s.East + 1
			home := farm + tc.farm.Width()
			if !s.Build(farm, tc.farm) || !s.Build(home, Hostel) {
				t.Fatal("setup", tc.farm)
			}
			if lab && !s.Build(home+Hostel.Width(), CommunityAILab) {
				t.Fatal("lab")
			}
			for n := 0; n < 5; n++ {
				s.People = append(s.People, Resident{ID: n + 1, Home: home, Cash: 1000})
			}
			s.Water, s.Chemicals, s.Recycling = 10, 10, 10
			s.NextDay()
			want := tc.without
			if lab {
				want = tc.with
			}
			if got := s.Production[farm].Output; got != want || s.Last.AI[AIFood].Bonus != want-tc.without {
				t.Fatal(tc.farm, lab, got, s.Last.AI[AIFood])
			}
		}
	}
}
