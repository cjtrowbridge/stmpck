package salvagecorps

import "testing"

func TestWallMountsAndLadderMovement(t *testing.T) {
	for slot, d := range decks {
		y := New(5)
		s := Site{Slot: slot}
		y.Enter(s)
		for _, o := range d.fixtures {
			w, h := o.Footprint()
			if o.Kind == "Bridge navigation console" {
				for _, room := range d.rooms {
					if room.Name != d.floor[tile(o.Point)] {
						continue
					}
					b := room.Bounds
					center := Point{float64(b.Min.X+b.Max.X-1) / 2, float64(b.Min.Y+b.Max.Y-1) / 2}
					if dist(o.Point, center) > .51 || d.wallFit(o.cells()) {
						t.Fatal("helm off center", slot, o.Point, center)
					}
				}
				continue
			}
			if w != h && o.Kind != engine && !d.wallFit(o.cells()) {
				t.Fatal("long side away from wall", slot, o)
			}
		}
		dir := s.LadderDirection()
		if d.floor[tile(plus(d.ladder, dir))] != "" || (dir == Point{}) {
			t.Fatal("missing supporting wall", slot)
		}
		y.Cabin = minus(d.ladder, dir)
		for range 45 {
			y.Move(dir.X, dir.Y)
		}
		if !same(y.Roof, s) {
			t.Fatal("held direction failed to climb or bounced", slot)
		}
		for range 24 {
			y.Move(-dir.X, -dir.Y)
		}
		for range 45 {
			y.Move(dir.X, dir.Y)
		}
		if !same(y.Interior, s) {
			t.Fatal("failed to descend", slot)
		}
	}
}
func TestDirectionalWindows(t *testing.T) {
	for slot, d := range decks {
		y := New(3)
		s := Site{Slot: slot}
		y.Enter(s)
		for _, room := range d.rooms {
			for turn, v := range windowNormals {
				exposed, covered := false, false
				for p, name := range d.floor {
					if name != room.Name {
						continue
					}
					if d.exteriorFace(p, v) {
						exposed = true
					}
					if t, ok := d.windows[p]; !ok || t != turn {
						continue
					}
					stand := p
					for q, glass := range d.views {
						if glass == p {
							stand = q
							break
						}
					}
					y.Cabin = point(stand)
					world, out, ok := y.Window()
					if !ok || out != point(v) || world != s.World(point(p)) || !d.exteriorFace(p, v) || d.solid[stand] {
						t.Errorf("unusable window %d %s %v at %v", slot, room.Name, v, p)
						continue
					}
					covered = true
				}
				if exposed && !covered {
					t.Errorf("missing window %d %s %v", slot, room.Name, v)
				}
			}
		}
		y.Cabin = d.entry
		if _, _, ok := y.Window(); ok {
			t.Fatal("window view persisted at entrance", slot)
		}
	}
}
func TestEnginePondsAndDrinking(t *testing.T) {
	for slot, d := range decks {
		s := Site{Slot: slot}
		y := New(8)
		y.Home = &s
		var pools []Object
		y.ponds(0, 0, func(o Object) { pools = append(pools, o) })
		drives := 0
		for _, o := range d.fixtures {
			if o.Kind != engine {
				continue
			}
			p := pools[drives]
			drives++
			want := s.World(Point{o.Point.X, o.Point.Y + 3.5})
			if p.Point != want || s.RoofTile(p.Point) != "" {
				t.Fatal("disconnected pond", slot, p)
			}
		}
		if len(pools) != drives {
			t.Fatal("pond count", slot)
		}
	}
	y := New(101)
	s := Site{Slot: Shuttle}
	y.Enter(s)
	// Observe the nearby pond without drawing aggression away from it.
	drank, returned := false, false
	var visitor Site
	for range 2400 {
		y.dogTick()
		for _, e := range y.Dogs {
			if e.Mode == "drinking" {
				drank = true
				visitor = e.Site
				if dist(e.At, e.Water) > .81 {
					t.Fatal("drinking away from water")
				}
			}
		}
		if drank && y.DogMode(visitor) == "returning" {
			returned = true
			break
		}
	}
	if !drank || !returned {
		t.Fatal("incomplete pond visit")
	}
}
func TestCloserHullsAndRoofMigration(t *testing.T) {
	start := Site{Slot: Shuttle}
	east := Site{1, 0, Stealth}
	south := Site{0, 1, Donor}
	if dist(start.Origin(), east.Origin()) != 23 || dist(start.Origin(), south.Origin()) != 26 {
		t.Fatal("starter hull positions")
	}
	y := New(44)
	y.Roof = &east
	y.LastBerth = &east
	y.DeckVersion = 4
	y.Player = plus(Point{47, -2}, decks[Stealth].entry)
	y.UpgradeDeck()
	if !y.Valid() || y.Player != east.World(decks[Stealth].entry) {
		t.Fatal("old roof position lost")
	}
}

func TestOldSaveAtCenterConsole(t *testing.T) {
	y := New(12)
	s := Site{Slot: Stealth}
	y.Enter(s)
	y.Home = &s
	y.DeckVersion = 5
	for _, o := range decks[s.Slot].fixtures {
		if o.Kind == "Bridge navigation console" {
			y.Cabin = o.Point
		}
	}
	y.UpgradeDeck()
	if !y.Valid() || !same(y.Home, s) || !same(y.Interior, s) || !y.canStand(y.Cabin) {
		t.Fatal("could not resume old bridge save")
	}
}
