package arcology

import (
	"encoding/json"
	"testing"
)

func TestDeliveryReachesOutlet(t *testing.T) {
	for mode := 0; mode < 3; mode++ {
		s := New(true)
		s.Build(Founding-1, Apartment)
		garden := Founding - Cols
		s.Build(garden, Beds)
		if mode > 0 {
			s.LiftUnlocked = true
			s.Build(Founding-Cols+6, Lift)
		}
		if mode == 2 {
			s.Build(Founding-Cols+7, FreightShaft)
		}
		s.People = []Resident{{Home: Founding - 1, Job: "Roof grower", Travel: Passenger{Level: -2}}}
		s.DayTick = shiftStart
		s.assignHarvest(9)
		sawTravel := false
		for i := 0; i < 600 && s.Food == 0; i++ {
			s.tickLift()
			s.tickDeliveries()
			p := s.People[0]
			d := p.Delivery
			if d.Stage == InTransit {
				if d.Freight != (mode == 2) || d.Elevator != (mode > 0) {
					t.Fatal("wrong route", mode, d)
				}
				sawTravel = sawTravel || p.Travel.StairTick > 0 || p.Travel.Riding || d.Freight && d.Walk == 1
			}
			if i == 90 {
				data, _ := json.Marshal(s)
				var resumed Settlement
				if err := json.Unmarshal(data, &resumed); err != nil || !resumed.Valid() {
					t.Fatal("delivery save", err)
				}
				s = resumed
			}
		}
		if s.Food != 9 || s.People[0].Delivery.Amount != 0 || !sawTravel {
			t.Fatal("uncompleted shipment", mode, s.Food)
		}
	}
}
func TestReplacementCreditAndSupports(t *testing.T) {
	s := New(true)
	garden := Founding - Cols
	if !s.Build(garden, Beds) || !s.Replace(garden, Tank) || s.Cash != 5_000_000-250-24_000+187 || s.CreditCents != 50 {
		t.Fatal("garden credit")
	}
	if !s.Build(Founding-1, Apartment) || s.Rooms[Founding-1+Cols] != Lobby {
		t.Fatal("supported apartment")
	}
	if !s.Replace(Founding-1, Empty) || s.Cash != 5_000_000-250-24_000+187-100_000 {
		t.Fatal("apartment credit")
	}
	if s.Build(Founding+Cols, Apartment) {
		t.Fatal("housing in lobby")
	}
}

func TestLegacyApartmentCreditAndUnaffordableReplacement(t *testing.T) {
	var rooms [20]Room
	rooms[9], rooms[12], rooms[13], rooms[14] = Apartment, Utility, Center, Kitchen
	raw, _ := json.Marshal(map[string]any{"Rooms": rooms, "BudgetVersion": 1, "Cash": 100, "Coop": true})
	var s Settlement
	if err := json.Unmarshal(raw, &s); err != nil || !s.Valid() {
		t.Fatal("migration", err)
	}
	oldHome := 2*Cols + FirstCol + 1
	if s.Refund(oldHome) != 1_350_000 {
		t.Fatal("historical purchase cost", s.Refund(oldHome))
	}
	before, _ := json.Marshal(s)
	if s.Replace(Founding+1, Apartment) {
		t.Fatal("unfunded replacement")
	}
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Fatal("failed replacement changed state")
	}
}

func TestInteriorRoofConnectsClosestStairs(t *testing.T) {
	for _, offset := range []int{1, 4} {
		s := New(true)
		origin := Founding - Cols
		edge, side := 0, 0
		if offset == 4 {
			edge, side = 5, 1
		}
		if !s.Build(origin+edge, Tank) || !s.Build(origin+offset, Beds) || s.StairRise != [2]int{} {
			t.Fatal("outdoor equipment raised stairs")
		}
		if !s.Build(origin+offset, Apartment) {
			t.Fatal("roof apartment")
		}
		if s.AccessFloors[FirstCol+edge] != 2 || s.StairRise[side] != 3 || s.StairRise[1-side] != 0 || !s.Stairs(1) {
			t.Fatal("floor or stair reach", s.AccessFloors, s.StairRise)
		}
		if s.Rooms[origin+edge-Cols] != Tank || s.Rooms[origin+offset-Cols] != Beds || s.Rooms[origin+edge] != Empty {
			t.Fatal("outdoor equipment or open floor lost")
		}
		b, _ := json.Marshal(s)
		var resumed Settlement
		if json.Unmarshal(b, &resumed) != nil || !resumed.Valid() || !resumed.Build(origin+edge, Apartment) {
			t.Fatal("saved blank floor cannot be fitted")
		}
	}
}

func TestWaterTankBelowGround(t *testing.T) {
	s := New(true)
	col := FirstCol + 2
	bay := (s.LobbyRow()+1)*Cols + col
	if !s.Build(bay, Tank) || !s.Valid() {
		t.Fatal("founding basement")
	}
	s.Water = 24
	s.NextDay()
	if s.Last.Rain != 4 || s.Water != 28 {
		t.Fatal("rain into basement tank", s.Last.Rain, s.Water)
	}
	if s.Build(bay+Cols, Tank) {
		t.Fatal("premature excavation")
	}
	s.PeakResidents = 50
	if !s.Build(bay+Cols, Apartment) || !s.Replace(bay+Cols, Tank) || !s.Valid() {
		t.Fatal("replace in deeper basement")
	}
	if s.Rooms[bay] != Tank || s.Rooms[bay+Cols] != Tank {
		t.Fatal("tank placement")
	}
}
