package salvagecorps

import (
	"encoding/json"
	"testing"
)

func TestRecovery(t *testing.T) {
	for _, route := range []struct {
		class int
		rig   string
	}{{Shuttle, "Fit defender"}, {Shuttle, "Fit winch"}, {Stealth, "Borrow stern emitter"}} {
		t.Run(route.rig, func(t *testing.T) {
			y := New(824)
			home := Site{0, 0, route.class}
			if route.class == Stealth {
				home.X = 1
			}
			donor := Site{0, 1, Donor}
			use := func(kind, action string) {
				t.Helper()
				found := false
				y.Objects(func(o Object) {
					if found || o.Kind != kind {
						return
					}
					region := home
					if kind == "ramp" {
						region = donor
					}
					if y.Interior == nil && (o.Site.X != region.X || o.Site.Y != region.Y) {
						return
					}
					for i, a := range y.Actions(o) {
						if a == action {
							y.Use(o, i)
							found = true
							return
						}
					}
				})
				if !found {
					t.Fatalf("missing %s at %s", action, kind)
				}
				if !y.Valid() {
					t.Fatalf("invalid state after %s", action)
				}
			}
			y.Enter(home)
			if y.Home != nil {
				t.Fatal("boarding claimed hull")
			}
			use("pump", "Test flush")
			use("bench", "Move workbench aboard")
			use("hatch", "Return to yard")
			use("scrap", "Sort galley scrap")
			use("scrap", "Sort galley scrap")
			y.Enter(home)
			use("bench", "Build gravity feeder")
			y.Leave()
			use("scrap", "Sort galley scrap")
			for range 60 {
				if !y.Tick() {
					t.Fatal("batch stalled")
				}
			}
			if y.FeedTicks != 0 || y.Sorted != 3 {
				t.Fatal("feeder did not finish")
			}
			y.Enter(home)
			use("bench", "Build padded cargo tug")
			use("bench", route.rig)
			if route.class == Stealth {
				use("pump", "Rewind pump motor")
			}
			y.Leave()
			if route.rig == "Fit winch" {
				y.Enter(donor)
				if len(y.Actions(Object{Site: donor, Kind: "Water recycler"})) != 0 {
					t.Fatal("winch skipped ramp")
				}
				y.Leave()
				use("ramp", "Winch over ramp")
			}
			y.Enter(donor)
			switch route.rig {
			case "Borrow stern emitter":
				use("Water recycler", "Cut motor and coast")
				fallthrough
			case "Fit winch":
				use("Water recycler", "Load water filter")
			case "Fit defender":
				use("Water recycler", "Drive off dog and load")
			}
			y.Leave()
			y.Enter(home)
			use("pump", "Install water filter")
			use("pump", "Supply parts washer")
			use("pump", "Filter nearby pond")
			y.Leave()
			use("pond", "Tend clear inlet")
			for range 3 {
				site := Site{home.X, home.Y, Dog}
				y.Player = y.patrol(site)
				if e := y.encounter(site); e != nil {
					y.Player = e.At
				}
				use("dog", "Leave food and back away")
				y.Player = plus(home.Object(y.Seed).Point, Point{-24, -24})
				for range 300 {
					y.Tick()
				}
			}
			data, err := json.Marshal(y)
			if err != nil {
				t.Fatal(err)
			}
			var loaded Yard
			if err = json.Unmarshal(data, &loaded); err != nil || !loaded.Valid() || !loaded.Repaired || !loaded.Shoot || !loaded.Bearing || loaded.Trust != 3 || loaded.Hose != "pond" {
				t.Fatal("lost repaired yard", err)
			}
		})
	}
}
func TestExploreAndRevisit(t *testing.T) {
	y := New(42)
	region := Site{-137, 82, Shuttle}
	for !y.hullPresent(region) {
		region.X--
	}
	wreck := region.Object(y.Seed)
	y.Player = wreck.Point
	seen := false
	y.Objects(func(o Object) {
		if o == wreck {
			seen = true
		}
	})
	if !seen {
		t.Fatal("wreck missing from distant region")
	}
	before := y.Player
	for range 30 {
		y.Move(3, 0)
	}
	if y.Player.X <= before.X || y.Player.Y != before.Y {
		t.Fatal("held movement")
	}
	x := y.Player.X
	y.Move(0, -3)
	if y.Player.X != x || y.Player.Y >= before.Y {
		t.Fatal("turn from origin")
	}
	stopped := y.Player
	y.Move(0, 0)
	if y.Player != stopped || region.Object(y.Seed) != wreck {
		t.Fatal("revisit or release changed yard")
	}
}

func TestHullsAndLegacyBerth(t *testing.T) {
	y := New(33)
	n := 0
	for x := -35; x <= 35; x++ {
		for j := -35; j <= 35; j++ {
			count := 0
			for _, k := range []int{Shuttle, Stealth, Donor} {
				if y.hullPresent(Site{x, j, k}) {
					count++
				}
			}
			if count > 1 {
				t.Fatal("crowded sector", x, j)
			}
			n += count
		}
	}
	if n < 900 || n > 1350 {
		t.Fatal("unexpected hull density", n)
	}
	legacy := Site{0, 0, Stealth}
	y.Interior = &legacy
	y.Leave()
	if !y.hullPresent(legacy) {
		t.Fatal("legacy berth disappeared on disembarking")
	}
}
func TestDogEscapeFoodAndBite(t *testing.T) {
	y := New(42)
	site := Site{X: -6, Y: 3, Slot: Dog}
	p := y.patrol(site)
	y.Tick()
	if y.patrol(site) == p {
		t.Fatal("motionless patrol")
	}
	y.Player = Point{p.X + 1, p.Y}
	y.Tick()
	if y.DogMode(site) != "chasing" {
		t.Fatal("missed approach")
	}
	for range 215 {
		y.Move(1, 0)
		y.Tick()
	}
	if dist(y.Player, y.encounterPosition(site)) < 3 || y.Wounds != 0 {
		t.Fatal("could not outrun dog", y.Dogs, y.Wounds)
	}
	y = New(42)
	// Isolate this dog's feeding and trust from packmates tested separately.
	for x := site.X - 2; x <= site.X+2; x++ {
		for z := site.Y - 2; z <= site.Y+2; z++ {
			other := Site{x, z, Dog}
			if other != site {
				y.Bonds = append(y.Bonds, DogBond{other, 3})
			}
		}
	}

	y.Player = y.patrol(site)
	y.Tick()
	if y.Wounds != 1 || y.SafeTicks == 0 {
		t.Fatal("bite had no consequence")
	}
	for meal := 1; meal <= 3; meal++ {
		var dog Object
		y.Player = y.patrol(site)
		y.Objects(func(o Object) {
			if o.Site == site {
				dog = o
			}
		})
		y.Player = dog.Point
		if y.Use(dog, 0) == "" || y.TrustAt(site) != meal || y.DogMode(site) != "eating" || y.Use(dog, 0) != "" {
			t.Fatal("feeding", meal)
		}
		wounds := y.Wounds
		for range 200 {
			y.Tick()
		}
		if y.Wounds != wounds || y.DogMode(site) != "eating" {
			t.Fatal("distracted dog attacked")
		}
		data, _ := json.Marshal(y)
		var loaded Yard
		if json.Unmarshal(data, &loaded) != nil || !loaded.Valid() || loaded.TrustAt(site) != meal || loaded.DogMode(site) != "eating" {
			t.Fatal("lost dog on resume")
		}
		y.Player = plus(y.patrol(site), Point{-5, 0})
		for range 160 {
			y.Tick()
		}
	}
	if y.Rations != 0 {
		t.Fatal("feeding did not cost food")
	}
	y.Player = y.patrol(site)
	for range 240 {
		y.Tick()
	}
	if y.DogMode(site) != "tame" || y.Wounds != 1 {
		t.Fatal("tame dog attacked", y.Wounds, y.Dogs, y.DogMode(site))
	}
	y = New(42)
	y.Wounds = 2
	y.Player = y.patrol(site)
	y.Tick()
	if y.Player != (Point{}) || y.Wounds != 0 || y.SafeTicks == 0 {
		t.Fatal("failed retreat")
	}
}

func TestResupplyAndSeparateDogs(t *testing.T) {
	y := New(44)
	first, second := Site{0, 0, Dog}, Site{1, 0, Dog}
	// This is how an existing yard encodes its first animal relationship.
	y.FriendAt = &first
	y.Trust = 2
	y.Rations = 0
	s := second.Object(y.Seed)
	y.Player = s.Point
	if got := y.Use(s, 0); got != "" {
		t.Fatal("fed without a ration", got)
	}
	scrap := Site{1, 0, Pile}.Object(y.Seed)
	if y.Use(scrap, 0) == "" || y.Rations != 3 {
		t.Fatal("could not replenish food")
	}
	if y.Use(s, 0) == "" || y.TrustAt(second) != 1 || y.TrustAt(first) != 2 || !y.Valid() {
		t.Fatal("trust did not stay with its individual dog")
	}
	var load Yard
	b, _ := json.Marshal(y)
	if json.Unmarshal(b, &load) != nil || load.TrustAt(second) != 1 || load.TrustAt(first) != 2 || !load.Valid() {
		t.Fatal("lost second relationship")
	}
}
