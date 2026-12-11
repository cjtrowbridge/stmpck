package robinson

// Beside is the working area around the player. Movement and enemy contact use Near.
func (c *Camp) Beside(i int) bool {
	return i >= 0 && i < c.cellCount() && i != c.Player && abs(i%c.Cols()-c.Player%c.Cols()) <= 1 && abs(i/c.Cols()-c.Player/c.Cols()) <= 1
}

type Blueprint struct {
	Action, Name, Art, Section, Cost, Description string
	Tab                                           int
}

var Blueprints = []Blueprint{
	{"Build fence", "Fence", "fence", "Barriers", "1 timber", "Blocks a route through camp.", 0},
	{"Build gate", "Gate", "gate", "Barriers", "1 timber", "Open for passage. Close to block the route.", 0},
	{"Set box", "Bait box", "box", "Traps & snares", "1 bait", "Traps a crab for meat. Cook it to heal injuries or compost it for a larger fruit harvest.", 0},
	{"Place chest", "Wooden chest", "salvage-crate", "Storage & processing", "1 chest or timber", "Holds 64 slots. Empty it to pick it up and place it elsewhere.", 1},
	{"Build store", "Food store", "store", "Storage & processing", "1 timber", "Stores supplies in 64 slots. Crabs can raid stored fruit.", 1},
	{"Compost crab", "Compost pile", "pile", "Storage & processing", "1 meat", "Turns crab meat into compost. A maturing pile attracts rats.", 1},
	{"Sow fruit", "Fruit bed", "crop", "Planting", "1 seed", "Grows fruit to eat or plant.", 1},
	{"Plant + feed", "Fed sapling", "sprout", "Planting", "Fruit + compost", "Grows timber faster and unlocks the nursery.", 1},
	{"Plant tree", "Timber tree", "tree", "Planting", "1 fruit", "Yields two timber when fully grown.", 1},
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
		case "Lift chest", "Collect seeds", "Gather timber", "Gather driftwood", "Harvest", "Collect", "Cut timber", "Take compost", "Move box", "Reclaim fence", "Reclaim gate", "Reclaim store", "Lift bed", "Lift sapling", "Lift compost pile":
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
		if s.Yield > 0 || s.Seeds > 0 || c.Wave.Opening == AwaitRaid || s.Due > 0 && c.room(Seeds, PackSlots) == 0 {
			return ""
		}
		if s.Active && c.room(Compost, PackSlots) == 0 {
			return ""
		}
		if s.Active && s.Due > 0 {
			pack := c.Inventory
			pack.Seed++
			if pack.room(Compost, PackSlots) == 0 {
				return ""
			}
		}
		return "Lift bed"
	case "tree":
		if s.Due > c.Turn && c.room(Fruit, PackSlots) > 0 {
			return "Lift sapling"
		}
	case "pile":
		if s.Due > c.Turn && c.room(CrabMeat, PackSlots) > 0 {
			return "Lift compost pile"
		}
	}
	if c.fenced(i) && c.room(Timber, PackSlots) > 0 {
		return "Reclaim fence"
	}
	return ""
}
