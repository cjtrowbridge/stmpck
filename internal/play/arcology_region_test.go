package play

import (
	a "ebe-boilerplate/arcology"
	"testing"
)

func TestRegionalCargoSurvivesSaveAndPaysOnce(t *testing.T) {
	for _, charter := range []int{0, 1} {
		c := NewCollection()
		c.New(ArcologyID, charter, 42)
		if c.VisitSite(1) {
			t.Fatal("early expansion")
		}
		original := c.Arcology.Cash
		c.Arcology.PeakResidents = 200
		if !c.VisitSite(1) || c.Arcology.Cash+c.SiteAt(0).Cash != original {
			t.Fatal("founding capital")
		}
		s := &c.Arcology
		if !s.HasDeposit(a.CopperMine) || s.HasDeposit(a.ClayMine) || c.SiteAt(0).HasDeposit(a.CopperMine) {
			t.Fatal("geology")
		}
		built := false
		for i := range s.Rooms {
			if s.Build(i, a.CopperMine) {
				if !s.OnDeposit(i, a.CopperMine) {
					t.Fatal(i)
				}
				built = true
				break
			}
		}
		if !built {
			t.Fatal("underground placement")
		}
		s.FreightGoods("copper", 4, 0)
		before := s.Cash
		if !c.SendCargo(1, 0, "copper", 4) || s.Cash-before != 4*a.SalePrice("copper") || c.SiteAt(0).Goods("copper") != 0 || c.SendCargo(1, 0, "copper", 1) {
			t.Fatal("dispatch")
		}
		data, err := c.Encode()
		if err != nil {
			t.Fatal(err)
		}
		c, err = Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		c.SiteAt(0).ToggleFactoryExports()
		for range a.DayTicks {
			c.TickRegion()
		}
		if len(c.Cargo) != 0 || c.SiteAt(0).Goods("copper") != 4 || !c.SiteAt(0).Technology().Unlocked(a.WaferShop) || !c.VisitSite(0) {
			t.Fatal("receipt")
		}
		if err = c.Validate(); err != nil {
			t.Fatal(err)
		}
	}
}
