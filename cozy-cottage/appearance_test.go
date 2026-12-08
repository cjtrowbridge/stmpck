package cottage

import (
	"encoding/json"
	"testing"
)

func TestAppearanceFromEarlierHome(t *testing.T) {
	var s State
	err := json.Unmarshal([]byte(`{"Scene":3,"Skin":3,"Hair":2,"Coat":4,"House":2,"Chair":4,"Facing":2,"Ritual":300}`), &s)
	if err != nil || !s.Valid() {
		t.Fatal(s, err)
	}
	home := s
	if !s.Act(0) || !s.Act(2) || s.Scene != Wardrobe {
		t.Fatal("could not open wardrobe")
	}
	for slot, choices := range map[int]int{1: len(hairColors), 2: len(styles), 3: len(eyes)} {
		for range choices {
			if !s.Act(slot) {
				t.Fatal(slot)
			}
		}
	}
	if !s.Act(5) || s != home {
		t.Fatal("appearance cycles changed earlier home", s)
	}
}
