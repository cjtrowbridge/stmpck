package robinson

import (
	"encoding/json"
	"testing"
)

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
	if !c.Craft(FenceItem) || !c.CanBuild(tile, Blueprints[0]) || !c.Apply(tile, Blueprints[0].Action) || c.CanBuild(tile, Blueprints[1]) || c.Wood != 1 {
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

func TestCraftPackCapacityAndPlacement(t *testing.T) {
	c := New()
	c.Player = BeachWidth*10 + 15
	c.Wood = 2
	c.Stone = 6300
	original := c.Inventory
	if c.Apply(c.Player+1, "Build fence") || c.Craft(FenceItem) || c.Inventory != original {
		t.Fatal("raw placement or lost ingredients in full pack")
	}
	c.Wood = 1
	if !c.Craft(FenceItem) || c.Wood != 0 || c.Quantity(FenceItem) != 1 || c.Used() != 64 {
		t.Fatal("ingredient slot was not reused")
	}
	if c.Apply(c.Player+2, "Build fence") || !c.Apply(c.Player+1, "Build fence") || c.Quantity(FenceItem) != 0 || c.Apply(c.Player-1, "Build fence") {
		t.Fatal("placement exceeded reach or stock")
	}
	c.Stone = 0
	c.Wood = 120
	for range 112 {
		if !c.Craft(FenceItem) {
			t.Fatal("craft stack")
		}
	}
	if c.Used() != 3 || c.Move(Ship, false, FenceItem, 102) != 102 || c.Quantity(FenceItem) != 10 || c.TakeAll(Ship) == 0 || c.Quantity(FenceItem) != 112 {
		t.Fatal("crafted inventory stacks and transfers")
	}
	data, err := json.Marshal(c)
	var resumed Camp
	if err != nil || json.Unmarshal(data, &resumed) != nil || !resumed.UpgradeLayout() || resumed.Inventory != c.Inventory {
		t.Fatal("crafted stacks lost on resume")
	}
	c.Hearts = 0
	c.Tick()
	if drop := c.Graves[c.Player]; drop.Quantity(FenceItem) != 112 {
		t.Fatal("dropped crafted fences")
	}
}

func TestPickCarriedBuilding(t *testing.T) {
	c := New()
	at := c.Player + 1
	for n, b := range Blueprints {
		trial := c
		*trial.Inventory.count(b.Product) = 1
		if !trial.Apply(at, b.Action) {
			t.Fatal(b.Name, "placement")
		}
		if _, ok := trial.PickBuilding(at); ok {
			t.Fatal("raw stock selected", b.Name)
		}
		*trial.Inventory.count(b.Product) = 1
		if b.Product == GateItem {
			trial.Apply(at, "Open gate")
		}
		if b.Product == FedSapling {
			trial.Crafted[TimberSapling-FenceItem] = 1
		}
		if m, ok := trial.PickBuilding(at); !ok || m != n {
			t.Fatal("selection", b.Name, m)
		}
	}
	c.Chests = 1
	if _, ok := c.PickBuilding(c.WreckTile()); ok {
		t.Fatal("intact ship picked as chest")
	}
	c.Wrack.BrokeAt = 1
	if _, ok := c.PickBuilding(c.WreckTile()); !ok {
		t.Fatal("salvage chest")
	}
}

// Existing placement fixtures start with a finished item in the pack.
func (c *Camp) Craft(item Item) bool {
	trial := *c
	trial.Orders = nil
	trial.BuildFrames = 0
	if trial.QueueBuild(item, 1) != 1 {
		return false
	}
	trial.BuildFrames = BuildDuration - 1
	if !trial.tickBuild() {
		return false
	}
	c.Inventory = trial.Inventory
	return true
}
