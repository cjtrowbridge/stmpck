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
		mid = (x + w + float64(g.width)) / 2
		top = y + max(0, (h-106)/2)
	}
	centered(dst, g.statusText(), mid, top+18, p.ink)
	centered(dst, fmt.Sprintf("Fruit %d   Meal %d   Crab %d   Soil %d   Wood %d", c.Fruit, c.Meals, c.Meat, c.Compost, c.Wood), mid, top+38, p.ink)
	centered(dst, c.Last, mid, top+57, p.muted)
	msg := c.Name(g.cursor) + "  /  Select a nearby tile"
	if g.cursor == c.Tree && c.Tree >= 0 && c.TreeDue > c.Turn {
		msg = fmt.Sprintf("Timber in %d turns", c.TreeDue-c.Turn)
	}
	if g.cursor == robinson.Bed && c.CropDue > 0 {
		msg = fmt.Sprintf("Fruit in %d turns", c.CropDue-c.Turn)
	}
	if g.cursor == c.Pile && c.Pile >= 0 && c.BatchDue > c.Turn {
		msg = fmt.Sprintf("Compost in %d turns", c.BatchDue-c.Turn)
	}
	if actions := c.Actions(g.cursor); len(actions) > 0 {
		msg = fmt.Sprintf("%s  /  %s  (%d/%d)", c.Name(g.cursor), actions[g.shoreChoice%len(actions)], g.shoreChoice%len(actions)+1, len(actions))
	}
	centered(dst, msg, mid, top+77, p.ink)
	hint := "Grow fruit and catch a crab in a bait box"
	switch {
	case c.Complete:
		hint = "Your camp is established. Keep playing."
	case c.Wood > 0:
		hint = "Choose open ground to build a fence"
	case c.Tree >= 0:
		hint = "Cut the mature tree for building wood"
	case c.Harvested:
		hint = "Plant + feed: 1 fruit and 1 compost"
	case c.Meat > 0:
		hint = "Select ground to compost or yourself to cook"
	}
	centered(dst, hint, mid, top+95, p.muted)
	bottom := float64(g.height) - 85
	centered(dst, "Tap a tile. Cycle choices. Tap the action.", float64(g.width)/2, bottom, p.ink)
	centered(dst, "Arrows select   N cycles   Enter acts", float64(g.width)/2, bottom+16, p.muted)
}
func (g *Game) shoreUse() {
	if g.paused {
		return
	}
	c := &g.games.Robinson
	a := c.Actions(g.cursor)
	if len(a) > 0 {
		c.Apply(g.cursor, a[g.shoreChoice%len(a)])
		g.shoreChoice = 0
	}
}
