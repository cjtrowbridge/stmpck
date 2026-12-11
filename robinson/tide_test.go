package robinson

import (
	"encoding/json"
	"testing"
)

func TestTidalCycleAndCollection(t *testing.T) {
	c := New()
	c.Player = 10*BeachWidth + 2
	for range 300 * 60 {
		c.Tick()
	}
	if c.TideLevel() != 1 {
		t.Fatal("high water", c.Turn, c.TideLevel())
	}
	var land, sea int
	for i, p := range c.Wrack.Pieces {
		switch p.State {
		case Stranded:
			land++
			x, y, _ := c.PiecePosition(i, true)
			tile := int(x) + BeachWidth*int(y)
			c.Player = tile + BeachWidth
			c.Wood = 6400
			if c.Apply(tile, "Gather driftwood") {
				t.Fatal("full pack gathered wood")
			}
			c.Wood = 0
			if !c.Apply(tile, "Gather driftwood") || c.Wood != 1 || c.Apply(tile, "Gather driftwood") {
				t.Fatal("gather", i, tile)
			}
		case Outgoing:
			sea++
		default:
			t.Fatal("unresolved high tide", p)
		}
	}
	if land*sea == 0 {
		t.Fatal("missing tide outcome")
	}
	c.Player = 10*BeachWidth + 2
	bytes, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var resumed Camp
	if err = json.Unmarshal(bytes, &resumed); err != nil || !resumed.Valid() {
		t.Fatal("resume", err)
	}
	for range 300 * 60 {
		c.Tick()
		resumed.Tick()
	}
	if c != resumed || c.TideLevel() != 0 {
		t.Fatal("resume drift", c.Turn)
	}
	for i, p := range c.Wrack.Pieces {
		_, y, _ := c.PiecePosition(i, true)
		if p.State != Floating || y >= 0 {
			t.Fatal("replacement at low water", i, p, y)
		}
	}
}

func TestWrackVariantsAndActorDirection(t *testing.T) {
	c := New()
	seen := map[uint8]bool{}
	for seed := 1; seed <= 200; seed++ {
		c.InitTide(uint64(seed))
		for _, p := range c.Wrack.Pieces {
			seen[p.Variant] = true
		}
	}
	if len(seen) != WoodVariants {
		t.Fatal(len(seen))
	}
	p := c.Player
	if !c.Apply(p+1, "Walk") || c.CastawayPose.Facing != 3 || c.CastawayPose.Action != Walking {
		t.Fatal("walk pose")
	}
	c.Crab = c.Player + 1
	c.crabTurn()
	if c.Hearts != 1 || c.CrabPose.Facing != 1 || c.CrabPose.Action != Striking {
		t.Fatal("strike")
	}
	c.Player += BeachWidth * 4
	c.Plot = c.Crab + 2
	c.Ripe = 2
	c.crabTurn()
	if c.Ripe != 1 || c.CrabPose.Action != Eating || c.CrabPose.Facing != 3 {
		t.Fatal("eat", c.Ripe, c.CrabPose)
	}
	c.Ripe = 0
	c.crabTurn()
	if c.CrabPose.Action != Scuttling {
		t.Fatal("scuttle")
	}
}
