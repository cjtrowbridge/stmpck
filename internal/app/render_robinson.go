package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"

	"ebe-boilerplate/robinson/view"
)

func (g *Game) drawShore(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, p palette, active bool) {
	style := 1
	if g.Theme == menu.Wireframe {
		style = 0
	} else if g.Theme >= menu.Vivid {
		style = 2
	}
	cursor := -1
	if active {
		cursor = g.cursor
		left, first, cols, rows, _ := g.shoreWindow()
		view.DrawWindow(dst, c, x, y, w, left, first, cols, rows, style, cursor, g.Autoplay(), p.panel, p.edge, p.b, p.ink)
		return
	}
	if c.Beach() {
		view.DrawWindow(dst, c, x, y, w, robinson.BeachWidth/2-4, 1, 9, 9, style, cursor, g.Autoplay(), p.panel, p.edge, p.b, p.ink)
	} else {
		view.Draw(dst, c, x, y, w, style, cursor, p.panel, p.edge, p.b, p.ink)
	}
}
func (g *Game) shoreDetails(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	x, y, w, h := g.gameRect()
	countdown := fmt.Sprintf("Next wave in %d turns", max(0, c.WaveDue-c.Turn))
	if c.WaveDue-c.Turn == 1 {
		countdown = "Next wave in 1 turn"
	}
	if c.Beach() {
		countdown = fmt.Sprintf("Next wave in %ds", max(0, c.WaveDue-c.Turn))
	}
	if c.Turn >= c.WaveDue {
		countdown = "Next wave ready"
	}
	if c.Hearts == 0 {
		countdown = "Waves stopped"
	}
	label(dst, countdown, 16, int(y)-13, p.ink)
	view.Hearts(dst, float32(g.width-16), float32(y-29), c.Hearts, p.b)
	mid, top := x+w/2, y+h
	centered(dst, fmt.Sprintf("Bait %d   Fruit %d   Meat %d   Wood %d", c.Bait, c.Fruit, c.Meat, c.Wood), mid, top+11, p.ink)
	msg := c.Last
	if c.Hearts == 0 || c.Complete {
		msg = g.statusText()
	}
	centered(dst, msg, mid, top+29, p.muted)
	if g.shoreMenu && !g.paused && !g.restartConfirm {
		mx, my, mw, mh := g.shoreMenuRect()
		for j, action := range c.Interactions(g.cursor) {
			ry := my + float64(j)*mh
			rect(dst, mx, ry, mw, mh, p.edge)
			rect(dst, mx+1, ry+1, mw-2, mh-2, p.panel)
			ink := p.ink
			if j == g.shoreChoice {
				ink = p.a
			}
			centered(dst, action, mx+mw/2, ry+mh/2, ink)
		}
	}
}

// Fit whole square tiles to the available space, following the castaway at each scale.
func (g *Game) shoreWindow() (left, first, cols, rows int, cell float64) {
	c := &g.games.Robinson
	w, h := float64(max(1, g.width-12)), float64(max(1, g.height-menu.Header-26-107))
	scale := g.shoreScale
	if scale == 0 {
		scale = 1
	}
	base := max(17., min(w, h)/15)
	size := max(1., base*scale)
	cols = max(1, min(c.Cols(), int(w/size)))
	rows = max(1, min(c.Rows(), int(h/size)))
	cell = min(w/float64(cols), h/float64(rows))
	left = max(0, min(c.Cols()-cols, c.Player%c.Cols()-cols/2))
	first = max(0, min(c.Rows()-rows, c.Player/c.Cols()-rows/2))
	return
}
func (g *Game) zoomShore(factor float64) {
	if g.shoreScale == 0 {
		g.shoreScale = 1
	}
	g.shoreScale = max(.5, min(3., g.shoreScale*factor))
}
func (g *Game) shoreMenuRect() (x, y, w, h float64) {
	bx, by, bw, bh := g.gameRect()
	left, first, _, _, cell := g.shoreWindow()
	cols := g.games.Robinson.Cols()
	tx := bx + float64(g.cursor%cols-left)*cell
	ty := by + float64(g.cursor/cols-first)*cell
	count := len(g.games.Robinson.Interactions(g.cursor))
	w = min(116, bw)
	h = min(38, bh/float64(max(1, count)))
	x = tx + cell
	if x+w > bx+bw {
		x = max(bx, tx-w)
	}
	y = max(by, min(by+bh-h*float64(count), ty))
	return
}
func (g *Game) shoreCycle() {
	c := &g.games.Robinson
	if g.shoreMenu {
		if n := len(c.Interactions(g.cursor)); n > 0 {
			g.shoreChoice = (g.shoreChoice + 1) % n
		}
		return
	}
	targets := []int{c.Player}
	for d := 0; d < 4; d++ {
		i := c.Neighbor(c.Player, d)
		if i != c.Player && (len(c.Interactions(i)) > 0 || c.ContainerAt(i) != 0) {
			targets = append(targets, i)
		}
	}
	for j, i := range targets {
		if g.cursor == i {
			g.cursor = targets[(j+1)%len(targets)]
			return
		}
	}
	g.cursor = c.Player
}
func (g *Game) shoreUse() {
	if g.paused || g.restartConfirm {
		return
	}
	c := &g.games.Robinson
	if c.ContainerAt(g.cursor) != robinson.NoContainer {
		g.requestContainer(g.cursor, ctrlDown())
		return
	}
	a := c.Interactions(g.cursor)
	if len(a) > 1 && !g.shoreMenu {
		g.shoreMenu = true
		g.shoreChoice = 0
		return
	}
	if len(a) > 0 {
		c.Apply(g.cursor, a[g.shoreChoice%len(a)])
	}
	g.shoreMenu = false
	g.shoreChoice = 0
}
