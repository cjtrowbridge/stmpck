package arcology

import (
	"encoding/json"
	"testing"
)

func TestCharterFarmEconomy(t *testing.T) {
	for _, c := range []struct {
		coop        bool
		cash, meals int
	}{{true, 5_000_000, 375}, {false, 10_000_000, 225}} {
		for _, garden := range []Room{Beds, SolarGarden} {
			s := New(c.coop)
			if s.Cash != c.cash || !s.Build(Founding-Cols, garden) {
				t.Fatal("founding balance or garden")
			}
			if !c.coop && !s.Build(Founding+6, Franchise) {
				t.Fatal("outlet")
			}
			// One paid grower for 32 days, with a save and reload during a partial harvest.
			if !s.Build(Founding-1, Apartment) {
				t.Fatal("housing")
			}
			total := 0
			for day := 0; day < 32; day++ {
				s.People = nil
				s.NextDay()
				total += s.Last.Harvest
				if len(s.People) != 1 || s.People[0].Delivery.Amount != s.Last.Harvest || s.RoofStock != 0 {
					t.Fatal("delivery", c, garden, day, s.Last.Harvest)
				}
				if day == 5 {
					b, err := json.Marshal(s)
					if err != nil {
						t.Fatal(err)
					}
					var loaded Settlement
					if json.Unmarshal(b, &loaded) != nil || !loaded.Valid() || loaded.Cash != s.Cash || loaded.HarvestRemainder != s.HarvestRemainder {
						t.Fatal("harvest save")
					}
					s = loaded
				}
			}
			if total != c.meals || s.HarvestRemainder != 0 {
				t.Fatal("32-day production", c, garden, total)
			}
		}
	}
}
