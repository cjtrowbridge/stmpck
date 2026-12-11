package app

import (
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"ebe-boilerplate/robinson"
	"image"
	"math"
	"testing"
	"time"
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
			g.expansionTap(g.shoreMapLeft(x)+(float64(i%c.Cols()-left)+.5)*cell, g.shoreMapTop(y)+(float64(i/c.Cols()-top)+.5)*cell)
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
		c.Compost = 1
		g.setPackTab(0)
		g.transferSlot(0, 1, false)
		tap(c.Player + 1)
		tap(c.Player + 1)
		if c.Plot != c.Player+2 || c.Seed != 0 || c.CropDue == 0 {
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
		if c.Seed != 24 || c.Wood != 12 {
			t.Fatal("empty slot")
		}
		touch(0, 7, false)
		if c.Seed != 0 || c.Wood != 0 || c.Cargo.Seed != 24 || c.Cargo.Wood != 12 {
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
			xx := g.shoreMapLeft(x) + (float64(forest%c.Cols()-l)+.5)*cell
			yy := g.shoreMapTop(y) + (float64(forest/c.Cols()-first)+.5)*cell
			if yy >= y+h || yy < y || g.shoreTile(xx, yy) != forest {
				t.Fatal("forest hit target", size, zoom, xx, yy)
			}
		}
	}
}

func TestShorePackAndRecipesShareViewport(t *testing.T) {
	for _, size := range [][2]int{{320, 530}, {393, 812}, {610, 350}, {800, 340}, {540, 540}} {
		g := &Game{width: size[0], height: size[1]}
		g.games.Robinson = robinson.New()
		g.openPack()
		for focus := 0; focus < 3; focus++ {
			g.setPackTab(focus)
			pack := g.inventoryGrid(0)
			grid := image.Rect(pack.x, pack.y-28, pack.x+8*pack.width, pack.y+pack.cell*pack.rows)
			if !g.shoreTool.build || !grid.In(image.Rect(0, 0, g.width, g.height)) || pack.pages()*pack.rows < 8 {
				t.Fatal(size, grid)
			}
			for _, card := range g.shoreCards() {
				if card.box.Overlaps(grid) || g.width > g.height && card.box.Max.X > grid.Min.X || g.width <= g.height && card.box.Max.Y > grid.Min.Y {
					t.Fatal(size, card, grid)
				}
			}
		}
	}
}

func TestShoreFocusClock(t *testing.T) {
	g := &Game{store: &storage.Store{Root: t.TempDir()}}
	g.Selected = play.RobinsonID
	c := &g.games.Robinson
	*c = robinson.New()
	now := time.Now()
	tick := func(d time.Duration, away bool) { now = now.Add(d); g.advanceAwayShore(now, away) }
	tick(0, false)
	tick(time.Second*2, true)
	if c.Turn != 0 {
		t.Fatal("default ran while unfocused")
	}
	c.ContinueUnfocused = true
	tick(0, false)
	tick(time.Second*2, true)
	if c.Turn != 2 {
		t.Fatal("inactive clock", c.Turn)
	}
	tick(time.Second, false)
	if c.Turn != 3 {
		t.Fatal("resume", c.Turn)
	}
	for _, modal := range []string{"inventory", "entity", "pause", "settings", "setup", "new"} {
		g.shoreBag.open = robinson.NoContainer
		g.shoreMenu = false
		g.paused = false
		g.Settings = false
		g.setup = false
		g.restartConfirm = false
		switch modal {
		case "inventory":
			g.shoreBag.open = robinson.PersonalPack
		case "entity":
			g.shoreMenu = true
		case "pause":
			g.paused = true
		case "settings":
			g.Settings = true
		case "setup":
			g.setup = true
		case "new":
			g.restartConfirm = true
		}
		tick(time.Second*2, true)
		if c.Turn != 3 {
			t.Fatal(modal)
		}
	}
	g.restartConfirm = false
	tick(time.Second*20, false)
	if c.Turn != 3 {
		t.Fatal("modal time replayed")
	}
}

func TestShoreOpeningHoldsClockThroughResume(t *testing.T) {
	g := &Game{store: &storage.Store{Root: t.TempDir()}, width: 320, height: 640}
	g.Selected = play.RobinsonID
	g.startGame()
	c := &g.games.Robinson
	if !g.shoreStoryOpen() || c.StoryPage != 1 {
		t.Fatal("new shore missing opening")
	}
	c.StoryPage = 2
	c.ContinueUnfocused = true
	now := time.Now()
	g.advanceAwayShore(now, true)
	g.advanceAwayShore(now.Add(time.Minute), false)
	for range 120 {
		if c.Tick() {
			t.Fatal("story advanced camp")
		}
	}
	g.resumeMenu = true
	g.startGame()
	if c.StoryPage != 2 || c.Frame != 0 || c.Turn != 0 {
		t.Fatal("resume reset story or advanced time")
	}
	c.StoryPage = 0
	g.resumeMenu = true
	g.startGame()
	if g.shoreStoryOpen() {
		t.Fatal("replayed completed story")
	}
	for range 60 {
		c.Tick()
	}
	if c.Turn != 1 {
		t.Fatal("clock did not resume")
	}
}

func TestShoreCameraCentersOnContinuousPositionAtEdges(t *testing.T) {
	for _, size := range [][2]int{{393, 812}, {800, 340}} {
		g := &Game{width: size[0], height: size[1]}
		g.Selected = play.RobinsonID
		c := &g.games.Robinson
		*c = robinson.New()
		for _, tile := range []int{c.Player, 12 * c.Cols(), 14*c.Cols() - 1, robinson.ForestPath} {
			c.Player, c.OffsetX, c.OffsetY = tile, .23, -.19
			for _, zoom := range []float64{.5, 1, 3} {
				g.shoreScale = zoom
				x, y, w, h := g.gameRect()
				left, top, cell := g.shoreFrame()
				px, py := c.Position()
				if math.Abs((px-left)*cell-w/2) > .00001 || math.Abs((py-top)*cell-h/2) > .00001 || g.shoreTile(x+w/2, y+h/2) != tile {
					t.Fatal("off center", size, tile, zoom)
				}
				if tile%c.Cols() == 0 && g.shoreTile(x+w/2-2*cell, y+h/2) != -1 {
					t.Fatal("cliff mapped into previous row")
				}
			}
		}
	}
}
