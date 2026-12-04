package salvagecorps

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func perform(t *testing.T, y *Yard, o Object, a string) {
	t.Helper()
	i := slices.Index(y.Actions(o), a)
	if i < 0 {
		t.Fatalf("missing %s on %s: %v", a, o.Kind, y.Actions(o))
	}
	y.Use(o, i)
}
func TestRoofFootprintAndAccess(t *testing.T) {
	for k, d := range decks {
		y := New(7)
		site := Site{Slot: k}
		y.Enter(site)
		ladder := Object{Site: site, Point: d.ladder, Kind: "Roof ladder"}
		perform(t, &y, ladder, "Climb to roof")
		if !same(y.Roof, site) || y.Interior != nil || y.Player != site.Ladder() || !y.Valid() {
			t.Fatal("boarding roof", k)
		}
		for p, name := range d.floor {
			world := site.World(point(p))
			if site.RoofTile(world) != name || y.RoofArt(world) == "" {
				t.Fatal("roof footprint", k, p)
			}
		}
		b := site.RoofBounds()
		if y.roofMove(Point{float64(b.Max.X), float64(b.Max.Y)}) {
			t.Fatal("walked off roof")
		}
		perform(t, &y, ladder, "Descend to deck")
		if y.Roof != nil || y.Cabin != d.ladder {
			t.Fatal("ladder mismatch")
		}
	}
	y := New(42)
	s := Site{0, 1, Donor}
	r := y.landmark(Site{0, 1, Ramp}).Point
	pass := false
	for _, v := range steps {
		q := plus(r, point(v))
		if s.RoofTile(q) != "" && y.dogStep(r, q) {
			pass = true
		}
	}
	if !pass {
		t.Fatal("liner ramp does not connect")
	}
	other := Site{Slot: Shuttle}
	edge := other.World(Point{4, 3})
	if other.RoofTile(edge) == "" || y.dogStep(plus(edge, Point{1, 0}), edge) {
		t.Fatal("dog climbed bare hull")
	}
}
func TestBarkRadius(t *testing.T) {
	y := New(4)
	s := Site{-8, 8, Dog}
	source := y.patrol(s)
	y.Player = source
	close := Site{-7, 8, Dog}
	far := Site{-8, 9, Dog}
	y.Dogs = []Encounter{{Site: s, At: source, Mode: "chasing"}, {Site: close, At: plus(source, Point{8.9, 0}), Mode: "returning"}, {Site: far, At: plus(source, Point{0, 9.1}), Mode: "returning"}}
	for y.dogPhase(s)%96 != 95 {
		y.DogClock = (y.DogClock + 1) % 720
	}
	y.dogTick()
	if y.DogMode(close) != "chasing" || !y.encounter(close).Alerted || y.DogMode(far) == "chasing" {
		t.Fatal("bark distance", y.Dogs)
	}
}
func TestMedicalControls(t *testing.T) {
	y := New(3)
	s := Site{Slot: Shuttle}
	y.Enter(s)
	o := Object{Site: s, Kind: medical}
	if !strings.Contains(y.Diagnostic(o), "0 injuries") {
		t.Fatal("missing diagnosis")
	}
	if len(y.Actions(o)) != 0 {
		t.Fatal("healthy patient offered treatment")
	}
	y.Wounds = 2
	for want := 1; want >= 0; want-- {
		perform(t, &y, o, "Treat")
		if y.Wounds != want || y.doses(s) != want+1 {
			t.Fatal("treatment accounting", y.Wounds, y.doses(s))
		}
	}
	if len(y.Actions(o)) != 0 {
		t.Fatal("treatment continued after healing")
	}
	y.Wounds = 1
	perform(t, &y, o, "Treat")
	y.Wounds = 1
	if slices.Contains(y.Actions(o), "Treat") {
		t.Fatal("used empty cartridge")
	}
	o.Site = Site{Slot: Survey}
	y.Enter(o.Site)
	for i := 0; i < 100; i++ {
		y.Seed = uint64(i)
		if !y.localPanel(o) {
			if len(y.Actions(o)) != 0 {
				t.Fatal("dead display accepts commands")
			}
			return
		}
	}
	t.Fatal("no damaged display")
}
func TestPointDefense(t *testing.T) {
	for _, energy := range []bool{false, true} {
		y := New(500)
		s := Site{Slot: Shuttle}
		y.Enter(s)
		y.Home = &s
		mill := Object{Site: s, Kind: "CNC mill"}
		if energy {
			perform(t, &y, mill, "Fit energy PDC")
		} else {
			perform(t, &y, mill, "Fit projectile PDC")
			perform(t, &y, mill, "Mill and load six rounds")
		}
		arm := y.arm(s)
		m := y.Mounts(s)[0]
		sign := -1.
		if energy {
			sign = 1
		}
		pos := plus(m.Point, Point{2 * sign, -1})
		dog := Site{Slot: Dog}
		y.Dogs = []Encounter{{Site: dog, At: pos, Mode: "returning"}}
		if !y.clearShot(s, m, pos) || y.clearShot(s, m, plus(m.Point, Point{11 * sign, 0})) || y.clearShot(s, m, plus(m.Point, Point{-10 * sign, 0})) {
			t.Fatal("mount visibility", m, pos)
		}
		var orders Orders
		orders.Kill[0] = true
		y.contacts(s, m, func(o Object) {
			if o.Slot == Dog {
				orders.Except = append(orders.Except, o.Site)
			}
		})
		y.SaveOrders(s, orders)
		y.Power = 3
		y.defenseTick()
		if y.dead(dog) || y.Power != 3 {
			t.Fatal("exception ignored")
		}
		orders.Except = slices.DeleteFunc(slices.Clone(orders.Except), func(v Site) bool { return v == dog })
		y.SaveOrders(s, orders)
		y.Power = 0
		y.defenseTick()
		if y.dead(dog) {
			t.Fatal("fired without power")
		}
		y.Power = 2
		if !energy {
			arm.Magazine = 0
			y.defenseTick()
			if y.dead(dog) {
				t.Fatal("empty magazine fired")
			}
			arm.Magazine = 1
		}
		y.defenseTick()
		if !y.dead(dog) || arm.Magazine != 0 || y.Power != 1 || len(y.Fleet.Splashes) != 1 || y.encounter(dog) != nil {
			t.Fatal("did not resolve hit", y.Fleet, y.Power)
		}
		y.SystemClock = 1
		for range 150 {
			y.defenseTick()
		}
		if len(y.Fleet.Splashes) != 1 || !y.Fleet.Splashes[0].Settled || y.Fleet.Splashes[0].Ticks != smearTicks {
			t.Fatal("missing settled smear")
		}
		raw, _ := json.Marshal(y)
		var restored Yard
		if json.Unmarshal(raw, &restored) != nil || !restored.Valid() || !restored.dead(dog) {
			t.Fatal("save did not preserve removed contact")
		}
		for range smearTicks {
			restored.defenseTick()
		}
		if len(restored.Fleet.Splashes) != 0 {
			t.Fatal("smear failed to expire")
		}
		other := Site{1, 0, Stealth}
		if restored.ShipDefense(other).Orders.Kill[0] {
			t.Fatal("orders leaked between ships")
		}
	}
}

func TestDogFollowsRampOntoRoof(t *testing.T) {
	y := New(22)
	s := Site{0, 1, Donor}
	r := y.landmark(Site{0, 1, Ramp}).Point
	target, ok := y.access(s)
	if !ok {
		t.Fatal("missing ramp")
	}
	e := Encounter{At: r}
	for range 90 {
		y.DogClock = (y.DogClock + 1) % 720
		y.dogWalk(&e, target, .035)
	}
	if e.At != target || s.RoofTile(e.At) == "" {
		t.Fatal("dog stuck below ramp", e.At, target)
	}
}
func TestLegacyWorldMigration(t *testing.T) {
	y := New(16)
	s := Site{1, 0, Stealth}
	y.Enter(s)
	y.Home = &s
	y.DeckVersion = 3
	y.Wounds = 1
	y.Trust = 2
	friend := Site{1, 0, Dog}
	y.FriendAt = &friend
	y.Dogs = []Encounter{{Site: friend, At: friend.Object(y.Seed).Point, Mode: "eating", Ticks: 100}}
	y.UpgradeDeck()
	if !y.Valid() || y.Dogs[0].Ticks != 100 || y.TrustAt(friend) != 2 || y.Wounds != 1 || y.Player != s.Object(y.Seed).Point {
		t.Fatal("lost legacy state")
	}
}

func TestPursuitExpiresThroughPackAlerts(t *testing.T) {
	for _, alerted := range []bool{false, true} {
		y := New(4)
		dog := Site{-8, 8, Dog}
		at := y.patrol(dog)
		y.Dogs = []Encounter{{Site: dog, At: at, Mode: "chasing", Alerted: alerted}}
		for tick := 1; tick <= chaseLimit; tick++ {
			e := y.encounter(dog)
			// Keep the player and the den in range while simulating a blocked route.
			e.At = at
			y.Player = plus(at, Point{0, 1})
			y.dogTick()
			if tick < chaseLimit && y.DogMode(dog) != "chasing" {
				t.Fatal("early disengagement", tick)
			}
		}
		if e := y.encounter(dog); e.Mode != "returning" || e.Ticks != disengageTicks {
			t.Fatal("unbounded pursuit", e)
		}
		for range disengageTicks - 1 {
			y.broadcast(Site{-7, 8, Dog}, y.encounter(dog).At)
			y.dogTick()
			if y.DogMode(dog) != "returning" {
				t.Fatal("immediate reacquisition")
			}
		}
	}
}
func TestBroadsideBurst(t *testing.T) {
	for slot := range decks {
		y := New(500)
		s := Site{Slot: slot}
		arm := y.arm(s)
		arm.Projectile = true
		arm.Energy = true
		for _, m := range y.Mounts(s) {
			dx := -1.
			if m.Energy {
				dx = 1
			}
			if s.RoofTile(m.Point) != "" || s.RoofTile(plus(m.Point, Point{-dx, 0})) == "" {
				t.Fatalf("mount off wall: %v %v", s, m)
			}
		}
	}
	y := New(500)
	s := Site{Slot: Shuttle}
	y.Home = &s
	arm := y.arm(s)
	arm.Projectile = true
	arm.Magazine = 3
	arm.Orders.Kill[0] = true
	y.Power = 5
	m := y.Mounts(s)[0]
	y.contacts(s, m, func(o Object) {
		if o.Slot == Dog {
			arm.Orders.Except = append(arm.Orders.Except, o.Site)
		}
	})
	for i := range 4 {
		site := Site{900 + i, 0, Dog}
		y.Dogs = append(y.Dogs, Encounter{Site: site, Mode: "returning", At: plus(m.Point, Point{-2, float64(i) - 1})})
	}
	for tick := 1; tick <= 25; tick++ {
		y.SystemClock = tick
		y.defenseTick()
		if got := len(y.Fleet.Splashes); got != min(3, tick/5) {
			t.Fatalf("tick %d hit count %d", tick, got)
		}
	}
	if arm.Magazine != 0 || y.Power != 2 || len(y.Dogs) != 1 {
		t.Fatal("burst resource or target accounting")
	}
}

func TestInstalledMagazineMatchesMountAndInventory(t *testing.T) {
	for slot, d := range decks {
		y := New(5)
		s := Site{Slot: slot}
		y.Enter(s)
		count := func() int {
			n := 0
			y.Objects(func(o Object) {
				if o.Kind == magazine {
					n++
				}
			})
			return n
		}
		if !y.HasMount(s, false) && count() != 0 {
			t.Fatal("magazine without mount", slot)
		}
		arm := y.arm(s)
		arm.Projectile = true
		arm.Magazine = 7
		o := s.magazineObject()
		p := tile(o.Point)
		if w, h := o.Footprint(); w != 1 || h != 1 || count() != 1 || y.Mounts(s)[0].Point != s.World(plus(o.Point, Point{-1, 0})) || d.floor[p] == "" {
			t.Fatal("magazine placement", slot, o)
		}
		for _, fixture := range d.fixtures {
			if p.In(fixture.cells()) {
				t.Fatal("magazine overlaps", slot, fixture.Kind)
			}
		}
		rows := y.Inventory(s)
		if rows[len(rows)-1] != (InstalledMachine{magazine, d.floor[p]}) || y.ShipDefense(s).Magazine != 7 {
			t.Fatal("magazine inventory", slot)
		}
		t.Log("magazine tile", slot, p)
	}
}
