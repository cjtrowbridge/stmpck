package salvagecorps

import "testing"

func TestReachableNames(t *testing.T) {
	for _, kind := range []string{"shuttle", "stealth", "donor", "dog", "scrap", "pond", "ramp", "bench", "pump", "hose", "hatch", "cassette", "player", "tug"} {
		seen := map[string]bool{}
		for seed := uint64(0); seed < 4096; seed++ {
			y := New(seed)
			o := Object{Site: Site{-5, 3, 0}, Kind: kind}
			name := y.EntityName(o)
			o.Point = Point{4, 2}
			if name == "" || y.EntityName(o) != name {
				t.Fatalf("%s identity depends on movement", kind)
			}
			seen[name] = true
		}
		if len(seen) < 100 {
			t.Fatalf("%s has only %d names", kind, len(seen))
		}
	}
}

func TestPondAtStern(t *testing.T) {
	y := New(218)
	for _, site := range []Site{{0, 0, Shuttle}, {1, 0, Stealth}, {0, 1, Donor}} {
		ship := site.Object(y.Seed)
		y.Player = ship.Point
		found := false
		y.Objects(func(o Object) {
			if o.Site.X != site.X || o.Site.Y != site.Y {
				return
			}
			if o.Site == site && !found {
				t.Fatal("pond must be drawn before hull")
			}
			if o.Kind != "pond" {
				return
			}
			found = true
			if dist(o.Point, ship.Point) < 1 || dist(o.Point, ship.Point) > 2 {
				t.Fatal("bank unreachable")
			}
			if site.Slot == Donor && o.Point.X >= ship.Point.X || site.Slot != Donor && o.Point.Y <= ship.Point.Y {
				t.Fatal("pond ahead of ship")
			}
		})
		if !found {
			t.Fatal("missing pond")
		}
	}
}
