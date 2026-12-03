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
		first, rows := g.shoreRows()
		view.DrawRows(dst, c, x, y, w, first, rows, style, cursor, p.panel, p.edge, p.b, p.ink)
		return
	}
	view.Draw(dst, c, x, y, w, style, cursor, p.panel, p.edge, p.b, p.ink)
}
func (g *Game) shoreDetails(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	x, y, w, h := g.gameRect()
	countdown := fmt.Sprintf("Next wave in %d turns", max(0, c.WaveDue-c.Turn))
	if c.WaveDue-c.Turn == 1 {
		countdown = "Next wave in 1 turn"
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
	if g.shoreWide() {
		left := float64(g.width) * .62
		mid = (left + float64(g.width)) / 2
		overviewW := min((h-42)*robinson.Width/float64(c.Rows()), float64(g.width)-left-8)
		if overviewW > 0 {
			g.drawShore(dst, c, mid-overviewW/2, y, overviewW, p, false)
		}
		top = y + h - 42
	}
	centered(dst, fmt.Sprintf("Bait %d   Fruit %d   Meat %d   Wood %d", c.Bait, c.Fruit, c.Meat, c.Wood), mid, top+11, p.ink)
	msg := c.Last
	if c.Hearts == 0 || c.Complete {
		msg = g.statusText()
	}
	centered(dst, msg, mid, top+29, p.muted)
	centered(dst, "Swipe / arrows to step", float64(g.width)*.75, float64(g.height)-43, p.ink)
	centered(dst, "Tap an object to act", float64(g.width)*.75, float64(g.height)-26, p.muted)
	if g.shoreMenu && !g.paused && !g.restartConfirm {
		mx, my, mw, mh := g.shoreMenuRect()
		for j, action := range c.Actions(g.cursor) {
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

func (g *Game) shoreRows() (first, rows int) {
	c := &g.games.Robinson
	rows = c.Rows()
	if g.shoreWide() {
		rows = min(rows, max(3, (g.height-menu.Header-90)/42))
		first = max(0, min(c.Rows()-rows, c.Player/robinson.Width-rows/2))
	}
	return
}

func (g *Game) shoreMenuRect() (x, y, w, h float64) {
	bx, by, bw, bh := g.gameRect()
	cell := bw / robinson.Width
	first, _ := g.shoreRows()
	tx := bx + float64(g.cursor%robinson.Width)*cell
	ty := by + float64(g.cursor/robinson.Width-first)*cell
	count := len(g.games.Robinson.Actions(g.cursor))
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
		if n := len(c.Actions(g.cursor)); n > 0 {
			g.shoreChoice = (g.shoreChoice + 1) % n
		}
		return
	}
	targets := []int{c.Player}
	for d := 0; d < 4; d++ {
		i := c.Neighbor(c.Player, d)
		if i != c.Player && len(c.Actions(i)) > 0 {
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
	a := c.Actions(g.cursor)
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
