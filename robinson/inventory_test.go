package robinson

import (
	"encoding/json"
	"testing"
)

func TestInventoryCapacityAndTransfers(t *testing.T) {
	c := New()
	c.Inventory = Inventory{Wood: 6200, Fruit: 49, Meat: 20}
	c.ShipOpened = true
	c.Cargo = Inventory{Fruit: 108, Wood: 200}
	if c.Used() != 64 || c.TakeAll(Ship) != 1 || c.Fruit != 50 || c.Cargo.Fruit != 107 || c.Wood != 6200 {
		t.Fatal("partial stack in full pack", c.Inventory, c.Cargo)
	}
	c.Inventory.Wood -= 100
	if n := c.Move(Ship, true, Fruit, 1000); n != 50 || c.Fruit != 100 || c.Cargo.Fruit != 57 {
		t.Fatal("one free slot", n)
	}
	if n := c.Move(Ship, false, Timber, 1<<30); n != 6100 || c.Cargo.Wood != 6300 {
		t.Fatal("all stacks", n)
	}
	c.Stored = Inventory{Fruit: (FoodStoreSlots - 1) * 50, Meat: 19}
	if c.Move(FoodStore, false, CrabMeat, 10) != 1 || c.Stored.Meat != 20 || c.Meat != 19 {
		t.Fatal("deposit into nearly full store")
	}
	c.Cargo = Inventory{}
	data, _ := json.Marshal(c)
	var resumed Camp
	if json.Unmarshal(data, &resumed) != nil || !resumed.UpgradeLayout() || *resumed.Stock(Ship) != (Inventory{}) || resumed.Inventory != c.Inventory {
		t.Fatal("empty wreck or pack changed on resume")
	}
}
func TestOldInventoryAndArrival(t *testing.T) {
	c := New()
	data := []byte(`{"Seed":7000,"Wood":3}`)
	if json.Unmarshal(data, &c) != nil || c.Seed != 7000 || c.Wood != 3 {
		t.Fatal("old resource names")
	}
	if i, _ := c.PersonalSlot(1); i != Timber {
		t.Fatal("overfull pack hid wood")
	}
	if c.Move(Ship, true, Seeds, 1) != 0 {
		t.Fatal("overfull pack accepted more")
	}
	c = New()
	c.Player += 8
	c.Order(BeachWreck)
	c.LootOnArrival = true
	for range 180 {
		c.Tick()
	}
	if c.Seed != 24 || c.Wood != 12 || c.Destination != 0 || c.LootOnArrival || *c.Stock(Ship) != (Inventory{}) {
		t.Fatal("approach and take", c.Inventory)
	}
}
func TestHarvestRespectsPackCapacity(t *testing.T) {
	c := New()
	c.Inventory = Inventory{Wood: 6300, Fruit: 49}
	c.Plot = c.Player + 2
	c.Ripe = 2
	if !c.Apply(c.Plot-1, "Harvest") || c.Fruit != 50 || c.Ripe != 1 || c.Apply(c.Plot-1, "Harvest") {
		t.Fatal("partial harvest", c.Inventory, c.Ripe)
	}
}

func TestOldSuppliesAcrossStorage(t *testing.T) {
	c := New()
	old := Inventory{LegacyBait: 5, LegacyMeals: 4, Wood: 2, Meat: 3}
	at := c.Player + 1
	c.Inventory = old
	c.Cargo = old
	c.ShipOpened = true
	c.Stored = old
	c.Graves = map[int]Inventory{at: old}
	chest := old
	c.putSite(at, Structure{Kind: "chest", Stock: &chest})
	data, _ := json.Marshal(c)
	var loaded Camp
	if json.Unmarshal(data, &loaded) != nil || !loaded.UpgradeLayout() || !loaded.UpgradeLayout() {
		t.Fatal("upgrade")
	}
	want := Inventory{Wood: 7, Meat: 7}
	for _, stock := range []Inventory{loaded.Inventory, loaded.Cargo, loaded.Stored, loaded.Graves[at], *loaded.Sites[at].Stock} {
		if stock != want {
			t.Fatal("old supplies", stock)
		}
	}
}
func TestPassiveCrabTrap(t *testing.T) {
	c := New()
	c.Wood = 1
	at := c.Player + 1
	if !c.Craft(CrabTrapItem) || !c.Apply(at, "Set snare") || c.Wood != 0 {
		t.Fatal("craft and place")
	}
	for n := 0; n < 2; n++ {
		if n == 1 && (!c.Craft(CrabTrapItem) || !c.Apply(at, "Set snare")) {
			t.Fatal("reset snare with recovered wood")
		}
		if c.capture(at, 2) || !c.capture(at, 1) || c.capture(at, 1) || !c.Apply(at, "Collect") {
			t.Fatal("trap occupancy")
		}
	}
	c.hit()
	if !c.Apply(c.Player, "Eat crab") || c.Meat != 1 || c.HealthUnits() != 10 || c.Apply(c.Player, "Eat crab") {
		t.Fatal("eat catch")
	}
	if c.Wood != 1 || c.TrapCatch(at) != 0 || c.structure(at).Kind != "" || c.Apply(at, "Collect") {
		t.Fatal("spent snare")
	}
	if !c.Craft(PileItem) || !c.Apply(c.Player-1, "Build compost bin") || !c.Apply(c.Player-1, "Compost crab") || c.Meat != 0 {
		t.Fatal("compost and reclaim")
	}
}

func TestSprungSnareKeepsBothDropsUntilTheyFit(t *testing.T) {
	c := New()
	at := c.Player + 1
	c.putSite(at, Structure{Kind: "box", Yield: 1})
	c.Inventory = Inventory{Stone: 6300}
	if c.Collect(at) || c.Meat != 0 || c.Wood != 0 || c.Terrain(at) != "snare-sprung" {
		t.Fatal("partial pickup")
	}
	c.Stone = 6200
	if !c.Collect(at) || c.Meat != 1 || c.Wood != 1 || c.Terrain(at) != "" || c.Collect(at) {
		t.Fatal("single pickup")
	}
}
