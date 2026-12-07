package arcology

import (
	"encoding/json"
	"testing"
)

func TestIntensiveSites(t *testing.T) {
	for _, coop := range []bool{true, false} {
		for r := Mycoculture; r <= Spirulina; r++ {
			s := New(coop)
			s.Cash = 10_000_000
			s.PeakResidents = 199
			s.ExpandSky()
			i := (s.LobbyRow()-1)*Cols + s.East + 1
			if s.Build(i, r) {
				t.Fatal("early unlock", r)
			}
			s.PeakResidents++
			upperRight := i - (r.Height()-1)*Cols + r.Width() - 1
			s.Rooms[upperRight] = Apartment
			if s.Build(i, r) {
				t.Fatal("overlap", r)
			}
			s.Rooms[upperRight] = Empty
			if !s.Build(i, r) || !s.Valid() {
				t.Fatal("build", r)
			}
			for y := 0; y < r.Height(); y++ {
				for x := 0; x < r.Width(); x++ {
					j := i - y*Cols + x
					if s.RoomAnchor(j) != i || s.Build(j, Apartment) {
						t.Fatal("footprint", r, x, y)
					}
				}
			}
			if !s.Replace(i, Empty) || s.RoomAnchor(upperRight) != upperRight {
				t.Fatal("remove", r)
			}
		}
	}
}
func TestSpirulinaShipment(t *testing.T) {
	s := New(true)
	s.PeakResidents = 200
	s.ExpandSky()
	i := (s.LobbyRow()-1)*Cols + s.East + 1
	home := i + 2
	if !s.Build(i, Spirulina) || !s.Build(home, Hostel) {
		t.Fatal("construction")
	}
	for n := 0; n < 5; n++ {
		s.People = append(s.People, Resident{ID: n + 1, Home: home, Cash: 1000, Travel: Passenger{Level: -1}})
	}
	s.Water = 2
	s.Recycling = 2
	s.Export = false
	s.NextDay()
	if b := s.Production[i]; b.Drying != 70 || b.Ready != 0 || s.Last.Harvest != 70 || s.Water != 0 || s.Recycling != 0 {
		t.Fatal("batch", b)
	}
	raw, _ := json.Marshal(s)
	var loaded Settlement
	if json.Unmarshal(raw, &loaded) != nil || !loaded.Valid() {
		t.Fatal("drying save")
	}
	for loaded.DayTick < DayTicks/2 {
		loaded.Tick()
	}
	if loaded.Food != loaded.PurchasedFood || loaded.Production[i].Drying != 70 {
		t.Fatal("early shipment")
	}
	for loaded.DayTick < DayTicks-1 {
		loaded.Tick()
	}
	if loaded.Food-loaded.PurchasedFood != 70 || loaded.Production[i].Drying != 0 {
		t.Fatal("delivery", loaded.Food, loaded.Production[i])
	}
	loaded.NextDay()
	if loaded.Production[i].Output != 0 {
		t.Fatal("processed without inputs")
	}
}
func TestIntensiveInputsAndImports(t *testing.T) {
	s := New(false)
	s.Cash = 5000
	sites := []int{0, 4, 8, 12}
	for j, r := range []Room{Hydroponics, ChemicalFactory, Mycoculture, Aquaculture} {
		s.Rooms[sites[j]] = r
	}
	identity := func(_, n, _ int) int { return n }
	s.Chemicals = 2
	s.Water = 10
	s.Recycling = 4
	power := s.runIndustry(sites, 4, identity)
	s.finishBatches()
	if power != 18 || s.Chemicals != 8 || s.Water != 0 || s.Recycling != 0 || s.Last.Harvest != 144 || s.accounts().ChemicalImports != 0 {
		t.Fatal("local production", power, s.Last.Harvest)
	}
	s.Chemicals = 1
	s.Water = 3
	s.runIndustry(sites, 1, identity)
	if s.Cash != 4988 || s.Chemicals != 0 || s.accounts().ChemicalImports != 1 || s.accounts().ChemicalPurchases != 1200 || s.accounts().ImportValue != 1200 {
		t.Fatal("chemical import")
	}
}

func TestChemicalStockTradeAndDemand(t *testing.T) {
	s := New(true)
	s.Rooms[0], s.Rooms[1] = ChemicalFactory, Hydroponics
	identity := func(_, n, _ int) int { return n }
	s.Water = 5
	s.runIndustry([]int{0, 1}, 2, identity)
	l := &s.Last
	if !s.ChemicalMarket || l.ChemicalDemand != 2 || l.ChemicalIn != 2 || l.ChemicalUsed != 2 || l.ChemicalMade != 0 {
		t.Fatal("before release", *l)
	}
	s.ExportChemicals = true
	cash := s.Cash
	s.releaseIndustryFood()
	s.releaseIndustryFood()
	m := s.accounts()
	if l.ChemicalMade != 8 || s.Chemicals != 2 || l.ChemicalOut != 6 || s.Cash != cash+60 || m.ChemicalSales != 6000 || m.ChemicalPurchases != 2400 || m.ExportValue != 6000 || l.FoodTradeDollars != 0 {
		t.Fatal("settled", *l, *m)
	}
}

func TestFishAndFungiRequireRecycling(t *testing.T) {
	for room, units := range map[Room]int{Mycoculture: 1, Aquaculture: 3} {
		s := New(true)
		s.Rooms[0] = room
		s.Water = room.Recipe().Water
		s.Chemicals = 10
		output := func(_, amount, _ int) int { return amount }
		s.runIndustry([]int{0}, 1, output)
		if s.Production[0].Output != 0 {
			t.Fatal(room, "ran without recycling")
		}
		s.Recycling = units
		s.runIndustry([]int{0}, 1, output)
		if s.Production[0].Output == 0 || s.Recycling != 0 || s.Chemicals != 10 || s.ChemicalMarket || s.Last.ChemicalIn != 0 {
			t.Fatal(room, "incorrect inputs", s.Last)
		}
	}
}
