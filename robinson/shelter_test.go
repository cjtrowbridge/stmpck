package robinson

import (
	"encoding/json"
	"testing"
)

func TestShoreContact(t *testing.T) {
	c := New()
	at := c.Player
	c.Wave.Tiles[0] = uint16(at + 1)
	if !c.waveContacts() || c.HealthUnits() != 9 || c.waveContacts() {
		t.Fatal("half heart on contact entry")
	}
	data, _ := json.Marshal(c)
	var saved Camp
	if json.Unmarshal(data, &saved) != nil || !saved.UpgradeLayout() || saved.HealthUnits() != 9 || saved.waveContacts() {
		t.Fatal("saved half heart and contact")
	}
	c.Wave.Tiles[1] = uint16(at + 1)
	if !c.waveContacts() || c.HealthUnits() != 8 {
		t.Fatal("independent contact")
	}
	c.Player += 3
	c.waveContacts()
	c.Player = at
	c.waveContacts()
	if c.HealthUnits() != 6 {
		t.Fatal("new contacts after separation")
	}
	c.hit()
	c.Fruit = 1
	if !c.Apply(at, "Eat fruit") || c.HealthUnits() != 7 {
		t.Fatal("heal two half hearts")
	}
	c.Meat = 1
	if !c.Apply(at, "Eat crab") || c.HealthUnits() != 10 {
		t.Fatal("clamp healing")
	}
}
func TestShoreRefuges(t *testing.T) {
	for seed := 1; seed <= 12; seed++ {
		c := New()
		c.InitTide(uint64(seed))
		path := c.waveDistances(false)
		for i := 0; i < BeachWidth*3; i++ {
			if path[i] == 0 {
				t.Fatal("blocked wave lane", seed, i)
			}
		}
		// The sheltered cell behind the first outcrop has an inland exit.
		h := shoreHash(c.Wrack.Seed + 7117)
		cap := (7+int((h>>8)%3))*BeachWidth + 2 + int(h%4)
		pocket := cap + BeachWidth
		c.Player = pocket
		if !c.Rock(cap) || c.Rock(pocket) || c.Rock(pocket+BeachWidth) || c.FreeBuildingSite(cap) || c.Order(cap) || c.Apply(cap, "Walk") {
			t.Fatal("invalid shelter", seed)
		}
		for range 30 {
			c.Walk(0, -1)
		}
		if c.Player != pocket {
			t.Fatal("walk through rock")
		}
		for start := 0; start < BeachWidth; start++ {
			at := start
			for at/BeachWidth < BeachRows-1 {
				next := c.waveStep(at, &path)
				if next == at || c.Rock(next) || next == pocket {
					t.Fatal("unsafe pocket or blocked exit", seed, next)
				}
				at = next
			}
		}
		c.Rocks = nil
		c.Player = cap
		c.putSite(cap-1, Structure{Kind: "chest", Stock: &Inventory{}})
		if !c.UpgradeLayout() || c.Rock(cap) || c.Rock(cap-1) {
			t.Fatal("migration buried resident or structure")
		}
	}
}
func TestShoreWarningFollowsRoute(t *testing.T) {
	c := New()
	c.Player = 6*BeachWidth + 10
	c.Wave.Opening = Established
	at := c.Player - BeachWidth
	c.Wave.Tiles[0] = uint16(at + 1)
	if !c.InEnemyPath() {
		t.Fatal("incoming crab")
	}
	c.Player++
	if c.InEnemyPath() {
		t.Fatal("passing alongside")
	}
	c.OffsetX = -.49
	if !c.InEnemyPath() {
		t.Fatal("exposed at inner edge of adjacent lane")
	}
	c.OffsetX = 0
	c.Player = at - BeachWidth
	if c.InEnemyPath() {
		t.Fatal("receding crab")
	}
	c.Player = at + 3*BeachWidth
	if c.InEnemyPath() {
		t.Fatal("out of range")
	}
}

func TestGatherStoneOre(t *testing.T) {
	c := New()
	at := 0
	for !c.Rock(at) {
		at++
	}
	// Approach an exposed stone from beside the formation.
	c.Player = at - BeachWidth
	before := c
	c.Wood = 6400
	if c.Gather(at, "") != "" || !c.Rock(at) {
		t.Fatal("full pack removed shelter")
	}
	c.Wood = 6300
	c.Stone = 99
	original := c.depositAt(at)
	if c.Gather(at, "Gather driftwood") != "" || c.Gather(at+3*BeachWidth, "Mine boulder") != "" {
		t.Fatal("wrong type or range")
	}
	if c.Gather(at, "") != "Mine boulder" || !c.Rock(at) || c.Stone != 100 || c.Collect(at) {
		t.Fatal("partial stack capacity")
	}
	b, _ := json.Marshal(c)
	var restored Camp
	if json.Unmarshal(b, &restored) != nil || !restored.UpgradeLayout() || restored.depositAt(at) != c.depositAt(at) {
		t.Fatal("partial save")
	}
	restored.Wood = 0
	if !restored.Collect(at) || restored.Rock(at) || !restored.openSand(at) || !restored.FreeBuildingSite(at) || !before.Rock(at) || restored.Collect(at) {
		t.Fatal("depletion")
	}
	for i, n := range original {
		item := StoneOre + Item(i)
		want := int(n)
		if item == StoneOre {
			want += 99
		}
		if restored.Quantity(item) != want || restored.Move(Ship, false, item, want) != want || restored.Cargo.Quantity(item) != want {
			t.Fatal("lost mineral", item, want)
		}
	}
	if len(restored.OreLeft) != 0 || !restored.Valid() {
		t.Fatal("invalid depleted save")
	}
}
func TestBeachOreDistribution(t *testing.T) {
	var counts [Coal + 1 - StoneOre]int
	var sizes [11]bool
	c := New()
	units := 0
	for seed := 1; seed <= 20; seed++ {
		c.Wrack.Seed = uint32(seed)
		for tile := 0; tile < 250; tile++ {
			deposit := c.depositAt(tile)
			total := 0
			for i, n := range deposit {
				counts[i] += int(n)
				total += int(n)
			}
			if total < 40 || total > 50 || deposit != c.depositAt(tile) {
				t.Fatal("unstable or invalid deposit", seed, tile, total)
			}
			sizes[total-40] = true
			units += total
		}
	}
	for _, seen := range sizes {
		if !seen {
			t.Fatal("missing deposit size")
		}
	}
	for i, n := range counts {
		expected := float64(units) / 60
		if i == 0 {
			expected *= 54
		}
		if float64(n) < expected*.92 || float64(n) > expected*1.08 {
			t.Fatalf("unexpected distribution %v", counts)
		}
	}
	t.Logf("5,000 deposits: %d units, counts %v", units, counts)
}

func TestMineRareOreIntoLastPartialStack(t *testing.T) {
	c := New()
	tile := 0
	for !c.Rock(tile) {
		tile++
	}
	c.Player = tile - BeachWidth
	c.Wood = 6300
	*c.count(IronOre) = 98
	c.OreLeft = map[int]oreDeposit{tile: {5, 3, 0, 0, 0, 0, 0}}
	if !c.Collect(tile) || c.Quantity(IronOre) != 100 || c.Stone != 0 || c.OreLeft[tile] != (oreDeposit{5, 1}) || c.Collect(tile) {
		t.Fatal("partial iron stack")
	}
	if c.Move(Ship, false, IronOre, 100) != 100 || !c.Collect(tile) || c.Stone != 5 || c.OreLeft[tile] != (oreDeposit{0, 1}) {
		t.Fatal("partially emptied deposit")
	}
	c.Wood = 0
	if !c.Collect(tile) || c.OreLeft != nil || c.Rock(tile) || c.Quantity(IronOre) != 1 {
		t.Fatal("final ore")
	}
}
