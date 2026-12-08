package app

import (
	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func pickArcModule(t *testing.T, g *Game, tab int, room arcology.Room) {
	t.Helper()
	g.playTap((float64(tab)+.5)*float64(g.width)/float64(len(arcTabs)), 60)
	for n, r := range g.arcBuild.visible[tab] {
		if r == room {
			box := g.blueprintRect(n)
			g.playTap(float64(box.Min.X+15), float64(box.Min.Y+box.Dy()/2))
			if g.arcBuild.placing {
				return
			}
		}
	}
	t.Fatalf("could not select %s for placement", room.Name())
}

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
			s := &g.games.Arcology
			gx, gy, gw, gh := settlementFrame(s, x, y, w, h)
			g.playTap(gx+gw*(arcBayLeft(s, i%arcology.Cols)+arcBay/2), gy+gh*(arcTop+(float64(i/arcology.Cols)+.5)*arcHeight/arcology.Rows))
		}
		if g.cursor != arcology.Founding-1 || bottom != float64(g.height-128) {
			t.Fatal("opening selection or unused play area")
		}
		tap(arcology.Founding - 1)
		g.gameAction(2)
		if g.arcVerb() != "" || g.games.Arcology.Rooms[g.cursor] != arcology.Empty {
			t.Fatal("duplicate build action")
		}
		g.openArcMenu()
		pickArcModule(t, g, 0, arcology.Apartment)
		tap(arcology.Founding - 1)
		if charter == 0 {
			tap(arcology.Founding + 6)
			tap(arcology.Founding + 6)
			if !g.arcBuild.open {
				t.Fatal("missing double-tap catalog")
			}
			pickArcModule(t, g, 1, arcology.Franchise)
			tap(arcology.Founding + 6)
		}
		for n := 0; n < arcology.DayTicks; n++ {
			g.updateExpansion()
		}
		if g.games.Arcology.Last.Imported != 2 || g.games.Arcology.Last.Served != 1 {
			t.Fatal("first shipment", g.games.Arcology)
		}
		tap(g.games.Arcology.RoofDeckRow()*arcology.Cols + arcology.FirstCol)
		g.openArcMenu()
		pickArcModule(t, g, 1, arcology.Beds)
		tap(g.games.Arcology.RoofDeckRow()*arcology.Cols + arcology.FirstCol)
		tap(arcology.Founding + 1)
		if !g.arcMenu || g.arcInspect.title != g.games.Arcology.RoomName(g.cursor) {
			t.Fatal("missing civic inspection")
		}
		g.Back()
		g.gameAction(2)
		for n, item := range g.arcItems {
			if item.choice == arcExport {
				g.chooseArcEntry(n)
				break
			}
		}
		g.Back()
		g.Back()
		for n := 0; n < arcology.DayTicks; n++ {
			g.updateExpansion()
		}
		if !g.games.Arcology.Harvested || g.games.Arcology.Last.Harvest <= 0 || g.games.Rival.Day != 2 {
			t.Fatal("harvest or rival")
		}
		tap(arcology.Founding - 1)
		if g.games.Arcology.Rooms[g.cursor] != arcology.Apartment {
			t.Fatal("resident inspection")
		}
		g.Back()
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
		if l.cards[0].Overlaps(l.cards[1]) {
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
		if g.option != 0 || g.setup || g.games.Arcology.Coop || !g.games.Ready[play.ArcologyID] || g.arcVerb() != "" {
			t.Fatal("one tap should found the partnership and show no build prompt", size)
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
	g.tapArcCell(arcology.Founding-arcology.Cols, now.Add(100*time.Millisecond))
	g.tapArcCell(arcology.Founding-arcology.Cols, now.Add(time.Second))
	if g.arcMenu || g.arcBuild.open {
		t.Fatal("unrelated taps opened menu")
	}
	g.tapArcCell(arcology.Founding-arcology.Cols, now.Add(1200*time.Millisecond))
	if !g.arcBuild.open || g.arcMenu {
		t.Fatal("expected full catalog")
	}
	pickArcModule(t, g, 2, arcology.Tank)
	if g.games.Arcology.Rooms[g.cursor] != arcology.Empty {
		t.Fatal("selection built too early")
	}
	g.expansionConfirm()
	if g.games.Arcology.Rooms[g.cursor] != arcology.Tank {
		t.Fatal("placement failed")
	}
	g.openBuilder()
	if g.arcBuild.tab != 2 {
		t.Fatal("lost tab after placing")
	}
	g.Back()
	if g.arcBuild.open || g.Selected != play.ArcologyID {
		t.Fatal("back should dismiss catalog")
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
		x, y, w, h = settlementFrame(&g.games.Arcology, x, y, w, h)
		at := func(u, v float64) { g.expansionTap(x+w*u, y+h*v) }
		middle := arcTop + arcHeight*3.5/arcology.Rows
		at(arcLeft+arcBay/2, middle)
		if !g.arcFocus || g.cursor != arcology.Founding || g.games.Arcology.Rooms[g.cursor] != arcology.Utility {
			t.Fatal("utility room hit", size)
		}
		at(arcBayLeft(&g.games.Arcology, g.games.Arcology.West-1)+arcBay/2, middle)
		if !g.arcFocus || len(g.games.Arcology.Options(g.cursor)) == 0 {
			t.Fatal("missing expansion bay")
		}
		at(arcBayLeft(&g.games.Arcology, g.games.Arcology.East+1)+arcBay/2, middle)
		if !g.arcFocus || len(g.games.Arcology.Options(g.cursor)) == 0 {
			t.Fatal("missing expansion bay")
		}
	}
}

func TestArcologyStairHeight(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := arcology.New(coop)
		if arcRoofRow(&s) != arcology.Street-1 {
			t.Fatal("stairs above unfitted lobby")
		}
		s.Build(arcology.Founding-1, arcology.Apartment)
		if arcRoofRow(&s) != arcology.Street-1 {
			t.Fatal("upstairs apartment needs landing")
		}
		s.Build(s.RoofDeckRow()*arcology.Cols+arcology.FirstCol, arcology.Beds)
		if arcRoofRow(&s) != arcology.Street-1 {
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
		if s.Rooms[arcology.Founding+2].Name() != name || s.RoomAnchor(arcology.Founding+3) != arcology.Founding+2 || s.Build(arcology.Founding+3, arcology.Apartment) {
			t.Fatal("incorrect wide room", name)
		}
		now := time.Unix(1, 0)
		g.tapArcCell(arcology.Founding+2, now)
		g.tapArcCell(arcology.Founding+3, now.Add(time.Millisecond*100))
		if !g.arcMenu || g.cursor != arcology.Founding+2 {
			t.Fatal("both halves should inspect the same room")
		}
		s.Rooms[arcology.Founding+3] = arcology.Apartment
		if s.RoomAnchor(arcology.Founding+3) != arcology.Founding+3 {
			t.Fatal("covered older apartment")
		}
	}
}

func TestArcologySideModulesReachRoof(t *testing.T) {
	g := &Game{width: 393, height: 812, games: play.NewCollection()}
	g.Selected = play.ArcologyID
	s := &g.games.Arcology
	*s = arcology.New(true)
	s.Cash = 6_000_000
	{
		roof := arcology.Street - 1
		y := arcTop + float64(roof)*arcHeight/arcology.Rows
		for _, u := range []float64{arcShellLeft + arcStairWidth/2, arcBayLeft(s, s.StairEast) + 1.5*arcBay} {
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
			g.tapArcCell(target, time.Now())
			g.openArcMenu()
			if g.arcStair != target || g.arcInspect.title != g.arcStairName() || g.arcItems[g.arcMenuRow].choice != arcRoster {
				t.Fatal("room actions leaked into stairwell")
			}
			g.Back()
		}
	}
}

func TestArcologySquareGridFrame(t *testing.T) {
	for _, size := range [][2]float64{{381, 602}, {788, 240}, {628, 110}, {96, 96}} {
		x, y, w, h := arcGridFrame(6, 82, size[0], size[1])
		bay := arcBay * w
		story := arcHeight * h / arcology.Rows
		if math.Abs(bay-story) > 1e-9 || math.Abs(arcStairWidth*w-story) > 1e-9 {
			t.Fatal("unequal module axes", size, bay, story)
		}
		s := arcology.New(true)
		left, top := x+arcLeft*w, y+arcTop*h
		target := func(px, py float64) int { return s.RoomAnchor(arcTarget(&s, (px-x)/w, (py-y)/h)) }
		for row := 0; row < arcology.Rows; row++ {
			for col := 0; col < 4; col++ {
				i := s.RoomAnchor(row*arcology.Cols + col + arcology.FirstCol)
				for _, edge := range []float64{.01, .99} {
					want := i
					if row == s.RoofDeckRow()+1 && edge < .04 {
						want = (row-1)*arcology.Cols + col + arcology.FirstCol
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
	if !c.showLabels() {
		t.Fatal("missing initial labels")
	}
	x, y, w, h := c.frame(6, 82, 381, 602)
	u, v := arcLeft+arcWidth*.83, arcTop+arcHeight*.71
	px, py := x+u*w, y+v*h
	for _, step := range []struct{ factor, want float64 }{{1.2, 1.2}, {10, 3}, {.01, .5}, {2, 1}} {
		c.zoom(u, v, step.factor)
		if c.showLabels() != (step.want >= 1) {
			t.Fatal("map label visibility", step)
		}
		nx, ny, nw, nh := c.frame(6, 82, 381, 602)
		if math.Abs((px-nx)/nw-u) > 1e-9 || math.Abs((py-ny)/nh-v) > 1e-9 || math.Abs(nw/w-step.want) > 1e-9 || math.Abs(nh/h-step.want) > 1e-9 {
			t.Fatalf("lost room anchor or scale at %v: %+v", step, c)
		}
	}
}

func TestArcologySpeedAndReturn(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	g.arcMenu = false
	g.startArcClock()
	start := g.games.Arcology.CalendarStart
	g.gameAction(0)
	if !g.arcMenu || !g.arcSpeedMenu || g.paused {
		t.Fatal("speed chooser")
	}
	g.updatePlay(false, false, false, false, false)
	if g.games.Arcology.DayTick != 0 {
		t.Fatal("clock advanced in speed dialog")
	}
	g.chooseArcEntry(len(arcology.Speeds) - 2)
	for range 8 {
		g.updateExpansion()
	}
	if g.games.Arcology.Day != 1 || g.games.Arcology.DayTick != 80 || g.games.Rival.DayTick != 80 {
		t.Fatal("100x simulation clocks")
	}
	g.Back()
	g.galleryOrder = []int{play.ArcologyID}
	g.Open(0)
	if !g.resumeMenu || !g.setup {
		t.Fatal("missing saved-game choice")
	}
	g.confirmGame()
	if g.paused || g.setup || g.resumeMenu || g.games.Arcology.Rate() != 100 || start != g.games.Arcology.CalendarStart || g.games.Arcology.DayTick != 80 {
		t.Fatal("return changed or stopped settlement")
	}
}

func TestArcologyResidentAndLobbyActions(t *testing.T) {
	g := &Game{games: play.NewCollection()}
	s := &g.games.Arcology
	*s = arcology.New(true)
	g.cursor = arcology.Founding - 1
	s.Build(g.cursor, arcology.Apartment)
	action := func(label string) int {
		g.openArcMenu()
		for n, item := range g.arcItems {
			if item.label == label {
				return n
			}
		}
		return -1
	}
	if action("Residents") < 0 || action("Next resident") >= 0 {
		t.Fatal("expected resident submenu")
	}
	g.cursor = arcology.Founding + arcology.Cols
	if action("New Game") < 0 {
		t.Fatal("missing lobby restart")
	}
}

func TestModuleResidentInspectionPages(t *testing.T) {
	g := &Game{height: 360, width: 320, games: play.NewCollection()}
	s := &g.games.Arcology
	*s = arcology.New(true)
	home := arcology.Founding - 1
	s.Build(home, arcology.Apartment)
	for id := 1; id <= 24; id++ {
		s.People = append(s.People, arcology.Resident{ID: id, Home: home, Job: "Cafeteria crew", Cash: 100 + id})
	}
	g.tapArcCell(home, time.Now())
	for n, item := range g.arcItems {
		if item.choice == arcRoster {
			g.chooseArcEntry(n)
			break
		}
	}
	for n := 0; n < 20; n++ {
		next := -1
		for j, item := range g.arcItems {
			if item.choice == 24 {
				g.chooseArcEntry(j)
				if g.arcInspect.title != s.ResidentName(24) {
					t.Fatal("wrong person")
				}
				g.Back()
				if g.arcInspect.title != "Residents" {
					t.Fatal("roster back")
				}
				return
			}
			if item.choice == arcNextPage {
				next = j
			}
		}
		if next < 0 {
			break
		}
		g.chooseArcEntry(next)
	}
	t.Fatal("last household member unreachable")
}

func TestBlueprintAffordabilityAndIndicators(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	s := &g.games.Arcology
	g.startArcClock()
	g.gameAction(1)
	if !g.arcBuild.open {
		t.Fatal("hammer not wired")
	}
	s.Cash = s.Quote(arcology.Apartment) - 1
	if g.selectBlueprint(0) {
		t.Fatal("unaffordable blueprint selected")
	}
	s.Cash++
	if !g.selectBlueprint(0) {
		t.Fatal("affordable blueprint disabled")
	}
	s.Cash--
	g.dropBlueprint(arcology.Founding - 1)
	if !g.arcBuild.open || s.Rooms[arcology.Founding-1] != arcology.Empty {
		t.Fatal("stale quote spent cash")
	}
	g.Back()
	s.ChemicalMarket = true
	for i, m := range arcMetrics {
		r := g.metricRect(i)
		g.playTap(float64(r.Min.X+3), float64(r.Min.Y+3))
		if m.report == arcTech {
			if !g.tech.open {
				t.Fatal("technology map")
			}
			g.Back()
			continue
		}
		if !g.arcMenu || g.arcInspect.resident != m.report {
			t.Fatal("indicator", i)
		}
		g.arcMenu = false
	}
}

func TestArcologyToolbarTargets(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	g.width, g.height = 480, 800
	y := float64(g.height - 30)
	g.playTap(float64(g.width)/8, y)
	if !g.games.Arcology.DontPause {
		t.Fatal("left checkbox")
	}
	saved, err := g.store.Load()
	if err != nil || !saved.Arcology.DontPause {
		t.Fatal("background preference save", err)
	}
	g.playTap(float64(g.width)*3/8, y)
	if !g.arcSpeedMenu || !g.arcMenu {
		t.Fatal("speed control")
	}
	g.Back()
	g.playTap(float64(g.width)*7/8, y)
	if !g.arcBuild.open {
		t.Fatal("right hammer")
	}
}

func TestThousandSpeedAdvancesBothSettlements(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	g.startArcClock()
	g.openArcSpeedMenu()
	g.chooseArcEntry(len(arcology.Speeds) - 1)
	g.updateExpansion()
	for _, s := range []*arcology.Settlement{&g.games.Arcology, &g.games.Rival} {
		if s.Day != 1 || s.DayTick != 1000-arcology.DayTicks {
			t.Fatalf("clock at %d:%d", s.Day, s.DayTick)
		}
	}
	g.saveGames()
	loaded, err := g.store.Load()
	if err != nil || loaded.Arcology.Rate() != 1000 {
		t.Fatal("speed after resume", err)
	}
}

func TestModuleSecondClickKeepsActions(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	g.width, g.height = 400, 800
	s := &g.games.Arcology
	site := s.RoofDeckRow()*arcology.Cols + arcology.FirstCol
	s.Build(site, arcology.Beds)
	s.Harvested = true
	g.tapArcCell(site, time.Now())
	r, h := g.arcMenuLayout()
	g.arcInspect.tapX, g.arcInspect.tapY = float64(r.Min.X+20), float64(r.Min.Y+40+h/2)
	g.arcMenuTap(g.arcInspect.tapX, g.arcInspect.tapY)
	if !g.arcMenu || g.arcInspect.title != s.RoomName(site) || s.GardenPower[site] != 0 {
		t.Fatal("double-click activated another action")
	}
	for _, v := range g.arcItems {
		if v.label == "Inspect harvest" || v.label == "Farm designs" {
			t.Fatal(v.label)
		}
	}
}

func TestBudgetResetsIndependently(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	g.width, g.height = 400, 800
	s := &g.games.Arcology
	for _, tc := range []struct {
		coop bool
		rent int
	}{{false, 1193}, {true, 1693}} {
		*s = arcology.New(tc.coop)
		s.SetWage(2900)
		s.SetRent(2500)
		for _, kind := range []int{arcWages, arcRents} {
			g.inspectArc(kind)
			for i, item := range g.arcItems {
				if item.choice == arcResetRate {
					g.chooseArcEntry(i)
					break
				}
			}
			if s.HourlyCents != 0 || kind == arcWages && s.RentRate() != 2500 || kind == arcRents && s.RentRate() != tc.rent {
				t.Fatal("rate reset", kind)
			}
		}
	}
}

func TestExpandedFoundingStairTargets(t *testing.T) {
	s := arcology.New(true)
	for _, j := range []int{-1, 6, -2, 7} {
		if !s.Build(arcology.Founding+j, arcology.Apartment) {
			t.Fatal("expansion")
		}
	}
	y := arcTop + arcHeight*3.5/arcology.Rows
	for col := s.West; col <= s.East; col++ {
		if hit := arcTarget(&s, arcBayLeft(&s, col)+arcBay/2, y); hit != (arcology.Street-1)*arcology.Cols+col {
			t.Fatal("bay", col, hit)
		}
	}
	if arcTarget(&s, arcBayLeft(&s, s.StairWest)-arcBay/2, y) != westStair || arcTarget(&s, arcBayLeft(&s, s.StairEast)+1.5*arcBay, y) != eastStair {
		t.Fatal("founding stair hit after expanding")
	}
}

func TestPlaceBelowBasement(t *testing.T) {
	g := &Game{width: 393, height: 812, store: &storage.Store{Root: t.TempDir()}, games: play.NewCollection()}
	g.Selected = play.ArcologyID
	g.games.Arcology = arcology.New(true)
	s := &g.games.Arcology
	g.arcBuild.selected = arcology.Apartment
	g.refreshBlueprints()
	if g.arcBuild.sites[s.Floors()*arcology.Cols+s.West+1] {
		t.Fatal("early excavation site")
	}
	s.PeakResidents = 50
	for n := 0; n < 9; n++ {
		row := s.Floors()
		i := row*arcology.Cols + s.West + 1
		g.arcCamera.depth = float64(row+1-arcology.Rows) * arcHeight / arcology.Rows
		g.arcCamera.pan(0, -arcHeight/arcology.Rows)
		x, y, w, h := g.gameRect()
		gx, gy, gw, gh := g.arcCamera.frame(x, y, w, h)
		gx, gy, gw, gh = settlementFrame(s, gx, gy, gw, gh)
		px, py := gx+gw*(arcBayLeft(s, i%arcology.Cols)+arcBay/2), gy+gh*(arcTop+(float64(row)+.5)*arcHeight/arcology.Rows)
		if g.buildTarget(px, py) != i {
			t.Fatal("subsoil target", n)
		}
		if n%2 == 0 {
			g.arcBuild.selected = arcology.Apartment
			g.refreshBlueprints()
			if !g.arcBuild.sites[i] {
				t.Fatal("missing blueprint site", n)
			}
			g.dropBlueprint(i)
		} else {
			now := time.Now()
			g.tapArcCell(i, now)
			g.tapArcCell(i, now.Add(time.Millisecond))
			if !g.arcBuild.open {
				t.Fatal("missing catalog", n)
			}
			pickArcModule(t, g, 0, arcology.Apartment)
			g.playTap(px, py)
		}
		if s.Rooms[i] != arcology.Apartment || s.Floors() != row+1 {
			t.Fatal("failed normal placement", n)
		}
	}
}

func TestAnnualTradeNavigation(t *testing.T) {
	g := &Game{width: 393, height: 812}
	s := &g.games.Arcology
	s.Months = []arcology.MonthAccounts{{Month: "2025-12", ExportValue: 100}, {Month: "2026-01", ExportValue: 200}, {Month: "2026-02", ExportValue: 400}}
	s.CompactAccounts()
	g.arcAccounts(arcTrade)
	check := func(period, balance string) {
		t.Helper()
		found := map[string]bool{}
		for _, e := range g.arcInspect.lines {
			found[e.label] = true
		}
		if !found[period] || !found[balance] || !found["All recorded trade\t"+arcCents(700)] {
			t.Fatal(g.arcInspect.lines)
		}
	}
	selectPeriod := func(choice int) {
		t.Helper()
		for _, e := range g.arcInspect.lines {
			if e.choice == choice {
				g.arcItems = []arcEntry{e}
				g.chooseArcEntry(0)
				return
			}
		}
		t.Fatal("missing accounting period navigation")
	}
	check("Reporting month\t2026-02", "Monthly trade balance\t"+arcCents(400))
	selectPeriod(arcEarlier)
	check("Reporting year\t2026", "Annual trade balance\t"+arcCents(600))
	selectPeriod(arcEarlier)
	check("Reporting year\t2025", "Annual trade balance\t"+arcCents(100))
	selectPeriod(arcLater)
	selectPeriod(arcLater)
	check("Reporting month\t2026-02", "Monthly trade balance\t"+arcCents(400))
}

func TestTopModuleRaiseActions(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	s := &g.games.Arcology
	col := s.StairWest
	row := arcStairTopRow(s, col)
	g.extendTransport(row*arcology.Cols+col, westStair, false)
	if arcStairTopRow(s, col) != row-1 {
		t.Fatal("founding stair extension")
	}
	col = s.West - 1
	i := (arcology.Street-1)*arcology.Cols + col
	if !s.Build(i, arcology.Stairwell) {
		t.Fatal("new stair")
	}
	top, _, _ := s.StairSpan(col)
	i = top*arcology.Cols + col
	g.extendTransport(i, 0, false)
	if s.Rooms[i-arcology.Cols] != arcology.Stairwell {
		t.Fatal("new stair extension")
	}
}
func TestTechnologyCatalogCoverage(t *testing.T) {
	seen := map[arcology.Room]bool{}
	for charter, tree := range ownershipTrees {
		local := map[arcology.Room]bool{}
		for _, branch := range tree {
			for _, r := range branch.rooms {
				if local[r] || arcFlow(r) == "" {
					t.Fatal(r)
				}
				local[r] = true
				seen[r] = true
			}
		}
		coop := charter == 1
		if local[arcology.Center] != coop || local[arcology.LargeBiogas] != coop || local[arcology.Board] == coop || local[arcology.Treatment] == coop {
			t.Fatal("charter catalog", charter)
		}
	}
	for _, tab := range arcTabs {
		for _, r := range tab.rooms {
			if !seen[r] {
				t.Fatal("missing technology", r)
			}
		}
	}
	s := arcology.New(true)
	state := s.Technology()
	if state.Unlocked(arcology.Lift) || state.Unlocked(arcology.Board) || !state.Unlocked(arcology.Center) {
		t.Fatal("founding tech")
	}
	s.Harvested = true
	s.PeakResidents = 75
	s.Build((arcology.Street+1)*arcology.Cols+s.West, arcology.Well)
	state = s.Technology()
	if !state.Unlocked(arcology.Office) || !state.Unlocked(arcology.Biogas) || state.Unlocked(arcology.Treatment) {
		t.Fatal("late tech")
	}
}

func TestFoodStatementSeparatesHarvestFromTrade(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	s := &g.games.Arcology
	if !g.metricRect(chemicalMetricRow).Empty() {
		t.Fatal("chemical indicator before demand")
	}
	s.Last = arcology.Ledger{Harvest: 90, IndoorMeals: [5]int{20, 0, 30, 10, 10}, Served: 25, FoodDemand: 25, FoodNet: 65, Exported: 7, Imported: 2, FoodTradeDollars: 19, ChemicalOut: 9}
	g.inspectArc(arcFood)
	rows := map[string]bool{}
	for _, line := range g.arcInspect.lines {
		rows[line.label] = true
	}
	for _, want := range []string{"Roof gardens\t20", "Total local harvest\t90", "Consumption (meals eaten)\t-25", "Local output less consumption\t65", "Total exported\t7", "Net exports\t5", "Trade balance\t" + arcCents(1900)} {
		if !rows[want] {
			t.Error("missing", want)
		}
	}
}

func TestRecyclingFarmInspection(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	s := &g.games.Arcology
	s.Recycling, s.Chemicals = 7, 99
	g.cursor = arcology.Founding
	for room, want := range map[arcology.Room]string{arcology.Aquaculture: "Recycling per batch: 3 (7 stored)", arcology.Mycoculture: "Recycling per batch: 1 (7 stored)", arcology.Hydroponics: "Chemicals per batch: 2 (99 stored)"} {
		s.Rooms[g.cursor] = room
		g.inspectArc(0)
		found := false
		for _, e := range g.arcInspect.lines {
			if e.label == want {
				found = true
			}
			if room != arcology.Hydroponics && strings.Contains(strings.ToLower(e.label), "chemical") {
				t.Fatalf("%v showed %q", room, e.label)
			}
		}
		if !found {
			t.Fatal(room, want, g.arcInspect.lines)
		}
	}
}

func TestResourceStocksAndPopulationLayout(t *testing.T) {
	g := idleGame(t, play.ArcologyID)
	s := &g.games.Arcology
	s.Last.FoodNet, s.Food = -27, 518
	s.Last.ChemicalMade, s.Last.ChemicalDemand, s.Chemicals = 31, 6, 74
	if v, n := stockMetric(s, arcFood); v != -27 || n != 518 {
		t.Fatal(v, n)
	}
	if v, n := stockMetric(s, arcChemicals); v != 25 || n != 74 {
		t.Fatal(v, n)
	}
	pop := chemicalMetricRow + 1
	old := g.metricRect(pop)
	s.ChemicalMarket = true
	chem := g.metricRect(chemicalMetricRow)
	if arcMetrics[pop].report != arcPopulation || arcMetrics[chemicalMetricRow].icon != "1f9ea" || chem.Min != old.Min || chem.Max.Y != g.metricRect(pop).Min.Y {
		t.Fatal("unlocked row positions", old, chem, g.metricRect(pop))
	}
}

func TestRemoveShaftFromLandingAndHoist(t *testing.T) {
	for _, kind := range []arcology.Room{arcology.Lift, arcology.FreightShaft} {
		g := &Game{width: 393, height: 812, store: &storage.Store{Root: t.TempDir()}, games: play.NewCollection()}
		g.games.New(play.ArcologyID, 1, 3)
		s := &g.games.Arcology
		s.PeakResidents = 50
		col := arcology.FirstCol + 6
		bay := (s.LobbyRow()-2)*arcology.Cols + col
		if !s.Build(bay, kind) {
			t.Fatal("build")
		}
		choose := func(id int) {
			t.Helper()
			for n, item := range g.arcItems {
				if item.choice == id {
					g.chooseArcEntry(n)
					return
				}
			}
			t.Fatalf("missing action %d in %v", id, g.arcItems)
		}
		g.cursor = bay
		g.openArcMenu()
		choose(arcRemoveShaft)
		if g.arcItems[g.arcMenuRow].label != "Keep shaft" {
			t.Fatal("unsafe default")
		}
		choose(arcModuleBack)
		if !s.BuiltStop(col, s.LobbyRow()) {
			t.Fatal("cancellation removed shaft")
		}
		g.cursor = s.MachineryRow(col)*arcology.Cols + col
		g.openArcMenu()
		choose(arcRemoveShaft)
		choose(arcConfirmRemoval)
		game, err := g.store.Load()
		if err != nil || game.Arcology.BuiltStop(col, s.LobbyRow()) || g.arcMenu {
			t.Fatal("saved removal", err)
		}
	}
}

func TestDownwardExtensionUsesNextBasement(t *testing.T) {
	for _, kind := range []arcology.Room{arcology.Lift, arcology.FreightShaft} {
		g := &Game{width: 393, height: 812, games: play.NewCollection(), store: &storage.Store{Root: t.TempDir()}}
		g.games.New(play.ArcologyID, 1, 1)
		s := &g.games.Arcology
		s.PeakResidents = 50
		col := arcology.FirstCol + 6
		i := s.LobbyRow()*arcology.Cols + col
		if !s.Build(i, kind) {
			t.Fatal("initial shaft")
		}
		for range 4 {
			r, target := g.extensionChoice(i, 0, true)
			if r != kind || target != i+arcology.Cols {
				t.Fatal("next basement", i, r, target)
			}
			cash := s.Cash
			g.extendTransport(i, 0, true)
			if !s.ShaftStop(col, target/arcology.Cols) || s.Cash != cash-s.Quote(kind) || !s.Valid() {
				t.Fatal("extension", target)
			}
			if r, _ := g.extensionChoice(i, 0, true); r != arcology.Empty {
				t.Fatal("arrow on intermediate landing")
			}
			i = target
		}
		if !s.Build(i+arcology.Cols, arcology.Apartment) {
			t.Fatal("blocked basement setup")
		}
		if r, _ := g.extensionChoice(i, 0, true); r != arcology.Empty {
			t.Fatal("arrow into occupied room")
		}
	}
}

func TestFullFactoryList(t *testing.T) {
	g := &Game{width: 320, height: 480, games: play.NewCollection()}
	g.games.New(play.ArcologyID, 1, 1)
	g.Selected = play.ArcologyID
	g.openBuilder()
	g.builderTap(310, 60)
	b := &g.arcBuild
	n := 0
	for section, group := range arcology.Sections {
		if b.visible[b.tab][n] != arcology.RoomCount+arcology.Room(section) {
			t.Fatal("heading", section)
		}
		g.factoryRowAction(n)
		n++
		for _, r := range group.Rooms {
			if b.visible[b.tab][n] != r || !strings.HasSuffix(factoryDescription(r), ".") {
				t.Fatal("description", r)
			}
			n++
		}
	}
	if n != len(b.visible[b.tab]) {
		t.Fatal("missing rows")
	}
	for range n {
		g.expansionDirection(3)
	}
	box := g.blueprintRect(n - 1)
	if row, ok := g.blueprintAt(40, float64(box.Max.Y-3)); !ok || row != n-1 || box.Max.Y > g.height-45 || b.allowed[arcology.ClayMine] {
		t.Fatal("last mine", row, box, b.scroll)
	}
	scroll := b.scroll
	g.expansionDirection(0)
	g.expansionDirection(2)
	if b.scroll != scroll {
		t.Fatal("tab switch lost offset")
	}
	g.Back()
	g.openBuilder()
	if b.tab != factoryTab || b.scroll != scroll {
		t.Fatal("reopen lost factory location")
	}
	g.scrollFactories(-99999)
	if b.scroll != 0 {
		t.Fatal("first heading unreachable")
	}
}

func TestTenCarLandingInspection(t *testing.T) {
	for _, kind := range []arcology.Room{arcology.Lift, arcology.FreightShaft} {
		g := idleGame(t, play.ArcologyID)
		s := &g.games.Arcology
		s.PeakResidents = 50
		col := arcology.FirstCol + 6
		bay := (s.LobbyRow()-1)*arcology.Cols + col
		if !s.Build(bay, kind) {
			t.Fatal("shaft setup")
		}
		g.cursor = bay
		g.openArcMenu()
		cash := s.Cash
		freight := kind == arcology.FreightShaft
		action := arcAddPassenger
		if freight {
			action = arcAddFreight
		}
		for count := 1; count <= 10; count++ {
			add := -1
			summary := false
			for _, entry := range g.arcInspect.lines {
				if strings.HasPrefix(entry.label, "Car ") {
					t.Fatal("individual car row", entry.label)
				}
				if entry.label == fmt.Sprintf("Cars: %d/10   Capacity: 8 per car", count) {
					summary = true
				}
			}
			for n, entry := range g.arcItems {
				if entry.choice == action {
					add = n
				}
			}
			if !summary || (add >= 0) != (count < 10) {
				t.Fatal(kind, count, g.arcItems)
			}
			if add >= 0 {
				g.chooseArcEntry(add)
			}
		}
		if s.AddCar(col, freight) || cash-s.Cash != 9*arcology.ExtraCarCost {
			t.Fatal("purchase limit")
		}
		loaded, err := g.store.Load()
		if err != nil || loaded.Arcology.CarCount(col, freight) != 10 {
			t.Fatal("saved fleet", err)
		}
	}
}

func TestLowerBothFoundingStairsAndBuiltStair(t *testing.T) {
	for _, stair := range []int{westStair, eastStair, 0} {
		g := idleGame(t, play.ArcologyID)
		s := &g.games.Arcology
		col := s.StairWest
		if stair == eastStair {
			col = s.StairEast
		}
		if stair == 0 {
			col = s.StairEast + 1
			if !s.Build((s.LobbyRow()-1)*arcology.Cols+col, arcology.Stairwell) {
				t.Fatal("new stair")
			}
		}
		row := s.BasementBottom(col)
		if r, _ := g.extensionChoice(row*arcology.Cols+col, stair, true); r != arcology.Empty {
			t.Fatal("early excavation")
		}
		s.PeakResidents = 50
		for range 3 {
			g.cursor = row*arcology.Cols + col
			g.arcStair = stair
			g.openArcMenu()
			n := -1
			for j, item := range g.arcItems {
				if item.choice == arcExtendDown {
					n = j
				}
			}
			if n < 0 {
				t.Fatal("missing down action", stair, row)
			}
			cash := s.Cash
			g.chooseArcEntry(n)
			row++
			if cash-s.Cash != s.Quote(arcology.Stairwell) || s.BasementBottom(col) != row || !s.Valid() {
				t.Fatal("excavation", stair, row)
			}
			if stair == 0 {
				if s.Rooms[row*arcology.Cols+col] != arcology.Stairwell || s.StairColumn(row, s.LobbyRow(), col) != col {
					t.Fatal("player-built route")
				}
			} else if s.Rooms[row*arcology.Cols+col] != arcology.Empty {
				t.Fatal("founding stairs overwrote neighboring bay")
			}
			if r, _ := g.extensionChoice(g.cursor, stair, true); r != arcology.Empty {
				t.Fatal("intermediate arrow")
			}
		}
		loaded, err := g.store.Load()
		if err != nil || loaded.Arcology.BasementBottom(col) != row {
			t.Fatal(err)
		}
	}
}
