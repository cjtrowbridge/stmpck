package robinson

const WaveSize = BeachWidth * 3
const (
	Established uint8 = iota // Includes real-time saves from before the planting introduction.
	AwaitPlant
	AwaitRaid
)

type CrabWave struct {
	// Tile plus one, zero after a capture or escape. Shows three ranks across the entire coast.
	Tiles          [WaveSize]uint16
	Action, Facing [WaveSize]uint8
	Opening        uint8
	SeedDrop       uint8
	Loot           [WaveSize]uint8 `json:",omitzero"`
	Foraging       bool
	Contact        [3]uint64 `json:",omitzero"`
	RaidBeds       []int     `json:",omitempty"`
}

func (w *CrabWave) Count() int {
	n := 0
	for _, t := range w.Tiles {
		if t != 0 {
			n++
		}
	}
	return n
}
func (c *Camp) waveAt(tile int) bool {
	if tile < 0 {
		return false
	}
	for n, t := range c.Wave.Tiles {
		if t == 0 {
			continue
		}
		at := int(t) - 1
		if at != tile && !c.Near(at, tile) {
			continue
		}
		x, y := c.WavePosition(n)
		if int(x)+int(y)*BeachWidth == tile {
			return true
		}
	}
	return false
}
func (w *CrabWave) valid() bool {
	for _, tile := range w.RaidBeds {
		if tile < 0 || tile >= BeachWidth*BeachRows {
			return false
		}
	}
	if w.Opening > AwaitRaid || w.SeedDrop > 3 {
		return false
	}
	for i, p := range w.Tiles {
		if w.Loot[i] > uint8(CrabMeat) || p == 0 && w.Loot[i] != 0 || p > BeachWidth*BeachRows || w.Facing[i] > 3 || w.Action[i] != Resting && w.Action[i] != Eating && w.Action[i] != Striking && w.Action[i] != Scuttling {
			return false
		}
	}
	return true
}
func (c *Camp) startWave() {
	w := &c.Wave
	w.Contact = [3]uint64{}
	w.Loot = [WaveSize]uint8{}
	w.Foraging = w.Opening == AwaitRaid
	if w.Foraging {
		w.RaidBeds = nil
		for i := 0; i < c.cellCount(); i++ {
			s := c.structure(i)
			if s.Kind == "bed" && (s.Due > 0 || s.Yield > 0) {
				w.RaidBeds = append(w.RaidBeds, i)
			}
		}
	}
	c.Blocked, c.Waited = false, false
	for i := range w.Tiles {
		w.Tiles[i] = uint16(i + 1)
		w.Facing[i] = 0
		w.Action[i] = Resting
	}
	c.WaveDue = c.Turn + 35
	c.Last = "Robber crabs crossing. watch out!"
}

type shoreDistances [BeachWidth * BeachRows]uint16

// One reverse breadth-first pass supplies a route for every crab. A second small
// field leads empty-clawed robbers to a nearby crop or stocked food store.
func (c *Camp) waveDistances(raid bool) shoreDistances {
	var dist shoreDistances
	var q [BeachWidth * BeachRows]int
	end := 0
	add := func(i int, d uint16) {
		if dist[i] == 0 && !c.wall(i) && !c.hull(i) && i != c.site(Wreck) && !c.structureBlocks(i) {
			dist[i] = d
			q[end] = i
			end++
		}
	}
	if raid {
		approach := func(bed int) {
			for dir := 0; dir < 4; dir++ {
				add(c.Neighbor(bed, dir), 1)
			}
		}
		if c.Wave.Opening == AwaitRaid {
			for _, bed := range c.Wave.RaidBeds {
				approach(bed)
			}
		} else if !c.Wave.Foraging {
			if c.Depot > 0 && (c.Stored.Fruit > 0 || c.Stored.Meat > 0) {
				approach(c.Depot - 1)
			}
			for tile, s := range c.Sites {
				if s.Kind == "wild" && s.Yield > 0 || s.Kind == "store" && s.Stock != nil && (s.Stock.Fruit > 0 || s.Stock.Meat > 0) {
					approach(tile)
				}
			}
		}
	} else {
		for i := BeachWidth * (BeachRows - 1); i < BeachWidth*BeachRows; i++ {
			add(i, 1)
		}
	}
	for head := 0; head < end; head++ {
		i := q[head]
		for dir := 0; dir < 4; dir++ {
			add(c.Neighbor(i, dir), dist[i]+1)
		}
	}
	return dist
}
func (c *Camp) tickWave() {
	w := &c.Wave
	if w.Count() == 0 {
		if w.Opening != AwaitPlant && c.Crab < 0 && c.Turn >= c.WaveDue {
			c.startWave()
		}
		return
	}
	route := c.waveDistances(false)
	var towardFood shoreDistances
	if w.Opening == AwaitRaid && len(w.RaidBeds) == 0 && c.site(Bed) >= 0 {
		w.RaidBeds = []int{c.site(Bed)}
	}
	if w.Opening == AwaitRaid || !w.Foraging && (c.BuiltFoodStore || len(c.Sites) > 0) {
		towardFood = c.waveDistances(true)
	}
	for n, encoded := range w.Tiles {
		if encoded == 0 {
			continue
		}
		at := int(encoded) - 1
		wasStriking := w.Action[n] == Striking
		w.Action[n] = Resting
		target := -1
		if at/BeachWidth == BeachRows-1 {
			w.Tiles[n] = 0
			w.Loot[n] = 0
			c.Escapes++
			continue
		}
		if target = c.eatSnared(at); target >= 0 {
			w.Action[n] = Eating
		} else if target = c.eatWildFruit(at); target >= 0 {
			w.Action[n] = Eating
		} else if c.Hearts > 0 && w.Opening == AwaitRaid {
			for j, bed := range w.RaidBeds {
				if c.Near(at, bed) {
					s := c.structure(bed)
					s.Yield, s.Due, s.Seeds = 0, 0, 3
					c.putSite(bed, s)
					w.RaidBeds = append(w.RaidBeds[:j], w.RaidBeds[j+1:]...)
					if len(w.RaidBeds) == 0 {
						w.RaidBeds = nil
						w.Opening = Established
					}
					c.Last = "Crabs stripped the bed and left seeds"
					target = bed
					break
				}
			}
		} else if c.Hearts > 0 && !w.Foraging && w.Loot[n] == 0 {
			if !wasStriking && w.Contact[n/64]&(1<<uint(n%64)) != 0 {
				target = c.Player
				w.Action[n] = Striking
			} else {
				target = c.robNearby(n, at)
			}
		}
		if target >= 0 {
			pose := ActorPose{Facing: w.Facing[n]}
			pose.start(at, target, BeachWidth, Eating)
			w.Facing[n] = pose.Facing
			if w.Action[n] != Striking {
				w.Action[n] = Eating
			}
			if c.Hearts == 0 {
				return
			}
			continue
		}
		// A few crabs stop briefly. The ranks break up as they cross the beach.
		if (c.Turn+n)%9 == 0 {
			continue
		}
		if ahead := at + BeachWidth; ahead < BeachWidth*BeachRows && c.wall(ahead) && !c.Blocked {
			c.Blocked = true
			c.Learned = min(3, c.Learned+1)
			if c.Learned == 1 {
				continue
			}
		}
		if c.Learned >= 2 && c.SawGate && !c.Waited && c.nearClosedGate(at) {
			c.Waited = true
			continue
		}
		path := &route
		if c.Hearts > 0 && w.Loot[n] == 0 && (w.Opening == AwaitRaid || !w.Foraging) && towardFood[at] > 0 && towardFood[at] <= 10 {
			path = &towardFood
		}
		next := c.waveStep(at, path)
		if next == at {
			continue
		}
		if c.capture(next, 1) {
			w.Tiles[n] = 0
			w.Loot[n] = 0
			continue
		}
		pose := ActorPose{Facing: w.Facing[n]}
		pose.start(at, next, BeachWidth, Scuttling)
		w.Tiles[n] = uint16(next + 1)
		w.Facing[n] = pose.Facing
		w.Action[n] = Scuttling
	}
	if w.Count() == 0 {
		c.sproutWildFood()
	}
}

// WavePose reconstructs the current subsecond pose from the shared saved clock.
func (c *Camp) WavePose(n int) ActorPose {
	a := c.Wave.Action[n]
	p := ActorPose{Facing: c.Wave.Facing[n], Action: a}
	if c.Frame < int(poseFrames[a]) {
		p.Remaining = poseFrames[a] - uint8(c.Frame)
	} else {
		p.Action = Resting
	}
	return p
}

// Zero means empty claws. The food item IDs also identify the carried sprite.
func takeFood(stock *Inventory) uint8 {
	for _, item := range [...]Item{Fruit, CrabMeat} {
		if stock.Quantity(item) > 0 {
			*stock.count(item)--
			return uint8(item)
		}
	}
	return 0
}
func (c *Camp) robNearby(n, at int) int {
	for dir := 0; dir < 4; dir++ {
		tile := c.Neighbor(at, dir)
		if tile == at {
			continue
		}
		s := c.structure(tile)
		var loot uint8
		if s.Kind == "bed" && s.Yield > 0 {
			s.Yield--
			c.putSite(tile, s)
			loot = uint8(Fruit)
		} else if k := c.ContainerAt(tile); k != NoContainer {
			loot = takeFood(c.Stock(k))
		}
		if loot != 0 {
			c.Wave.Loot[n] = loot
			c.Last = "Robber crab stole " + Items[loot].Name
			return tile
		}
	}
	return -1
}
