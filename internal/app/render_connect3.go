package app

import (
	"image/color"
	"math"

	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var iconSets = [...]string{"Neon", "Orchard", "Reef", "Ink"}

// Each row is seven pixels wide. Use silhouettes that survive a 96px poster.
var iconShapes = [4][6][7]byte{
	{ // heart, drop, leaf, star, moon, bolt
		{54, 127, 127, 127, 62, 28, 8}, {8, 28, 28, 62, 127, 127, 62}, {7, 31, 61, 123, 119, 110, 64}, {8, 28, 127, 62, 28, 54, 34}, {30, 56, 112, 112, 113, 63, 30}, {14, 28, 56, 127, 14, 28, 24},
	},
	{ // cherries, berries, pear, lemon, grapes, orange
		{12, 20, 18, 18, 119, 119, 119}, {28, 20, 62, 119, 119, 62, 28}, {4, 8, 28, 28, 62, 127, 62}, {1, 7, 31, 62, 124, 112, 64}, {6, 8, 119, 119, 54, 54, 8}, {12, 62, 127, 127, 127, 127, 62},
	},
	{ // coral, spiral, turtle, ray, shell, seahorse
		{8, 73, 107, 62, 28, 8, 28}, {62, 65, 93, 85, 93, 64, 62}, {8, 54, 62, 127, 62, 54, 8}, {8, 28, 62, 127, 8, 4, 2}, {42, 127, 119, 85, 62, 28, 28}, {28, 62, 51, 24, 60, 44, 56},
	},
	{
		{62, 99, 65, 65, 65, 99, 62}, {8, 28, 28, 62, 62, 127, 127}, {28, 28, 127, 127, 127, 28, 28}, {127, 127, 127, 127, 127, 127, 127}, {8, 28, 62, 127, 62, 28, 8}, {0, 48, 121, 79, 6, 0, 0},
	},
}
var iconColors = [4][6]uint32{
	{0xff5395, 0x32defa, 0x9cea50, 0xffda45, 0xc489ff, 0xff8741},
	{0xff495d, 0x8796ff, 0xaadc45, 0xffec50, 0xd873ff, 0xff982e},
	{0xff8071, 0x60c6ff, 0x3de5aa, 0xffdc76, 0xe79bff, 0xffa854},
	{0xf8e9cc, 0xf8e9cc, 0xf8e9cc, 0xf8e9cc, 0xf8e9cc, 0xf8e9cc},
}

func (g *Game) icon(dst *ebiten.Image, set, id int, x, y, r float64, p palette) {
	ink := rgb(iconColors[set][id])
	shape := iconShapes[set][id]
	unit := r / 7
	wire := g.Theme == menu.Wireframe
	if wire {
		ink = p.ink
	}
	for row, v := range shape {
		if wire && row > 0 && row < 6 && r > 15 {
			v &^= v << 1 & v >> 1 & shape[row-1] & shape[row+1]
		}
		for col := 0; col < 7; {
			if v&(64>>col) == 0 {
				col++
				continue
			}
			start := col
			for col < 7 && v&(64>>col) != 0 {
				col++
			}
			left, top := x+(float64(start)-3.5)*unit, y+(float64(row)-3.5)*unit
			w := float64(col-start) * unit
			rect(dst, left, top, w, unit+.1, ink)
			if !wire && r > 18 && row < 3 {
				rect(dst, left, top, w, unit*.24, color.RGBA{70, 70, 70, 70})
			}
		}
	}
}

func (g *Game) drawConnect(dst *ebiten.Image, c *play.Connect3, x, y, w float64, p palette, active bool) {
	set := 0
	if active {
		set = g.icons
	}
	cell := w / 8
	mask := c.Matches()
	rect(dst, x, y, w, w, p.background)
	for i := range c.Cells {
		left, top := x+float64(i%8)*cell, y+float64(i/8)*cell
		bg := p.panel
		if (i+i/8)%2 == 0 {
			bg = p.edge
		}
		rect(dst, left+.5, top+.5, cell-1, cell-1, bg)
		if active && i == g.cursor || i == c.Selected || c.Phase == play.Clearing && mask&(1<<i) != 0 {
			ink := p.muted
			thick := 1.
			if c.Selected == i || c.Phase == play.Clearing && mask&(1<<i) != 0 {
				ink = p.ink
				thick = math.Max(1.4, cell*.075)
			}
			vector.StrokeRect(dst, float32(left+thick), float32(top+thick), float32(cell-thick*2), float32(cell-thick*2), float32(thick), ink, false)
		}
	}
	for i, id := range c.Cells {
		cx, cy := x+(float64(i%8)+.5)*cell, y+(float64(i/8)+.5)*cell
		size := cell * .72
		if g.Autoplay() {
			switch c.Phase {
			case play.Swapping, play.Returning:
				if i == c.From || i == c.To {
					j := c.From + c.To - i
					f := cell * (1 - float64(c.Delay)/9)
					cx += float64(j%8-i%8) * f
					cy += float64(j/8-i/8) * f
				}
			case play.Clearing:
				if mask&(1<<i) != 0 {
					size *= .25 + .75*float64(c.Delay)/14
				}
			case play.Falling:
				cy -= float64(c.Fall[i]) * cell * math.Pow(float64(c.Delay)/15, 2)
			case play.Shuffling:
				size *= .5 + .5*math.Abs(float64(c.Delay)/11-1)
			}
		}
		if cy-size*.5 >= y {
			g.icon(dst, set, int(id), cx, cy, size, p)
		}
	}
}

func (g *Game) iconChoice(i int) (x, y, w, h float64) {
	x, y, w, h = g.gameRect()
	y += h + 34
	w /= 4
	if g.catalogRail() {
		x = float64(g.railLeft())
		w = float64(g.width-g.railLeft()) / 2
		y = menu.Header + 40 + float64(i/2)*51
		if y+48 > float64(g.height-104) {
			return 0, 0, 0, 0
		}
		i %= 2
	}
	return x + float64(i)*w + 2, y, w - 4, 46
}

func (g *Game) drawIconChoices(dst *ebiten.Image, p palette) {
	for i, name := range iconSets {
		x, y, w, h := g.iconChoice(i)
		if h == 0 {
			continue
		}
		rect(dst, x, y, w, h, p.panel)
		if i == g.icons {
			vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(h), 2, p.a, true)
		}
		for j := range 3 {
			g.icon(dst, i, j, x+w*(.26+float64(j)*.24), y+14, math.Min(16, w*.2), p)
		}
		centered(dst, name, x+w/2, y+34, p.ink)
	}
}
