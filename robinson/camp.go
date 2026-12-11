// Package robinson owns the shore settlement and its saved camps.
package robinson

const (
	Width        = 9
	Height       = 12
	trialRows    = 16
	maxCells     = Width * trialRows
	Cells        = Width * Height
	Wreck        = 5*Width + 3
	Bed          = Wreck + Width
	Store        = Bed + Width
	Gate         = Store + 2
	Entry        = 5
	waveInterval = 12
)

const BeachWidth, BeachRows = 45, 28
const BeachWreck = 3*BeachWidth + BeachWidth/2

type Camp struct {
	Wave                   CrabWave
	Wrack                  Wrack
	CastawayPose, CrabPose ActorPose

	Plot, Depot, Door, Destination, Frame               int // Plot and movement target store tile index plus one.
	BeachFence                                          [(BeachWidth*BeachRows + 63) / 64]uint64
	LayoutVersion, WaveDue                              int
	Coastal, Tall                                       bool
	RatBite                                             int // Last rat-damaged tile plus one. Zero means none.
	Player, Hearts, Turn                                int
	Crab, Rat, Track, Box, Pile, Tree                   int // -1 means absent
	Fence                                               [maxCells]bool
	Open, Armed, Harvested, Nursery, Complete, Enriched bool
	SawGate, Blocked, Waited                            bool
	Learned, Catch, Escapes                             int
	Inventory
	Cargo, Stored                    Inventory
	LootOnArrival                    bool
	ShipOpened, GrewTimber           bool
	CropDue, BatchDue, TreeDue, Ripe int
	Last                             string
}

func New() Camp {
	c := Camp{LayoutVersion: 5, WaveDue: 45, Player: BeachWreck + BeachWidth, Hearts: 2, Crab: -1, Rat: -1, Track: -1, Box: -1, Pile: -1, Tree: -1, Wave: CrabWave{Opening: AwaitPlant}, Last: "Plant fruit seeds for food"}
	c.InitTide(1)
	return c
}

func (c *Camp) Beach() bool { return c.LayoutVersion == 5 }
func (c *Camp) Cols() int {
	if c.Beach() {
		return BeachWidth
	}
	return Width
}
func (c *Camp) WreckTile() int { return c.site(Wreck) }
func (c *Camp) hull(i int) bool {
	return c.Beach() && c.Wrack.BrokeAt == 0 && i >= BeachWreck-1 && i <= BeachWreck+1
}
func (c *Camp) firstSand() int {
	if c.Beach() {
		return 3 * c.Cols()
	}
	return c.Cols()
}
func (c *Camp) besideHull() bool {
	for i := BeachWreck - 1; i <= BeachWreck+1; i++ {
		if c.Beside(i) {
			return true
		}
	}
	return false
}
func (c *Camp) fenced(i int) bool {
	if c.Beach() {
		return c.BeachFence[i/64]&(1<<uint(i%64)) != 0
	}
	return c.Fence[i]
}

// An extensively built 16-row trial camp can still resume intact.
func (c *Camp) Rows() int {
	if c.Beach() {
		return BeachRows
	}
	if c.Tall {
		return trialRows
	}
	return Height
}
func (c *Camp) cellCount() int { return c.Rows() * c.Cols() }
func (c *Camp) Near(a, b int) bool {
	width := c.Cols()
	if a < 0 || b < 0 || a >= c.cellCount() || b >= c.cellCount() {
		return false
	}
	return abs(a%width-b%width)+abs(a/width-b/width) == 1
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func (c *Camp) Neighbor(at, d int) int {
	n := at + [4]int{-1, -c.Cols(), 1, c.Cols()}[d]
	if n < c.cellCount() && c.Near(at, n) {
		return n
	}
	return at
}
func (c *Camp) site(i int) int {
	if c.Beach() {
		switch i {
		case Wreck:
			return BeachWreck
		case Bed:
			return c.Plot - 1
		case Store:
			return c.Depot - 1
		case Gate:
			return c.Door - 1
		}
		return -2
	}
	if c.Coastal {
		return i - (4*Width + 2)
	}
	return i
}
func (c *Camp) wall(i int) bool { return c.fenced(i) || i == c.site(Gate) && !c.Open }
func (c *Camp) Name(i int) string {
	if c.hull(i) || !c.Beach() && !c.Coastal && i == Width+1 {
		return "Wreck"
	}
	switch i {
	case c.Crab:
		return "Robber crab"
	case c.Rat:
		return "Rat"
	case c.Player:
		return "Castaway"
	case c.site(Wreck):
		if c.Coastal {
			return "Wreck"
		}
		return "Supply crate"
	case c.site(Bed):
		return "Fruit bed"
	case c.site(Store):
		return "Food store"
	case c.site(Gate):
		return "Gate"
	case c.Box:
		return "Bait box"
	case c.Tree:
		return "Timber tree"
	case c.Pile:
		return "Compost pile"
	}
	if c.Wave.At(i) {
		return "Robber crab"
	}
	if c.looseWood(i) {
		return "Driftwood"
	}
	if c.fenced(i) {
		return "Fence"
	}
	if i < c.firstSand() {
		return "Ocean"
	}
	if i >= c.cellCount()-c.Cols() {
		return "Forest"
	}
	return "Ground"
}

// Actions are both the UI choices and the legal moves used by Apply.
func (c *Camp) Actions(i int) []string {
	a := c.actions(i)
	if c.Hearts > 0 && c.Beside(i) && c.room(Timber, PackSlots) > 0 && c.looseWood(i) {
		a = append(a, "Gather driftwood")
	}
	return a
}
func (c *Camp) actions(i int) []string {
	if c.Hearts == 0 || i < 0 || i >= c.cellCount() {
		return nil
	}
	if i == c.Player {
		var a []string
		if !c.Beach() {
			a = []string{"Wait"}
		}
		if c.Hearts < 3 && c.Fruit > 0 {
			a = append(a, "Eat fruit")
		}
		if c.Hearts < 3 && c.Meals > 0 {
			a = append(a, "Eat meal")
		}
		after := c.Inventory
		after.Meat--
		if c.Meat > 0 && after.room(Meals, PackSlots) > 0 {
			a = append(a, "Cook crab")
		}
		return a
	}
	if c.hull(i) && c.besideHull() {
		return []string{"Salvage"}
	}
	if !c.Beside(i) {
		return nil
	}
	if c.hull(i) || !c.Beach() && !c.Coastal && i == Width+1 {
		return []string{"Salvage"}
	}
	switch i {
	case c.site(Wreck):
		return []string{"Salvage"}
	case c.site(Bed):
		var a []string
		if c.Wave.SeedDrop > 0 && c.room(Seeds, PackSlots) > 0 {
			a = append(a, "Collect seeds")
		}
		if c.Ripe > 0 && c.room(Fruit, PackSlots) > 0 {
			a = append(a, "Harvest")
		}
		if c.CropDue == 0 && c.Ripe == 0 && c.Seed > 0 {
			a = append(a, "Sow fruit")
		}
		if !c.Enriched && c.Compost > 0 && c.Ripe == 0 {
			a = append(a, "Fertilize")
		}
		return a
	case c.site(Store):
		return nil
	case c.site(Gate):
		if c.Open {
			if c.Near(c.Player, i) {
				return []string{"Close gate", "Walk"}
			}
			return []string{"Close gate"}
		}
		return []string{"Open gate"}
	case c.Box:
		if c.Catch != 0 {
			if c.Catch == 1 && c.room(CrabMeat, PackSlots) == 0 {
				return nil
			}
			return []string{"Collect"}
		}
		if !c.Armed && c.Bait > 0 {
			return []string{"Bait box", "Move box"}
		}
		if c.Armed && c.room(Bait, PackSlots) == 0 {
			return nil
		}
		return []string{"Move box"}
	case c.Tree:
		if c.TreeDue <= c.Turn && c.room(Timber, PackSlots) >= 2 {
			return []string{"Cut timber"}
		}
		return nil
	case c.Pile:
		if c.BatchDue <= c.Turn && c.room(Compost, PackSlots) > 0 {
			return []string{"Take compost"}
		}
		return nil
	}
	if i >= c.cellCount()-c.Cols() && c.Terrain(i) == "forest" && c.room(Timber, PackSlots) > 0 {
		return []string{"Gather timber"}
	}
	if i < c.firstSand() || i >= c.cellCount()-c.Cols() || c.fenced(i) || i == c.Crab || i == c.Rat || c.Wave.At(i) {
		return nil
	}
	var a []string
	if c.Near(c.Player, i) {
		a = append(a, "Walk")
	}
	if c.Beach() && c.Plot == 0 && c.Seed > 0 {
		a = append(a, "Sow fruit")
	}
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
		if c.Beach() && c.Door == 0 {
			a = append(a, "Build gate")
		}
		if c.Beach() && c.Depot == 0 {
			a = append(a, "Build store")
		}
	}
	return a
}
func (c *Camp) Interactions(i int) []string {
	a := c.Actions(i)
	for j, v := range a {
		if v == "Walk" {
			return append(a[:j], a[j+1:]...)
		}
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
	if !c.Beach() {
		c.Turn++
	}
	c.Destination = 0
	c.LootOnArrival = false
	c.Last = a
	pose := Working
	switch a {
	case "Walk":
		pose = Walking
	case "Eat fruit", "Eat meal":
		pose = Eating
	case "Wait":
		pose = Resting
	}
	c.CastawayPose.start(c.Player, i, c.Cols(), pose)
	switch a {
	case "Gather timber":
		c.Wood++
	case "Gather driftwood":
		if n := c.driftwoodAt(i); n >= 0 {
			c.Wrack.Pieces[n].State = Empty
		} else {
			n := c.debrisAt(i)
			c.Wrack.Collected[n/64] |= uint64(1) << uint(n%64)
		}
		c.Wood++
	case "Walk":
		c.Player = i
	case "Salvage":
		c.Move(Ship, true, Seeds, 1)
		c.Move(Ship, true, Bait, 1)
		c.Last = "Recovered seed and box supplies"
		if c.Beach() {
			c.Last = "Choose nearby sand to sow fruit or set a trap"
		}
	case "Collect seeds":
		got := min(int(c.Wave.SeedDrop), c.room(Seeds, PackSlots))
		c.Seed += got
		c.Wave.SeedDrop -= uint8(got)
	case "Sow fruit":
		if c.Wave.Opening == AwaitPlant {
			c.Wave.Opening = AwaitRaid
			c.WaveDue = c.Turn + 4
		}
		if c.Beach() {
			c.Plot = i + 1
		}
		c.Seed--
		c.CropDue = c.Turn + 4
	case "Harvest":
		n := min(2, c.Ripe, c.room(Fruit, PackSlots))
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
		width := c.Cols()
		if c.Open {
			sees := func(tile int) bool { return tile >= 0 && abs(tile%width-i%width)+abs(tile/width-i/width) <= 2 }
			if sees(c.Crab) {
				c.SawGate = true
			}
			for _, tile := range c.Wave.Tiles {
				if tile != 0 && sees(int(tile)-1) {
					c.SawGate = true
					break
				}
			}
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
			c.Rat = c.cellCount() - c.Cols() + 1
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
		c.GrewTimber = true
		c.Tree = -1
		c.TreeDue = 0
		c.Wood += 2
	case "Build gate":
		c.Wood--
		c.Door = i + 1
	case "Build store":
		c.Wood--
		c.Depot = i + 1
	case "Build fence":
		c.Wood--
		if c.Beach() {
			c.BeachFence[i/64] |= 1 << uint(i%64)
		} else {
			c.Fence[i] = true
		}
		c.Complete = c.Complete || !c.Beach() || c.GrewTimber
	}
	if !c.Beach() {
		c.advance()
	}
}

func (c *Camp) advance() {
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
	if c.Beach() {
		c.tickWave()
		return
	}
	if c.Crab < 0 && c.Turn >= c.WaveDue {
		c.WaveDue = c.Turn + waveInterval
		c.Crab = c.site(Gate) % Width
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
	queue := [BeachWidth * BeachRows]node{{start, start}}
	end := 1
	var seen [BeachWidth * BeachRows]bool
	seen[start] = true
	for k := 0; k < end; k++ {
		n := queue[k]
		if goal(n.at) {
			return n.first
		}
		for _, d := range [...]int{3, 0, 2, 1} {
			v := c.Neighbor(n.at, d)
			if c.Beach() && start == c.Player && !c.openSand(v) {
				continue
			}
			if seen[v] || c.wall(v) || c.hull(v) || v == c.site(Wreck) || v == c.site(Store) || v == c.site(Bed) || v < c.Cols() {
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
	if c.Near(p, c.Player) {
		c.Hearts--
		c.CrabPose.start(p, c.Player, c.Cols(), Striking)
		if c.Hearts == 0 {
			c.CrabPose.Remaining /= 2
		}
		c.Last = "Crab strike"
		return
	}
	if c.feed(p) {
		target := c.site(Bed)
		if c.Last == "Food store raided" {
			target = c.site(Store)
		}
		c.CrabPose.start(p, target, c.Cols(), Eating)
		return
	}
	next := p + c.Cols()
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
	if c.Learned >= 2 && c.SawGate && c.Near(p, c.site(Gate)) && !c.Open && !c.Waited {
		c.Waited = true
		c.Last = "Crab waits at gate"
		return
	}
	next = c.step(p, func(v int) bool { return v >= c.cellCount()-c.Cols() })
	c.Track = p
	if next == p {
		c.Crab = -1
		c.Last = "Crab retreated"
		return
	}
	c.CrabPose.start(p, next, c.Cols(), Scuttling)
	c.Crab = next
	if c.capture(next, 1) {
		c.Crab = -1
	} else if next >= c.cellCount()-c.Cols() {
		c.Crab = -1
		c.Escapes++
		c.Last = "Crab reached forest"
	}
}
func (c *Camp) feed(p int) bool {
	if c.Near(p, c.site(Bed)) && c.Ripe > 0 {
		c.Ripe--
		c.Last = "Fruit bed raided"
		return true
	}
	if c.Near(p, c.site(Store)) && *c.storeFruit() > 0 {
		(*c.storeFruit())--
		c.Last = "Food store raided"
		return true
	}
	return false
}
func (c *Camp) storeFruit() *int {
	if c.Beach() || c.Stored.Fruit > 0 {
		return &c.Stored.Fruit
	}
	return &c.Fruit
}
func (c *Camp) ratTurn() {
	if c.Rat < 0 {
		return
	}
	if c.feed(c.Rat) {
		if c.Last == "Fruit bed raided" {
			c.RatBite = c.site(Bed) + 1
		} else {
			c.RatBite = c.site(Store) + 1
		}
		c.Rat = -1
		return
	}
	if c.Ripe == 0 && (*c.storeFruit() == 0 || c.site(Store) < 0) {
		if c.Pile < 0 || c.Turn >= c.BatchDue {
			c.Rat = -1
		}
		return
	}
	next := c.step(c.Rat, func(p int) bool {
		return c.Ripe > 0 && c.Near(p, c.site(Bed)) || *c.storeFruit() > 0 && c.Near(p, c.site(Store))
	})
	if c.capture(next, 2) {
		c.Rat = -1
	} else {
		c.Rat = next
	}
}
func (c *Camp) Valid() bool {
	if !c.Wave.valid() {
		return false
	}
	if c.Wrack.BrokeAt < 0 || c.Wrack.BrokeAt > c.Turn {
		return false
	}
	for _, p := range c.Wrack.Pieces {
		if p.State > Outgoing || p.Variant >= WoodVariants {
			return false
		}
	}
	if !c.CrabPose.valid() || !c.CastawayPose.valid() {
		return false
	}
	if !c.Cargo.valid(ShipSlots) || !c.Stored.valid(PackSlots) {
		return false
	}
	if c.Beach() && (c.Frame < 0 || c.Frame >= 60 || c.Plot < 0 || c.Plot > c.cellCount() || c.Destination < 0 || c.Destination > c.cellCount() || c.Door < 0 || c.Door > c.cellCount() || c.Depot < 0 || c.Depot > c.cellCount()) {
		return false
	}
	if (!c.Beach() && c.LayoutVersion != 4) || c.WaveDue < 1 || c.WaveDue > 1<<30+waveInterval {
		return false
	}
	if (c.RatBite != 0 && c.RatBite != c.site(Bed)+1 && c.RatBite != c.site(Store)+1) || c.Player < c.firstSand() || c.Player >= c.cellCount()-c.Cols() || c.Hearts < 0 || c.Hearts > 3 || c.Catch < 0 || c.Catch > 2 || c.Learned < 0 || c.Learned > 3 {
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
		// The first planting starts the approaching wave.
		c.Apply(BeachWreck, "Salvage")
	case 3:
		c.Apply(c.Player+1, "Sow fruit")
	case 5:
		c.Apply(c.Player-1, "Walk")
	case 7:
		c.Apply(c.Player+c.Cols(), "Set box")
	case 16:
		c.Apply(c.Player+1, "Walk")
	case 18:
		c.Apply(c.Player+1, "Harvest")
	}
}

// Order sends the castaway to an open sand tile. Replacing an order cancels its route.
func (c *Camp) Order(i int) bool {
	if !c.Beach() || c.Hearts == 0 || (c.ContainerAt(i) == NoContainer && !c.openSand(i)) {
		return false
	}
	c.LootOnArrival = false
	c.Destination = i + 1
	return true
}
func (c *Camp) openSand(i int) bool {
	return i >= c.firstSand() && i < c.cellCount()-c.Cols() && !c.wall(i) && !c.hull(i) && i != c.site(Bed) && i != c.site(Store) && i != c.Box && i != c.Tree && i != c.Pile
}

// Tick advances one frame of active play. Report changes at movement or world boundaries.
func (c *Camp) Tick() bool {
	if !c.Beach() || c.Hearts == 0 {
		return false
	}
	c.CastawayPose.tick()
	c.CrabPose.tick()
	c.Frame = (c.Frame + 1) % 60
	moved := false
	if c.Destination > 0 && c.Frame%12 == 0 {
		target := c.Destination - 1
		container := c.ContainerAt(target) != NoContainer
		next := c.step(c.Player, func(i int) bool {
			if container {
				return c.Near(i, target)
			}
			return i == target
		})
		stopped := next == c.Player
		if next != c.Player {
			c.CastawayPose.start(c.Player, next, c.Cols(), Walking)
		}
		c.Player = next
		if container && c.Accessible(target) {
			if c.LootOnArrival {
				c.TakeAll(c.ContainerAt(target))
				c.Last = "Collected available supplies"
			}
			c.Destination = 0
		} else if stopped || next == target {
			c.Destination = 0
		}
		if c.Destination == 0 {
			c.LootOnArrival = false
		}
		moved = true
	}
	if c.Frame != 0 {
		return moved
	}
	c.Turn++
	c.changeTide()
	c.advance()
	return true
}

// UpgradeLayout projects old coordinates into the wider grid. Occupied trial
// extensions retain their full height, and built coastal camps keep their sites.
func (c *Camp) UpgradeLayout() bool {
	if c.Beach() && c.Wrack.Seed == 0 {
		c.GrewTimber = c.Nursery && c.Tree < 0 && c.Wood > 0
		c.InitTide(1)
	}
	if c.Beach() || c.LayoutVersion == 4 {
		return c.Valid()
	}
	oldWidth, oldRows := 8, Height
	switch c.LayoutVersion {
	case 0:
		oldWidth, oldRows = 7, 7
	case 2:
		oldRows = trialRows
	case 3:
	default:
		return false
	}
	positions := []*int{&c.Player, &c.Crab, &c.Rat, &c.Track, &c.Box, &c.Pile, &c.Tree}
	c.Coastal, c.Tall = true, false
	for _, at := range positions {
		if *at < -1 || *at >= oldWidth*oldRows {
			return false
		}
		if oldRows == trialRows && *at/oldWidth >= Height-1 && *at/oldWidth < oldRows-1 {
			c.Tall = true
		}
	}
	for i, built := range c.Fence {
		if built && i >= oldWidth*oldRows {
			return false
		}
		if built && oldRows == trialRows && i/oldWidth >= Height-1 {
			c.Tall = true
		}
	}
	project := func(i int) int {
		row := i / oldWidth
		if row == oldRows-1 {
			row = c.Rows() - 1
		}
		return row*Width + i%oldWidth
	}
	for _, at := range positions {
		if *at >= 0 {
			*at = project(*at)
		}
	}
	if c.RatBite != 0 {
		if c.RatBite != 2*oldWidth+2 && c.RatBite != 3*oldWidth+2 {
			return false
		}
		c.RatBite = project(c.RatBite-1) + 1
	}
	old := c.Fence
	c.Fence = [maxCells]bool{}
	for i, built := range old {
		if built {
			c.Fence[project(i)] = true
		}
	}
	if c.LayoutVersion == 0 {
		c.WaveDue = c.Turn + 1 + (3-c.Turn%waveInterval+waveInterval)%waveInterval
	}
	c.LayoutVersion = 4
	return c.Valid()
}
