package robinson

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestFirstWaveAndReplant(t *testing.T) {
	c := New()
	tick := func(n int) {
		for range n * 60 {
			c.Tick()
		}
	}
	tick(50)
	if c.Wave.Count() != 0 {
		t.Fatal("wave before planting")
	}
	bed := c.Player + 1
	c.Seed = 1
	c.Compost = 1
	if !c.Apply(bed, "Apply compost") || !c.Apply(bed, "Sow seeds") {
		t.Fatal("first crop")
	}
	tick(3)
	if c.Wave.Count() != 0 {
		t.Fatal("early wave")
	}
	tick(1)
	if c.Wave.Count() != WaveSize || !c.Wave.Foraging {
		t.Fatal("wave size")
	}
	var columns [BeachWidth]int
	for _, at := range c.Wave.Tiles {
		columns[(int(at)-1)%BeachWidth]++
	}
	for _, n := range columns {
		if n != 3 {
			t.Fatal("missing rank or empty lane")
		}
	}
	data, _ := json.Marshal(c)
	var restored Camp
	if json.Unmarshal(data, &restored) != nil || !restored.UpgradeLayout() || !reflect.DeepEqual(restored, c) {
		t.Fatal("save during wave")
	}
	for n := 0; n < 20 && c.Wave.Opening == AwaitRaid; n++ {
		tick(1)
		for range 60 {
			restored.Tick()
		}
	}
	if !reflect.DeepEqual(c, restored) || c.Wave.SeedDrop != 3 || c.Ripe != 0 || c.CropDue != 0 || c.Hearts != 5 {
		t.Fatal("first raid")
	}
	c.Stone = 6300
	c.Seed = 99
	if !c.Collect(bed) || c.Seed != 100 || c.Wave.SeedDrop != 2 || c.Collect(bed) {
		t.Fatal("partial seed pickup")
	}
	c.Stone = 0
	c.Seed = 0
	if !c.Collect(bed) || c.Seed != 2 || !c.Apply(bed, "Sow seeds") {
		t.Fatal("replant")
	}
	tick(5)
	if c.Ripe != 10 || c.Wave.Opening != Established {
		t.Fatal("new crop")
	}
}

func TestWildFoodBetweenWaves(t *testing.T) {
	c := New()
	c.Wave.Opening = Established
	c.WaveDue = 1000
	for round := 1; round <= 2; round++ {
		c.Turn = round * 40
		c.Wave.Tiles[0] = uint16(ForestPath + 1)
		c.tickWave()
		if len(c.Sites) != round {
			t.Fatal("expected one new wild plant per crossing")
		}
		c.tickWave()
		if len(c.Sites) != round {
			t.Fatal("duplicate during quiet interval")
		}
	}
	var plant int
	for tile, s := range c.Sites {
		if s.Kind != "wild" || tile/BeachWidth < 5 || c.Rock(tile) {
			t.Fatal("invalid sprout")
		}
		plant = tile
	}
	data, _ := json.Marshal(c)
	var saved Camp
	if json.Unmarshal(data, &saved) != nil || !saved.UpgradeLayout() || !reflect.DeepEqual(c, saved) {
		t.Fatal("save")
	}
	c.Player = plant - 1
	if !c.Beside(plant) {
		c.Player = plant + 1
	}
	c.Inventory = Inventory{Stone: 6400}
	if c.Collect(plant) {
		t.Fatal("full pack")
	}
	c.Stone = 6300
	if !c.Collect(plant) || c.Seed != 1 || c.Fruit != 0 || c.Sites[plant].Yield != 1 {
		t.Fatal("first free slot should recover seed")
	}
	c.Stone = 0
	if !c.Collect(plant) || c.Seed != 1 || c.Fruit != 1 || c.Sites[plant].Kind != "" {
		t.Fatal("remaining fruit")
	}
}

func TestWildFoodOutsideCamp(t *testing.T) {
	for _, open := range []bool{false, true} {
		c := New()
		c.Rocks = new([rockWords]uint64)
		c.Player = 12*BeachWidth + 20
		gate := 9*BeachWidth + 20
		for y := 9; y <= 15; y++ {
			for x := 16; x <= 24; x++ {
				tile := y*BeachWidth + x
				if tile != gate && (y == 9 || y == 15 || x == 16 || x == 24) {
					c.BeachFence[tile/64] |= 1 << uint(tile%64)
				}
			}
		}
		c.putSite(gate, Structure{Kind: "gate", Active: open})
		for c.Turn = 1; c.Turn <= 128; c.Turn++ {
			c.sproutWildFood()
			if len(c.Sites) != 1 {
				t.Fatal("no exposed sprout", open, c.Turn)
			}
			for tile := range c.Sites {
				x, y := tile%BeachWidth, tile/BeachWidth
				if (x >= 16 && x <= 24 && y >= 9 && y <= 15) || (abs(x-gate%BeachWidth) <= 1 && abs(y-gate/BeachWidth) <= 1) {
					t.Fatal("sprout inside or within reach of gate", tile, open)
				}
				delete(c.Sites, tile)
			}
		}
		for tile := c.firstSand(); tile < c.firstSand()+BeachWidth; tile++ {
			c.BeachFence[tile/64] |= 1 << uint(tile%64)
		}
		c.sproutWildFood()
		if len(c.Sites) != 0 {
			t.Fatal("sprouted behind sealed shoreline")
		}
	}
}
