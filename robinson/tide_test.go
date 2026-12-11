package robinson

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestTidalCycleAndCollection(t *testing.T) {
	c := New()
	c.Player = 10*BeachWidth + 2
	for range TideSeconds / 2 * 60 {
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
	for range TideSeconds / 2 * 60 {
		c.Tick()
		resumed.Tick()
	}
	if !reflect.DeepEqual(c, resumed) || c.TideLevel() != 0 {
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
	if c.HealthUnits() != 9 || c.CrabPose.Facing != 1 || c.CrabPose.Action != Striking {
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

func TestFirstCrestBreaksHullOnceAndKeepsCargo(t *testing.T) {
	c := New()
	c.Stock(Ship).Wood = 13
	c.Turn = TideSeconds/2 - 1
	c.Frame = 59
	c.Tick()
	if c.Wrack.BrokeAt != 150 || c.Terrain(BeachWreck) != "salvage-crate" || c.ContainerAt(BeachWreck+1) != NoContainer || c.Stock(Ship).Wood != 13 || c.WreckTravel() != 0 {
		t.Fatal("breakup or cargo", c.Turn)
	}
	for range 4 * 60 {
		c.Tick()
	}
	if c.WreckTravel() != 1 {
		t.Fatal("planks still afloat")
	}
	for i := ForestBranches; i < ForestBranches+WreckPlanks; i++ {
		x, y, _, exists := c.Debris(i)
		if !exists {
			continue
		}
		tile := int(y)*BeachWidth + int(x)
		c.Player = tile + BeachWidth
		before := c.Wood
		for c.debrisAt(tile) >= 0 {
			if !c.Collect(tile) {
				t.Fatal("stranded fragment unreachable")
			}
		}
		if c.Wood == before {
			t.Fatal("no planks gathered")
		}
	}
	for i := range WreckPlanks {
		if _, _, _, ok := c.Debris(ForestBranches + i); ok {
			t.Fatal("fragment left", i)
		}
	}
	x, y, _, ok := c.Debris(12)
	tile := int(y)*BeachWidth + int(x)
	c.Player = tile - 1
	if !ok || !c.Collect(tile) {
		t.Fatal("forest driftwood")
	}
	c.Turn += TideSeconds - 4
	c.changeTide()
	if c.Wrack.BrokeAt != 150 {
		t.Fatal("broke twice")
	}
	bytes, _ := json.Marshal(c)
	var resumed Camp
	if err := json.Unmarshal(bytes, &resumed); err != nil || !resumed.UpgradeLayout() || !reflect.DeepEqual(resumed, c) {
		t.Fatal("resume", err)
	}
	if _, _, _, ok := resumed.Debris(12); ok {
		t.Fatal("collected branch came back")
	}
}

func TestGatherStrandedWoodUnderfoot(t *testing.T) {
	c := New()
	c.Wrack.Pieces[0].State = Stranded
	x, y := c.anchor(0)
	c.Player = int(y)*BeachWidth + int(x)
	if c.Gather(c.Player, "Mine boulder") != "" || c.Gather(c.Player, "") != "Gather driftwood" || c.Wood != 1 || c.Collect(c.Player) {
		t.Fatal("underfoot wood must respect the sweep filter and grant timber once")
	}
}
