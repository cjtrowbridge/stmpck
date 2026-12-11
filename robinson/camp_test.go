package robinson

import (
	"encoding/json"
	"reflect"
	"testing"
)

// A complete camp from a fresh start, using only actions offered by the UI.
func TestShoreCamp(t *testing.T) {
	c := legacyCamp()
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
	use(Wreck+2, "Walk")
	use(Bed+2, "Set snare")
	use(Wreck+1, "Walk")
	use(Wreck, "Salvage")
	use(Bed+1, "Walk")
	use(Bed, "Sow seeds")
	for c.Catch == 0 && c.Turn < 16 {
		use(Bed+1, "Wait")
	}
	use(Bed+2, "Collect")
	if c.Meat != 1 {
		t.Fatal("missing catch")
	}
	cooking := c
	if !cooking.Apply(Bed+1, "Eat crab") || cooking.Hearts != 3 || cooking.Meat != 0 || cooking.Apply(Bed+1, "Eat crab") {
		t.Fatal("meal branch")
	}
	use(Bed+1, "Wait")
	use(Wreck+1, "Compost crab")
	for c.Turn < c.BatchDue {
		use(Bed+1, "Wait")
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var resumed Camp
	if err := json.Unmarshal(data, &resumed); err != nil || !reflect.DeepEqual(resumed, c) {
		t.Fatal("resume", err)
	}
	use(Wreck+1, "Take compost")
	use(Bed, "Harvest")
	use(Wreck+1, "Plant + feed")
	for c.Turn < c.TreeDue {
		use(Bed+1, "Wait")
	}
	use(Wreck+1, "Cut timber")
	use(Wreck+1, "Build fence")
	if !c.Nursery || !c.Complete || c.Wood != 2 || !c.Fence[Wreck+1] {
		t.Fatal(c)
	}
	use(Bed+1, "Wait")
}
func TestThreatsAndGate(t *testing.T) {
	c := legacyCamp()
	c.Crab = Bed + 2
	c.Player = Bed + 1
	for c.Hearts > 0 {
		if !c.Apply(Bed+1, "Wait") {
			t.Fatal("wait")
		}
	}
	if c.Apply(Bed+1, "Wait") {
		t.Fatal("defeated camp advanced")
	}
	c = legacyCamp()
	c.Crab = Bed + 2
	c.Player = Wreck
	c.crabTurn()
	if c.Learned != 1 || c.Crab != Bed+2 {
		t.Fatal("first blocked approach")
	}
	c.Blocked = false
	c.SawGate = true
	c.crabTurn()
	if !c.Waited || c.Crab != Bed+2 {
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
	c = legacyCamp()
	c.Ripe = 1
	c.Crab = Bed + 1
	c.Player = Wreck + 2
	c.crabTurn()
	if c.Ripe != 0 {
		t.Fatal("crop raid")
	}
	c.Rat = Store + Width
	c.Fruit = 2
	c.ratTurn()
	if c.Fruit != 1 || c.Rat != -1 {
		t.Fatal("store raid")
	}
	c.Rat = Store + 2*Width
	c.Box = Store + Width

	c.ratTurn()
	if c.Catch != 0 || c.Rat == -1 {
		t.Fatal("rat box")
	}
}

func TestFertilizerAndRecovery(t *testing.T) {
	c := legacyCamp()
	c.Player = Bed + 1
	c.Seed = 2
	c.Compost = 1
	if !c.Apply(Bed, "Fertilize") || !c.Apply(Bed, "Sow seeds") {
		t.Fatal("planting")
	}
	for c.Ripe == 0 {
		c.Apply(Bed+1, "Wait")
	}
	if c.Ripe != 3 || c.Enriched {
		t.Fatal("one enriched harvest", c)
	}
	c.Apply(Bed, "Harvest")
	c.Apply(Bed, "Harvest")
	if c.Fruit != 3 || c.Ripe != 0 {
		t.Fatal("store")
	}
	c = legacyCamp()
	c.Fruit = 2
	c.Apply(c.Player, "Eat fruit")
	if c.Hearts != 3 || c.Apply(c.Player, "Eat fruit") {
		t.Fatal("full-health guard")
	}
	c = legacyCamp()
	if !c.Apply(Wreck, "Salvage") || c.Seed == 0 || c.Wood == 0 {
		t.Fatal("wreck supplies")
	}
	c.Nursery = true
	c.Fruit = 1
	c.Harvested = true
	if !c.Apply(Bed+1, "Plant tree") || c.TreeDue != c.Turn+8 {
		t.Fatal("repeat nursery planting")
	}
}

func TestCrabWitnessesGateAndRespectsIt(t *testing.T) {
	c := legacyCamp()
	c.Player, c.Crab = Gate-1, Gate-Width
	c.Fence[c.Player] = false
	if !c.Apply(Gate, "Open gate") || !c.SawGate || c.Crab != Gate {
		t.Fatal("crab did not witness and use opening")
	}
	// A later crab waits next to the closed gate. Keeping it shut routes the crab around.
	c.Open = false
	c.Crab = Gate - Width
	c.Learned = 2
	c.Waited = false
	c.Blocked = false
	c.crabTurn()
	if !c.Waited || c.Crab != Gate-Width {
		t.Fatal("wait tactic")
	}
	c.crabTurn()
	if c.Crab == Gate || c.Crab == Gate-Width {
		t.Fatal("crab did not respect closed gate")
	}
	c = legacyCamp()
	c.Player = Gate + Width
	c.Crab = Entry
	if !c.Apply(Gate, "Open gate") || c.SawGate {
		t.Fatal("distant crab learned an unseen opening")
	}
}

func TestNormalHarvestAfterEnrichment(t *testing.T) {
	c := legacyCamp()
	c.Player = Bed + 1
	c.Seed = 2
	c.Compost = 1
	c.Turn = 4
	c.WaveDue = 16
	c.Apply(Bed, "Fertilize")
	for _, want := range []int{3, 2} {
		if !c.Apply(Bed, "Sow seeds") {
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

func TestWaveCountdownAndBoardEdges(t *testing.T) {
	c := legacyCamp()
	for remaining := 4; remaining > 0; remaining-- {
		if c.WaveDue-c.Turn != remaining || c.Crab >= 0 {
			t.Fatal("early wave")
		}
		if c.Apply(-1, "Walk") {
			t.Fatal("invalid move advanced clock")
		}
		c.Apply(c.Player, "Wait")
	}
	if c.Crab != Entry || c.WaveDue != 16 {
		t.Fatal("arrival and countdown reset")
	}
	if c.Near(8, 9) || c.Neighbor(107, 3) != 107 || !c.Near(98, 107) {
		t.Fatal("board edges")
	}
	c.Crab = Cells - Width - 1
	c.Turn = 15
	c.Apply(c.Player, "Wait")
	if c.Crab != Entry || c.Escapes != 1 || c.WaveDue != 28 {
		t.Fatal("forest exit and next wave")
	}
}

func TestTrialResize(t *testing.T) {
	c := legacyCamp()
	c.LayoutVersion = 2
	c.Rat = 125
	if !c.UpgradeLayout() || c.Rows() != 12 || c.Rat != 104 || c.WaveDue != 4 {
		t.Fatal("trial migration", c)
	}
	c = legacyCamp()
	c.LayoutVersion = 2
	c.Fence[100] = true
	if !c.UpgradeLayout() || c.Rows() != 16 || !c.Fence[112] {
		t.Fatal("lost trial construction")
	}
}

func legacyCamp() Camp {
	c := Camp{LayoutVersion: 4, WaveDue: 4, Player: Wreck + 1, Hearts: 2, Crab: -1, Rat: -1, Track: -1, Box: -1, Pile: -1, Tree: -1, Last: "Tap the supply crate beside you"}
	c.Fence[Gate-1], c.Fence[Gate+1] = true, true
	return c
}

func TestBeachClockAndOrders(t *testing.T) {
	c := New()
	for i := 0; i < c.cellCount(); i++ {
		switch c.Terrain(i) {
		case "", "surf", "wreck", "forest", "boulder":
		default:
			t.Fatalf("built tile %d", i)
		}
	}
	c.Compost = 1
	if !c.Apply(c.WreckTile(), "Salvage") || !c.Apply(c.Player+1, "Apply compost") || !c.Apply(c.Player+1, "Sow seeds") || c.Turn != 0 {
		t.Fatal("starting actions")
	}
	dest := c.Player + 3
	if !c.Order(dest) {
		t.Fatal("movement order")
	}
	for range 4 * 60 {
		c.Tick()
	}
	if c.Player != dest || c.Ripe != 10 || c.Turn != 4 {
		t.Fatal("real-time movement and growth", c)
	}
	for range 41 * 60 {
		c.Tick()
	}
	if c.Wave.Count() == 0 {
		t.Fatal("expected a wave across the coast")
	}
	data, _ := json.Marshal(c)
	var restored Camp
	if json.Unmarshal(data, &restored) != nil || !restored.UpgradeLayout() || !reflect.DeepEqual(restored, c) {
		t.Fatal("resume")
	}
	old := legacyCamp()
	before := old
	for range 120 {
		old.Tick()
	}
	if !reflect.DeepEqual(before, old) {
		t.Fatal("legacy camp clock")
	}
}

func TestBuildFromBareBeach(t *testing.T) {
	c := New()
	use := func(i int, a string) {
		t.Helper()
		for _, b := range Blueprints {
			if a == b.Action && b.Ingredient != ItemCount && !c.Craft(b.Product) {
				t.Fatalf("craft %s", b.Name)
			}
		}
		if !c.Apply(i, a) {
			t.Fatalf("%s at %d: %v", a, i, c.Actions(i))
		}
	}
	travel := func(i int) {
		t.Helper()
		if !c.Order(i) {
			t.Fatal("order", i)
		}
		for n := 0; c.Destination != 0 && n < 600; n++ {
			c.Tick()
		}
		if c.Player != i {
			t.Fatal("could not arrive", i, c.Player)
		}
	}
	seconds := func(n int) {
		for range n * 60 {
			c.Tick()
		}
	}
	home := c.Player
	use(c.WreckTile(), "Salvage")
	bin := home + 1
	use(bin, "Build compost bin")
	use(c.WreckTile(), "Salvage")
	use(bin, "Compost wood")
	seconds(3)
	use(bin, "Take compost")
	use(home-1, "Apply compost")
	use(home-1, "Sow seeds")
	use(c.WreckTile(), "Salvage")
	travel(home + 3)
	use(c.Player+1, "Set snare")
	travel(home)
	seconds(5)
	if c.Ripe == 0 {
		use(home-1, "Collect seeds")
		use(home-1, "Sow seeds")
		seconds(4)
	}
	use(home-1, "Harvest")
	seconds(45)
	travel(home + 3)
	use(c.Player+1, "Collect")
	for c.looseWood(c.Player + c.Cols()) {
		use(c.Player+c.Cols(), "Gather driftwood")
	}
	travel(home)
	use(bin, "Compost wood")
	seconds(4)
	use(bin, "Take compost")
	travel(home + 3)
	use(c.Player+c.Cols(), "Plant + feed")
	seconds(7)
	use(c.Player+c.Cols(), "Cut timber")
	use(c.Player+c.Cols(), "Build gate")
	use(c.Player-1, "Build fence")
	if !c.Complete || c.Terrain(c.Player+c.Cols()) != "gate" || !c.Valid() {
		t.Fatal("construction failed")
	}
}

func TestOrderReturnsToWreck(t *testing.T) {
	c := New()
	if !c.Order(c.Player + 8) {
		t.Fatal("start walking")
	}
	for range 36 {
		c.Tick()
	}
	if !c.Order(BeachWreck + 1) {
		t.Fatal("replacement salvage order")
	}
	for range 120 {
		c.Tick()
	}
	if c.Seed != 0 || c.Wood != 0 || c.Destination != 0 || !c.besideHull() {
		t.Fatal("salvage did not finish once")
	}
	c.Wood = 1
	i := c.Player + c.Cols()
	if !c.Craft(FoodStoreItem) || !c.Apply(i, "Build store") || c.Terrain(i) != "store" || c.Wood != 0 {
		t.Fatal("build store")
	}
}
