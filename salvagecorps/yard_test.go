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
			home := Site{1, -2, route.class}
			donor := Site{1, -2, Donor}
			use := func(kind, action string) {
				t.Helper()
				found := false
				y.Objects(func(o Object) {
					if found || o.Kind != kind {
						return
					}
					if y.Interior == nil && (o.Site.X != 1 || o.Site.Y != -2) {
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
			if y.Tick() {
				t.Fatal("idle feeder ticked")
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
				if len(y.Actions(Object{Site: donor, Kind: "cassette"})) != 0 {
					t.Fatal("winch skipped ramp")
				}
				y.Leave()
				use("ramp", "Winch over ramp")
			}
			y.Enter(donor)
			switch route.rig {
			case "Borrow stern emitter":
				use("cassette", "Cut motor and coast")
				fallthrough
			case "Fit winch":
				use("cassette", "Load membrane cassette")
			case "Fit defender":
				use("cassette", "Drive off dog and load")
			}
			y.Leave()
			y.Enter(home)
			use("pump", "Install membrane cassette")
			use("hose", "Supply parts washer")
			use("hose", "Filter nearby pond")
			y.Leave()
			use("pond", "Tend clear inlet")
			for range 3 {
				use("dog", "Leave food and back away")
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
