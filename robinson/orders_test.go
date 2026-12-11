package robinson

import (
	"encoding/json"
	"testing"
)

func TestQueuedBuildOrders(t *testing.T) {
	c := New()
	c.Wood = 12
	if c.QueueBuild(FenceItem, 5) != 5 || c.QueueBuild(GateItem, 1<<30) != 7 || c.Wood != 0 || c.Quantity(FenceItem) != 0 {
		t.Fatal("pay and queue")
	}
	for range BuildDuration - 1 {
		c.Tick()
	}
	data, _ := json.Marshal(c)
	var loaded Camp
	if json.Unmarshal(data, &loaded) != nil || !loaded.UpgradeLayout() || loaded.BuildFrames != 59 {
		t.Fatal("resume")
	}
	loaded.Stone = 6400
	loaded.Tick()
	if loaded.Quantity(FenceItem) != 0 || loaded.Orders[0].Count != 5 {
		t.Fatal("completed item lost while pack full")
	}
	loaded.Stone = 0
	loaded.Tick()
	if loaded.Quantity(FenceItem) != 1 || loaded.Quantity(GateItem) != 0 {
		t.Fatal("first delivery")
	}
	for range BuildDuration * 11 {
		loaded.Tick()
	}
	if loaded.Quantity(FenceItem) != 5 || loaded.Quantity(GateItem) != 7 || len(loaded.Orders) != 0 {
		t.Fatal("ordered delivery")
	}
}
func TestEatSnaredCatch(t *testing.T) {
	c := New()
	at := c.Player + 1
	c.putSite(at, Structure{Kind: "box", Yield: 1})
	c.Wave.Opening = Established
	c.Wave.Tiles[0] = uint16(at + BeachWidth + 1)
	c.tickWave()
	if c.Wave.Action[0] != Eating || c.Wave.Tiles[0] != uint16(at+BeachWidth+1) || c.Name(at) != "Broken snare" || !c.Valid() {
		t.Fatal("eat and stop")
	}
	if !c.Collect(at) || c.Meat != 0 || c.Wood != 1 || c.Collect(at) {
		t.Fatal("recover timber once")
	}
}

func TestOnlyFoodCanEnterAnyFoodStore(t *testing.T) {
	c := New()
	c.putSite(c.Player+1, Structure{Kind: "store"})
	c.putSite(c.Player-1, Structure{Kind: "store"})
	old := legacyCamp()
	for _, camp := range []*Camp{&c, &old} {
		stores := []Container{FoodStore}
		if camp.Beach() {
			stores = append(stores, camp.ContainerAt(camp.Player-1))
		}
		for _, k := range stores {
			for i := Item(0); i < ItemCount; i++ {
				*camp.count(i) = 2
			}
			for i := Item(0); i < ItemCount; i++ {
				if !i.Edible() && camp.Move(k, false, i, 2) != 0 {
					t.Fatalf("food store accepted %s", Items[i].Name)
				}
			}
			if camp.MoveAll(k, false) != 4 || camp.Stock(k).Used() != 2 {
				t.Fatal("bulk filtering")
			}
		}
	}
}
