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
	c.Meals = 1
	if !c.Apply(at, "Eat meal") || c.HealthUnits() != 10 {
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
