package robinson

const BuildDuration = 60 // active simulation frames per item
type BuildOrder struct {
	Item  Item
	Count int
}

// Ingredients are paid up front. A finished job waits if the pack fills.
func (c *Camp) QueueBuild(item Item, limit int) int {
	if limit <= 0 || c.CraftIssue(item) != "" {
		return 0
	}
	index, _ := RecipeFor(item)
	b := Blueprints[index]
	n := min(limit, c.Quantity(b.Ingredient))
	if b.Extra != ItemCount {
		n = min(n, c.Quantity(b.Extra))
		*c.count(b.Extra) -= n
	}
	*c.count(b.Ingredient) -= n
	last := len(c.Orders) - 1
	if last >= 0 && c.Orders[last].Item == item {
		c.Orders[last].Count += n
	} else {
		c.Orders = append(c.Orders, BuildOrder{item, n})
	}
	return n
}
func (c *Camp) tickBuild() bool {
	if len(c.Orders) == 0 {
		return false
	}
	c.BuildFrames = min(BuildDuration, c.BuildFrames+1)
	if c.BuildFrames < BuildDuration {
		return false
	}
	job := &c.Orders[0]
	if c.room(job.Item, PackSlots) == 0 {
		return false
	}
	*c.count(job.Item)++
	c.BuildFrames = 0
	job.Count--
	if job.Count == 0 {
		c.Orders = c.Orders[1:]
		if len(c.Orders) == 0 {
			c.Orders = nil
		}
	}
	return true
}
func (c *Camp) validOrders() bool {
	if c.BuildFrames < 0 || c.BuildFrames > BuildDuration || len(c.Orders) == 0 && c.BuildFrames != 0 {
		return false
	}
	for _, job := range c.Orders {
		n, ok := RecipeFor(job.Item)
		if !c.Beach() || !ok || Blueprints[n].Ingredient == ItemCount || job.Count <= 0 {
			return false
		}
	}
	return true
}
