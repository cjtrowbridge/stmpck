// Package robinson owns the turn-based shore camp.
package robinson

const (
	Width        = 8
	Height       = 12
	trialRows    = 16
	maxCells     = Width * trialRows
	Cells        = Width * Height
	Wreck        = Width + 1
	Bed          = 2*Width + 1
	Store        = 3*Width + 1
	Gate         = 3*Width + 3
	Entry        = 3
	waveInterval = 12
)

type Camp struct {
	LayoutVersion, WaveDue                              int
	RatBite                                             int // Last rat-damaged tile plus one. Zero means none.
	Player, Hearts, Turn                                int
	Crab, Rat, Track, Box, Pile, Tree                   int // -1 means absent
	Fence                                               [maxCells]bool
	Open, Armed, Harvested, Nursery, Complete, Enriched bool
	SawGate, Blocked, Waited                            bool
	Learned, Catch, Escapes                             int
	Seed, Bait, Fruit, Meals, Meat, Compost, Wood       int
	CropDue, BatchDue, TreeDue, Ripe                    int
	Last                                                string
}

func New() Camp {
	c := Camp{LayoutVersion: 3, WaveDue: 4, Player: Wreck + 1, Hearts: 2, Crab: -1, Rat: -1, Track: -1, Box: -1, Pile: -1, Tree: -1, Last: "Select the wreck to salvage supplies"}
	c.Fence[Gate-1], c.Fence[Gate+1] = true, true
	return c
}

// An extensively built 16-row trial camp can still resume intact.
func (c *Camp) Rows() int {
	if c.LayoutVersion == 2 {
		return trialRows
	}
	return Height
}
func (c *Camp) cellCount() int { return c.Rows() * Width }
func Near(a, b int) bool {
	if a < 0 || b < 0 || a >= maxCells || b >= maxCells {
		return false
	}
	return abs(a%Width-b%Width)+abs(a/Width-b/Width) == 1
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func (c *Camp) Neighbor(at, d int) int {
	n := at + [4]int{-1, -Width, 1, Width}[d]
	if n < c.cellCount() && Near(at, n) {
		return n
	}
	return at
}
func (c *Camp) wall(i int) bool { return c.Fence[i] || i == Gate && !c.Open }
func (c *Camp) Name(i int) string {
	switch i {
	case c.Crab:
		return "Robber crab"
	case c.Rat:
		return "Rat"
	case c.Player:
		return "Castaway"
	case Wreck:
		return "Wreck"
	case Bed:
		return "Fruit bed"
	case Store:
		return "Food store"
	case Gate:
		return "Gate"
	case c.Box:
		return "Bait box"
	case c.Tree:
		return "Timber tree"
	case c.Pile:
		return "Compost pile"
	}
	if c.Fence[i] {
		return "Fence"
	}
	if i < Width {
		return "Ocean"
	}
	if i >= c.cellCount()-Width {
		return "Forest"
	}
	return "Ground"
}

// Actions are both the UI choices and the legal moves used by Apply.
func (c *Camp) Actions(i int) []string {
	if c.Hearts == 0 || i < 0 || i >= c.cellCount() {
		return nil
	}
	if i == c.Player {
		a := []string{"Wait"}
		if c.Hearts < 3 && c.Fruit > 0 {
			a = append(a, "Eat fruit")
		}
		if c.Hearts < 3 && c.Meals > 0 {
			a = append(a, "Eat meal")
		}
		if c.Meat > 0 {
			a = append(a, "Cook crab")
		}
		return a
	}
	if !Near(c.Player, i) {
		return nil
	}
	switch i {
	case Wreck:
		return []string{"Salvage"}
	case Bed:
		var a []string
		if c.Ripe > 0 {
			a = append(a, "Harvest")
		}
		if c.CropDue == 0 && c.Ripe == 0 && c.Seed > 0 {
			a = append(a, "Sow fruit")
		}
		if !c.Enriched && c.Compost > 0 && c.Ripe == 0 {
			a = append(a, "Fertilize")
		}
		return a
	case Store:
		return nil
	case Gate:
		if c.Open {
			return []string{"Close gate", "Walk"}
		}
		return []string{"Open gate"}
	case c.Box:
		if c.Catch != 0 {
			return []string{"Collect"}
		}
		if !c.Armed && c.Bait > 0 {
			return []string{"Bait box", "Move box"}
		}
		return []string{"Move box"}
	case c.Tree:
		if c.TreeDue <= c.Turn {
			return []string{"Cut timber"}
		}
		return nil
	case c.Pile:
		if c.BatchDue <= c.Turn {
			return []string{"Take compost"}
		}
		return nil
	}
	if i < Width || i >= c.cellCount()-Width || c.Fence[i] || i == c.Crab || i == c.Rat {
		return nil
	}
	a := []string{"Walk"}
	if c.Box < 0 && c.Bait > 0 {
		a = append(a, "Set box")
	}
	if c.Meat > 0 && c.Pile < 0 {
		a = append(a, "Compost crab")
	}
	if c.Tree < 0 && c.Harvested && c.Fruit > 0 {
		if c.Nursery {
			a = append(a, "Plant tree")
		}
		if c.Compost > 0 {
			a = append(a, "Plant + feed")
		}
	}
	if c.Wood > 0 {
		a = append(a, "Build fence")
	}
	return a
}
func (c *Camp) Apply(i int, action string) bool {
	for _, a := range c.Actions(i) {
		if a == action {
			c.act(i, a)
			return true
		}
	}
	return false
}
func (c *Camp) act(i int, a string) {
	c.Turn++
	c.Last = a
	switch a {
	case "Walk":
		c.Player = i
	case "Salvage":
		c.Seed++
		c.Bait++
		c.Last = "Recovered seed and box supplies"
	case "Sow fruit":
		c.Seed--
		c.CropDue = c.Turn + 4
	case "Harvest":
		n := min(2, c.Ripe)
		c.Fruit += n
		c.Ripe -= n
		c.Harvested = true
	case "Eat fruit":
		c.Hearts++
		c.Fruit--
	case "Eat meal":
		c.Hearts = min(3, c.Hearts+2)
		c.Meals--
	case "Cook crab":
		c.Meat--
		c.Meals++
	case "Open gate", "Close gate":
		c.Open = !c.Open
		if c.Open && c.Crab >= 0 && abs(c.Crab%Width-Gate%Width)+abs(c.Crab/Width-Gate/Width) <= 2 {
			c.SawGate = true
		}
	case "Set box", "Bait box":
		c.Box = i
		c.Armed = true
		c.Bait--
	case "Move box":
		if c.Armed {
			c.Bait++
		}
		c.Box = -1
		c.Armed = false
	case "Collect":
		if c.Catch == 1 {
			c.Meat++
		}
		c.Catch = 0
	case "Compost crab":
		c.Meat--
		c.Pile = i
		c.BatchDue = c.Turn + 3
		if c.Rat < 0 {
			c.Rat = c.cellCount() - Width + 1
		}
	case "Take compost":
		c.Pile = -1
		c.BatchDue = 0
		c.Compost++
	case "Fertilize":
		c.Enriched = true
		c.Compost--
	case "Plant tree", "Plant + feed":
		c.Fruit--
		c.Tree = i
		c.TreeDue = c.Turn + 8
		if a == "Plant + feed" {
			c.Compost--
			c.Nursery = true
			c.TreeDue -= 2
		}
	case "Cut timber":
		c.Tree = -1
		c.TreeDue = 0
		c.Wood += 2
	case "Build fence":
		c.Wood--
		c.Fence[i] = true
		c.Complete = true
	}
	c.crabTurn()
	if c.Hearts == 0 {
		return
	}
	c.ratTurn()
	if c.CropDue != 0 && c.CropDue <= c.Turn {
		c.CropDue = 0
		c.Ripe = 2
		if c.Enriched {
			c.Ripe++
			c.Enriched = false
		}
	}
	if c.Crab < 0 && c.Turn >= c.WaveDue {
		c.WaveDue = c.Turn + waveInterval
		c.Crab = Entry
		c.Blocked = false
		c.Waited = false
		c.Track = -1
	}
}

func (c *Camp) capture(p, kind int) bool {
	if c.Box != p || !c.Armed {
		return false
	}
	c.Armed = false
	c.Catch = kind
	if kind == 1 {
		c.Last = "Crab caught"
	} else {
		c.Last = "Rat caught"
	}
	return true
}

// A small breadth-first search returns the first step, preferring south on ties.
func (c *Camp) step(start int, goal func(int) bool) int {
	type node struct{ at, first int }
	queue := [maxCells]node{{start, start}}
	end := 1
	var seen [maxCells]bool
	seen[start] = true
	for k := 0; k < end; k++ {
		n := queue[k]
		if goal(n.at) {
			return n.first
		}
		for _, d := range [...]int{3, 0, 2, 1} {
			v := c.Neighbor(n.at, d)
			if seen[v] || c.wall(v) || v == Wreck || v == Store || v == Bed || v < Width {
				continue
			}
			seen[v] = true
			first := n.first
			if k == 0 {
				first = v
			}
			queue[end] = node{v, first}
			end++
		}
	}
	return start
}
func (c *Camp) crabTurn() {
	p := c.Crab
	if p < 0 {
		return
	}
	if Near(p, c.Player) {
		c.Hearts--
		c.Last = "Crab strike"
		return
	}
	if c.feed(p) {
		return
	}
	next := p + Width
	if next >= c.cellCount() {
		c.Crab = -1
		c.Escapes++
		return
	}
	if c.wall(next) && !c.Blocked {
		c.Blocked = true
		c.Learned = min(3, c.Learned+1)
		if c.Learned == 1 {
			return
		}
	}
	if c.Learned >= 2 && c.SawGate && Near(p, Gate) && !c.Open && !c.Waited {
		c.Waited = true
		c.Last = "Crab waits at gate"
		return
	}
	next = c.step(p, func(v int) bool { return v >= c.cellCount()-Width })
	c.Track = p
	if next == p {
		c.Crab = -1
		c.Last = "Crab retreated"
		return
	}
	c.Crab = next
	if c.capture(next, 1) {
		c.Crab = -1
	} else if next >= c.cellCount()-Width {
		c.Crab = -1
		c.Escapes++
		c.Last = "Crab reached forest"
	}
}
func (c *Camp) feed(p int) bool {
	if Near(p, Bed) && c.Ripe > 0 {
		c.Ripe--
		c.Last = "Fruit bed raided"
		return true
	}
	if Near(p, Store) && c.Fruit > 0 {
		c.Fruit--
		c.Last = "Store raided"
		return true
	}
	return false
}
func (c *Camp) ratTurn() {
	if c.Rat < 0 {
		return
	}
	if c.feed(c.Rat) {
		if c.Last == "Fruit bed raided" {
			c.RatBite = Bed + 1
		} else {
			c.RatBite = Store + 1
		}
		c.Rat = -1
		return
	}
	if c.Ripe == 0 && c.Fruit == 0 {
		if c.Pile < 0 || c.Turn >= c.BatchDue {
			c.Rat = -1
		}
		return
	}
	next := c.step(c.Rat, func(p int) bool { return c.Ripe > 0 && Near(p, Bed) || c.Fruit > 0 && Near(p, Store) })
	if c.capture(next, 2) {
		c.Rat = -1
	} else {
		c.Rat = next
	}
}
func (c *Camp) Valid() bool {
	if (c.LayoutVersion != 3 && c.LayoutVersion != 2) || c.WaveDue < 1 || c.WaveDue > 1<<30+waveInterval {
		return false
	}
	if (c.RatBite != 0 && c.RatBite != Bed+1 && c.RatBite != Store+1) || c.Player < Width || c.Player >= c.cellCount()-Width || c.Hearts < 0 || c.Hearts > 3 || c.Catch < 0 || c.Catch > 2 || c.Learned < 0 || c.Learned > 3 {
		return false
	}
	for _, p := range []int{c.Crab, c.Rat, c.Track, c.Box, c.Pile, c.Tree} {
		if p < -1 || p >= c.cellCount() {
			return false
		}
	}
	for _, v := range []int{c.Turn, c.Seed, c.Bait, c.Fruit, c.Meals, c.Meat, c.Compost, c.Wood, c.CropDue, c.BatchDue, c.TreeDue, c.Ripe, c.Escapes} {
		if v < 0 || v > 1<<30 {
			return false
		}
	}
	return c.Ripe <= 3 && len(c.Last) <= 80 && !(c.Armed && c.Catch != 0) && (c.Box >= 0 || (!c.Armed && c.Catch == 0))
}

func (c *Camp) Demonstrate(turn int) {
	switch turn % 20 {
	case 1:
		*c = New()
		c.Apply(Wreck, "Salvage")
	case 2:
		c.Apply(Wreck+2, "Walk")
	case 3:
		c.Apply(Bed+2, "Set box")
	case 4:
		c.Apply(Wreck+1, "Walk")
	case 5:
		c.Apply(Bed+1, "Walk")
	case 6:
		c.Apply(Bed, "Sow fruit")
	case 9:
		c.Apply(Bed+2, "Collect")
	case 10:
		c.Apply(Wreck+1, "Compost crab")
	case 12:
		c.Apply(Bed, "Harvest")
	default:
		c.Apply(c.Player, "Wait")
	}
}

// UpgradeLayout preserves the original camp coordinates, anchoring forest tiles
// to the new southern edge. Only saves from the first draft lack a version.
func (c *Camp) UpgradeLayout() bool {
	if c.LayoutVersion == 2 {
		if !c.Valid() {
			return false
		}
		// Trim empty ground only. Forest foragers move with the forest.
		positions := []*int{&c.Player, &c.Crab, &c.Rat, &c.Track, &c.Box, &c.Pile, &c.Tree}
		for _, at := range positions {
			if *at >= Cells-Width && *at < maxCells-Width {
				return true
			}
		}
		for _, built := range c.Fence[Cells-Width:] {
			if built {
				return true
			}
		}
		for _, at := range positions {
			if *at >= maxCells-Width {
				*at -= maxCells - Cells
			}
		}
		c.LayoutVersion = 3
		return true
	}
	if c.LayoutVersion != 0 {
		return c.LayoutVersion == 3
	}
	project := func(i int) int {
		row := i / 7
		if row == 6 {
			row = Height - 1
		}
		return row*Width + i%7
	}
	if c.Player < 7 || c.Player >= 42 || c.Turn < 0 || c.Turn > 1<<30 {
		return false
	}
	for _, at := range []*int{&c.Player, &c.Crab, &c.Rat, &c.Track, &c.Box, &c.Pile, &c.Tree} {
		if *at < -1 || *at >= 49 {
			return false
		}
		if *at >= 0 {
			*at = project(*at)
		}
	}
	if c.RatBite != 0 {
		if c.RatBite != 16 && c.RatBite != 23 {
			return false
		}
		c.RatBite = project(c.RatBite-1) + 1
	}
	old := c.Fence
	c.Fence = [maxCells]bool{}
	for i, v := range old {
		if v {
			if i >= 49 {
				return false
			}
			c.Fence[project(i)] = true
		}
	}
	c.LayoutVersion = 3
	c.WaveDue = c.Turn + 1 + (3-c.Turn%waveInterval+waveInterval)%waveInterval
	return true
}
