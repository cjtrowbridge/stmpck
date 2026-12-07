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
			s.Build(Founding, Lift)
		}
		if mode == 2 {
			s.Build(Founding, FreightLift)
		}
		s.People = []Resident{{Home: Founding - 1, Job: "Roof grower", Travel: Passenger{Level: -2}}}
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
	if !s.Build(garden, Beds) || !s.Replace(garden, Tank) || s.Cash != 3_000_000-250-24_000+187 || s.CreditCents != 50 {
		t.Fatal("garden credit")
	}
	if !s.Build(Founding-1, Apartment) || s.Rooms[Founding-1+Cols] != Lobby {
		t.Fatal("supported apartment")
	}
	if !s.Replace(Founding-1, Empty) || s.Cash != 3_000_000-250-24_000+187-250_000 {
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
