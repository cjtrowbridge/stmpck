package robinson

const ForestPath = (BeachRows-1)*BeachWidth + BeachWidth/2
const FoodGoal = 100

var binFeeds = [...]struct {
	action string
	item   Item
}{
	{"Compost wood", Timber}, {"Compost crab", CrabMeat}, {"Compost pirate remains", PirateRemains},
}

func (c *Camp) StoredFood() int {
	n := 0
	if c.Depot > 0 {
		n = c.Stored.Fruit + c.Stored.Meat
	}
	for _, s := range c.Sites {
		if s.Kind == "store" && s.Stock != nil {
			n += s.Stock.Fruit + s.Stock.Meat
		}
	}
	return n
}
func (c *Camp) checkStores() {
	if c.Beach() && c.Planted && c.BuiltFoodStore && !c.ForestOpen && c.StoredFood() >= FoodGoal {
		c.ForestOpen = true
		c.Last = "A path opened at the center of the forest edge"
	}
}
func (c *Camp) isForestPath(i int) bool { return c.Beach() && c.ForestOpen && i == ForestPath }
func (c *Camp) arriveForest() {
	c.Player = ForestPath
	if !c.Journeyed {
		c.Journeyed = true
		c.IslandMap = true
		c.IslandAt = 0
		c.FormationPage = 1
		c.ChoosingSeed = true
		c.LeftLanding = false
		c.Last = "Forest reached · shore level complete"
	}
}
