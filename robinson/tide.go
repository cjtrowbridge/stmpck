package robinson

import "math"

const TideSeconds = 300
const WoodVariants = 50
const (
	Empty uint8 = iota
	Floating
	Stranded
	Outgoing
)

type ShorePiece struct{ State, Variant uint8 }
type Wrack struct {
	BrokeAt   int       // Simulation second of the first high tide experienced by this wreck.
	Collected [2]uint64 // Forest branches and wreck planks, stable across tides.
	Seed      uint32
	Pieces    [15]ShorePiece
}

func shoreHash(n uint32) uint32 {
	n ^= n >> 16
	n *= 0x7feb352d
	n ^= n >> 15
	n *= 0x846ca68b
	return n ^ (n >> 16)
}
func (c *Camp) InitTide(seed uint64) {
	if !c.Beach() {
		return
	}
	c.Wrack = Wrack{Seed: uint32(seed) ^ uint32(seed>>32)}
	if c.Wrack.Seed == 0 {
		c.Wrack.Seed = 1
	}
	c.seedRocks()
	for i := range c.Wrack.Pieces {
		h := c.pieceHash(i)
		state := uint8(Floating)
		if h%3 != 0 {
			state = Stranded
		} else if c.Turn%TideSeconds >= TideSeconds/2 {
			state = Outgoing
		}
		c.Wrack.Pieces[i] = ShorePiece{state, uint8((h >> 8) % WoodVariants)}
	}
}
func (c *Camp) pieceHash(i int) uint32 {
	return shoreHash(c.Wrack.Seed + uint32(i)*971 + uint32(c.Turn/TideSeconds)*100003)
}
func (c *Camp) changeTide() {
	switch c.Turn % TideSeconds {
	case TideSeconds / 2:
		if c.Wrack.BrokeAt == 0 {
			c.Wrack.BrokeAt = c.Turn
			c.splitCargo()
			c.Last = "High tide broke up the wreck"
		}
		for i, p := range c.Wrack.Pieces {
			if p.State == Empty {
				continue
			}
			state := uint8(Stranded)
			if c.pieceHash(i)%4 == 0 {
				state = Outgoing
			}
			c.Wrack.Pieces[i].State = state
		}
	case 0:
		for i, p := range c.Wrack.Pieces {
			if p.State != Stranded {
				c.Wrack.Pieces[i] = ShorePiece{Floating, uint8((c.pieceHash(i) >> 8) % WoodVariants)}
			}
		}
	}
}
func HighWater(x float64) float64 {
	return 5.68 + .26*math.Sin(x*.43) + .12*math.Sin(x*1.27) + .045*math.Cos(x*3.1)
}

// TideLevel runs low to high to low over five minutes of simulation time.
func (c *Camp) TideLevel() float64 {
	t := float64(c.Turn%TideSeconds) + float64(c.Frame)/60
	return .5 - .5*math.Cos(2*math.Pi*t/TideSeconds)
}
func (c *Camp) Surf(x float64) float64 {
	t := float64(c.Turn%60) + float64(c.Frame)/60
	return .10*math.Sin(t*math.Pi/2+x*.32) + .045*math.Sin(t*math.Pi/3-x*.54)
}

// The foam band is the visible edge of the sea, in world rows.
func (c *Camp) Waterline(x float64, animate bool) float64 {
	lap := 0.
	if animate {
		lap = c.Surf(x)
	}
	return HighWater(x) - 3.5*(1-c.TideLevel()) + (3.47 - 3.93) + lap
}
func (c *Camp) anchor(i int) (float64, float64) {
	h := shoreHash(c.Wrack.Seed + uint32(i)*829)
	x := float64(3*i) + .65 + float64(h%170)/100
	return x, HighWater(x) - .08 - float64((h>>9)%18)/100
}
func (c *Camp) PiecePosition(i int, animate bool) (x, y, angle float64) {
	p := c.Wrack.Pieces[i]
	x, y = c.anchor(i)
	angle = (float64(p.Variant%9) - 4) * .09
	if p.State == Stranded {
		return
	}
	level := c.TideLevel()
	shore := x
	x += (1 - level) * .6 * math.Sin(float64(i))
	y -= (1 - level) * (6.9 + float64(p.Variant%4)*.25)
	if animate {
		bob := c.Surf(shore)
		y += bob
		x += bob * .7
		angle += bob * .85
	}
	return
}
func (c *Camp) driftwoodAt(tile int) int {
	if !c.Beach() || tile/c.Cols() < 4 || tile/c.Cols() > 6 {
		return -1
	}
	i := (tile % c.Cols()) / 3
	if i < 0 || i >= len(c.Wrack.Pieces) || c.Wrack.Pieces[i].State != Stranded {
		return -1
	}
	x, y := c.anchor(i)
	if int(x)+int(y)*c.Cols() == tile {
		return i
	}
	return -1
}

const WreckPlanks = 64
const ForestBranches = BeachWidth
const plankStartCol = BeachWidth/2 - 8

// Debris positions and shapes are seeded. Only the harvested bits need to be saved.
func (c *Camp) Debris(i int) (x, y float64, variant int, visible bool) {
	if !c.Beach() || c.Wrack.Collected[i/64]&(uint64(1)<<uint(i%64)) != 0 {
		return
	}
	h := shoreHash(c.Wrack.Seed + uint32(i+1)*196613)
	variant = int(h % WoodVariants)
	dx := .12 + float64((h>>8)%76)/100
	dy := float64((h>>16)%100) / 100
	if i < ForestBranches {
		return float64(i) + dx, float64(BeachRows) - 2.3 + dy, variant, true
	}
	if c.Wrack.BrokeAt == 0 {
		return
	}
	x = float64(plankStartCol+(i-ForestBranches)/4) + dx
	y = HighWater(x) - .55 + dy*.98
	return x, y, variant, true
}

// WreckTravel reaches one after the splinters wash from the hull to the tide mark.
func (c *Camp) WreckTravel() float64 {
	return min(1., (float64(c.Turn-c.Wrack.BrokeAt)+float64(c.Frame)/60)/4.)
}
func (c *Camp) debrisAt(tile int) int {
	if !c.Beach() || tile < 0 || tile >= c.cellCount() {
		return -1
	}
	col, row := tile%BeachWidth, tile/BeachWidth
	first, count := col, 1
	if row < BeachRows-3 {
		if row < 4 || row > 6 || col < plankStartCol || col >= plankStartCol+WreckPlanks/4 || c.Wrack.BrokeAt == 0 || c.WreckTravel() < 1 {
			return -1
		}
		first, count = ForestBranches+4*(col-plankStartCol), 4
	}
	for i := first; i < first+count; i++ {
		_, y, _, ok := c.Debris(i)
		if ok && int(y) == row {
			return i
		}
	}
	return -1
}
func (c *Camp) looseWood(tile int) bool { return c.driftwoodAt(tile) >= 0 || c.debrisAt(tile) >= 0 }
