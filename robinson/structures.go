package robinson

import "math/rand/v2"

// The original site of each kind retains its save representation. Additional sites
// store only the state belonging to that tile, and share the same interaction rules.
type Structure struct {
	Kind       string
	Active     bool       `json:",omitempty"` // Open gate, enriched bed or fed tree.
	Due, Yield int        `json:",omitempty"`
	Seeds      uint8      `json:",omitempty"`
	Stock      *Inventory `json:",omitempty"`
}

func (c *Camp) originalSite(kind string) int {
	switch kind {
	case "gate":
		return c.site(Gate)
	case "store":
		return c.site(Store)
	case "bed":
		return c.site(Bed)
	case "box":
		return c.Box
	case "tree":
		return c.Tree
	case "pile":
		return c.Pile
	}
	return -1
}
func (c *Camp) structure(i int) Structure {
	if i < 0 {
		return Structure{}
	}
	if s, ok := c.Sites[i]; ok {
		return s
	}
	switch i {
	case c.site(Gate):
		return Structure{Kind: "gate", Active: c.Open}
	case c.site(Store):
		return Structure{Kind: "store", Stock: &c.Stored}
	case c.site(Bed):
		return Structure{Kind: "bed", Active: c.Enriched, Due: c.CropDue, Yield: c.Ripe, Seeds: c.Wave.SeedDrop}
	case c.Box:
		return Structure{Kind: "box", Yield: c.Catch}
	case c.Tree:
		return Structure{Kind: "tree", Due: c.TreeDue, Active: c.FedTree}
	case c.Pile:
		return Structure{Kind: "pile", Due: c.BatchDue}
	}
	return Structure{}
}

func (c *Camp) putSite(i int, s Structure) {
	if c.Beach() && s.Kind == "store" {
		c.BuiltFoodStore = true
	}
	at := c.originalSite(s.Kind)
	if _, exists := c.Sites[i]; s.Kind == "wild" || s.Kind == "chest" || exists || at >= 0 && at != i {
		if c.Sites == nil {
			c.Sites = make(map[int]Structure)
		}
		if s.Kind == "store" && s.Stock == nil {
			s.Stock = new(Inventory)
		}
		c.Sites[i] = s
		return
	}
	switch s.Kind {
	case "gate":
		c.Door, c.Open = i+1, s.Active
	case "bed":
		c.Plot, c.Enriched, c.CropDue, c.Ripe, c.Wave.SeedDrop = i+1, s.Active, s.Due, s.Yield, s.Seeds
	case "store":
		c.Depot = i + 1
	case "box":
		c.Box, c.Catch = i, s.Yield
	case "tree":
		c.Tree, c.TreeDue, c.FedTree = i, s.Due, s.Active
	case "pile":
		c.Pile, c.BatchDue = i, s.Due
	}
}
func (c *Camp) removeSite(i int, s Structure) {
	if _, ok := c.Sites[i]; ok {
		delete(c.Sites, i)
		if len(c.Sites) == 0 {
			c.Sites = nil
		}
	} else {
		switch s.Kind {
		case "gate":
			c.Door, c.Open = 0, false
		case "store":
			c.Depot = 0
		case "bed":
			c.Plot, c.Enriched, c.CropDue, c.Ripe, c.Wave.SeedDrop = 0, false, 0, 0, 0
		case "box":
			c.Box, c.Catch = -1, 0
		case "tree":
			c.Tree, c.TreeDue, c.FedTree = -1, 0, false
		case "pile":
			c.Pile, c.BatchDue = -1, 0
		}
	}
	if c.RatBite == i+1 {
		c.RatBite = 0
	}
}
func (c *Camp) TrapCatch(i int) int {
	if i == c.Box {
		return c.Catch
	}
	if s := c.Sites[i]; s.Kind == "box" {
		return s.Yield
	}
	return 0
}
func (c *Camp) structureBlocks(i int) bool {
	s := c.structure(i)
	return s.Kind == "bed" || s.Kind == "store" || s.Kind == "chest"
}
func (c *Camp) validSites() bool {
	for i, s := range c.Sites {
		if !c.Beach() || i < c.firstSand() || i >= c.cellCount()-c.Cols() || c.hull(i) || i == c.site(Wreck) || c.fenced(i) || s.Due < 0 || s.Seeds > 3 || s.Yield < 0 || s.Yield > shoreHarvest || s.Kind != "bed" && s.Kind != "box" && s.Yield > 2 {
			return false
		}
		for _, k := range [...]string{"gate", "store", "bed", "box", "tree", "pile"} {
			if i == c.originalSite(k) {
				return false
			}
		}
		switch s.Kind {
		case "store", "chest":
			if s.Stock == nil || !s.Stock.valid(c.ContainerSlots(c.ContainerAt(i))) {
				return false
			}
		case "box":
			if s.Yield > spentSnare || s.Active && s.Yield != 0 {
				return false
			}
		case "wild":
			if s.Seeds > 1 || s.Yield > 1 || (s.Seeds == 0 && s.Yield == 0) || s.Stock != nil || s.Active || s.Due != 0 {
				return false
			}
		case "bed", "pile", "tree", "gate":
		default:
			return false
		}
	}
	return true
}

// Use the same roll when offering and performing the final pick.
func (c *Camp) harvestSeeds(tile int) int {
	rng := rand.New(rand.NewPCG(uint64(c.Wrack.Seed)^uint64(c.Turn)<<32, uint64(tile)))
	if rng.IntN(10) == 0 {
		return 2
	}
	return 1
}

// Leave the last fruit until every seed can fit in the pack or on the bed.
func (c *Camp) harvestAmount(tile int, s Structure) int {
	n := min(s.Yield, c.room(Fruit, PackSlots))
	if !c.Beach() {
		return min(2, n)
	}
	if n == s.Yield && s.Seeds >= 2 {
		pack := c.Inventory
		pack.Fruit += n
		if pack.room(Seeds, PackSlots)+3-int(s.Seeds) < c.harvestSeeds(tile) {
			return max(0, n-1)
		}
	}
	return n
}
func (c *Camp) foodAt(i int) bool {
	s := c.structure(i)
	return s.Kind == "bed" && s.Yield > 0 || s.Kind == "store" && (s.Stock.Fruit > 0 || !c.Beach() && i == c.site(Store) && *c.storeFruit() > 0)
}
func (c *Camp) feast(at int) int {
	for d := 0; d < 4; d++ {
		i := c.Neighbor(at, d)
		if i == at || !c.foodAt(i) {
			continue
		}
		s := c.structure(i)
		if s.Kind == "bed" {
			s.Yield--
			c.putSite(i, s)
			c.Last = "Compost bed raided"
		} else {
			if i == c.site(Store) {
				*c.storeFruit()--
			} else {
				s.Stock.Fruit--
			}
			c.Last = "Food store raided"
		}
		return i
	}
	return -1
}

func (c *Camp) nearClosedGate(at int) bool {
	for d := 0; d < 4; d++ {
		s := c.structure(c.Neighbor(at, d))
		if s.Kind == "gate" && !s.Active {
			return true
		}
	}
	return false
}

// Yield values 1 and 2 are the original saved crab and rat catches.
const spentSnare = 3

func (c *Camp) eatSnared(at int) int {
	if !c.Beach() {
		return -1
	}
	for dir := 0; dir < 4; dir++ {
		tile := c.Neighbor(at, dir)
		if c.TrapCatch(tile) != 1 {
			continue
		}
		s := c.structure(tile)
		s.Yield = spentSnare
		c.putSite(tile, s)
		c.Last = "A robber crab ate the snared crab"
		return tile
	}
	return -1
}
