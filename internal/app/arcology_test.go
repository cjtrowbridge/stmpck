package app

import (
	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"math"
	"testing"
	"time"
)

func TestArcologyFoundingInput(t *testing.T) {
	for charter := 0; charter < 2; charter++ {
		g := &Game{width: 393, height: 812, store: &storage.Store{Root: t.TempDir()}, games: play.NewCollection()}
		g.Selected = play.ArcologyID
		g.prepareNewGame()
		if g.optionCount() != 2 {
			t.Fatal("missing charter")
		}
		g.option = charter
		g.confirmGame()
		x, y, w, h := g.gameRect()
		bottom := y + h
		x, y, w, h = arcGridFrame(x, y, w, h)
		tap := func(i int) {
			g.playTap(x+w*(arcLeft+(float64(i%4)+.5)*arcWidth/4), y+h*(arcTop+(float64(i/4)+.5)*arcHeight/5))
		}
		if g.cursor != 9 || bottom != float64(g.height-128) {
			t.Fatal("opening selection or unused play area")
		}
		tap(9)
		g.gameAction(2)
		if charter == 0 {
			tap(7)
			tap(7)
			if !g.arcMenu {
				t.Fatal("missing double-tap menu")
			}
			g.direction(3)
			g.confirmGame()
		}
		for n := 0; n < arcology.DayTicks; n++ {
			g.updateExpansion()
		}
		if g.games.Arcology.Last.Imported != 1 || g.games.Arcology.Last.Served != 1 {
			t.Fatal("first shipment", g.games.Arcology)
		}
		tap(g.games.Arcology.RoofDeckRow() * 4)
		g.openArcMenu()
		for n, item := range g.arcItems {
			if item.build == arcology.Beds {
				g.chooseArcEntry(n)
				break
			}
		}
		tap(13)
		g.gameAction(2)
		for n := 0; n < arcology.DayTicks; n++ {
			g.updateExpansion()
		}
		if !g.games.Arcology.Harvested || g.games.Arcology.Last.Exported <= 0 || g.games.Rival.Day != 2 {
			t.Fatal("harvest or rival")
		}
		tap(9)
		if g.games.Arcology.Rooms[g.cursor] != arcology.Apartment {
			t.Fatal("resident inspection")
		}
		g.pauseGame()
		g.gameAction(3)
		if g.games.Arcology.Day != 2 {
			t.Fatal("day advanced while paused")
		}
		loaded, err := g.store.Load()
		if err != nil || loaded.Arcology.Day != 2 || !loaded.Arcology.Export {
			t.Fatal("resume from storage", err)
		}
	}
}

func TestCharterComparison(t *testing.T) {
	for _, size := range [][2]int{{320, 568}, {393, 812}, {800, 450}, {640, 320}} {
		g := &Game{width: size[0], height: size[1], store: &storage.Store{Root: t.TempDir()}, games: play.NewCollection()}
		g.Selected = play.ArcologyID
		g.prepareNewGame()
		l := g.charterLayout()
		if l.action.Max.Y > g.height || l.action.Min.Y < l.body.Min.Y || l.cards[0].Overlaps(l.cards[1]) {
			t.Fatalf("layout at %v: %+v", size, l)
		}
		g.direction(2)
		if g.option != 1 || g.games.Ready[play.ArcologyID] {
			t.Fatal("selection started settlement")
		}
		if l.scrollMax > 0 {
			g.charterTap(l.up.Min.X+20, l.up.Min.Y+20)
			g.charterTap(l.down.Min.X+20, l.down.Min.Y+20)
		}
		g.showCharter(0)
		pt := l.cards[0].Min
		g.playTap(float64(pt.X+18), float64(pt.Y+20-g.charterScroll))
		if g.option != 0 || !g.setup {
			t.Fatal("pointer selection", size)
		}
		g.direction(2)
		g.playTap(float64(l.action.Min.X+20), float64(l.action.Min.Y+20))
		if !g.games.Arcology.Coop || g.games.Arcology.Cash != 3_000_000 || g.setup {
			t.Fatal("founding", size)
		}
		g.setup = true
		g.resumeMenu = true
		if g.choosingCharter() {
			t.Fatal("resume opened charter screen")
		}
	}
}

func TestArcologyCellMenu(t *testing.T) {
	g := &Game{width: 393, height: 812, store: &storage.Store{Root: t.TempDir()}, games: play.NewCollection()}
	g.Selected = play.ArcologyID
	g.games.Arcology = arcology.New(true)
	now := time.Unix(100, 0)
	g.tapArcCell(9, now)
	g.tapArcCell(8, now.Add(100*time.Millisecond))
	g.tapArcCell(8, now.Add(time.Second))
	if g.arcMenu {
		t.Fatal("unrelated taps opened menu")
	}
	g.tapArcCell(8, now.Add(1200*time.Millisecond))
	if !g.arcMenu || g.games.Arcology.Rooms[8] != arcology.Empty {
		t.Fatal("double tap should only open menu")
	}
	r, h := g.arcMenuLayout()
	g.playTap(float64(r.Min.X+12), float64(r.Min.Y+40+(len(g.arcItems)-2)*h+h/2))
	if g.arcMenu || g.games.Arcology.Rooms[8] != arcology.Tank {
		t.Fatal("tapped blueprint was not built")
	}
	g.gameAction(3)
	g.Back()
	if g.arcMenu || g.Selected != play.ArcologyID {
		t.Fatal("back should dismiss menu")
	}
}

func TestFoundingShellHitTargets(t *testing.T) {
	g := &Game{games: play.NewCollection()}
	g.Selected = play.ArcologyID
	g.games.Arcology = arcology.New(true)
	for _, size := range [][2]int{{393, 812}, {800, 450}} {
		g.width, g.height = size[0], size[1]
		x, y, w, h := g.gameRect()
		x, y, w, h = arcGridFrame(x, y, w, h)
		at := func(u, v float64) { g.expansionTap(x+w*u, y+h*v) }
		middle := arcTop + arcHeight*3.5/arcology.Rows
		at(arcLeft+arcWidth/(2*arcology.Cols), middle)
		if !g.arcFocus || g.cursor != 12 || g.games.Arcology.Rooms[g.cursor] != arcology.Utility {
			t.Fatal("utility room hit", size)
		}
		at(.09, middle)
		if g.arcFocus {
			t.Fatal("ground selected bay")
		}
		at(.91, middle)
		if g.arcFocus {
			t.Fatal("ground selected bay")
		}
	}
}

func TestArcologyStairHeight(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := arcology.New(coop)
		if arcRoofRow(&s) != arcology.Street {
			t.Fatal("stairs above unfitted lobby")
		}
		s.Build(9, arcology.Apartment)
		if arcRoofRow(&s) != 2 {
			t.Fatal("upstairs apartment needs landing")
		}
		s.Build(s.RoofDeckRow()*4, arcology.Beds)
		if arcRoofRow(&s) != 2 {
			t.Fatal("roof growing beds need access")
		}
	}
}

func TestArcologyTwoBayRooms(t *testing.T) {
	for _, coop := range []bool{false, true} {
		g := &Game{games: play.NewCollection()}
		g.games.Arcology = arcology.New(coop)
		s := &g.games.Arcology
		name := "Chamber of Commerce"
		if coop {
			name = "Community Cafeteria"
		}
		if s.Rooms[14].Name() != name || s.RoomAnchor(15) != 14 || s.Build(15, arcology.Apartment) {
			t.Fatal("incorrect wide room", name)
		}
		now := time.Unix(1, 0)
		g.tapArcCell(14, now)
		g.tapArcCell(15, now.Add(time.Millisecond*100))
		if !g.arcMenu || g.cursor != 14 {
			t.Fatal("both halves should inspect the same room")
		}
		s.Rooms[15] = arcology.Apartment
		if s.RoomAnchor(15) != 15 {
			t.Fatal("covered older apartment")
		}
	}
}

func TestArcologySideModulesReachRoof(t *testing.T) {
	g := &Game{games: play.NewCollection()}
	g.Selected = play.ArcologyID
	s := &g.games.Arcology
	*s = arcology.New(true)
	s.Cash = 6_000_000
	for roof := arcology.Street; roof >= 1; roof-- {
		if roof < arcology.Street && !s.Build(roof*arcology.Cols+1, arcology.Apartment) {
			t.Fatal("upper floor")
		}
		y := arcTop + float64(roof)*arcHeight/arcology.Rows
		for _, u := range []float64{arcShellLeft + arcStairWidth/2, 1 - arcShellLeft - arcStairWidth/2} {
			target := arcTarget(s, u, y+.0001)
			if u < .5 && target != westStair || u > .5 && target != eastStair || arcTarget(s, u, y-arcHeight/arcology.Rows-.0001) != -1 {
				t.Fatal("roof landing", roof, target)
			}
			for floor := roof - 1; floor < arcology.Rows; floor++ {
				for _, fraction := range []float64{.001, .5, .999} {
					v := arcTop + (float64(floor)+fraction)*arcHeight/arcology.Rows
					if arcTarget(s, u, v) != target {
						t.Fatal("incomplete stairwell module", roof, floor, v)
					}
				}
			}
			if arcCell(u, y+.0001) != -1 {
				t.Fatal("stairwell overlaps a room bay")
			}
			g.tapArcCell(target, time.Now())
			g.openArcMenu()
			if g.arcStair != target || len(g.arcItems) != 1 || g.arcItems[0].label != "Close" {
				t.Fatal("room actions leaked into stairwell")
			}
			g.Back()
		}
	}
}

func TestArcologySquareGridFrame(t *testing.T) {
	for _, size := range [][2]float64{{381, 602}, {788, 240}, {628, 110}, {96, 96}} {
		x, y, w, h := arcGridFrame(6, 82, size[0], size[1])
		bay := arcWidth * w / arcology.Cols
		story := arcHeight * h / arcology.Rows
		if math.Abs(bay-story) > 1e-9 || math.Abs(arcStairWidth*w-story) > 1e-9 {
			t.Fatal("unequal module axes", size, bay, story)
		}
		s := arcology.New(true)
		left, top := x+arcLeft*w, y+arcTop*h
		target := func(px, py float64) int { return s.RoomAnchor(arcTarget(&s, (px-x)/w, (py-y)/h)) }
		for row := 0; row < arcology.Rows; row++ {
			for col := 0; col < arcology.Cols; col++ {
				i := s.RoomAnchor(row*arcology.Cols + col)
				for _, edge := range []float64{.01, .99} {
					want := i
					if row == s.RoofDeckRow()+1 && edge < .04 {
						want = (row-1)*arcology.Cols + col
					}
					if target(left+(float64(col)+edge)*bay, top+(float64(row)+edge)*story) != want {
						t.Fatal("missed cell boundary", size, row, col)
					}
				}
			}
		}
	}
}

func TestArcologyZoomAnchorsRoom(t *testing.T) {
	var c arcCamera
	x, y, w, h := c.frame(6, 82, 381, 602)
	u, v := arcLeft+arcWidth*.83, arcTop+arcHeight*.71
	px, py := x+u*w, y+v*h
	for _, step := range []struct{ factor, want float64 }{{1.2, 1.2}, {10, 3}, {.01, .5}, {2, 1}} {
		c.zoom(u, v, step.factor)
		nx, ny, nw, nh := c.frame(6, 82, 381, 602)
		if math.Abs((px-nx)/nw-u) > 1e-9 || math.Abs((py-ny)/nh-v) > 1e-9 || math.Abs(nw/w-step.want) > 1e-9 || math.Abs(nh/h-step.want) > 1e-9 {
			t.Fatalf("lost room anchor or scale at %v: %+v", step, c)
		}
	}
}
