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
	if !g.paused && !g.restartConfirm {
		g.shoreOverlay(dst, p)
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
func (g *Game) shoreCycle() {
	c := &g.games.Robinson
	targets := []int{c.Player}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			i := c.Player + dy*c.Cols() + dx
			if c.Beside(i) {
				targets = append(targets, i)
			}
		}
	}
	for j, i := range targets {
		if i == g.cursor {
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
	if g.shoreTool.blueprint > 0 {
		g.placeShore(g.cursor, g.shoreTool.blueprint-1)
		return
	}
	g.shoreInspect(g.cursor)
}
