package cottage

import (
	"image"
	"testing"
)

func TestLookingAroundAndReturningFromForest(t *testing.T) {
	for h := range Names {
		s := New()
		s.House = h
		s.Scene = Trail
		s.Act(1)
		entry, _, _ := s.resident()
		for range 180 {
			s.Tick()
		}
		window, _, _ := s.resident()
		if window == entry || !onFloor(window) {
			t.Fatal(h, entry, window)
		}
		for range 576 {
			s.Tick()
		}
		_, _, sit := s.resident()
		if !sit {
			t.Fatal("bed", h)
		}
		s.Act(1)
		s.Act(0)
		s.Act(0)
		for i := range Furniture {
			q := image.Pt(54+i*8, 79)
			if !s.Place(q) || s.Location(i) != q || s.Place(image.Pt(10, 1)) {
				t.Fatal(i, q)
			}
			s.Act(0)
		}
		s.Act(2)
		before := s
		s.Act(1)
		s.Act(4)
		s.Tick()
		if s.Scene != ForestWalk || !s.Act(0) || s.Scene != Home || s.Placement != before.Placement || s.House != h {
			t.Fatal(s)
		}
	}
}
