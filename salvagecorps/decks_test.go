package salvagecorps

import (
	"image"
	"math"
	"testing"
)

func TestHullDecks(t *testing.T) {
	if len(decks) != 8 {
		t.Fatal("expected eight distinct layouts")
	}
	y := New(7)
	for slot, d := range decks {
		t.Run((Site{Slot: slot}).Name(), func(t *testing.T) {
			y.Enter(Site{Slot: slot})
			if !y.Valid() {
				t.Fatal("invalid boarding position")
			}
			start := image.Pt(int(y.Cabin.X), int(y.Cabin.Y))
			queue := []image.Point{start}
			seen := map[image.Point]bool{start: true}
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				var neighbors []string
				for _, step := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					q := p.Add(step)
					name := d.floor[q]
					if name == "" || d.solid[q] {
						continue
					}
					neighbors = append(neighbors, name)
					if !seen[q] {
						seen[q] = true
						queue = append(queue, q)
					}
				}
				if d.floor[p] == "Doorway" {
					if len(neighbors) != 2 || neighbors[0] == neighbors[1] {
						t.Fatal("doorway must join exactly two rooms", p, neighbors)
					}
				}
				if d.floor[p] == "Airlock" && len(neighbors) != 1 {
					t.Errorf("hatch %v should project one square outside its room, got %v", p, neighbors)
				}
			}
			for p, name := range d.floor {
				if !d.solid[p] && !seen[p] {
					t.Errorf("unreachable %s at %v", name, p)
					break
				}
			}
			fitted := map[string]bool{}
			occupied := map[image.Point]string{}
			y.Objects(func(o Object) {
				f := equipment[o.Kind]
				w, h := o.Footprint()
				f.w, f.h = int(w), int(h)
				service := false
				x0, y0 := int(math.Round(o.Point.X-float64(f.w-1)/2)), int(math.Round(o.Point.Y-float64(f.h-1)/2))
				for j := 0; j < f.h; j++ {
					for i := 0; i < f.w; i++ {
						p := image.Pt(x0+i, y0+j)
						if prior := occupied[p]; prior != "" && o.Kind != "Service drone" && prior != "Service drone" {
							t.Errorf("%s overlaps %s at %v", o.Kind, prior, p)
						}
						occupied[p] = o.Kind
						if d.floor[p] == "" || d.floor[p] != y.RoomAt(o.Point) {
							t.Errorf("%s outside room at %v", o.Kind, p)
						}
						for _, step := range []image.Point{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
							q := p.Add(step)
							y.Cabin = Point{float64(q.X), float64(q.Y)}
							if seen[q] && y.InReachableRoom(o) && o.Distance(y.Cabin) <= 1 {
								service = true
							}
						}
					}
				}
				if !service {
					t.Errorf("%s lacks accessible service face", o.Kind)
				}
				fitted[o.Kind] = true
			})
			for _, kind := range []string{"hatch", "Air recycler", "Electrical generator", "Battery bank", "Power distribution board", "Cooling system", engine, "Bridge navigation console", "Control network", "Ship AI core", "Service drone", "Charging dock", medical, "3D printer", "Laser cutter", "CNC mill"} {
				if !fitted[kind] {
					t.Error("missing", kind)
				}
			}
			if !(fitted["pump"] || fitted["Water recycler"]) {
				t.Error("missing water recycler")
			}
		})
	}
}
func TestCrossPartition(t *testing.T) {
	y := New(1)
	y.Enter(Site{Slot: Stealth})
	y.Cabin = Point{1, -3}
	for range 90 {
		y.Move(0, -1)
	}
	if y.RoomAt(y.Cabin) != "Main room" {
		t.Fatal("walked through wall")
	}
	y.Cabin = Point{0, -3}
	for range 90 {
		y.Move(0, -1)
	}
	if y.RoomAt(y.Cabin) != "Bridge" {
		t.Fatal("blocked doorway")
	}
	y.Cabin = Point{-2, 3}
	for range 90 {
		y.Move(1, 0)
	}
	if y.Cabin.X > -1.68 {
		t.Fatal("walked into engine", y.Cabin)
	}
	y.DeckVersion = 0
	y.Cabin = Point{0, 4}
	y.UpgradeDeck()
	if !y.Valid() || y.Cabin != decks[Stealth].entry {
		t.Fatal("old save inside engine did not recover")
	}
}
func TestDiscoverEveryDeck(t *testing.T) {
	y := New(9)
	found := map[int]bool{}
	for x := -45; x <= 45; x++ {
		for j := -45; j <= 45; j++ {
			count := 0
			for slot := range decks {
				if y.hullPresent(Site{x, j, slot}) {
					found[slot] = true
					count++
				}
			}
			if count > 1 {
				t.Fatal("overlapping hull sites", x, j)
			}
		}
	}
	if len(found) != len(decks) {
		t.Fatal("unreachable classes", found)
	}
}

func TestSternDrivesAndLandedExits(t *testing.T) {
	for slot, d := range decks {
		y := New(15)
		site := Site{X: 2, Y: 3, Slot: slot}
		y.Enter(site)
		if y.RoomAt(y.Cabin) == "Airlock" {
			t.Fatal("spawn on threshold", slot)
		}
		var hull image.Rectangle
		for _, r := range d.rooms {
			hull = hull.Union(r.Bounds)
		}
		var engines []image.Rectangle
		scanners, cloaks := 0, 0
		for _, o := range d.fixtures {
			switch o.Kind {
			case "Recon scanner":
				scanners++
			case "Cloaking device":
				cloaks++
			case engine:
				x, y := int(o.Point.X-.5), int(o.Point.Y-1.5)
				r := image.Rect(x, y, x+2, y+4)
				if r.Max.Y != hull.Max.Y {
					t.Fatal("engine ahead of stern", slot, r, hull)
				}
				engines = append(engines, r)
			}
		}
		if slot == Stealth && (scanners != 1 || cloaks != 1) {
			t.Fatal("missing recon or cloak system")
		}
		if slot == Hauler || slot == Battleship {
			if len(engines) != 2 || engines[0].Min.X != hull.Min.X || engines[1].Max.X != hull.Max.X {
				t.Fatal("twin drives must occupy opposite stern corners", slot, engines, hull)
			}
		} else {
			if len(engines) != 1 || math.Abs(float64(engines[0].Min.X+engines[0].Max.X-1)) > 1 {
				t.Fatal("single engine off centerline", slot, engines)
			}
			engineRoom := d.floor[engines[0].Min]
			side := false
			for _, h := range roomPlans[slot].hatches {
				for _, dx := range []int{-1, 1} {
					if d.floor[h.Add(image.Pt(dx, 0))] == engineRoom {
						side = true
					}
				}
			}
			if !side {
				t.Fatal("engine room missing side hatch", slot)
			}
		}
		for _, h := range roomPlans[slot].hatches {
			y.Enter(site)
			for _, step := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				inside := h.Add(step)
				if d.floor[inside] == "" {
					continue
				}
				y.Cabin = Point{float64(inside.X), float64(inside.Y)}
				for i := 0; i < 30 && y.Interior != nil; i++ {
					y.Move(-float64(step.X), -float64(step.Y))
				}
				if y.Interior != nil || !same(y.LastBerth, site) || y.Player != site.outsideAt(point(h)) {
					t.Fatal("movement did not exit landed ship", slot, h)
				}
				break
			}
		}
	}
}
