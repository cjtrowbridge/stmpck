package robinson

import (
	"encoding/json"
	"math"
	"testing"
)

func TestFreeWalkAndRecovery(t *testing.T) {
	c := New()
	c.Player = BeachWidth*10 + 10
	start := c.Player
	x, y := c.Position()
	c.Walk(1, 1)
	nx, ny := c.Position()
	if c.Player != start || math.Abs(math.Hypot(nx-x, ny-y)-1./12) > 1e-9 {
		t.Fatal("diagonal step", nx, ny)
	}
	c.Wood = 3
	c.Craft(FenceItem)
	c.Apply(start+1, "Build fence")
	for range 30 {
		c.Walk(1, 0)
	}
	if c.Player != start {
		t.Fatal("passed fence")
	}
	c.Hearts = 0
	c.Tick()
	if c.RespawnFrames != 599 || c.Wood != 0 || c.Graves[start].Wood != 2 {
		t.Fatal("death")
	}
	for range 200 {
		c.Tick()
	}
	data, _ := json.Marshal(c)
	var resumed Camp
	if json.Unmarshal(data, &resumed) != nil || !resumed.UpgradeLayout() {
		t.Fatal("reload")
	}
	for range 398 {
		resumed.Tick()
	}
	if resumed.Hearts != 0 {
		t.Fatal("early respawn")
	}
	resumed.Tick()
	if resumed.Player != BeachWreck+BeachWidth || resumed.Hearts != 5 || resumed.OffsetX != 0 || resumed.RecoverPack(start) {
		t.Fatal("respawn or reach")
	}
	resumed.Player = start
	resumed.Wood = 6399
	if !resumed.RecoverPack(start) || resumed.Graves[start].Wood != 1 || resumed.Wood != 6400 {
		t.Fatal("partial pickup")
	}
	resumed.Hearts = 0
	resumed.Tick()
	if resumed.Graves[start].Wood != 6401 {
		t.Fatal("repeat death")
	}
	resumed.Hearts = 2
	resumed.RespawnFrames = 0
	resumed.RecoverPack(start)
	resumed.Wood = 0
	if !resumed.RecoverPack(start) || len(resumed.Graves) != 0 || resumed.Wood != 1 {
		t.Fatal("final recovery")
	}
}
func TestWreckChests(t *testing.T) {
	c := New()
	c.Stock(Ship).Wood = 9000
	c.Turn = 150
	c.changeTide()
	k := c.ContainerAt(BeachWreck)
	if k != WreckChest || c.ContainerSlots(k) != 64 || c.Stock(k).Used() > 64 {
		t.Fatal("wreck storage")
	}
	n := 0
	var other int
	for i, s := range c.Sites {
		if s.Kind == "chest" {
			n += s.Stock.Wood
			other = i
		}
	}
	if c.Stock(k).Wood+n != 9000 || n == 0 || !c.Valid() {
		t.Fatal("cargo lost")
	}
	c.Cargo = Inventory{}
	if c.Gather(BeachWreck, "") != "Lift chest" || c.Chests != 1 || c.ContainerAt(BeachWreck) != NoContainer {
		t.Fatal("wreck pickup")
	}
	tile := c.Player + BeachWidth
	if !c.Apply(tile, "Place chest") || c.Chests != 0 || c.ContainerSlots(c.ContainerAt(tile)) != 64 {
		t.Fatal("placement")
	}
	c.Wood = 19
	c.MoveAll(c.ContainerAt(tile), false)
	if c.Stock(c.ContainerAt(other)).Wood != n || c.Stock(c.ContainerAt(tile)).Wood != 19 {
		t.Fatal("isolated storage")
	}
	c.Wood = 1
	if !c.Craft(WoodenChest) || !c.Apply(c.Player+1, "Place chest") || c.Wood != 0 {
		t.Fatal("craft chest")
	}
}

func TestWildlifeBetweenWaypoints(t *testing.T) {
	c := New()
	a := 10*BeachWidth + 14
	z := a + BeachWidth
	c.RatFrom = a + 1
	c.Rat = z
	c.Wave.Tiles[3] = uint16(z + 1)
	c.Wave.Action[3] = Scuttling
	for _, position := range []func() (float64, float64){c.RatPosition, func() (float64, float64) { return c.WavePosition(3) }} {
		c.Frame = 0
		x, y := position()
		c.Frame = 30
		mx, my := position()
		if int(y) != a/BeachWidth || my <= y || my >= y+1 || x == float64(a%BeachWidth)+.5 && mx == x {
			t.Fatal("animal snapped to centers", x, y, mx, my)
		}
	}
}
