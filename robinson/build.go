package robinson

// Beside is the working area around the player. Movement and enemy contact use Near.
func (c *Camp) Beside(i int) bool {
	return i >= 0 && i < c.cellCount() && i != c.Player && abs(i%c.Cols()-c.Player%c.Cols()) <= 1 && abs(i/c.Cols()-c.Player/c.Cols()) <= 1
}

type Blueprint struct {
	Action, Name, Art, Section, Cost, Description string
	Tab                                           int
	Product, Ingredient, Extra                    Item
}

var Blueprints = []Blueprint{
	{"Build fence", "Fence", "fence", "Barriers", "1 timber", "Blocks a route through camp.", 0, FenceItem, Timber, ItemCount},
	{"Build gate", "Gate", "gate", "Barriers", "1 timber", "Open for passage. Close to block the route.", 0, GateItem, Timber, ItemCount},
	{"Set snare", "Snare", "snare", "Traps & snares", "1 timber", "Catches one passing robber crab. Collect the crab and the broken snare’s timber together.", 0, CrabTrapItem, Timber, ItemCount},
	{"Place chest", "Wooden chest", "salvage-crate", "Storage & processing", "1 timber", "Holds 64 slots. Empty it to pick it up and place it elsewhere.", 1, WoodenChest, Timber, ItemCount},
	{"Build store", "Food store", "store", "Storage & processing", "1 timber", "Holds 512 stacks of fruit or crab meat. Fence it against robber crabs. Store 100 food to open the forest path.", 1, FoodStoreItem, Timber, ItemCount},
	{"Build compost bin", "Compost bin", "pile", "Storage & processing", "1 timber", "Load wood, a dead crab or pirate remains. Collect compost and reuse the bin.", 1, PileItem, Timber, ItemCount},
	{"Apply compost", "Garden bed", "bed", "", "", "Apply compost to bare ground.", -1, Compost, ItemCount, ItemCount},
	{"Plant + feed", "Fed sapling", "sprout", "Planting", "Fruit + compost", "Grows timber faster and unlocks the nursery.", 1, FedSapling, Fruit, Compost},
	{"Plant tree", "Timber tree", "tree", "Planting", "1 fruit", "Yields two timber when fully grown.", 1, TimberSapling, Fruit, ItemCount},
}

func RecipeFor(item Item) (int, bool) {
	for n, b := range Blueprints {
		if b.Product == item {
			return n, true
		}
	}
	return 0, false
}

// Price the output against the space left after consuming its ingredients.
func (c *Camp) craftResult(item Item) (Inventory, string) {
	pack := c.Inventory
	n, ok := RecipeFor(item)
	if !c.Beach() || !ok || c.Hearts == 0 {
		return pack, "Crafting unavailable"
	}
	b := Blueprints[n]
	if b.Ingredient == ItemCount {
		return pack, "Apply compost directly to ground"
	}
	if (item == FedSapling || item == TimberSapling) && !c.Harvested {
		return pack, "Harvest fruit first"
	}
	if item == TimberSapling && !c.Nursery {
		return pack, "Grow a fed sapling first"
	}
	for _, input := range [...]Item{b.Ingredient, b.Extra} {
		if input == ItemCount {
			continue
		}
		if pack.Quantity(input) < 1 {
			return c.Inventory, "Needs " + b.Cost
		}
		*pack.count(input)--
	}
	if pack.room(item, PackSlots) == 0 {
		return c.Inventory, "Pack full"
	}
	*pack.count(item)++
	return pack, ""
}
func (c *Camp) CraftIssue(item Item) string { _, issue := c.craftResult(item); return issue }
func (c *Camp) Craft(item Item) bool {
	pack, issue := c.craftResult(item)
	if issue != "" {
		return false
	}
	c.Inventory = pack
	return true
}

func (c *Camp) FreeBuildingSite(i int) bool {
	if !c.Beside(i) || c.looseWood(i) || i == c.Crab || i == c.Rat || c.waveAt(i) {
		return false
	}
	terrain := c.Terrain(i)
	return terrain == "" || terrain == "trail"
}
func (c *Camp) CanBuild(i int, b Blueprint) bool {
	if !c.FreeBuildingSite(i) {
		return false
	}
	if c.Beach() {
		return c.Hearts > 0 && c.Quantity(b.Product) > 0
	}
	for _, a := range c.Actions(i) {
		if a == b.Action {
			return true
		}
	}
	return false
}
func (c *Camp) Collect(i int) bool {
	return c.Gather(i, "") != ""
}

// Gather selects the first successful operation on a press. Reusing that operation
// prevents a sweep over loose wood from dismantling a neighboring structure.
func (c *Camp) Gather(i int, only string) string {
	if c.Hearts > 0 && c.canLootGrave(i) && (only == "" || only == "Recover pack") {
		if c.RecoverPack(i) {
			return "Recover pack"
		}
		return ""
	}
	if !c.Beside(i) || c.Hearts == 0 {
		return ""
	}
	allows := func(kind string) bool { return only == "" || only == kind }
	k := c.ContainerAt(i)
	if k != NoContainer {
		kind := "Store supplies"
		if k == WreckChest || c.Sites[i].Kind == "chest" {
			kind = "Chest supplies"
		}
		if k == Ship {
			kind = "Ship supplies"
		}
		if allows(kind) && c.TakeAll(k) > 0 {
			c.Last = "Collected supplies"
			return kind
		}
		if k == Ship || c.Stock(k).Used() > 0 {
			return ""
		}
	}
	for _, a := range c.Actions(i) {
		switch a {
		case "Forage wild plant", "Mine boulder", "Lift chest", "Collect seeds", "Gather timber", "Gather driftwood", "Harvest", "Collect", "Cut timber", "Take compost", "Pick up snare", "Reclaim fence", "Reclaim gate", "Reclaim store", "Lift bed", "Lift sapling", "Pick up compost bin":
			if allows(a) && c.Apply(i, a) {
				return a
			}
		}
	}
	return ""
}
func (c *Camp) reclaimAction(i int) string {
	if !c.Beach() || c.Hearts == 0 || !c.Beside(i) {
		return ""
	}
	s := c.structure(i)
	if (i == c.site(Wreck) && c.Wrack.BrokeAt > 0 || s.Kind == "chest") && c.Stock(c.ContainerAt(i)).Used() == 0 && c.room(WoodenChest, PackSlots) > 0 {
		return "Lift chest"
	}
	switch s.Kind {
	case "gate", "store":
		if c.room(Timber, PackSlots) == 0 || s.Kind == "store" && s.Stock.Used() > 0 {
			return ""
		}
		return "Reclaim " + s.Kind
	case "bed":
		if s.Yield > 0 || s.Seeds > 0 || c.Wave.Opening == AwaitRaid {
			return ""
		}
		pack := c.Inventory
		pack.Compost++
		if s.Due > 0 {
			pack.Seed++
		}
		if s.Active {
			pack.Compost++
		}
		if pack.Used() > PackSlots {
			return ""
		}
		return "Lift bed"
	case "tree":
		if s.Due > c.Turn && c.room(Fruit, PackSlots) > 0 {
			return "Lift sapling"
		}
	case "pile":
		if s.Due == 0 && c.room(PileItem, PackSlots) > 0 {
			return "Pick up compost bin"
		}
	}
	if c.fenced(i) && c.room(Timber, PackSlots) > 0 {
		return "Reclaim fence"
	}
	return ""
}

// PickBuilding matches the finished structure under the pointer to carried stock.
// Growth, trap contents and gate position do not change which item places it.
func (c *Camp) PickBuilding(i int) (int, bool) {
	if !c.Beach() || c.Hearts == 0 || i < 0 || i >= c.cellCount() {
		return 0, false
	}
	s := c.structure(i)
	var item Item
	switch {
	case c.fenced(i):
		item = FenceItem
	case s.Kind == "gate":
		item = GateItem
	case s.Kind == "box":
		item = CrabTrapItem
	case s.Kind == "store":
		item = FoodStoreItem
	case s.Kind == "chest" || c.ContainerAt(i) == WreckChest:
		item = WoodenChest
	case s.Kind == "pile":
		item = PileItem
	case s.Kind == "bed":
		item = Compost
	case s.Kind == "tree":
		item = TimberSapling
		if s.Active || c.Quantity(TimberSapling) == 0 {
			item = FedSapling
		}
		if c.Quantity(item) == 0 {
			item = TimberSapling
		}
	default:
		return 0, false
	}
	if c.Quantity(item) == 0 {
		return 0, false
	}
	return RecipeFor(item)
}
