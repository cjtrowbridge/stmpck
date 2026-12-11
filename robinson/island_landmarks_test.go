package robinson

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSharedIslandSeed(t *testing.T) {
	for _, seed := range []uint32{0, 1, 3, 71, 136, 4294967295} {
		a, b := GenerateIsland(seed), GenerateIsland(seed)
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("island %d changed between generations", seed)
		}
		if len(a.Places) > MaxIslandStops || a.Places[PirateBase].Y <= center || !a.cells[ix(a.Places[PirateBase].Point)].crag {
			t.Fatalf("invalid pirate coast %d", seed)
		}
		entrances := map[int]bool{}
		for _, e := range a.Trails {
			if e.To == PirateBase {
				entrances[e.From] = true
			}
		}
		if len(entrances) < 2 || len(entrances) > 3 {
			t.Fatalf("seed %d has %d pirate approaches", seed, len(entrances))
		}
		for i := 1; i < len(a.Places); i++ {
			if len(a.Route(0, i)) == 0 {
				t.Fatalf("seed %d unreachable stop %d", seed, i)
			}
		}
	}
	c := New()
	c.InitTide(777)
	c.ForestOpen = true
	c.arriveForest()
	zero := uint32(0)
	c.IslandSeedOverride = &zero
	data, _ := json.Marshal(c)
	var resumed Camp
	if json.Unmarshal(data, &resumed) != nil || !resumed.ChoosingSeed || resumed.IslandSeed() != 0 || resumed.Wrack.Seed != 777 {
		t.Fatal("shared seed or shore changed on resume")
	}
}
