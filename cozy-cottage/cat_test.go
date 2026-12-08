package cottage

import (
	"encoding/json"
	"image"
	"testing"
)

func TestChoosingCatAndEarlierSave(t *testing.T) {
	var s State
	if err := json.Unmarshal([]byte(`{"Cat":true,"Dog":true,"Scene":3,"Chair":3,"House":4,"Ritual":350}`), &s); err != nil || !s.Valid() {
		t.Fatal(err, s)
	}
	s.EnterCottage()
	s.Act(0)
	s.Act(3)
	if s.Scene != CatPicker {
		t.Fatal(s)
	}
	s.Act(4)
	if !s.Cat || s.Feline.Profile != 0 {
		t.Fatal("cancel changed earlier cat")
	}
	s.Act(3)
	s.Act(2)
	if s.Scene != Decorate || s.Feline.Profile != 3 || !s.Dog || s.House != 4 || s.Chair != 3 {
		t.Fatal(s)
	}
}
func TestCatCallsAndLap(t *testing.T) {
	for _, accept := range []bool{false, true} {
		s := New()
		s.Cat = true
		s.Scene = Home
		s.Ritual = Cycle - 5
		s.Feline = CatLife{Profile: 1, Mode: catNapping, At: image.Pt(60, 75), Left: 2500}
		if !accept {
			s.Feline.Seed = 1000
		}
		s.Act(1)
		s.Act(6)
		if s.Feline.Mode != catLooking || s.Feline.Accept != accept || s.Feline.Cue == 0 {
			t.Fatal(s.Feline)
		}
		seed := s.Feline.Seed
		s.Act(1)
		s.Act(6)
		if s.Feline.Seed != seed {
			t.Fatal("rerolled while looking")
		}
		modes := map[int]bool{}
		for range 700 {
			s.Tick()
			modes[s.Feline.Mode] = true
			if !s.Valid() {
				t.Fatal(s)
			}
		}
		if !accept {
			if modes[catStretching] || !modes[catNapping] {
				t.Fatal(modes)
			}
			continue
		}
		for _, m := range []int{catLooking, catStretching, toLap, catJumping, catOnLap} {
			if !modes[m] {
				t.Fatal(m, modes)
			}
		}
		for range 60 * 60 {
			s.Tick()
		}
		s.EnterCottage()
		if s.Feline.Mode != catOnLap {
			t.Fatal("lap interrupted")
		}
		s.Act(1)
		s.Act(0)
		if s.Feline.Mode == catOnLap || s.Ritual != 0 {
			t.Fatal("lap persisted after standing")
		}
	}
}
func TestCatTemperaments(t *testing.T) {
	var priorNaps int
	for i, p := range Cats {
		s := New()
		s.Scene = Home
		s.Cat = true
		s.Dog = true
		s.Feline.Profile = i + 1
		accepts, greetings, beds := 0, 0, 0
		for range 12000 {
			s.Feline.Mode = catNapping
			s.EnterCottage()
			if s.Feline.Mode == toGreet {
				greetings++
			}
			s.callCat()
			if s.Feline.Accept {
				accepts++
			}
			s.catNap()
			if s.Feline.Bed {
				beds++
			}
		}
		if abs(accepts-12000*p.Affection/15) > 180 || abs(greetings-120*(15+9*p.Affection)) > 220 || abs(beds-120*(95-12*p.Dogs)) > 220 {
			t.Fatal(p, accepts, greetings, beds)
		}
		s.Feline.At = s.napSpot()
		s.Feline.Mode = toNap
		s.Feline.Seed = 9
		s.Tick()
		if i == 0 {
			priorNaps = s.Feline.Left
		}
		if i == 1 && s.Feline.Left >= priorNaps {
			t.Fatal("energy failed to shorten naps")
		}
		asleep := 0
		for range 60 * 60 * 30 {
			s.Tick()
			if s.Feline.Mode == catNapping {
				asleep++
			}
		}
		if asleep < 60*60*15 {
			t.Fatal("cat slept less than half of a half-hour", p, asleep)
		}
	}
}

func TestStandingResidentCanBeCalledTo(t *testing.T) {
	s := New()
	s.Scene = Home
	s.Cat = true
	s.Feline.Profile = 1
	s.Feline.At = image.Pt(82, 86)
	s.callCat()
	if !s.Feline.Accept {
		t.Fatal("test seed must yield acceptance")
	}
	for range 720 {
		s.Tick()
	}
	if s.Feline.Mode != catOnLap || s.Ritual < WalkEnd {
		t.Fatal(s)
	}
	s.Scene = Decorate
	s.Act(2)
	if s.Feline.Mode == catOnLap || s.Scene != Wardrobe {
		t.Fatal("wardrobe must release the lap")
	}
}

func TestReshuffleReturnAndAdoptAgain(t *testing.T) {
	s := New()
	s.Scene = CatPicker
	s.Dog = true
	s.House = 6
	s.Chair = 3
	for range 24 {
		before := s.catIDs()
		if !s.Act(CatCardCount) || s.Scene != CatPicker || !s.Valid() {
			t.Fatal("reshuffle", s)
		}
		for i, id := range s.Candidates {
			for _, old := range before {
				if old == id {
					t.Fatal("repeated previous candidate")
				}
			}
			if s.Actions()[i] != Cats[id-1].Name || s.CatCard(i) != Cats[id-1] {
				t.Fatal("profile mismatch")
			}
		}
	}
	data, _ := json.Marshal(s)
	var resumed State
	if err := json.Unmarshal(data, &resumed); err != nil || resumed != s {
		t.Fatal("lost lineup", err)
	}
	want := s.Candidates[1]
	s.Act(4)
	s.Act(3)
	s.Act(1)
	if !s.Cat || s.Feline.Profile != want {
		t.Fatal("wrong adoption", s)
	}
	original := s
	s.Act(6)
	if s.Scene != CatReturn || !s.Cat {
		t.Fatal("returned before confirmation")
	}
	s.Act(0)
	if s != original {
		t.Fatal("cancel changed save")
	}
	s.Act(6)
	s.Act(1)
	if s.Scene != Decorate || s.Cat || s.Feline.Profile != 0 || s.Feline.Mode != catUnsettled || !s.Dog || s.House != 6 || s.Chair != 3 {
		t.Fatal(s)
	}
	s.Act(5)
	s.Act(1)
	if s.Actions()[6] != "" || s.Act(6) {
		t.Fatal("absent cat could be called")
	}
	s.Act(7)
	s.Act(0)
	s.Act(3)
	s.Act(3)
	s.Act(0)
	if !s.Valid() || !s.Cat || s.Feline.Profile == want {
		t.Fatal("readoption", s)
	}
}
