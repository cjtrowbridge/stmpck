package robinson

import (
	"encoding/json"
	"testing"
)

// A complete camp from a fresh start, using only actions offered by the UI.
func TestShoreCamp(t *testing.T) {
	c := New()
	use := func(i int, a string) {
		t.Helper()
		if !c.Apply(i, a) {
			t.Fatalf("turn %d: %s at %d unavailable: %v; %+v", c.Turn, a, i, c.Actions(i), c)
		}
		if !c.Valid() {
			t.Fatal("invalid camp")
		}
	}
	use(Wreck, "Salvage")
	use(10, "Walk")
	use(17, "Set box")
	use(9, "Walk")
	use(Wreck, "Salvage")
	use(16, "Walk")
	use(Bed, "Sow fruit")
	use(16, "Wait")
	use(17, "Collect")
	if c.Meat != 1 {
		t.Fatal("missing catch")
	}
	cooking := c
	if !cooking.Apply(16, "Cook crab") || !cooking.Apply(16, "Eat meal") || cooking.Hearts != 3 || cooking.Meat != 0 || cooking.Apply(16, "Eat meal") {
		t.Fatal("meal branch")
	}
	use(17, "Bait box")
	use(9, "Compost crab")
	for c.Turn < c.BatchDue {
		use(16, "Wait")
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var resumed Camp
	if err := json.Unmarshal(data, &resumed); err != nil || resumed != c {
		t.Fatal("resume", err)
	}
	use(9, "Take compost")
	use(Bed, "Harvest")
	use(9, "Plant + feed")
	for c.Turn < c.TreeDue {
		use(16, "Wait")
	}
	use(9, "Cut timber")
	use(9, "Build fence")
	if !c.Nursery || !c.Complete || c.Wood != 1 || !c.Fence[9] {
		t.Fatal(c)
	}
	use(16, "Wait")
}
func TestThreatsAndGate(t *testing.T) {
	c := New()
	c.Crab = 17
	c.Player = 16
	for c.Hearts > 0 {
		if !c.Apply(16, "Wait") {
			t.Fatal("wait")
		}
	}
	if c.Apply(16, "Wait") {
		t.Fatal("defeated camp advanced")
	}
	c = New()
	c.Crab = 17
	c.Player = 8
	c.crabTurn()
	if c.Learned != 1 || c.Crab != 17 {
		t.Fatal("first blocked approach")
	}
	c.Blocked = false
	c.SawGate = true
	c.crabTurn()
	if !c.Waited || c.Crab != 17 {
		t.Fatal("learned gate wait")
	}
	c.Open = true
	c.crabTurn()
	if c.Crab != Gate {
		t.Fatal("gate opening")
	}
	for c.Crab >= 0 {
		c.crabTurn()
	}
	if c.Escapes != 1 {
		t.Fatal("forest escape")
	}
	c = New()
	c.Ripe = 1
	c.Crab = 16
	c.Player = 9 + 1
	c.crabTurn()
	if c.Ripe != 0 {
		t.Fatal("crop raid")
	}
	c.Rat = 29
	c.Fruit = 2
	c.ratTurn()
	if c.Fruit != 1 || c.Rat != -1 {
		t.Fatal("store raid")
	}
	c.Rat = 36
	c.Box = 29
	c.Armed = true
	c.ratTurn()
	if c.Catch != 2 || c.Rat != -1 {
		t.Fatal("rat box")
	}
}

func TestFertilizerAndRecovery(t *testing.T) {
	c := New()
	c.Player = 16
	c.Seed = 2
	c.Compost = 1
	if !c.Apply(Bed, "Fertilize") || !c.Apply(Bed, "Sow fruit") {
		t.Fatal("planting")
	}
	for c.Ripe == 0 {
		c.Apply(16, "Wait")
	}
	if c.Ripe != 3 || c.Enriched {
		t.Fatal("one enriched harvest", c)
	}
	c.Apply(Bed, "Harvest")
	c.Apply(Bed, "Harvest")
	if c.Fruit != 3 || c.Ripe != 0 {
		t.Fatal("store")
	}
	c = New()
	c.Fruit = 2
	c.Apply(c.Player, "Eat fruit")
	if c.Hearts != 3 || c.Apply(c.Player, "Eat fruit") {
		t.Fatal("full-health guard")
	}
	c = New()
	if !c.Apply(Wreck, "Salvage") || c.Seed == 0 || c.Bait == 0 {
		t.Fatal("wreck supplies")
	}
	c.Nursery = true
	c.Fruit = 1
	c.Harvested = true
	if !c.Apply(16, "Plant tree") || c.TreeDue != c.Turn+8 {
		t.Fatal("repeat nursery planting")
	}
}

func TestCrabWitnessesGateAndRespectsIt(t *testing.T) {
	c := New()
	c.Player, c.Crab = Gate-1, Gate-Side
	c.Fence[c.Player] = false
	if !c.Apply(Gate, "Open gate") || !c.SawGate || c.Crab != Gate {
		t.Fatal("crab did not witness and use opening")
	}
	// A later crab waits next to the closed gate. Keeping it shut routes the crab around.
	c.Open = false
	c.Crab = Gate - Side
	c.Learned = 2
	c.Waited = false
	c.Blocked = false
	c.crabTurn()
	if !c.Waited || c.Crab != Gate-Side {
		t.Fatal("wait tactic")
	}
	c.crabTurn()
	if c.Crab == Gate || c.Crab == Gate-Side {
		t.Fatal("crab did not respect closed gate")
	}
	c = New()
	c.Player = Gate + Side
	c.Crab = Entry
	if !c.Apply(Gate, "Open gate") || c.SawGate {
		t.Fatal("distant crab learned an unseen opening")
	}
}

func TestNormalHarvestAfterEnrichment(t *testing.T) {
	c := New()
	c.Player = 16
	c.Seed = 2
	c.Compost = 1
	c.Turn = 4
	c.Apply(Bed, "Fertilize")
	for _, want := range []int{3, 2} {
		if !c.Apply(Bed, "Sow fruit") {
			t.Fatal("seed")
		}
		for c.CropDue > 0 {
			if !c.Apply(c.Player, "Wait") {
				t.Fatal("wait")
			}
		}
		if c.Ripe != want {
			t.Fatalf("crop gave %d want %d", c.Ripe, want)
		}
		for c.Ripe > 0 {
			c.Apply(Bed, "Harvest")
		}
	}
}
