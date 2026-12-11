package robinson

const crabContactRadius = .78

const rockWords = (BeachWidth*BeachRows + 63) / 64

func (c *Camp) Rock(i int) bool {
	return c.Rocks != nil && i >= 0 && i < BeachWidth*BeachRows && c.Rocks[i/64]&(1<<uint(i%64)) != 0
}

// Separate outcrops leave connected passages between them. Their backs face
// the incoming wave. The dry pocket on the inland side has a walk-in entrance.
func (c *Camp) seedRocks() {
	c.Rocks = new([rockWords]uint64)
	var occupied [BeachWidth * BeachRows]bool
	for n, t := range c.Wave.Tiles {
		at := int(t) - 1
		if at < 0 || at >= len(occupied) {
			continue
		}
		occupied[at] = true
		if c.Wave.Action[n] == Scuttling && c.Wave.Facing[n] < 4 {
			from := at + [...]int{-BeachWidth, 1, BeachWidth, -1}[c.Wave.Facing[n]]
			if c.Near(at, from) {
				occupied[from] = true
			}
		}
	}
	for band := 0; band < 3; band++ {
		for lane := 0; lane < 5; lane++ {
			h := shoreHash(c.Wrack.Seed + uint32(7117+lane+band*5))
			x := 2 + lane*9 + int(h%4)
			y := 7 + band*6 + int((h>>8)%3)
			at := y*BeachWidth + x
			offsets := []int{-1, 0, 1, BeachWidth - 1, BeachWidth + 1}
			switch (h >> 16) % 3 {
			case 0:
				offsets = append(offsets, 2, 2*BeachWidth-1)
			case 1:
				offsets = append(offsets, -2, 2*BeachWidth+1)
			}
			// Some formations have a detached stone inland of a flank.
			if h&8 != 0 {
				offsets = append(offsets, 3*BeachWidth+2)
			}
			for _, offset := range offsets {
				i := at + offset
				if i == c.Player || c.structure(i).Kind != "" || c.fenced(i) || i == c.Crab || i == c.Rat || i == c.Track || occupied[i] || i == c.RatFrom-1 || i == c.Destination-1 {
					continue
				}
				if _, ok := c.Graves[i]; ok {
					continue
				}
				c.Rocks[i/64] |= 1 << uint(i%64)
			}
		}
	}
}

func (c *Camp) MaxHearts() int {
	if c.Beach() {
		return 5
	}
	return 3
}
func (c *Camp) HealthUnits() int {
	n := 2 * c.Hearts
	if c.HalfHeart {
		n--
	}
	return n
}
func (c *Camp) setHealth(units int) { c.Hearts = (units + 1) / 2; c.HalfHeart = units%2 != 0 }
func (c *Camp) hit()                { c.setHealth(max(0, c.HealthUnits()-1)); c.Last = "Crab strike" }
func (c *Camp) heal(hearts int)     { c.setHealth(min(c.MaxHearts()*2, c.HealthUnits()+2*hearts)) }

// Track entry and exit independently for each crab so holding contact doesn't
// charge damage every frame. A new crab reaching the player is a separate hit.
func (c *Camp) waveContacts() bool {
	w := &c.Wave

	px, py := c.Position()
	hit := false
	for n, t := range w.Tiles {
		at := int(t) - 1
		mask := uint64(1) << uint(n%64)
		word := &w.Contact[n/64]
		if t != 0 && abs(at%BeachWidth-c.Player%BeachWidth) <= 2 && abs(at/BeachWidth-c.Player/BeachWidth) <= 2 {
			x, y := c.WavePosition(n)
			if (x-px)*(x-px)+(y-py)*(y-py) <= crabContactRadius*crabContactRadius {
				if *word&mask == 0 {
					*word |= mask
					c.hit()
					if !w.Foraging && w.Loot[n] == 0 {
						if loot := takeFood(&c.Inventory); loot != 0 {
							w.Loot[n] = loot
							c.Last = "Robber crab stole " + Items[loot].Name + " from your inventory"
						}
					}
					hit = true
					if c.Hearts == 0 {
						break
					}
				}
				continue
			}
		}
		*word &^= mask
	}
	return hit
}

func (c *Camp) waveStep(at int, path *shoreDistances) int {
	next := at
	for _, dir := range [...]int{3, 0, 2, 1} {
		v := c.Neighbor(at, dir)
		if path[v] != 0 && (path[next] == 0 || path[v] < path[next]) {
			next = v
		}
	}
	return next
}

// Only inspect the route field when a hostile crab is within two tile lengths.
// The current destination and its next steps use the same tie-break as movement.
func (c *Camp) InEnemyPath() bool {
	if !c.Beach() || c.Hearts == 0 {
		return false
	}
	px, py := c.Position()
	near := func(x, y float64) bool { return (x-px)*(x-px)+(y-py)*(y-py) <= 4 }
	// Compare the player's body with the actual sub-tile segments. A player
	// standing at a grid edge can be hit by a crab in the adjoining lane.
	crosses := func(x, y float64, at, id int, radius float64, next func(int) int) bool {
		for i := 0; i < 3; i++ {
			ex, ey := c.animalPosition(at, -1, id)
			dx, dy := ex-x, ey-y
			t := 0.
			if length := dx*dx + dy*dy; length > 0 {
				t = max(0., min(1., ((px-x)*dx+(py-y)*dy)/length))
			}
			gapX, gapY := x+t*dx-px, y+t*dy-py
			if gapX*gapX+gapY*gapY <= radius*radius {
				return true
			}
			if i == 2 {
				break
			}
			waypoint := next(at)
			if waypoint == at {
				break
			}
			x, y, at = ex, ey, waypoint
		}
		return false
	}
	if c.Crab >= 0 {
		x, y := c.CrabPosition()
		if near(x, y) && crosses(x, y, c.Crab, WaveSize+1, 1.2, func(at int) int { return c.step(at, func(v int) bool { return v >= BeachWidth*(BeachRows-1) }) }) {
			return true
		}
	}
	if c.Rat >= 0 {
		x, y := c.RatPosition()
		if near(x, y) && crosses(x, y, c.Rat, WaveSize, crabContactRadius, c.ratStep) {
			return true
		}
	}
	var route, crops shoreDistances
	ready := false
	for n, v := range c.Wave.Tiles {
		at := int(v) - 1
		if v == 0 || abs(at%BeachWidth-c.Player%BeachWidth) > 3 || abs(at/BeachWidth-c.Player/BeachWidth) > 3 {
			continue
		}
		x, y := c.WavePosition(n)
		if !near(x, y) {
			continue
		}
		if crosses(x, y, at, n, crabContactRadius, func(tile int) int {
			if !ready {
				route = c.waveDistances(false)
				if c.Wave.Opening == AwaitRaid || !c.Wave.Foraging && c.BuiltFoodStore {
					crops = c.waveDistances(true)
				}
				ready = true
			}
			if c.Wave.Loot[n] == 0 && crops[tile] > 0 && crops[tile] <= 10 {
				return c.waveStep(tile, &crops)
			}
			return c.waveStep(tile, &route)
		}) {
			return true
		}
	}
	return false
}
