package robinson

import (
	"encoding/json"
	"testing"
)

func TestIslandRoutesAndPause(t *testing.T) {
	c := New()
	c.IslandMap = true
	for i := 1; i < len(IslandPlaces); i++ {
		c.IslandAt = 0
		for _, next := range IslandRoute(0, i) {
			if !c.TravelIsland(next) {
				t.Fatal(i, next)
			}
		}
		if c.IslandAt != i {
			t.Fatal("unreachable", i)
		}
	}
	if c.TravelIsland(0) {
		t.Fatal("direct jump from cape")
	}
	data, _ := json.Marshal(c)
	var loaded Camp
	if json.Unmarshal(data, &loaded) != nil || !loaded.UpgradeLayout() || !loaded.IslandMap || loaded.IslandAt != c.IslandAt || loaded.Tick() {
		t.Fatal("map resume")
	}
	n := 0
	for _, edge := range IslandTrails {
		if edge[0] == 0 || edge[1] == 0 {
			n++
		}
	}
	if n != 3 {
		t.Fatal("beach routes", n)
	}
}
func TestWildFruitAttractsCrabsAndLeavesSeedUnderfoot(t *testing.T) {
	c := New()
	c.Rocks = new([rockWords]uint64)
	c.Wave.Opening = Established
	tile := 12*BeachWidth + 20
	c.putSite(tile, Structure{Kind: "wild", Yield: 1, Seeds: 1})
	c.Wave.Tiles[0] = uint16(tile - 3 + 1)
	for range 9 {
		c.Turn++
		c.tickWave()
		if c.structure(tile).Yield == 0 {
			break
		}
	}
	if c.structure(tile).Seeds != 1 || c.structure(tile).Yield != 0 || c.Wave.Action[0] != Eating || c.Wave.Loot[0] != 0 {
		t.Fatal("foraging crab", c.structure(tile))
	}
	c.Player = tile
	if !c.Collect(tile) || c.Seed != 1 || c.Fruit != 0 || c.Collect(tile) || c.FreeBuildingSite(tile) {
		t.Fatal("underfoot pickup")
	}
}
