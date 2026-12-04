package salvagecorps

import (
	"math"
	"testing"
)

func TestWorkingDecks(t *testing.T) {
	for slot, d := range decks {
		y := New(17)
		s := Site{Slot: slot}
		y.Enter(s)
		for _, o := range d.fixtures {
			room := y.RoomAt(o.Point)
			switch o.MachineName() {
			case "Autodoc", "Air recycler", "Water recycler":
				if len(d.rooms) > 3 && room != "Life support" {
					t.Fatalf("%v: %s in %s", slot, o.Kind, room)
				}
			case "Workbench", "Laser cutter", "CNC mill", "3D printer":
				if len(d.rooms) > 2 && room != "Workshop" {
					t.Fatalf("%v: %s in %s", slot, o.Kind, room)
				}
			case engine:
				attached := false
				for _, g := range d.fixtures {
					if g.Kind == "Electrical generator" && g.Point.X == o.Point.X && g.Point.Y+3 == o.Point.Y {
						attached = true
					}
				}
				if !attached {
					t.Fatal("disconnected drive", slot, o)
				}
			}
		}
		for _, route := range d.routes {
			travel := (len(route.path) - 1) * droneStep
			seen := map[string]bool{}
			prev := route.path[0]
			left := false
			for i := 0; i < travel+300; i++ {
				p, b, mode := route.state(i)
				seen[mode] = true
				if !y.canStand(p) || b < 0 || b > 100 {
					t.Fatal("invalid route", slot, i, p, b)
				}
				if mode == "Charging" && tile(p) != route.path[0] {
					t.Fatal("charging away from dock")
				}
				if tile(p) != prev {
					left = true
				}
			}
			if !left || !seen["Returning"] || !seen["Charging"] {
				t.Fatal("incomplete drone cycle", slot)
			}
		}
	}
}

func TestCoreExpansionAndProduction(t *testing.T) {
	y := New(321)
	s := Site{Slot: Shuttle}
	y.Home = &s
	y.Enter(s)
	core := decks[Shuttle].core
	core.Site = s
	if y.PartHealth(core, 1) != -1 {
		t.Fatal("occupied spare socket")
	}
	d, base := y.CoreLimits(core)
	if d != 1 {
		t.Fatal("initial CPU count")
	}
	y.Use(core, 0)
	y.Use(core, 0)
	y.Use(core, 0)
	n := 0
	y.Objects(func(o Object) {
		if o.Kind == "Service drone" {
			n++
		}
	})
	d, c := y.CoreLimits(core)
	if d != 2 || n != 2 || c <= base || len(y.Actions(core)) != 0 {
		t.Fatal("expansion limits", d, c, n)
	}
	var gen, pump, drive Object
	y.Objects(func(o Object) {
		switch o.Kind {
		case engine:
			drive = o
		case "Electrical generator":
			gen = o
		case "pump":
			pump = o
		}
	})
	for i := 0; i < 60; i++ {
		y.Tick()
	}
	if y.CleanWater != 0 || y.Power != 0 {
		t.Fatal("failed water filter or generator rate")
	}
	y.Use(drive, 0)
	y.Repaired = true
	total := 0
	for i := range pump.Slots() {
		total += y.PartHealth(pump, i)
	}
	for i := 0; i < 60; i++ {
		y.Tick()
	}
	if y.Power != y.generatorRate(gen) || y.Power <= 0 {
		t.Fatal("drive coupling")
	}
	if math.Abs(y.CleanWater-float64(total)/float64(100*len(pump.Slots()))) > 1e-9 {
		t.Fatal("water rate", y.CleanWater)
	}
}
func TestDirectionalDogs(t *testing.T) {
	y := New(123)
	s := Site{Slot: Dog}
	y.FriendAt = &s
	y.Trust = 1
	poses := map[string]bool{}
	coat := -1
	for i := 0; i < 720; i++ {
		y.DogClock = i
		pose, face, c := y.DogAppearance(s)
		poses[pose] = true
		if face < 0 || face > 7 || coat >= 0 && coat != c {
			t.Fatal("unstable appearance")
		}
		coat = c
	}
	for _, p := range []string{"sitting", "belly", "walking"} {
		if !poses[p] {
			t.Fatal("missing pose", p)
		}
	}
	for f := 0; f < 8; f++ {
		a := float64(f) * math.Pi / 4
		if direction(math.Cos(a), math.Sin(a)) != f {
			t.Fatal("facing", f)
		}
		y.Dogs = []Encounter{{Site: s, Mode: "chasing", Facing: f}}
		bark, aggressive := false, false
		for i := 0; i < 96; i++ {
			y.DogClock = i
			pose, face, _ := y.DogAppearance(s)
			if face != f {
				t.Fatal("lost facing")
			}
			bark = bark || pose == "bark"
			aggressive = aggressive || pose == "aggressive"
		}
		y.Dogs[0].Mode = "attacking"
		pose, face, _ := y.DogAppearance(s)
		if pose != "attack" || face != f || !bark || !aggressive {
			t.Fatal("missing directional action", f)
		}
	}
}

func TestRepairAdvice(t *testing.T) {
	for _, tc := range []struct {
		name   string
		health int
		want   string
	}{
		{"CPU", -1, ""}, {"Display panel", 50, ""}, {"Display panel", 49, "needs maintenance"}, {"Water filter", 22, "needs to be replaced"}, {"Cloak emitter", 0, "needs to be replaced"},
	} {
		if got := (Part{Name: tc.name}).RepairAdvice(tc.health); got != tc.want {
			t.Errorf("%s at %d: %q", tc.name, tc.health, got)
		}
	}
}
