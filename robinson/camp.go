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

const shoreHarvest = 10

const BeachWidth, BeachRows = 45, 28
const BeachWreck = 3*BeachWidth + BeachWidth/2

type Camp struct {
	IslandSeedOverride             *uint32            `json:",omitempty"`
	ChoosingSeed                   bool               `json:",omitempty"`
	LeftLanding                    bool               `json:",omitempty"`
	FormationPage                  uint8              `json:",omitempty"`
	IslandAt                       int                `json:",omitempty"`
	IslandMap                      bool               `json:",omitempty"`
	StoryPage                      int                `json:",omitempty"` // Zero for finished introductions and older saves.
	Orders                         []BuildOrder       `json:",omitempty"`
	BuildFrames                    int                `json:",omitempty"`
	BuiltFoodStore                 bool               `json:",omitempty"`
	Planted, ForestOpen, Journeyed bool               `json:",omitempty"`
	OreLeft                        map[int]oreDeposit `json:",omitempty"`
	FedTree                        bool               `json:",omitempty"`
	ContinueUnfocused              bool               `json:",omitempty"`
	HalfHeart                      bool               `json:",omitempty"` // The last occupied heart is half full.
	Rocks                          *[rockWords]uint64 `json:",omitempty"`
	SoloContact                    bool               `json:",omitempty"`
	OffsetX, OffsetY               float64            `json:",omitempty"`
	RatFrom                        int                `json:",omitempty"` // Previous waypoint plus one.
	RespawnFrames                  int                `json:",omitempty"`
	Graves                         map[int]Inventory  `json:",omitempty"`
	WreckCollected                 bool               `json:",omitempty"`

	Sites                  map[int]Structure `json:",omitempty"`
	Wave                   CrabWave
	Wrack                  Wrack
	CastawayPose, CrabPose ActorPose

	Plot, Depot, Door, Destination, Frame        int // Plot and movement target store tile index plus one.
	BeachFence                                   [(BeachWidth*BeachRows + 63) / 64]uint64
	LayoutVersion, WaveDue                       int
	Coastal, Tall                                bool
	RatBite                                      int // Last rat-damaged tile plus one. Zero means none.
	Player, Hearts, Turn                         int
	Crab, Rat, Track, Box, Pile, Tree            int // -1 means absent
	Fence                                        [maxCells]bool
	Open, Harvested, Nursery, Complete, Enriched bool
	SawGate, Blocked, Waited                     bool
	Learned, Catch, Escapes                      int
	Inventory
	Cargo, Stored                    Inventory
	LootOnArrival                    bool
	ShipOpened, GrewTimber           bool
	CropDue, BatchDue, TreeDue, Ripe int
	Last                             string
}

func New() Camp {
	c := Camp{LayoutVersion: 5, WaveDue: 45, Player: BeachWreck + BeachWidth, Hearts: 5, Crab: -1, Rat: -1, Track: -1, Box: -1, Pile: -1, Tree: -1, Wave: CrabWave{Opening: AwaitPlant}, Last: "Plant fruit seeds for food"}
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
			if c.WreckCollected {
				return -2
			}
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
func (c *Camp) wall(i int) bool {
	s := c.structure(i)
	return c.Rock(i) || c.fenced(i) || s.Kind == "gate" && !s.Active
}
func (c *Camp) Name(i int) string {
	if c.hull(i) || !c.Beach() && !c.Coastal && i == Width+1 {
		return "Wreck"
	}
	if c.isForestPath(i) {
		return "Forest path"
	}
	if c.Rock(i) {
		return "Beach boulder"
	}
	switch i {
	case c.Crab:
		return "Robber crab"
	case c.Rat:
		return "Rat"
	case c.Player:
		return "Castaway"
	case c.site(Wreck):
		if c.Beach() && c.Wrack.BrokeAt > 0 {
			return "Wooden chest"
		}
		if c.Coastal {
			return "Wreck"
		}
		return "Supply crate"

	}
	switch c.structure(i).Kind {
	case "wild":
		return "Wild food plant"
	case "chest":
		return "Wooden chest"
	case "bed":
		return "Compost bed"
	case "store":
		return "Food store"
	case "gate":
		return "Gate"
	case "box":
		if c.TrapCatch(i) == spentSnare {
			return "Broken snare"
		}
		if c.TrapCatch(i) > 0 {
			return "Sprung snare"
		}
		return "Snare"
	case "tree":
		return "Timber tree"
	case "pile":
		return "Compost bin"
	}
	if c.waveAt(i) {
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
	if i == c.Player && c.Hearts > 0 {
		if !c.Beach() {
			a = append(a, "Wait")
		}
		if c.HealthUnits() < 2*c.MaxHearts() && c.Fruit > 0 {
			a = append(a, "Eat fruit")
		}
		if c.HealthUnits() < 2*c.MaxHearts() && c.Meat > 0 {
			a = append(a, "Eat crab")
		}
	}
	if c.Hearts > 0 && c.withinReach(i) && c.room(Timber, PackSlots) > 0 && c.looseWood(i) {
		a = append(a, "Gather driftwood")
	}
	if action := c.reclaimAction(i); action != "" {
		a = append(a, action)
	}
	return a
}
func (c *Camp) actions(i int) []string {
	if c.Hearts == 0 || i < 0 || i >= c.cellCount() {
		return nil
	}
	if c.hull(i) && c.besideHull() {
		return []string{"Salvage"}
	}
	if !c.withinReach(i) {
		return nil
	}
	if c.hull(i) || !c.Beach() && !c.Coastal && i == Width+1 {
		return []string{"Salvage"}
	}
	if i == c.site(Wreck) {
		return []string{"Salvage"}
	}
	if c.Rock(i) {
		if c.canMine(i) {
			return []string{"Mine boulder"}
		}
		return nil
	}
	if c.isForestPath(i) {
		return []string{"Journey into the forest"}
	}
	site := c.structure(i)
	switch site.Kind {
	case "wild":
		if (site.Seeds > 0 && c.room(Seeds, PackSlots) > 0) || (site.Yield > 0 && c.room(Fruit, PackSlots) > 0) {
			return []string{"Forage wild plant"}
		}
		return nil
	case "bed":
		var a []string
		if site.Seeds > 0 && c.room(Seeds, PackSlots) > 0 {
			a = append(a, "Collect seeds")
		}
		if site.Yield > 0 && c.harvestAmount(i, site) > 0 {
			a = append(a, "Harvest")
		}
		if site.Due == 0 && site.Yield == 0 && c.Seed > 0 {
			a = append(a, "Sow seeds")
		}
		if !c.Beach() && !site.Active && c.Compost > 0 && site.Yield == 0 {
			a = append(a, "Fertilize")
		}
		return a
	case "store", "chest":
		return nil
	case "gate":
		if site.Active {
			if c.Near(c.Player, i) {
				return []string{"Close gate", "Walk"}
			}
			return []string{"Close gate"}
		}
		return []string{"Open gate"}
	case "box":
		if site.Yield != 0 {
			pack := c.Inventory
			if site.Yield == 1 {
				pack.Meat++
			}
			if c.Beach() {
				pack.Wood++
			}
			if pack.Used() > PackSlots {
				return nil
			}
			return []string{"Collect"}
		}
		if c.room(CrabTrapItem, PackSlots) == 0 {
			return nil
		}
		return []string{"Pick up snare"}
	case "tree":
		if site.Due <= c.Turn && c.room(Timber, PackSlots) >= 2 {
			return []string{"Cut timber"}
		}
		return nil
	case "pile":
		if site.Due == 0 && c.Beach() {
			var actions []string
			for _, feed := range binFeeds {
				if c.Quantity(feed.item) > 0 {
					actions = append(actions, feed.action)
				}
			}
			return actions
		}
		if site.Due <= c.Turn && c.room(Compost, PackSlots) > 0 {
			return []string{"Take compost"}
		}
		return nil
	}
	if i >= c.cellCount()-c.Cols() && c.Terrain(i) == "forest" && c.room(Timber, PackSlots) > 0 {
		return []string{"Gather timber"}
	}
	if i < c.firstSand() || i >= c.cellCount()-c.Cols() || c.wall(i) || i == c.Crab || i == c.Rat || c.waveAt(i) {
		return nil
	}
	var a []string
	if c.Near(c.Player, i) {
		a = append(a, "Walk")
	}
	if c.Beach() {
		if c.FreeBuildingSite(i) {
			for _, b := range Blueprints {
				if c.Quantity(b.Product) > 0 {
					a = append(a, b.Action)
				}
			}
		}
		return a
	}
	if c.Box < 0 && c.Wood > 0 {
		a = append(a, "Set snare")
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
	case "Eat fruit", "Eat crab":
		pose = Eating
	case "Wait":
		pose = Resting
	}
	c.CastawayPose.start(c.Player, i, c.Cols(), pose)
	site := c.structure(i)
	for _, b := range Blueprints {
		if b.Action != a {
			continue
		}
		if c.Beach() && site.Kind == "" {
			*c.Inventory.count(b.Product)--
		} else {
			*c.Inventory.count(b.Ingredient)--
			if b.Extra != ItemCount {
				*c.Inventory.count(b.Extra)--
			}
		}
		break
	}
	switch a {
	case "Lift chest":
		if i == c.site(Wreck) {
			c.WreckCollected = true
		} else {
			c.removeSite(i, site)
		}
		c.Chests++
	case "Place chest":
		c.putSite(i, Structure{Kind: "chest", Stock: new(Inventory)})
	case "Reclaim fence":
		c.BeachFence[i/64] &^= 1 << uint(i%64)
		c.Wood++
	case "Reclaim gate", "Reclaim store":
		c.removeSite(i, site)
		c.Wood++
	case "Lift bed":
		c.Compost++
		if site.Due > 0 {
			c.Seed++
		}
		if site.Active {
			c.Compost++
		}
		c.removeSite(i, site)
	case "Lift sapling":
		c.Fruit++
		c.removeSite(i, site)
	case "Pick up compost bin":
		*c.count(PileItem)++
		c.removeSite(i, site)
	case "Gather timber":
		c.Wood++
	case "Mine boulder":
		c.mineBoulder(i)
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
		c.Move(Ship, true, Timber, 1)
		c.Last = "Recovered seed and timber"
		if c.Beach() {
			c.Last = "Use timber to build a compost bin or a snare"
		}
	case "Forage wild plant":
		if site.Seeds > 0 && c.room(Seeds, PackSlots) > 0 {
			c.Seed++
			site.Seeds--
		}
		if site.Yield > 0 && c.room(Fruit, PackSlots) > 0 {
			c.Fruit++
			site.Yield--
		}
		if site.Yield == 0 && site.Seeds == 0 {
			c.removeSite(i, site)
		} else {
			c.putSite(i, site)
		}
	case "Collect seeds":
		got := min(int(site.Seeds), c.room(Seeds, PackSlots))
		c.Seed += got
		site.Seeds -= uint8(got)
		c.putSite(i, site)
	case "Journey into the forest":
		c.OffsetX, c.OffsetY = 0, 0
		c.arriveForest()
	case "Apply compost":
		c.putSite(i, Structure{Kind: "bed"})
	case "Sow seeds":
		c.Planted = true
		c.checkStores()
		c.Seed--
		if c.Wave.Opening == AwaitPlant {
			c.Wave.Opening = AwaitRaid
			c.WaveDue = c.Turn + 4
		}
		site.Kind = "bed"
		site.Due = c.Turn + 4
		if c.Beach() {
			site.Due--
		}
		c.putSite(i, site)
	case "Harvest":
		n := c.harvestAmount(i, site)
		c.Fruit += n
		site.Yield -= n
		if c.Beach() && site.Yield == 0 {
			seeds := c.harvestSeeds(i)
			packed := min(seeds, c.room(Seeds, PackSlots))
			c.Seed += packed
			site.Seeds += uint8(seeds - packed)
		}
		c.putSite(i, site)
		c.Harvested = true
	case "Eat fruit":
		c.Eat(&c.Inventory, Fruit)
	case "Eat crab":
		c.Eat(&c.Inventory, CrabMeat)
	case "Open gate", "Close gate":
		site.Active = !site.Active
		c.putSite(i, site)
		width := c.Cols()
		if site.Active {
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
	case "Set snare":
		c.putSite(i, Structure{Kind: "box"})
	case "Pick up snare":
		if c.Beach() {
			*c.count(CrabTrapItem)++
		} else {
			c.Wood++
		}
		c.removeSite(i, site)
	case "Collect":
		if site.Yield == 1 {
			c.Meat++
		}
		if c.Beach() {
			c.Wood++
			c.removeSite(i, site)
			if site.Yield == spentSnare {
				c.Last = "Recovered one timber"
			} else {
				c.Last = "Collected the catch and one timber"
			}
		} else {
			site.Yield = 0
			c.putSite(i, site)
		}
	case "Build compost bin":
		c.putSite(i, Structure{Kind: "pile"})
	case "Compost crab", "Compost wood", "Compost pirate remains":
		for _, feed := range binFeeds {
			if feed.action == a {
				*c.count(feed.item)--
			}
		}
		c.putSite(i, Structure{Kind: "pile", Due: c.Turn + 3})
		if c.Rat < 0 {
			c.RatFrom = 0
			c.Rat = c.cellCount() - c.Cols() + 1
		}
	case "Take compost":
		if c.Beach() {
			site.Due = 0
			c.putSite(i, site)
		} else {
			c.removeSite(i, site)
		}
		c.Compost++
	case "Fertilize":
		site.Active = true
		if c.Beach() && site.Due > c.Turn+1 {
			site.Due--
		}
		c.putSite(i, site)
		c.Compost--
	case "Plant tree", "Plant + feed":
		sapling := Structure{Kind: "tree", Due: c.Turn + 8}
		if a == "Plant + feed" {
			c.Nursery = true
			sapling.Due -= 2
			sapling.Active = true
		}
		c.putSite(i, sapling)
	case "Cut timber":
		c.GrewTimber = true
		c.removeSite(i, site)
		c.Wood += 2
	case "Build gate":
		c.putSite(i, Structure{Kind: "gate"})
	case "Build store":
		c.putSite(i, Structure{Kind: "store"})
	case "Build fence":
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
		if c.Beach() {
			c.Ripe = shoreHarvest
			c.Enriched = false
		} else if c.Enriched {
			c.Ripe++
			c.Enriched = false
		}
	}
	for i, s := range c.Sites {
		if s.Kind == "bed" && s.Due > 0 && s.Due <= c.Turn {
			s.Due = 0
			s.Yield = shoreHarvest
			s.Active = false
			c.putSite(i, s)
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
	s := c.structure(p)
	if s.Kind != "box" || s.Yield != 0 || kind != 1 {
		return false
	}
	s.Active = false
	s.Yield = kind
	c.putSite(p, s)
	c.Last = "A robber crab sprung a snare"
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
			if seen[v] || c.wall(v) || c.hull(v) || v == c.site(Wreck) || c.structureBlocks(v) || v < c.Cols() {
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
	if target := c.eatSnared(p); target >= 0 {
		c.CrabPose.start(p, target, c.Cols(), Eating)
		return
	}
	if c.biteRange(p) {
		if !c.Beach() {
			c.Hearts--
		} else if !c.SoloContact {
			c.hit()
			c.SoloContact = true
		}
		c.CrabPose.start(p, c.Player, c.Cols(), Striking)
		if c.Hearts == 0 {
			c.CrabPose.Remaining /= 2
		}
		c.Last = "Crab strike"
		return
	}
	c.SoloContact = false
	if target := c.feast(p); target >= 0 {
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
	} else if !c.Beach() && next >= c.cellCount()-c.Cols() {
		c.Crab = -1
		c.Escapes++
		c.Last = "Crab reached forest"
	}
}
func (c *Camp) storeFruit() *int {
	if c.Beach() || c.Stored.Fruit > 0 {
		return &c.Stored.Fruit
	}
	return &c.Fruit
}
func (c *Camp) ratTurn() {
	c.RatFrom = 0
	if c.Rat < 0 {
		return
	}
	if target := c.feast(c.Rat); target >= 0 {
		c.RatBite = target + 1
		c.Rat = -1
		return
	}
	hasFood := c.foodAt(c.site(Bed)) || c.foodAt(c.site(Store))
	lure := c.Pile >= 0 && c.Turn < c.BatchDue
	for tile, s := range c.Sites {
		hasFood = hasFood || c.foodAt(tile)
		lure = lure || s.Kind == "pile" && c.Turn < s.Due
	}
	if !hasFood {
		if !lure {
			c.Rat = -1
		}
		return
	}
	next := c.ratStep(c.Rat)
	if c.capture(next, 2) {
		c.Rat = -1
	} else {
		c.RatFrom = c.Rat + 1
		c.Rat = next
	}
}
func (c *Camp) Valid() bool {
	if c.IslandAt < 0 || c.IslandAt >= MaxIslandStops || int(c.FormationPage) > len(FormationTitles) || c.StoryPage < 0 || c.StoryPage > len(OpeningStory) || !c.validOrders() || !c.validOre() || !c.validMotion() || !c.Wave.valid() || !c.validSites() {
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
	if !c.Cargo.valid(ShipSlots) || !c.Stored.valid(c.ContainerSlots(FoodStore)) {
		return false
	}
	if c.Beach() && (c.Frame < 0 || c.Frame >= 60 || c.Plot < 0 || c.Plot > c.cellCount() || c.Destination < 0 || c.Destination > c.cellCount() || c.Door < 0 || c.Door > c.cellCount() || c.Depot < 0 || c.Depot > c.cellCount()) {
		return false
	}
	if (!c.Beach() && c.LayoutVersion != 4) || c.WaveDue < 1 || c.WaveDue > 1<<30+waveInterval {
		return false
	}
	if (c.RatBite != 0 && !c.structureBlocks(c.RatBite-1)) || c.Player < c.firstSand() || (c.Player >= c.cellCount()-c.Cols() && !c.isForestPath(c.Player)) || c.Remains < 0 || c.Remains > PackSlots*20 || c.Journeyed && !c.ForestOpen || c.Hearts < 0 || c.Hearts > c.MaxHearts() || c.HalfHeart && (c.Hearts == 0 || !c.Beach()) || c.Catch < 0 || c.Catch > spentSnare || c.Learned < 0 || c.Learned > 3 {
		return false
	}
	for _, p := range []int{c.Crab, c.Rat, c.Track, c.Box, c.Pile, c.Tree} {
		if p < -1 || p >= c.cellCount() {
			return false
		}
	}
	for _, v := range []int{c.Turn, c.Seed, c.Fruit, c.Meat, c.Compost, c.Wood, c.Chests, c.Stone, c.CropDue, c.BatchDue, c.TreeDue, c.Ripe, c.Escapes} {
		if v < 0 || v > 1<<30 {
			return false
		}
	}
	for _, n := range c.Crafted {
		if n < 0 || n > PackSlots*100 {
			return false
		}
	}
	return (c.Ripe <= 3 || c.Beach() && c.Ripe <= shoreHarvest) && len(c.Last) <= 80 && (c.Box >= 0 || c.Catch == 0)
}

func (c *Camp) Demonstrate(turn int) {
	switch turn % 20 {
	case 1:
		*c = New()
		// The first planting starts the approaching wave.
		c.Apply(BeachWreck, "Salvage")
	case 3:
		c.Apply(BeachWreck, "Salvage")
		c.QueueBuild(PileItem, 1)
		for range BuildDuration {
			c.Tick()
		}
		c.Apply(c.Player-1, "Build compost bin")
		c.Apply(c.Player-1, "Compost wood")
		for range 3 * 60 {
			c.Tick()
		}
		c.Apply(c.Player-1, "Take compost")
		c.Apply(c.Player+1, "Apply compost")
		c.Apply(c.Player+1, "Sow seeds")
	case 5:
		c.Apply(c.Player-1, "Walk")
	case 7:
		c.Apply(BeachWreck, "Salvage")
		c.QueueBuild(CrabTrapItem, 1)
		for range BuildDuration {
			c.Tick()
		}
		c.Apply(c.Player+c.Cols(), "Set snare")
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
	return (c.isForestPath(i) || i >= c.firstSand() && i < c.cellCount()-c.Cols()) && !c.wall(i) && !c.hull(i) && i != c.site(Wreck) && (c.structure(i).Kind == "" || c.structure(i).Kind == "gate" || c.structure(i).Kind == "wild")
}

// Tick advances one frame of active play. Report changes at movement or world boundaries.
func (c *Camp) Tick() bool {
	if !c.Beach() || c.StoryPage != 0 || c.IslandMap {
		return false
	}
	if c.Hearts == 0 {
		if c.RespawnFrames == 0 {
			c.dropPack()
		}
		c.Frame = (c.Frame + 1) % 60
		c.RespawnFrames--
		if c.Frame == 0 {
			c.Turn++
			c.changeTide()
			if c.Wave.Count() > 0 {
				c.tickWave()
			}
		}
		if c.RespawnFrames == 0 {
			c.Player = BeachWreck + BeachWidth
			c.OffsetX, c.OffsetY = 0, 0
			c.Hearts, c.HalfHeart = 5, false
			c.Last = "Back on the beach"
			return true
		}
		return c.Frame == 0
	}
	c.CastawayPose.tick()
	c.CrabPose.tick()
	c.Frame = (c.Frame + 1) % 60
	moved := c.tickBuild()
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
		if c.isForestPath(next) {
			c.arriveForest()
		}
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
	boundary := c.Frame == 0
	if boundary {
		c.Turn++
		c.changeTide()
		c.advance()
	}
	injured := false
	if c.Hearts > 0 {
		injured = c.waveContacts()
	}
	if c.Hearts == 0 {
		c.dropPack()
		return true
	}
	return moved || injured || boundary
}

// UpgradeLayout projects old coordinates into the wider grid. Occupied trial
// extensions retain their full height, and built coastal camps keep their sites.
func (c *Camp) UpgradeLayout() bool {
	if !c.upgradeFood() {
		return false
	}
	if c.Beach() && c.Wrack.Seed == 0 {
		c.GrewTimber = c.Nursery && c.Tree < 0 && c.Wood > 0
		c.InitTide(1)
	}
	if c.Beach() && c.Rocks == nil && c.Valid() {
		c.seedRocks()
	}
	if c.Beach() && c.Wrack.BrokeAt > 0 && !c.WreckCollected && c.Cargo.Used() > PackSlots {
		c.splitCargo()
	}
	if c.Beach() {
		c.BuiltFoodStore = c.BuiltFoodStore || c.Depot > 0 || c.ForestOpen
		for _, s := range c.Sites {
			if s.Kind == "store" {
				c.BuiltFoodStore = true
				break
			}
		}
		c.Planted = c.Planted || c.Harvested || c.CropDue > 0 || c.Ripe > 0 || c.Wave.Opening == AwaitRaid || c.Wave.SeedDrop > 0
		c.checkStores()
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

func (c *Camp) ratStep(at int) int {
	return c.step(at, func(p int) bool {
		for d := 0; d < 4; d++ {
			if c.foodAt(c.Neighbor(p, d)) {
				return true
			}
		}
		return false
	})
}
