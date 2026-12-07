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
