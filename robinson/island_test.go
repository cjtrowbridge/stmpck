package robinson

import (
	"encoding/json"
	"testing"
)

func TestIslandRoutesAndPause(t *testing.T) {
	c := New()
	c.IslandMap = true
	s := GenerateIsland(1)
	for i := 1; i < IslandStops; i++ {
		c.IslandAt = 0
		for _, next := range s.Route(0, i) {
			if _, ok := s.Trail(c.IslandAt, next); !ok {
				t.Fatal("missing trail")
			}
			c.IslandAt = next
		}
		if c.IslandAt != i {
			t.Fatal("unreachable", i)
		}
	}
	data, _ := json.Marshal(c)
	var loaded Camp
	if json.Unmarshal(data, &loaded) != nil || !loaded.UpgradeLayout() || !loaded.IslandMap || loaded.IslandAt != c.IslandAt || loaded.Tick() {
		t.Fatal("map resume")
	}
	n := 0
	for _, edge := range s.Trails {
		if edge.From == 0 || edge.To == 0 {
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

func TestCalderaDrainageAndTrailGeometry(t *testing.T) {
	// Seed 136 has a coastal shoal separated from the mainland.
	for _, seed := range []uint32{1, 2, 3, 4, 136, 0xffffffff} {
		s := GenerateIsland(seed)
		if s.Outlets < 2 || s.Outlets > 4 || s.lowLake >= s.fullLake {
			t.Fatal(seed, "outlets or lake level")
		}
		landing := s.Places[0].Point
		if !s.cells[ix(landing)].sand || !s.dry(landing) {
			t.Fatal(seed, "missing beach")
		}
		if !s.cells[ix(s.Places[10].Point)].lava {
			t.Fatal(seed, "barrens stop outside flow")
		}
		for _, e := range s.Trails {
			if len(e.Points) < 2 || e.Points[0] != s.Places[e.From].Point || e.Points[len(e.Points)-1] != s.Places[e.To].Point {
				t.Fatal(seed, "trail endpoints", e.From, e.To)
			}
			for j, p := range e.Points {
				if !s.dry(p) || j > 0 && distance(e.Points[j-1], p) > 1.42 {
					t.Fatal(seed, "broken path", p)
				}
			}
		}
		for _, course := range s.courses {
			for _, line := range course {
				if s.bed(line[len(line)-1]) > 0 {
					t.Fatal(seed, "inland outlet")
				}
			}
		}
	}
	c := New()
	c.ForestOpen = true
	c.arriveForest()
	if !c.IslandMap || c.FormationPage != 1 || c.Tick() {
		t.Fatal("first forest entry")
	}
	c.FormationPage = 0
	c.arriveForest()
	if c.FormationPage != 0 {
		t.Fatal("automatic replay")
	}
}

func TestShoreChart(t *testing.T) {
	for _, seed := range []uint32{0, 1, 2, 3, 4, 136, 2109036177, 0xffffffff} {
		s := GenerateIsland(seed)
		s.ShoreChart()
		p := s.Places[LavaBarrens].Point
		if !s.cells[ix(p)].lava || !s.dry(p) || s.barrensSide()*(p.X-center) <= 0 {
			t.Fatal(seed, "stop outside Barrens", p)
		}
		e, ok := s.Trail(0, LavaBarrens)
		if !ok || len(s.Trails) != 1 || e.Points[0] != s.Places[0].Point || e.Points[len(e.Points)-1] != p || len(s.Route(LavaBarrens, 0)) != 1 || len(s.Route(0, PirateBase)) != 0 {
			t.Fatal(seed, "expected one direct returnable trail")
		}
		for _, q := range e.Points {
			if !s.dry(q) {
				t.Fatal(seed, "offshore trail", q)
			}
		}
		var dx, dy, area int
		for i, c := range s.cells {
			x, y := i%IslandSize, i/IslandSize
			if c.lava && c.mainland && s.barrensSide()*(x-center) > 0 {
				dx += x - p.X
				dy += y - p.Y
				area++
			}
		}
		if area == 0 || abs(dx) > area || abs(dy) > area {
			t.Fatal(seed, "stop away from flow center", p)
		}
	}
}
