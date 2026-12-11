package robinson

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestRepeatedCampStructures(t *testing.T) {
	for _, b := range Blueprints {
		t.Run(b.Name, func(t *testing.T) {
			c := New()
			c.Player = 10*BeachWidth + 15
			c.Inventory = Inventory{Wood: 10, Seed: 10, Meat: 10, Compost: 10, Fruit: 10}
			c.Harvested = true
			c.Planted = true
			c.Nursery = true
			a, z := c.Player-1, c.Player+1
			for _, i := range []int{a, z} {
				if b.Ingredient != ItemCount && !c.Craft(b.Product) || !c.CanBuild(i, b) || !c.Apply(i, b.Action) {
					t.Fatalf("could not place at %d", i)
				}
			}
			if c.Terrain(a) != b.Art && b.Art != "tree" || c.Terrain(a) != c.Terrain(z) {
				t.Fatal("terrain", c.Terrain(a), c.Terrain(z))
			}
			switch b.Art {
			case "gate":
				if !c.Apply(z, "Open gate") || c.wall(z) || !c.wall(a) {
					t.Fatal("independent gates")
				}
			case "store":
				ka, kz := c.ContainerAt(a), c.ContainerAt(z)
				if ka == kz || c.Move(kz, false, Fruit, 4) != 4 || c.Stock(ka).Fruit != 0 || c.Stock(kz).Fruit != 4 {
					t.Fatal("separate inventory")
				}
				if c.feast(c.Player) != z || c.Stock(kz).Fruit != 3 {
					t.Fatal("store raid")
				}
			case "snare":
				if !c.capture(z, 1) || c.TrapCatch(a) != 0 || c.TrapCatch(z) != 1 || !c.Apply(z, "Collect") {
					t.Fatal("independent traps")
				}
			case "pile":
				if !c.Apply(z, "Compost wood") {
					t.Fatal("load")
				}
				c.Turn += 3
				if !c.Collect(z) || c.Terrain(z) != "pile" || c.structure(z).Due != 0 {
					t.Fatal("reuse bin")
				}
			case "sprout", "tree":
				c.Turn += 9
				if !c.Collect(z) || c.Terrain(a) == "" || c.Terrain(z) != "" {
					t.Fatal("independent production")
				}
			case "bed":
				if !c.Apply(z, "Sow seeds") || !c.Apply(a, "Sow seeds") {
					t.Fatal("sow beds")
				}
				if c.Apply(z, "Fertilize") {
					t.Fatal("shore bed offered repeat fertilizer")
				}
				for range 60 * 4 {
					c.Tick()
				}
				if c.structure(z).Yield != 10 || c.structure(a).Yield != 10 {
					t.Fatal("crop growth")
				}
				for range 60 * 22 {
					c.Tick()
				}
				if c.structure(z).Seeds != 3 || c.structure(a).Seeds != 3 {
					t.Fatal("multi-bed first raid")
				}
			}
			data, err := json.Marshal(c)
			var loaded Camp
			if err != nil || json.Unmarshal(data, &loaded) != nil || !loaded.UpgradeLayout() || !reflect.DeepEqual(c, loaded) {
				t.Fatal("round trip")
			}
		})
	}
}
func TestSweepLocksAndForestCrossing(t *testing.T) {
	c := New()
	c.Player = BeachWidth*(BeachRows-2) + 12
	// Stand beside a seeded forest-margin branch and build two fences.
	var wood int
	for i := c.Player - BeachWidth - 1; i <= c.Player+BeachWidth+1; i++ {
		if c.Beside(i) && c.looseWood(i) {
			wood = i
			break
		}
	}
	if wood == 0 {
		t.Fatal("no test branch")
	}
	c.Wood = 3
	c.Craft(FenceItem)
	c.Craft(FenceItem)
	var fences []int
	for d := -46; d <= 46 && len(fences) < 2; d++ {
		i := c.Player + d
		if c.CanBuild(i, Blueprints[0]) && c.Apply(i, "Build fence") {
			fences = append(fences, i)
		}
	}
	if len(fences) != 2 {
		t.Fatal("setup")
	}
	kind := c.Gather(wood, "")
	if kind != "Gather driftwood" || c.Gather(fences[0], kind) != "" || !c.fenced(fences[0]) {
		t.Fatal("driftwood swept fence")
	}
	kind = c.Gather(fences[0], "")
	if kind != "Reclaim fence" || c.Gather(fences[1], kind) != kind || c.fenced(fences[1]) {
		t.Fatal("fence sweep")
	}
	c = New()
	c.Hearts = 0
	c.Wave.Tiles[1] = uint16(BeachWidth*(BeachRows-2) + 13)
	for range 60 {
		c.Tick()
	}
	if c.Wave.Tiles[1] == 0 || (int(c.Wave.Tiles[1])-1)/BeachWidth != BeachRows-1 {
		t.Fatal("skipped forest row")
	}
	for range 60 {
		c.Tick()
	}
	if c.Wave.Count() != 0 || c.Escapes != 1 {
		t.Fatal("did not leave forest")
	}
}

func TestCompostAppearanceFollowsEachBatch(t *testing.T) {
	c := New()
	a, b := c.Player-1, c.Player+1
	c.Wood = 4
	for _, tile := range []int{a, b} {
		if !c.Craft(PileItem) || !c.Apply(tile, "Build compost bin") || c.Terrain(tile) != "pile" {
			t.Fatal("empty bin")
		}
	}
	c.Apply(a, "Compost wood")
	for range 120 {
		c.Tick()
	}
	c.Apply(b, "Compost wood")
	if c.Terrain(a) != "compost-working" || c.Terrain(b) != "compost-working" || c.Apply(a, "Take compost") {
		t.Fatal("unripe batch")
	}
	for range 60 {
		c.Tick()
	}
	if c.Terrain(a) != "compost-ready" || c.Terrain(b) != "compost-working" {
		t.Fatal("independent timers")
	}
	data, _ := json.Marshal(c)
	var saved Camp
	if json.Unmarshal(data, &saved) != nil || !saved.UpgradeLayout() || saved.Terrain(a) != "compost-ready" {
		t.Fatal("ready on reload")
	}
	if !saved.Collect(a) || saved.Terrain(a) != "pile" || saved.Terrain(b) != "compost-working" {
		t.Fatal("collect and reset")
	}
}
