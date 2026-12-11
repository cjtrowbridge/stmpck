package robinson

import "math"

// The cell identifies the construction grid underfoot. The offset is the
// castaway's saved displacement from its center, in tile units.
func (c *Camp) Position() (float64, float64) {
	return float64(c.Player%c.Cols()) + .5 + c.OffsetX, float64(c.Player/c.Cols()) + .5 + c.OffsetY
}
func (c *Camp) Walk(dx, dy float64) bool {
	if !c.Beach() || c.Hearts == 0 || dx == 0 && dy == 0 {
		return false
	}
	length := math.Hypot(dx, dy)
	dx, dy = dx/(length*12), dy/(length*12)
	x, y := c.Position()
	walkable := func(x, y float64) bool {
		if x < .13 || x > BeachWidth-.13 || y < 3 || y >= BeachRows-.13 {
			return false
		}
		at := int(y)*BeachWidth + int(x)
		return at == c.Player || c.openSand(at)
	}
	nx, ny := x, y
	if walkable(x+dx, y) {
		nx += dx
	}
	if walkable(nx, y+dy) {
		ny += dy
	}
	if nx == x && ny == y {
		return false
	}
	c.Player = int(ny)*BeachWidth + int(nx)
	if c.isForestPath(c.Player) {
		c.arriveForest()
	}
	c.OffsetX = nx - math.Floor(nx) - .5
	c.OffsetY = ny - math.Floor(ny) - .5
	c.Destination = 0
	c.LootOnArrival = false
	face := 0
	if math.Abs(dx) > math.Abs(dy) {
		if dx < 0 {
			face = 1
		} else {
			face = 3
		}
	} else if dy < 0 {
		face = 2
	}
	if c.CastawayPose.Action != Walking || c.CastawayPose.Remaining <= 1 {
		c.CastawayPose.Remaining = poseFrames[Walking]
	}
	c.CastawayPose.Action = Walking
	c.CastawayPose.Facing = uint8(face)
	return true
}
func (c *Camp) validMotion() bool {
	if !(math.Abs(c.OffsetX) <= .5 && math.Abs(c.OffsetY) <= .5) || c.RespawnFrames < 0 || c.RespawnFrames > 600 || c.RespawnFrames > 0 && c.Hearts != 0 || c.RatFrom < 0 || c.RatFrom > c.cellCount() {
		return false
	}
	for i, v := range c.Graves {
		if i < 0 || i >= c.cellCount() {
			return false
		}
		for j := Item(0); j < ItemCount; j++ {
			if v.Quantity(j) < 0 {
				return false
			}
		}
	}
	return true
}
func (c *Camp) dropPack() {
	if c.Graves == nil {
		c.Graves = make(map[int]Inventory)
	}
	v := c.Graves[c.Player]
	for i := Item(0); i < ItemCount; i++ {
		*v.count(i) += c.Inventory.Quantity(i)
	}
	c.Graves[c.Player] = v
	c.Inventory = Inventory{}
	c.Destination = 0
	c.LootOnArrival = false
	c.RespawnFrames = 600
	c.CastawayPose = ActorPose{}
}
func (c *Camp) canLootGrave(i int) bool {
	_, ok := c.Graves[i]
	return ok && (i == c.Player || c.Beside(i))
}
func (c *Camp) RecoverPack(i int) bool {
	if c.Hearts == 0 || !c.canLootGrave(i) {
		return false
	}
	v := c.Graves[i]
	before := v
	for j := Item(0); j < ItemCount; j++ {
		n := min(c.room(j, PackSlots), v.Quantity(j))
		*c.Inventory.count(j) += n
		*v.count(j) -= n
	}
	if v.Used() == 0 {
		delete(c.Graves, i)
		if len(c.Graves) == 0 {
			c.Graves = nil
		}
	} else {
		c.Graves[i] = v
	}
	if before != v || v.Used() == 0 {
		c.Last = "Recovered dropped pack"
		return true
	}
	return false
}

// The ship may have accumulated 128 slots before the tide. Land excess cargo
// in another chest, nearest to the wreck, so every stack remains accessible.
func (c *Camp) splitCargo() {
	if c.Cargo.Used() <= PackSlots {
		return
	}
	for d := 1; d < BeachWidth+BeachRows; d++ {
		for i := 3 * BeachWidth; i < BeachWidth*(BeachRows-1); i++ {
			if abs(i%BeachWidth-BeachWreck%BeachWidth)+abs(i/BeachWidth-BeachWreck/BeachWidth) != d || i == c.Player || c.Terrain(i) != "" {
				continue
			}
			var overflow Inventory
			for j := Item(0); j < ItemCount && c.Cargo.Used() > PackSlots; j++ {
				n := min(c.Cargo.Quantity(j), (c.Cargo.Used()-PackSlots)*Items[j].Limit)
				*overflow.count(j) += n
				*c.Cargo.count(j) -= n
			}
			c.putSite(i, Structure{Kind: "chest", Stock: &overflow})
			return
		}
	}
}

// Moving wildlife follows waypoints through open ground. Off-center waypoints
// and the saved simulation phase describe its position between decisions.
func (c *Camp) animalPosition(tile, from, id int) (float64, float64) {
	point := func(i int) (float64, float64) {
		h := shoreHash(uint32(id+1)*8191 + uint32(i))
		return float64(i%BeachWidth) + .24 + float64(h&255)/490, float64(i/BeachWidth) + .24 + float64((h>>8)&255)/490
	}
	x, y := point(tile)
	if from >= 0 && c.Near(from, tile) {
		a, b := point(from)
		t := float64(c.Frame) / 60
		return a + (x-a)*t, b + (y-b)*t
	}
	return x, y
}
func (c *Camp) WavePosition(n int) (float64, float64) {
	at := int(c.Wave.Tiles[n]) - 1
	from := -1
	if c.Wave.Action[n] == Scuttling {
		from = at + [...]int{-BeachWidth, 1, BeachWidth, -1}[c.Wave.Facing[n]]
	}
	return c.animalPosition(at, from, n)
}
func (c *Camp) RatPosition() (float64, float64) {
	return c.animalPosition(c.Rat, c.RatFrom-1, WaveSize)
}

// Track is the solo crab's last waypoint in earlier beach saves.
func (c *Camp) CrabPosition() (float64, float64) {
	from := -1
	if c.CrabPose.Action == Scuttling {
		from = c.Track
		x, y := c.animalPosition(c.Crab, -1, WaveSize+1)
		if c.Near(from, c.Crab) {
			a, b := c.animalPosition(from, -1, WaveSize+1)
			t := c.CrabPose.Progress()
			return a + (x-a)*t, b + (y-b)*t
		}
		return x, y
	}
	return c.animalPosition(c.Crab, -1, WaveSize+1)
}
func (c *Camp) biteRange(tile int) bool {
	if !c.Beach() {
		return c.Near(tile, c.Player)
	}
	x, y := c.animalPosition(tile, -1, WaveSize+1)
	px, py := c.Position()
	return math.Hypot(x-px, y-py) <= 1.2
}
