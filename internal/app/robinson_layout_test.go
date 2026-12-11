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
		_, _, cols, rows, _ := g.shoreWindow()
		if cols*rows <= 9*3 || (cols <= 9 && rows <= 12) {
			t.Fatal("narrow opening", cols, rows)
		}
		tap := func(i int) {
			x, y, _, _ := g.gameRect()
			left, top, _, _, cell := g.shoreWindow()
			g.expansionTap(x+(float64(i%c.Cols()-left)+.5)*cell, y+(float64(i/c.Cols()-top)+.5)*cell)
		}
		g.zoomShore(2)
		_, _, n, _, _ := g.shoreWindow()
		if n >= cols {
			t.Fatal("zoom in", n, cols)
		}
		tap(c.WreckTile())
		if g.shoreTool.tapped.IsZero() || g.shoreTool.tapTile != c.WreckTile() {
			t.Fatal("wreck tap did not select hull")
		}
		g.shoreInspect(g.shoreTool.tapTile)
		g.shoreTool = shoreTools{}
		if g.shoreBag.open != robinson.Ship {
			t.Fatal("wreck not opened")
		}
		g.transferSlot(1, 0, false)
		g.transferSlot(1, 1, false)
		g.Back()
		if c.Seed != 1 || c.Turn != 0 {
			t.Fatal("salvage")
		}
		g.zoomShore(.5)
		tap(c.Player + 1)
		tap(c.Player + 1)
		if !g.shoreTool.build || g.shoreTool.target != c.Player+2 {
			t.Fatal("double tap target")
		}
		for j, b := range robinson.Blueprints {
			if b.Action == "Sow fruit" {
				g.chooseShoreCard(j)
				break
			}
		}
		if c.Plot != 0 || c.Quantity(robinson.BedItem) != 1 || c.Seed != 0 {
			t.Fatal("craft before placement")
		}
		g.setPackTab(0)
		g.transferSlot(0, 1, false)
		if c.Plot != c.Player+2 || c.Seed != 0 {
			t.Fatal("sow")
		}
		tap(c.Player + 3)
		if c.Destination != 0 || c.Player != robinson.BeachWreck+robinson.BeachWidth {
			t.Fatal("click moved the castaway")
		}
	}
}

func TestShoreContainerGridHitTargets(t *testing.T) {
	for _, size := range [][2]int{{393, 777}, {800, 340}} {
		g := &Game{width: size[0], height: size[1], store: &storage.Store{Root: t.TempDir()}}
		g.Selected = play.RobinsonID
		c := &g.games.Robinson
		*c = robinson.New()
		g.requestContainer(c.WreckTile(), false)
		touch := func(side, slot int, ctrl bool) {
			r := g.inventoryGrid(side)
			box := r.slotRect(slot)
			g.inventoryTap((box.Min.X+box.Max.X)/2, (box.Min.Y+box.Max.Y)/2, ctrl)
		}
		touch(1, 0, false)
		if c.Seed != 1 {
			t.Fatal("single")
		}
		touch(1, 0, true)
		if c.Seed != 24 {
			t.Fatal("bulk")
		}
		touch(0, 0, true)
		if c.Seed != 0 || c.Cargo.Seed != 24 {
			t.Fatal("deposit")
		}
		touch(1, 7, true)
		if c.Seed != 24 || c.Bait != 12 {
			t.Fatal("empty slot")
		}
		touch(0, 7, false)
		if c.Seed != 0 || c.Bait != 0 || c.Cargo.Seed != 24 || c.Cargo.Bait != 12 {
			t.Fatal("empty pack slot did not deposit both items")
		}
		g.Back()
		before := c.Player
		c.Player += 4
		g.requestContainer(c.WreckTile(), false)
		g.requestContainer(c.WreckTile(), true)
		if g.shoreBag.open != robinson.NoContainer || c.Destination != 0 || c.Cargo.Seed != 24 {
			t.Fatal("remote container interaction")
		}
		c.Player = before
		g.requestContainer(c.WreckTile(), false)
		r := g.inventoryGrid(1)
		if r.pages() > 1 {
			g.inventoryTap(r.x+8*r.width-8, r.y-15, false)
			if g.shoreBag.page[1] != 1 {
				t.Fatal("page")
			}
			touch(1, 0, false)
			if g.shoreBag.slot != r.rows*8 {
				t.Fatal("wrong page offset")
			}
		}
	}
}

func TestShoreFillsViewportAndForestIsReachable(t *testing.T) {
	for _, size := range [][2]int{{320, 670}, {800, 340}, {360, 900}} {
		g := &Game{width: size[0], height: size[1]}
		g.Selected = play.RobinsonID
		c := &g.games.Robinson
		*c = robinson.New()
		c.Player = (c.Rows()-2)*c.Cols() + c.Cols()/2
		for _, zoom := range []float64{.5, 1, 3} {
			g.shoreScale = zoom
			x, y, w, h := g.gameRect()
			l, first, cols, rows, cell := g.shoreWindow()
			if x != 0 || w != float64(g.width) || y+h != float64(g.height) || float64(cols)*cell+1e-6 < w || float64(rows)*cell+1e-6 < h {
				t.Fatal("map coverage", size, zoom)
			}
			forest := c.Player + c.Cols()
			xx := x + (float64(forest%c.Cols()-l)+.5)*cell
			yy := g.shoreMapTop(y) + (float64(forest/c.Cols()-first)+.5)*cell
			if yy >= y+h || yy < y || g.shoreTile(xx, yy) != forest {
				t.Fatal("forest hit target", size, zoom, xx, yy)
			}
		}
	}
}
