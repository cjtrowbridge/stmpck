package play

import (
	cottage "ebe-boilerplate/cozy-cottage"
	"image"
	"testing"
)

func TestCottageFirstWinter(t *testing.T) {
	c := NewCollection()
	c.New(CottageID, 0, 1)
	s := &c.Cottage
	for _, slot := range []int{0, 1, 2, 3, 4, 5} {
		if !s.Act(slot) {
			t.Fatal("dress", slot)
		}
	}
	for h := 0; h < len(cottage.Names); h++ {
		if s.House != h || !s.Act(1) || s.Scene != cottage.Visit {
			t.Fatal("visit", h)
		}
		if h == len(cottage.Names)-1 {
			break
		}
		s.Act(0)
		s.Act(2)
		if s.Act(1) {
			t.Fatal("entered during walk")
		}
		for i := 0; i < cottage.Steps; i++ {
			s.Tick()
		}
	}
	s.Act(1)
	s.Act(0)
	s.Act(0)
	if !s.Place(image.Pt(68, 88)) {
		t.Fatal("place chair")
	}
	s.Act(2)
	s.Act(0)
	s.Act(1)
	s.Act(5)
	s.Act(1)
	s.Act(0)
	s.Act(1)
	s.Act(5)
	if s.Scene != cottage.Home || s.Ritual == 0 {
		t.Fatal(*s)
	}
	for s.Ritual < cottage.WalkEnd {
		s.Tick()
	}
	data, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	back, err := Decode(data)
	if err != nil || back.Cottage != *s || s.Location(0) != image.Pt(68, 88) || s.Facing != 1 || s.Coat != 1 || s.Hair != 1 || s.HairStyle != 1 || s.EyeColor != 1 || s.Skin != 1 {
		t.Fatal("resume", back.Cottage, err)
	}
	for i := 0; i < cottage.Cycle; i++ {
		s.Tick()
	}
	if s.Ritual != cottage.WalkEnd {
		t.Fatal("idle cycle")
	}
	s.Act(0)
	s.Act(2)
	if s.Scene != cottage.Wardrobe {
		t.Fatal("wardrobe")
	}
	s.Act(2)
	if s.Hair != 1 || s.EyeColor != 1 || s.HairStyle != 2 {
		t.Fatal("style coupled to color")
	}
	s.Act(5)
	if s.Scene != cottage.Home || s.Ritual != cottage.WalkEnd || s.Location(0) != image.Pt(68, 88) {
		t.Fatal("return home")
	}
	s.Chair = 6
	if c.Validate() == nil {
		t.Fatal("accepted unavailable chair position")
	}
}
