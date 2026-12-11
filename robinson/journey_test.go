package robinson

import (
	"encoding/json"
	"testing"
)

func TestCompostBinAndGardenBed(t *testing.T) {
	c := New()
	bin, bed := c.Player-1, c.Player+1
	c.Inventory = Inventory{Wood: 2, Meat: 1, Remains: 1, Seed: 1}
	if !c.Craft(PileItem) || c.Wood != 1 || !c.Apply(bin, "Build compost bin") || c.Craft(BedItem) || c.Craft(Compost) {
		t.Fatal("wooden bin recipe")
	}
	for _, feed := range binFeeds {
		if !c.Apply(bin, feed.action) || c.Quantity(feed.item) != 0 || c.Apply(bin, feed.action) || c.Apply(bin, "Take compost") {
			t.Fatal(feed.action)
		}
		c.Turn += 3
		if !c.Apply(bin, "Take compost") || c.Apply(bin, "Take compost") {
			t.Fatal("batch collected twice")
		}
	}
	if c.Compost != 3 || c.Apply(bin, "Apply compost") || c.Apply(bed+1, "Apply compost") || !c.Apply(bed, "Apply compost") || c.Compost != 2 || !c.Apply(bed, "Sow seeds") || !c.Planted {
		t.Fatal("planting")
	}
}
func TestProvisionedForestJourney(t *testing.T) {
	c := New()
	c.TakeAll(Ship)
	c.Planted = true
	first, second := c.Player+1, c.Player-1
	for _, tile := range []int{first, second} {
		c.Craft(FoodStoreItem)
		c.Apply(tile, "Build store")
	}
	c.Fruit = 99
	c.Meat = 50
	c.Graves = map[int]Inventory{c.Player: {Fruit: 100}}
	if c.Move(c.ContainerAt(first), false, Fruit, 50) != 50 || c.Move(c.ContainerAt(second), false, CrabMeat, 49) != 49 || c.ForestOpen || c.StoredFood() != 99 || c.openSand(ForestPath) {
		t.Fatal("early unlock")
	}
	if c.Move(c.ContainerAt(second), false, CrabMeat, 1) != 1 || !c.ForestOpen || c.Terrain(ForestPath) != "forest-path" || !c.openSand(ForestPath) || c.openSand(ForestPath+1) {
		t.Fatal("forest opening")
	}
	c.TakeAll(c.ContainerAt(first))
	c.Player = ForestPath - BeachWidth
	for range 12 {
		c.Walk(0, 1)
	}
	if !c.Journeyed || c.Player != ForestPath {
		t.Fatal("enter path")
	}
	data, _ := json.Marshal(c)
	var resumed Camp
	if json.Unmarshal(data, &resumed) != nil || !resumed.UpgradeLayout() || !resumed.Journeyed || !resumed.ForestOpen || resumed.StoredFood() != 50 {
		t.Fatal("resume")
	}
}
func TestRobberCrabCarriesOneFoodToForest(t *testing.T) {
	c := New()
	c.Player = 9*BeachWidth + 5
	at := 12*BeachWidth + 22
	c.Wave.Opening = Established
	c.Wave.Tiles[0] = uint16(at + 1)
	c.putSite(at+1, Structure{Kind: "chest", Stock: &Inventory{Meat: 2, Wood: 4}})
	c.tickWave()
	if c.Wave.Loot[0] != uint8(CrabMeat) || c.Sites[at+1].Stock.Meat != 1 {
		t.Fatal("rob chest")
	}
	data, _ := json.Marshal(c)
	var saved Camp
	if json.Unmarshal(data, &saved) != nil || !saved.UpgradeLayout() || saved.Wave.Loot[0] != uint8(CrabMeat) {
		t.Fatal("lost stolen food during reload")
	}
	for range 50 {
		if saved.Wave.Tiles[0] == 0 {
			break
		}
		saved.Turn++
		saved.tickWave()
	}
	if saved.Wave.Tiles[0] != 0 || saved.Wave.Loot[0] != 0 || saved.Sites[at+1].Stock.Meat != 1 || saved.Sites[at+1].Stock.Wood != 4 {
		t.Fatal("escape with one serving")
	}
	c = New()
	c.Wave.Opening = Established
	c.Fruit = 2
	c.Wave.Tiles[0] = uint16(c.Player + 1)
	if !c.waveContacts() || c.Fruit != 1 || c.Wave.Loot[0] != uint8(Fruit) || c.waveContacts() || c.Fruit != 1 {
		t.Fatal("pack contact")
	}
}

func TestCompostBedHarvest(t *testing.T) {
	for _, partial := range []bool{false, true} {
		c := New()
		c.Wave.Opening = Established
		c.WaveDue = 999
		c.Inventory = Inventory{Seed: 1, Compost: 1}
		bed := c.Player + 1
		c.Apply(bed, "Apply compost")
		c.Apply(bed, "Sow seeds")
		for range 4 * 60 {
			c.Tick()
		}
		if c.Ripe != 10 || c.Seed != 0 || !c.Valid() {
			t.Fatal("crop maturity")
		}
		if partial {
			c.Fruit = 47
			c.Stone = 6300
			if !c.Collect(bed) || c.Fruit != 50 || c.Seed != 0 || c.Ripe != 7 {
				t.Fatal("partial harvest")
			}
			data, _ := json.Marshal(c)
			var saved Camp
			if json.Unmarshal(data, &saved) != nil || !saved.UpgradeLayout() || saved.Ripe != 7 {
				t.Fatal("resume")
			}
			c = saved
			c.Stone = 6200
			c.Fruit = 0
		}
		want := c.Ripe
		if !c.Apply(bed, "Harvest") || c.Fruit != want || c.Ripe != 0 || c.Apply(bed, "Harvest") {
			t.Fatal("harvest")
		}
		if c.Seed != c.harvestSeeds(bed) || c.Wave.SeedDrop != 0 {
			t.Fatal("seed", c.Seed, c.Wave.SeedDrop)
		}
	}
	c := New()
	c.Plot = c.Player + 2
	c.Ripe = 10
	c.Stone = 6300
	c.Fruit = 40
	if !c.Apply(c.Plot-1, "Harvest") || c.Fruit != 50 || c.Seed != 0 || int(c.Wave.SeedDrop) != c.harvestSeeds(c.Plot-1) {
		t.Fatal("leave seed on bed")
	}
}

func TestFoodStoresAndCrabDefenses(t *testing.T) {
	c := New()
	at := 12*BeachWidth + 22
	c.Player = at - 1
	c.Inventory = Inventory{Wood: 2, Fruit: 54, Meat: 10}
	if !c.Craft(FoodStoreItem) || !c.Apply(at, "Build store") || !c.BuiltFoodStore {
		t.Fatal("place food store")
	}
	k := c.ContainerAt(at)
	if c.ContainerSlots(k) != 512 || c.MoveAll(k, false) != 64 || c.Wood != 1 || c.StoredFood() != 64 {
		t.Fatal("food filter")
	}
	c.Cargo = Inventory{Fruit: 100}
	c.ShipOpened = true
	if c.StoredFood() != 64 || c.ForestOpen {
		t.Fatal("wreck counted")
	}
	for _, closed := range []bool{true, false} {
		trial := c
		trial.Player = at - 100
		trial.Rocks = new([rockWords]uint64)
		for dir := 0; dir < 4; dir++ {
			tile := trial.Neighbor(at, dir)
			if dir == 1 {
				trial.putSite(tile, Structure{Kind: "gate", Active: !closed})
			} else {
				trial.BeachFence[tile/64] |= 1 << uint(tile%64)
			}
		}
		trial.Wave = CrabWave{Opening: Established}
		trial.Wave.Tiles[0] = uint16(at - 2*BeachWidth + 2)
		for range 12 {
			trial.Turn++
			trial.tickWave()
		}
		want := 63
		if closed {
			want = 64
		}
		if trial.StoredFood() != want {
			t.Fatal("gate protection", closed, trial.StoredFood())
		}
	}
	c.Stored.Wood = 1
	if c.Move(k, true, Timber, 1) != 1 || c.Move(k, false, Timber, 1) != 0 {
		t.Fatal("old stock withdraw-only")
	}
}

func TestCompostBedBonusAndResowing(t *testing.T) {
	c := New()
	bed := c.Player + 1
	c.Plot = bed + 1
	c.Wave.Opening = Established
	seen := [3]bool{}
	for turn := 1; turn < 200; turn++ {
		c.Turn = turn
		c.Ripe = 10
		c.Inventory = Inventory{}
		if !c.Apply(bed, "Harvest") || c.Fruit != 10 || c.Seed < 1 || c.Seed > 2 {
			t.Fatal("harvest", turn, c.Inventory)
		}
		seen[c.Seed] = true
		if !c.Apply(bed, "Sow seeds") || c.CropDue != turn+3 {
			t.Fatal("replant without compost")
		}
		c.CropDue = 0
	}
	if !seen[1] || !seen[2] {
		t.Fatal("missing seed outcome", seen)
	}
}

func TestBonusSeedFitsBetweenPackAndBed(t *testing.T) {
	c := New()
	bed := c.Player + 1
	for c.harvestSeeds(bed) != 2 {
		c.Turn++
	}
	c.Plot, c.Ripe, c.Wave.SeedDrop = bed+1, 10, 3
	c.Inventory = Inventory{Stone: 6200, Seed: 99, Fruit: 40}
	if !c.Apply(bed, "Harvest") || c.Ripe != 1 || c.Seed != 99 || c.Apply(bed, "Harvest") {
		t.Fatal("last fruit should wait for room for both seeds")
	}
	// Pick up one loose seed, then clear the fruit and seed stacks.
	if !c.Apply(bed, "Collect seeds") || c.Wave.SeedDrop != 2 {
		t.Fatal("collect seed from bed")
	}
	c.Seed, c.Fruit = 99, 40
	if !c.Apply(bed, "Harvest") || c.Seed != 100 || c.Wave.SeedDrop != 3 || c.Ripe != 0 {
		t.Fatal("split the bonus between pack and bed")
	}
}
