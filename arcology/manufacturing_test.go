package arcology

import "testing"

func TestManufacturingCatalogAndClosedLoop(t *testing.T) {
	seen := map[Room]bool{}
	for _, section := range Sections {
		for _, r := range section.Rooms {
			if seen[r] || r.Name() == "" || r.Width() < 1 || r.Height() < 1 {
				t.Fatal(r)
			}
			seen[r] = true
		}
	}
	if len(seen) != 31 {
		t.Fatal(len(seen))
	}
	primary, recovered := Smelter.Orders()[0], Foundry.Orders()[1]
	if (primary.Power+primary.Processing)*recovered.Products[0].Qty != 100*(recovered.Power+recovered.Processing)*primary.Products[0].Qty {
		t.Fatal("conversion cost per kg")
	}
	s := New(true)
	i := 0
	s.Rooms[i] = MetalShop
	s.moveGoods("aluminum kg", 100)
	s.runFactories([]int{i}, 1)
	s.completeProduction()
	if s.Goods("frame") != 1 || s.Goods("scrap kg") != 10 || s.Goods("aluminum kg") != 0 {
		t.Fatal(s.Manufacture.Stock)
	}
	s.Rooms[i] = Foundry
	if s.Demand()["recycling"] != 10 || s.runFactories([]int{i}, 1) != 0 || s.Plant(i).Reason != "Awaiting recycling" {
		t.Fatal("missing shared recycling")
	}
	s.Recycling = 11
	if s.runFactories([]int{i}, 1) == 0 || s.Recycling != 1 || s.Goods("scrap kg") != 10 {
		t.Fatal("wrong foundry feedstock")
	}
	s.CycleOrder(i)
	s.completeProduction()
	if s.Goods("aluminum kg") != 980 {
		t.Fatal("mixed recycling output")
	}
	s.ToggleMarketSupply(i)
	if s.runFactories([]int{i}, 1) != 0 || s.Plant(i).Reason != "Awaiting scrap kg" {
		t.Fatal(s.Plant(i))
	}
	s.ToggleMarketSupply(i)
	s.runFactories([]int{i}, 1)
	s.completeProduction()
	if s.Goods("aluminum kg") != 1960 || s.Manufacture.ImportedScrap != 990 || s.Manufacture.LocalScrap != 10 {
		t.Fatal(s.Manufacture)
	}
}

func TestPrecisionProgressionBothCharters(t *testing.T) {
	for _, coop := range []bool{true, false} {
		s := New(coop)
		s.PeakResidents = 200
		s.Cash = 10000000000
		if s.Technology().Unlocked(WaferShop) {
			t.Fatal("freight gate")
		}
		s.LinkRegion()
		if coop {
			s.Rooms[0] = CommunityAILab
		} else {
			s.Rooms[0] = Datacenter
		}
		for tier := range Grades {
			fab := Fab1000 + Room(tier)
			if !s.Technology().Unlocked(fab) || s.Quote(fab) != 25000000<<(2*tier) || s.FabReady(fab) {
				t.Fatal(tier)
			}
			for _, m := range s.FabKit(fab) {
				s.moveGoods(m.Good, m.Qty)
			}
			placed := false
			for i := range s.Rooms {
				if s.Build(i, fab) {
					placed = true
					break
				}
			}
			if !placed || s.FabReady(fab) {
				t.Fatal("fit-out", tier)
			}
			i := 1
			s.Rooms[i] = PackagingShop
			f := s.factoryState()
			f.Plants[i] = FactoryState{Order: tier}
			s.moveGoods(dies(tier), 8)
			for lot := 0; lot < 8; lot++ {
				if tier < 4 && s.Technology().Unlocked(fab+1) {
					t.Fatal("early qualification")
				}
				if s.runFactories([]int{i}, 1) == 0 {
					t.Fatal(s.Plant(i))
				}
				s.completeProduction()
			}
			if f.Qualified[tier] != 8 || s.Goods(Chip(tier)) != 8 || !s.InstallChips() || s.StockBonus() != ComputeBonus[tier+1] {
				t.Fatal(tier, f)
			}
			if !s.ShipSale(Chip(tier), 7) || s.ShipSale(Chip(tier), 1) {
				t.Fatal("double sale")
			}
			want := 100 + s.StockBonus()
			if !coop {
				want = 100 + s.StockBonus() - s.StockBonus()*9/10
			}
			if got := s.aiProduction(AIFood, 100, 100); got != want {
				t.Fatal(coop, tier, got, want)
			}
			s.ExpandSky()
		}
	}
}
