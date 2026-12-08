package salvagecorps

import (
	"encoding/json"
	"testing"
)

func TestSameNamedDogsKeepSeparateTrust(t *testing.T) {
	y := New(824)
	type key struct {
		name string
		coat int
	}
	seen := map[key]Site{}
	for x := 0; x < 800; x++ {
		s := Site{X: x, Slot: Dog}
		o := s.Object(y.Seed)
		_, _, coat := y.DogAppearance(s)
		k := key{y.EntityName(o), coat}
		first, ok := seen[k]
		if !ok {
			seen[k] = s
			continue
		}
		y.Player = o.Point
		for i, action := range y.Actions(o) {
			if action == "Leave food and back away" {
				y.Use(o, i)
				break
			}
		}
		data, err := json.Marshal(y)
		if err != nil {
			t.Fatal(err)
		}
		var loaded Yard
		if err = json.Unmarshal(data, &loaded); err != nil {
			t.Fatal(err)
		}
		if loaded.TrustAt(first) != 0 || loaded.TrustAt(s) != 1 {
			t.Fatal("feeding one dog changed its namesake")
		}
		return
	}
	t.Fatal("fixture did not exercise a name and coat collision")
}
