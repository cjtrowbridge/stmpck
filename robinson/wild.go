package robinson

// Pick from the castaway's walkable beach once the last crab leaves.
// The shore seed and simulation clock keep the choice stable across reloads.
func (c *Camp) sproutWildFood() {
	var seen [BeachRows * BeachWidth]bool
	var queue [BeachRows * BeachWidth]int
	queue[0] = c.Player
	seen[c.Player] = true
	end := 1
	for head := 0; head < end; head++ {
		for dir := 0; dir < 4; dir++ {
			tile := c.Neighbor(queue[head], dir)
			if !seen[tile] && c.openSand(tile) {
				seen[tile] = true
				queue[end] = tile
				end++
			}
		}
	}
	start := int(shoreHash(c.Wrack.Seed^uint32(c.Turn)) % uint32(end))
	for offset := 0; offset < end; offset++ {
		tile := queue[(start+offset)%end]
		if tile == c.Player || tile == c.Rat || tile == c.Crab || float64(tile/BeachWidth) < HighWater(float64(tile%BeachWidth)+.5) || c.Terrain(tile) != "" || c.looseWood(tile) {
			continue
		}
		if _, grave := c.Graves[tile]; grave {
			continue
		}
		c.putSite(tile, Structure{Kind: "wild", Seeds: 1, Yield: 1})
		c.Last = "A wild food plant sprouted on the beach"
		return
	}
}
