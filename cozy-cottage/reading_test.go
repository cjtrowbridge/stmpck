package cottage

import (
	"encoding/json"
	"image"
	"testing"
)

func TestShelfReadingAndResume(t *testing.T) {
	s := State{Scene: Decorate}
	if !s.Act(9) || !s.Bookshelf || s.Item != ShelfItem || !s.Place(image.Pt(92, 77)) || !s.Act(2) {
		t.Fatal(s)
	}
	s.Placement[0] = image.Pt(57, 84)
	s.Ritual = WalkEnd + 300
	s.Reading = 1
	check := func(tick int, at image.Point, carried, seated bool) {
		t.Helper()
		for steps := 0; s.Reading != tick && steps <= readingEnd; steps++ {
			s.Tick()
		}
		if s.Reading != tick {
			t.Fatalf("reading never reached tick %d", tick)
		}
		pos, _, sit := s.resident()
		if pos != at || s.hasBook() != carried || sit != seated || !s.Valid() {
			t.Fatal(tick, pos, sit, s)
		}
	}
	shelf := s.Location(ShelfItem).Add(image.Pt(2, 5))
	chair := s.Location(0).Add(image.Pt(0, -4))
	check(takeBook, shelf, true, false)
	check(readBook, chair, true, true)
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var resumed State
	if err = json.Unmarshal(b, &resumed); err != nil || resumed != s || !resumed.Valid() {
		t.Fatal("resume", err)
	}
	check(returnBook-1, chair, true, true)
	check(shelveBook, shelf, false, false)
	check(0, chair, false, true)
	s.Reading = readBook
	s.Act(1)
	s.Act(1)
	if !s.Cooking || s.Reading != 0 {
		t.Fatal("soup failed to interrupt reading")
	}
	s.Act(0)
	s.Act(9)
	s.Act(1)
	if s.Bookshelf || !s.Valid() {
		t.Fatal("remove", s)
	}
}
