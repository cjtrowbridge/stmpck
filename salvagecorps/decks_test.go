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
				service := false
				x0, y0 := int(math.Round(o.Point.X-float64(f.w-1)/2)), int(math.Round(o.Point.Y-float64(f.h-1)/2))
				for j := 0; j < f.h; j++ {
					for i := 0; i < f.w; i++ {
						p := image.Pt(x0+i, y0+j)
						if prior := occupied[p]; prior != "" {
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
	y.Cabin = Point{-3, 3}
	for range 90 {
		y.Move(-1, 0)
	}
	if y.Cabin.X < -3.32 {
		t.Fatal("walked into engine", y.Cabin)
	}
	y.DeckVersion = 0
	y.Cabin = Point{-5, 3}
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
