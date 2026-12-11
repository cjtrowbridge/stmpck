package robinson

// Flood from the surf, treating even open gates as part of a camp perimeter.
// A castaway waiting behind a closed gate can still get a sprout outside it.
func (c *Camp) sproutWildFood() {
	var exposed [BeachRows * BeachWidth]bool
	var queue [BeachRows * BeachWidth]int
	end := 0
	add := func(tile int) {
		if !exposed[tile] && tile < (BeachRows-1)*BeachWidth && c.openSand(tile) && c.structure(tile).Kind != "gate" {
			exposed[tile] = true
			queue[end] = tile
			end++
		}
	}
	for tile := c.firstSand(); tile < c.firstSand()+BeachWidth; tile++ {
		add(tile)
	}
	for head := 0; head < end; head++ {
		for dir := 0; dir < 4; dir++ {
			add(c.Neighbor(queue[head], dir))
		}
	}
	// Reuse the flood queue to choose uniformly among dry, unoccupied sites.
	candidates := queue[:0]
	for _, tile := range queue[:end] {
		if tile == c.Player || tile == c.Rat || tile == c.Crab || float64(tile/BeachWidth) < HighWater(float64(tile%BeachWidth)+.5) || c.Terrain(tile) != "" || c.looseWood(tile) {
			continue
		}
		if _, grave := c.Graves[tile]; grave {
			continue
		}
		// Gathering reaches diagonally. Keep the plant out of reach from a
		// gate or a walkable tile on the sheltered side of a barrier.
		sheltered := false
		for y := tile/BeachWidth - 1; y <= tile/BeachWidth+1 && !sheltered; y++ {
			for x := max(0, tile%BeachWidth-1); x <= min(BeachWidth-1, tile%BeachWidth+1); x++ {
				near := y*BeachWidth + x
				if c.structure(near).Kind == "gate" || (!exposed[near] && c.openSand(near)) {
					sheltered = true
					break
				}
			}
		}
		if !sheltered {
			candidates = append(candidates, tile)
		}
	}
	if len(candidates) > 0 {
		tile := candidates[shoreHash(c.Wrack.Seed^uint32(c.Turn))%uint32(len(candidates))]
		c.putSite(tile, Structure{Kind: "wild", Seeds: 1, Yield: 1})
		c.Last = "A wild food plant sprouted on the beach"
	}
}
