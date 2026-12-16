package play

import "math/bits"

// Connect3 advances one visible step at a time. A save includes the in-flight
// step, so a restored cascade consumes the same random stream exactly once.
type Connect3 struct {
	Cells              [64]uint8
	RNG                RNG
	Total              uint64
	Chain              int
	Selected, From, To int
	Phase, Delay       int
	Fall               [64]uint8
}

const (
	Ready3 = iota
	Swapping
	Returning
	Clearing
	Falling
	Shuffling
)

func NewConnect3(seed uint64) Connect3 {
	c := Connect3{RNG: RNG(seed), Selected: -1}
	c.deal()
	return c
}

func (c *Connect3) deal() {
	for range 12 {
		for i := range c.Cells {
			v := uint8(c.RNG.Next(6))
			for (i%8 >= 2 && c.Cells[i-1] == v && c.Cells[i-2] == v) || (i >= 16 && c.Cells[i-8] == v && c.Cells[i-16] == v) {
				v = (v + 1) % 6
			}
			c.Cells[i] = v
		}
		if _, _, ok := c.Move(); ok {
			return
		}
	}
	// A known playable top corner with no lines elsewhere.
	for i := range c.Cells {
		c.Cells[i] = uint8((i + i/8) % 6)
	}
	c.Cells[2], c.Cells[9] = 0, 0
}

func (c *Connect3) Matches() uint64 {
	var marked uint64
	for i, v := range c.Cells {
		if i%8 < 6 && v == c.Cells[i+1] && v == c.Cells[i+2] {
			marked |= 7 << i
		}
		if i < 48 && v == c.Cells[i+8] && v == c.Cells[i+16] {
			marked |= 0x10101 << i
		}
	}
	return marked
}

func adjacent3(a, b int) bool {
	return a >= 0 && b >= 0 && a < 64 && b < 64 && (a+8 == b || a-8 == b || a/8 == b/8 && (a+1 == b || a-1 == b))
}

func (c *Connect3) Move() (int, int, bool) {
	for a := range c.Cells {
		for _, b := range []int{a + 1, a + 8} {
			if !adjacent3(a, b) || c.Cells[a] == c.Cells[b] {
				continue
			}
			c.Cells[a], c.Cells[b] = c.Cells[b], c.Cells[a]
			ok := c.Matches() != 0
			c.Cells[a], c.Cells[b] = c.Cells[b], c.Cells[a]
			if ok {
				return a, b, true
			}
		}
	}
	return 0, 0, false
}

func (c *Connect3) Choose(i int) {
	if c.Phase != Ready3 || i < 0 || i >= 64 {
		return
	}
	if c.Selected == i {
		c.Selected = -1
		return
	}
	if !c.Swap(c.Selected, i) {
		c.Selected = i
	}
}

func (c *Connect3) Swap(a, b int) bool {
	if c.Phase != Ready3 || !adjacent3(a, b) {
		return false
	}
	c.From, c.To, c.Selected = a, b, -1
	c.Phase, c.Delay = Swapping, 9
	return true
}

func (c *Connect3) refill(mask uint64) {
	for x := range 8 {
		dest := 56 + x
		for src := dest; src >= 0; src -= 8 {
			if mask&(1<<src) != 0 {
				continue
			}
			c.Cells[dest] = c.Cells[src]
			c.Fall[dest] = uint8((dest - src) / 8)
			dest -= 8
		}
		n := (dest + 8 - x) / 8
		for ; dest >= 0; dest -= 8 {
			c.Cells[dest] = uint8(c.RNG.Next(6))
			c.Fall[dest] = uint8(n)
		}
	}
}

func (c *Connect3) shuffle() {
	for range 24 {
		for i := 63; i > 0; i-- {
			j := c.RNG.Next(i + 1)
			c.Cells[i], c.Cells[j] = c.Cells[j], c.Cells[i]
		}
		if c.Matches() == 0 {
			if _, _, ok := c.Move(); ok {
				return
			}
		}
	}
	c.deal()
}

func (c *Connect3) Tick() {
	if c.Phase == Ready3 {
		return
	}
	c.Delay--
	if c.Delay > 0 {
		return
	}
	switch c.Phase {
	case Swapping, Returning:
		a, b := c.From, c.To
		c.Cells[a], c.Cells[b] = c.Cells[b], c.Cells[a]
		if c.Phase == Returning {
			c.Phase = Ready3
			return
		}
		if c.Matches() == 0 {
			c.Phase, c.Delay = Returning, 9
			return
		}
		c.Chain = 0
	case Clearing:
		mask := c.Matches()
		c.Total += uint64(bits.OnesCount64(mask))
		c.refill(mask)
		c.Phase, c.Delay = Falling, 15
		return
	case Falling:
		if c.Matches() == 0 {
			c.Phase = Ready3
			if _, _, ok := c.Move(); !ok {
				c.shuffle()
				c.Phase, c.Delay = Shuffling, 22
			}
			return
		}
	case Shuffling:
		c.Phase = Ready3
		return
	}
	c.Chain++
	c.Phase, c.Delay = Clearing, 14
}

func (c *Connect3) Valid() bool {
	if c.Phase < Ready3 || c.Phase > Shuffling || c.Delay < 0 || c.Delay > 22 || (c.Delay == 0) != (c.Phase == Ready3) || c.Selected < -1 || c.Selected >= 64 || c.Chain < 0 || c.Chain >= 1<<30 || c.Phase != Ready3 && c.Selected != -1 {
		return false
	}
	for i, v := range c.Cells {
		if v >= 6 || c.Fall[i] > 8 {
			return false
		}
	}
	switch c.Phase {
	case Swapping, Returning:
		return c.Delay <= 9 && adjacent3(c.From, c.To) && c.Matches() == 0
	case Clearing:
		return c.Chain > 0 && c.Matches() != 0 && c.Delay <= 14
	case Falling:
		return c.Delay <= 15
	default:
		_, _, ok := c.Move()
		return ok && c.Matches() == 0
	}
}
