package robinson

import (
	"fmt"
	"math/rand/v2"
)

// Only a partially mined boulder needs a saved deposit. An untouched tile always
// generates the same yield, independent of visit order, tides or reloading.
type oreDeposit [Coal + 1 - StoneOre]uint8

func (c *Camp) depositAt(tile int) oreDeposit {
	if left, ok := c.OreLeft[tile]; ok {
		return left
	}
	rng := rand.New(rand.NewPCG(uint64(c.Wrack.Seed), uint64(tile)))
	var deposit oreDeposit
	for range 40 + rng.IntN(11) {
		item := StoneOre
		// 54 of 60 outcomes are stone. Each remaining outcome is one material.
		if roll := rng.IntN(60); roll >= 54 {
			item = IronOre + Item(roll-54)
		}
		deposit[item-StoneOre]++
	}
	return deposit
}
func (c *Camp) canMine(tile int) bool {
	for i, n := range c.depositAt(tile) {
		if n > 0 && c.room(StoneOre+Item(i), PackSlots) > 0 {
			return true
		}
	}
	return false
}
func (c *Camp) mineBoulder(tile int) {
	left := c.depositAt(tile)
	taken, remaining := 0, 0
	for i, n := range left {
		if n == 0 {
			continue
		}
		item := StoneOre + Item(i)
		amount := min(int(n), c.room(item, PackSlots))
		*c.count(item) += amount
		left[i] -= uint8(amount)
		taken += amount
		remaining += int(left[i])
	}
	if remaining > 0 {
		if c.OreLeft == nil {
			c.OreLeft = make(map[int]oreDeposit)
		}
		c.OreLeft[tile] = left
		c.Last = fmt.Sprintf("Mined %d units · %d still in boulder", taken, remaining)
		return
	}
	delete(c.OreLeft, tile)
	if len(c.OreLeft) == 0 {
		c.OreLeft = nil
	}
	rocks := *c.Rocks
	rocks[tile/64] &^= 1 << uint(tile%64)
	c.Rocks = &rocks
	c.Last = fmt.Sprintf("Mined %d units", taken)
}
func (c *Camp) validOre() bool {
	for _, n := range c.Minerals {
		if n < 0 || n > PackSlots*100 {
			return false
		}
	}
	for tile, left := range c.OreLeft {
		if !c.Rock(tile) {
			return false
		}
		total := 0
		for _, n := range left {
			total += int(n)
		}
		if total < 1 || total >= 50 {
			return false
		}
	}
	return true
}
