package robinson

// Beside is the working area around the player. Movement and enemy contact use Near.
func (c *Camp) Beside(i int) bool {
	return i >= 0 && i < c.cellCount() && i != c.Player && abs(i%c.Cols()-c.Player%c.Cols()) <= 1 && abs(i/c.Cols()-c.Player/c.Cols()) <= 1
}

type Blueprint struct {
	Action, Name, Art, Section, Cost string
	Tab                              int
}

var Blueprints = []Blueprint{
	{"Build fence", "Fence", "fence", "Barriers", "1 timber", 0},
	{"Build gate", "Gate", "gate", "Barriers", "1 timber", 0},
	{"Set box", "Bait box", "box", "Traps & snares", "1 bait", 0},
	{"Build store", "Food store", "store", "Storage & processing", "1 timber", 1},
	{"Compost crab", "Compost pile", "pile", "Storage & processing", "1 meat", 1},
	{"Sow fruit", "Fruit bed", "crop", "Planting", "1 seed", 1},
	{"Plant + feed", "Fed sapling", "sprout", "Planting", "Fruit + compost", 1},
	{"Plant tree", "Timber tree", "tree", "Planting", "1 fruit", 1},
}

func (c *Camp) FreeBuildingSite(i int) bool {
	if !c.Beside(i) || c.driftwoodAt(i) >= 0 || i == c.Crab || i == c.Rat {
		return false
	}
	terrain := c.Terrain(i)
	return terrain == "" || terrain == "trail"
}
func (c *Camp) CanBuild(i int, b Blueprint) bool {
	if !c.FreeBuildingSite(i) {
		return false
	}
	for _, a := range c.Actions(i) {
		if a == b.Action {
			return true
		}
	}
	return false
}
func (c *Camp) Collect(i int) bool {
	if !c.Beside(i) || c.Hearts == 0 {
		return false
	}
	if k := c.ContainerAt(i); k != NoContainer {
		n := c.TakeAll(k)
		if n > 0 {
			c.Last = "Collected supplies"
		}
		return n > 0
	}
	for _, a := range c.Actions(i) {
		switch a {
		case "Gather driftwood", "Harvest", "Collect", "Cut timber", "Take compost":
			return c.Apply(i, a)
		}
	}
	return false
}
