package app

import (
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"ebe-boilerplate/robinson"
	"testing"
)

func TestShoreDirectPlay(t *testing.T) {
	for _, size := range [][2]int{{393, 812}, {801, 341}} {
		g := &Game{width: size[0], height: size[1], store: &storage.Store{Root: t.TempDir()}}
		g.Selected = play.RobinsonID
		c := &g.games.Robinson
		*c = robinson.New()
		if c.Player != 5*9+4 {
			t.Fatal("camp placement")
		}
		x, y, w, h := g.gameRect()
		first, rows := g.shoreRows()
		cell := w / 9
		if h != float64(rows)*cell || cell < 35 {
			t.Fatalf("small or distorted tiles %v %f", size, cell)
		}
		tap := func(i int) { g.expansionTap(x+(float64(i%9)+.5)*cell, y+(float64(i/9-first)+.5)*cell) }
		g.expansionDirection(0)
		if c.Turn != 0 {
			t.Fatal("walk through crate")
		}
		tap(robinson.Wreck)
		if c.Seed != 1 || c.Turn != 1 {
			t.Fatal("direct salvage")
		}
		tap(c.Player + 1)
		if !g.shoreMenu || c.Turn != 1 {
			t.Fatal("missing local choices")
		}
		mx, my, mw, mh := g.shoreMenuRect()
		g.expansionTap(mx+mw/2, my+mh*1.5)
		if c.Box != c.Player+1 || c.Turn != 2 || g.shoreMenu {
			t.Fatal("touch box recipe")
		}
		old := c.Player
		g.sx, g.sy = 100, 100
		g.expansionSwipe(103, 50)
		if c.Player != old-9 || c.Turn != 3 {
			t.Fatal("north swipe")
		}
		g.expansionDirection(3)
		if c.Player != old || c.Turn != 4 {
			t.Fatal("south arrow")
		}
	}
}
