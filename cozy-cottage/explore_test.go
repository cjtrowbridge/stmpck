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
		for i := range Furniture[:RadioItem] {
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
		for range reachDoor {
			s.Tick()
		}
		at, _, sit := s.resident()
		if s.Doorway == 0 || s.doorOpening() != 0 || sit || abs(at.X-s.doorThreshold().X) > 5 {
			t.Fatal("approach", h, at)
		}
		for range openDoor - reachDoor {
			s.Tick()
		}
		if s.doorOpening() != 100 {
			t.Fatal("door closed at threshold", h)
		}
		for range doorWalkTicks - openDoor {
			s.Tick()
		}
		if s.Scene != ForestWalk || s.Doorway != 0 || !s.Act(0) || s.Doorway != -1 {
			t.Fatal("return", s)
		}
		for range doorWalkTicks - 1 {
			s.Tick()
		}
		if s.Scene != Home || s.Placement != before.Placement || s.House != h {
			t.Fatal(s)
		}
	}
}

func TestRadioFurnishing(t *testing.T) {
	s := State{Scene: Decorate}
	if s.Radio || !s.Act(7) || !s.Radio || s.Scene != Arrange || s.Item != RadioItem {
		t.Fatal(s)
	}
	q := image.Pt(86, 79)
	if !s.Place(q) || !s.Valid() || !s.Act(2) || !s.Act(0) || !s.Act(7) || s.Scene != Arrange {
		t.Fatal(s)
	}
	if s.Item != RadioItem || s.Location(RadioItem) != q || !s.Act(2) || s.Scene != Home {
		t.Fatal(s)
	}
	if !s.Act(0) || !s.Act(0) || s.Item != 0 || !s.Place(image.Pt(52, 80)) || s.Location(RadioItem) != q || s.Location(0) != image.Pt(52, 80) {
		t.Fatal("moving chair after radio", s)
	}

}
