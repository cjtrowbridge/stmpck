package robinson

import "testing"

func TestBuildAndCollectionReach(t *testing.T) {
	c := New()
	c.Wood = 2
	p := c.Player
	for _, offset := range []int{-46, -45, -44, -1, 1, 44, 45, 46} {
		if !c.Beside(p + offset) {
			t.Fatal("missing neighbor", offset)
		}
	}
	for _, offset := range []int{0, 2, 43, 47, 90} {
		if c.Beside(p+offset) || c.CanBuild(p+offset, Blueprints[0]) || c.Collect(p+offset) {
			t.Fatal("out of range", offset)
		}
	}
	c.Player = BeachWidth * 8
	if c.Beside(c.Player - 1) {
		t.Fatal("wrapped at edge")
	}
	c.Player = p
	tile := p + BeachWidth + 1
	c.Wrack.Pieces = [15]ShorePiece{}
	if !c.CanBuild(tile, Blueprints[0]) || !c.Apply(tile, Blueprints[0].Action) || c.CanBuild(tile, Blueprints[1]) || c.Wood != 1 {
		t.Fatal("overlapping barriers")
	}
	if c.Apply(p+BeachWidth-1, "Walk") {
		t.Fatal("diagonal movement")
	}
	c.Plot = p + BeachWidth
	c.Ripe = 2
	if !c.Collect(c.Plot-1) || c.Fruit != 2 || !c.Collect(c.Plot-1) || c.Plot != 0 {
		t.Fatal("diagonal harvest")
	}
}

func TestRenewableForestTimber(t *testing.T) {
	c := New()
	tile := BeachWidth*(BeachRows-1) + 8
	if c.Collect(tile) {
		t.Fatal("collected remotely")
	}
	c.Player = tile - BeachWidth - 1
	for n := 1; n <= 3; n++ {
		if !c.Collect(tile) || c.Wood != n || c.Terrain(tile) != "forest" {
			t.Fatal("repeated diagonal harvest", n)
		}
	}
	if c.GrewTimber || c.Complete {
		t.Fatal("forest advanced nursery milestone")
	}
	c.Wood = PackSlots*100 - 1
	if !c.Apply(tile, "Gather timber") || c.Collect(tile) || c.Wood != PackSlots*100 {
		t.Fatal("pack capacity")
	}
}
