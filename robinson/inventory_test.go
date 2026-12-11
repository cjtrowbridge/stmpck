package robinson

import (
	"encoding/json"
	"testing"
)

func TestInventoryCapacityAndTransfers(t *testing.T) {
	c := New()
	c.Inventory = Inventory{Wood: 6200, Fruit: 49, Meals: 10}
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
	c.Stored = Inventory{Wood: 6300, Meals: 9}
	if c.Move(FoodStore, false, Meals, 10) != 1 || c.Stored.Meals != 10 || c.Meals != 9 {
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
	if c.Seed != 24 || c.Bait != 12 || c.Destination != 0 || c.LootOnArrival || *c.Stock(Ship) != (Inventory{}) {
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
