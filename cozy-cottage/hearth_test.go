package cottage

import (
	"encoding/json"
	"image"
	"testing"
)

func TestHomeSuggestions(t *testing.T) {
	s := New()
	s.Scene = Home
	for _, i := range []int{3, 1, 4, 1} {
		s.Act(1)
		s.Act(i)
		if s.Suggested != 0 || s.Wait != 0 {
			t.Fatal("previous prompt survived start")
		}
		if i == 4 {
			for range 50 {
				s.Tick()
			}
			before, _, _ := s.resident()
			s.Act(0)
			after, _, _ := s.resident()
			if before != after {
				t.Fatal("turnaround moved resident", before, after)
			}
			for range 50 {
				s.Tick()
			}
		} else {
			for range Cycle {
				s.Tick()
			}
		}
		if s.Wait != SuggestionDelay || s.Suggested != 0 || !s.Valid() {
			t.Fatal("completion", s)
		}
	}
	if s.Recency != [5]int{0, 1, 0, 3, 2} {
		t.Fatal(s.Recency)
	}
	counts := [5]int{}
	for i := range 6 {
		counts[s.pick(i)-1]++
	}
	if counts != s.Recency {
		t.Fatal(counts)
	}
	for range SuggestionDelay - 1 {
		s.Tick()
	}
	if s.Actions()[2] != "" || s.Wait != 1 {
		t.Fatal("early suggestion")
	}
	data, _ := json.Marshal(s)
	var resumed State
	if err := json.Unmarshal(data, &resumed); err != nil {
		t.Fatal(err)
	}
	resumed.Tick()
	id := resumed.Suggested
	if id == 0 || resumed.Recency[id-1] == 0 || !resumed.Act(2) {
		t.Fatal("missing or untried suggestion")
	}
	s = New()
	s.Scene = Home
	s.Act(1)
	s.Act(2)
	s.Act(1)
	s.Act(4)
	s.Act(0)
	if s.Recency[2] != 0 {
		t.Fatal("interrupted tea counted")
	}
}
func TestPetAdoptionAndLight(t *testing.T) {
	s := New()
	s.Scene = Home
	s.Act(0)
	if !s.Act(3) || !s.Act(0) || s.Act(3) || !s.Act(4) || !s.Cat || !s.Dog {
		t.Fatal("adoption")
	}
	s.Act(5)
	a, _, _ := dogSpot(0)
	b, _, _ := dogSpot(24)
	if a == b {
		t.Fatal("dog stationary")
	}
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	Paint(img, s, 1, 0)
	first := img.RGBAAt(70, 55)
	changed := false
	for i := 1; i < 6; i++ {
		Paint(img, s, 1, i)
		if first != img.RGBAAt(70, 55) {
			changed = true
		}
	}
	if !changed {
		t.Fatal("stove never changes")
	}
}
