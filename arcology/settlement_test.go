package arcology

import "testing"

func TestTwoFoundingEconomies(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		if s.Build(9, Apartment) || s.Build(15, Recycler) {
			t.Fatal("premature construction")
		}
		if !s.Build(8, Lift) || !s.Build(9, Apartment) {
			t.Fatal("housing")
		}
		if !coop && !s.Build(15, Franchise) {
			t.Fatal("franchise")
		}
		s.NextDay()
		if s.Last.Imported != 1 || s.Last.Served != 1 || len(s.People) != 1 || s.People[0].Wage == 0 || s.People[0].Rent == 0 || (s.People[0].Meal == 0) != coop {
			t.Fatalf("opening %+v", s)
		}
		s.Build(0, Beds)
		s.Export = true
		s.NextDay()
		if !s.Harvested || s.Last.Exported != s.Last.Harvest-s.Last.Served || s.Last.Imported != 0 || s.Food != 0 {
			t.Fatalf("harvest %+v", s.Last)
		}
		waste, wrong := Treatment, Biogas
		if coop {
			waste, wrong = Biogas, Treatment
		}
		if s.Build(10, waste) || !s.Build(11, Recycler) || !s.Build(3, Tank) || s.Build(10, wrong) || !s.Build(10, waste) {
			t.Fatal("waste gates", coop)
		}
		s.NextDay()
		if s.Last.Treated != 0 {
			t.Fatal("treatment without water")
		}
		s.NextDay()
		if s.Last.Treated == 0 || s.Recycling == 0 || (s.Last.Power > 0) != coop || !s.Valid() {
			t.Fatal("waste operation", s)
		}
	}
}
func TestWellDrawdownAndDeparture(t *testing.T) {
	s := New(false)
	s.Build(17, Well)
	s.Build(15, Apartment)
	for s.Table() <= s.WellDepth {
		s.NextDay()
		s.Water = 0 // Drain the reservoir to keep drawing from the well.
	}
	s.NextDay()
	if s.Last.Pumped != 0 || s.Departure == "" {
		t.Fatal("dry well or departures", s)
	}
	cash, cost := s.Capital, s.DrillCost()
	if !s.Redrill() || s.Capital != cash-cost || s.Redrill() {
		t.Fatal("drilling price")
	}
	s.NextDay()
	if s.Last.Pumped == 0 {
		t.Fatal("deeper well still dry")
	}
}

func TestConstructionBudgetTrial(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		start := s.Capital
		if !s.Build(15, Apartment) || s.Capital != start-1_800_000 || s.Cash != OperatingReserve {
			t.Fatal("first apartment funding", s)
		}
		s.Capital = 1
		if s.Build(8, Lift) || s.Rooms[8] != Empty || s.Cash != OperatingReserve || s.Capital != 1 {
			t.Fatal("operating cash spent on lift")
		}
		s.Cash += 20_000
		s.Reinvest()
		s.Reinvest()
		if s.Capital != 20_001 || s.Cash != OperatingReserve {
			t.Fatal("duplicate surplus transfer")
		}
		s = New(coop)
		for d := 0; d < 30; d++ {
			s.RivalDay()
		}
		t.Logf("30 days co-op=%t residents=%d capital=%d operations=%d franchise=%d", coop, len(s.People), s.Capital, s.Cash, s.ShopCash)
		if len(s.People) == 0 || !s.Harvested || !s.Has(Recycler) || !s.Valid() {
			t.Fatal("opening failed", s)
		}
	}
}
func TestMonthlyGrossRent(t *testing.T) {
	s := New(false)
	s.Build(15, Apartment)
	for i := 0; i < 24; i++ {
		s.People = append(s.People, Resident{Home: 15, ID: i + 1, Cash: 5000})
	}
	s.Build(8, Lift)
	s.Build(9, Franchise)
	total := 0
	for i := 0; i < 30; i++ {
		s.NextDay()
		total += s.Last.Rent
	}
	if total != 12_000 {
		t.Fatalf("full bay monthly rent %d", total)
	}
}
