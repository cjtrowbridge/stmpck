package salvagecorps

import (
	"image"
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
			exits := map[[2]string]int{}
			for len(queue) > 0 {
				p := queue[0]
				queue = queue[1:]
				var neighbors []string
				for _, step := range []image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					q := p.Add(step)
					name := d.floor[q]
					if name == "" {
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
					a, b := neighbors[0], neighbors[1]
					if a > b {
						a, b = b, a
					}
					exits[[2]string{a, b}]++
				}
			}
			if len(seen) != len(d.floor) {
				t.Fatal("unreachable floor")
			}
			for pair, count := range exits {
				if count != 1 {
					t.Fatal("expected one tile between", pair)
				}
			}
			fitted := map[string]bool{}
			mounts := map[Point]bool{}
			y.Objects(func(o Object) {
				if !seen[image.Pt(int(o.Point.X), int(o.Point.Y))] || mounts[o.Point] {
					t.Fatal("unreachable or overlapping fixture", o)
				}
				mounts[o.Point] = true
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
	for _, slot := range []int{Shuttle, Stealth, Donor} {
		y.Enter(Site{Slot: slot})
		for _, corner := range []Point{{-2.7, -1.9}, {2.7, 1.9}, {-2.7, 1.9}, {2.7, -1.9}} {
			y.Cabin = corner
			if !y.Valid() {
				t.Fatal("old cabin position lost", slot, corner)
			}
		}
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
