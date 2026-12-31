package app

import (
	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/robinson"
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"time"

	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func (g *Game) initGames(root string) {
	g.games = play.NewCollection()
	if root == "" {
		root = storage.DefaultRoot()
	}
	g.store = &storage.Store{Root: root}
	g.loadGames()
	g.initPreviews()
	installLifecycle(g)
}

// SetStorage is called before Android starts its update loop.
func (g *Game) SetStorage(root string) { g.store = &storage.Store{Root: root}; g.loadGames() }
func (g *Game) loadGames() {
	if c, err := g.store.Load(); err == nil {
		g.games = c
	}
	g.Plays = g.games.Plays
	g.galleryOrder = g.State.Order()
	g.snapshot()
}

type gameSnapshot struct {
	data []byte
	err  error
}

func (g *Game) snapshot() {
	data, err := g.games.Encode()
	g.saveSnapshot.Store(&gameSnapshot{data, err})
}
func (g *Game) saveGames() { g.snapshot(); g.Flush() }

// Flush writes an immutable snapshot, so Android can save while its view is suspending.
func (g *Game) Flush() {
	// Selection and persistence share one order across game/lifecycle callers.
	g.flushMu.Lock()
	defer g.flushMu.Unlock()
	if snapshot := g.saveSnapshot.Load(); snapshot != nil {
		err := snapshot.err
		if err == nil {
			err = g.store.Save(snapshot.data)
		}
		if err != nil {
			message := err.Error()
			g.saveError.Store(&message)
		} else {
			g.saveError.Store(nil)
		}
	}
}
func (g *Game) Suspend() { g.away.Store(true); g.pendingSuspend.Store(true); g.Flush() }
func (g *Game) Resume()  { g.away.Store(false) }
func (g *Game) pauseGame() {
	g.cancelBoardSearch()
	if g.Selected != play.ArcologyID {
		g.arcMenu = false
	}
	g.arcTapTime = time.Time{}
	g.games.Pause()
	g.paused = true
	g.aiClock = 0
	g.saveGames()
}
func (g *Game) Back() {
	if g.islandOpen() {
		if g.island.seedInfo {
			g.island.seedInfo = false
			return
		}
		if g.games.Robinson.ChoosingSeed {
			g.games.Robinson.FormationPage = uint8(len(robinson.FormationTitles))
			g.island.filmTick = chapterTicks - 1
			g.saveGames()
			return
		}
		if g.games.Robinson.FormationPage > 0 {
			g.finishFormation()
			return
		}
		g.closeIsland()
		return
	}
	if g.shoreBag.open != 0 {
		g.finishFoodTap()
		if g.shoreBag.open == robinson.PersonalPack {
			g.shoreTool = shoreTools{}

		}
		g.shoreBag = shoreInventoryUI{}
		g.pressed = false
		return
	}
	if !g.Settings && (g.shoreTool.build || g.shoreMenu || g.shoreTool.blueprint > 0) {
		g.shoreTool = shoreTools{}

		g.shoreMenu = false
		g.pressed = false
		return
	}
	g.shoreTool.tapped = time.Time{}
	if g.cottageMix.open {
		g.cottageMix.open = false
		return
	}
	if g.cottagePlaying() && g.games.Cottage.Panel() {
		g.closeCottagePanel()
		return
	}
	if g.tech.open {
		g.closeTech()
		return
	}
	if g.Settings {
		g.Settings = false
		return
	}
	if g.arcBuild.open || g.arcBuild.placing {
		g.arcBuild = arcBuilder{}
		return
	}
	if g.arcMenu {
		if g.arcReplacing {
			g.openArcMenu()
			return
		}
		if g.arcInspect.title != "" && (g.arcInspect.resident == arcWages || g.arcInspect.resident == arcRents) {
			g.arcAccounts(arcBudget)
			return
		}
		if g.arcInspect.title != "" && g.arcInspect.resident < 0 {
			g.openArcMenu()
			return
		}
		if g.arcInspect.title != "" && g.arcInspect.resident > 0 {
			g.inspectArc(arcRoster)
			return
		}
		g.arcInspect.title = ""
		g.arcSpeedMenu = false
		g.arcMenu = false
		return
	}
	if g.salvagePanelOpen() {
		g.salvageUI.open = false
		return
	}
	if g.Selected == play.BloomID && (g.bloomPicker || g.bloomPlacing) {
		g.bloomPicker = false
		g.bloomPlacing = false
		return
	}
	if g.Selected >= 0 {
		g.pauseGame()
		g.mergeQueue = nil
		g.mergeAnimation = 0
		g.setup = false
		g.restartConfirm = false
	}
	g.State.Back()
	if g.Tab == menu.Discover {
		g.galleryOrder = g.State.Order()
		g.Focus = min(g.Focus, max(0, len(g.galleryOrder)-1))
		g.Clamp(g.height)
	}
}
func (g *Game) Open(row int) {
	if row < 0 || row >= len(g.galleryOrder) {
		return
	}
	g.Focus = row
	g.Selected = g.galleryOrder[row]
	if g.Selected < 0 {
		return
	}
	id := g.Selected
	g.atlas = islandAtlas{}
	g.island = islandNavigation{focus: g.games.Robinson.IslandAt}
	g.shoreTool = shoreTools{}
	g.shoreClock = shoreAwayClock{}
	g.shoreFX = shoreFeedback{}
	g.shoreMenu = false
	g.cottageMix.enabled = [len(soundFiles)]bool{}
	g.cottageMix.volume = [len(soundFiles)]float64{}
	g.cottageMix.open = false
	g.cottageMix.selected = 0
	g.shoreBag = shoreInventoryUI{}
	g.cottageView = cottageCamera{}
	g.radio.bar = radioToolbar{}
	g.salvageUI = salvagePanel{}
	g.setup = true
	g.resumeMenu = g.games.Ready[id]
	g.option = 0
	if !g.resumeMenu {
		g.prepareNewGame()
	}
	g.cursor = 0
	g.bloomPicker = false
	g.bloomPlacing = false
	g.paused = id == play.SnakeID || id == play.BounceID || id == play.TerritoryID
	if id >= play.CalibanID {
		g.paused = true
	}
	if id == play.ChessID || id == play.CheckersID || id == play.DeductionID || id == play.ShiftID || id == play.ClusterID || id == play.RobinsonID || id == play.SalvageID || id == play.ArcologyID || id == play.CottageID {
		g.paused = false
	}
	g.restartConfirm = false
	g.pressed = false
	g.arcBuild = arcBuilder{}
	if id == play.RobinsonID && !g.resumeMenu {
		g.startGame()
	}
}
func (g *Game) SetTab(tab int) { g.State.SetTab(tab); g.galleryOrder = g.State.Order() }

func (g *Game) prepareNewGame() {
	g.arcCamera = arcCamera{}
	g.resumeMenu = false
	g.charterScroll = 0
	g.setup = true
	g.option = 0
	if b := g.games.Board(g.Selected); b != nil {
		g.option = 1
		g.levelFocus = false
		g.boardLevel = play.Medium
		if g.games.Ready[g.Selected] {
			g.boardLevel = b.Difficulty
			g.option = b.Players
		}
	}
	switch g.Selected {
	case play.TerritoryID:
		g.prepareTerritorySetup()
	case play.BloomID, play.StackID:
		g.option = 1
	}
}

func (g *Game) startGame() {
	if g.Selected < 0 {
		return
	}
	if g.resumeMenu && g.option == 1 {
		g.prepareNewGame()
		if g.Selected != play.RobinsonID {
			return
		}
	}
	if g.resumeMenu {
		g.resumeMenu = false
		g.setup = false
		if g.Selected == play.ArcologyID {
			g.startArcClock()
			g.arcStair = 0
			g.arcFocus = false
			g.cursor = g.games.Arcology.UpperRows*arcology.Cols + arcology.Founding - 1
			g.arcChoice = 0
		}
		if g.Selected == play.RobinsonID {
			g.paused = false
			g.games.Robinson.Destination = 0
			g.games.Robinson.LootOnArrival = false
			g.cursor = g.games.Robinson.Player
			g.shoreMenu, g.shoreChoice = false, 0
		}
		if g.Selected == play.CottageID {
			g.games.Cottage.EnterCottage()
		}
		g.games.Plays[g.Selected]++
		g.Plays = g.games.Plays
		g.saveGames()
		return
	}
	if g.Selected == play.TerritoryID {
		g.games.Territory = g.territoryDrafts[g.option]
		g.games.Ready[play.TerritoryID] = true
		g.games.Plays[play.TerritoryID]++
	} else {
		g.games.New(g.Selected, g.option, rand.Uint64())
		if b := g.games.Board(g.Selected); b != nil {
			b.Difficulty = g.boardLevel
		}
		if g.Selected == play.SalvageID {
			g.salvageUI = salvagePanel{}
		}
		switch g.Selected {
		case play.BloomID:
			g.games.Bloom.Speed = g.option
		case play.StackID:
			g.games.Stack.Pace = g.option
		}
	}
	g.mergeAnimation = 0
	g.mergeQueue = nil
	g.Plays = g.games.Plays
	g.setup = false
	g.paused = g.Selected == play.BloomID
	g.restartConfirm = false
	g.cursor = 0
	if g.Selected == play.RobinsonID {
		g.island = islandNavigation{}
		g.games.Robinson.StoryPage = 1
		g.cursor = g.games.Robinson.WreckTile()
		g.shoreClock = shoreAwayClock{}
		g.shoreFX = shoreFeedback{}
		g.shoreScale = 1
		g.shorePanX, g.shorePanY = 0, 0
		g.shoreMenu, g.shoreChoice = false, 0
	}
	if g.Selected == play.ArcologyID {
		g.startArcClock()
		g.arcStair = 0
		g.arcFocus = false
		g.cursor = g.games.Arcology.UpperRows*arcology.Cols + arcology.Founding - 1
		g.arcChoice = 0
	}
	g.aiClock = 0
	g.saveGames()
}
func (g *Game) startArcClock() {
	g.games.Arcology.StartCalendar(time.Now())
	g.games.Rival.CalendarStart = g.games.Arcology.CalendarStart
	g.arcFrames = 0
	g.arcSpeedMenu = false
}
func (g *Game) catalogRail() bool {
	return !g.setup && !g.bloomPicker && g.Selected >= 0 && (g.Selected < play.RobinsonID || g.Selected >= play.PachinkoID) && g.width >= 480 && g.width > g.height
}
func (g *Game) railLeft() int { return g.width - min(264, max(180, g.width/3)) }
func (g *Game) railButton(slot int) image.Rectangle {
	left := g.railLeft()
	width := (g.width - left) / 2
	x := left + (slot%2)*width
	y := g.height - 102 + slot/2*50
	return image.Rect(x+3, y, x+width-3, y+46)
}
func (g *Game) gameDetailPoint() (float64, float64) {
	if g.catalogRail() {
		return float64(g.railLeft()+g.width) / 2, menu.Header + 19
	}
	_, y, _, h := g.gameRect()
	return float64(g.width) / 2, y + h + 18
}
func (g *Game) gameRect() (x, y, w, h float64) {
	x, w = g.cardBounds()
	if g.Selected == play.CottageID {
		bottom := 98
		if g.cottageTwoRows() {
			bottom += 52
		}
		return 0, menu.Header, float64(g.width), max(1., float64(g.height-menu.Header-bottom))
	}
	y = menu.Header + 8
	if g.Selected == play.ArcologyID {
		y = 82
		h = math.Max(40, float64(g.height)-y-128)
		return 6, y, float64(g.width - 12), h
	}
	if g.Selected == play.RobinsonID {
		y = menu.Header + 24
		return 0, y, float64(g.width), max(1, float64(g.height)-y)
	}
	h = math.Max(80, float64(g.height)-y-155)
	available := float64(g.width)
	if g.catalogRail() {
		available = float64(g.railLeft())
		w = available - 16
		h = math.Max(1, float64(g.height)-y-8)
	}
	switch g.Selected {
	case play.MergeID, play.FlowID, play.CalibanID, play.BloomID, play.EchoID, play.PlanetsID, play.DriftID, play.DeductionID, play.ClusterID, play.WaveID, play.ShiftID, play.Connect3ID, play.ChessID, play.CheckersID:
		w = math.Min(w, h)
		h = w
	case play.SnakeID:
		h = math.Min(h, w*float64(play.SnakeH)/play.SnakeW)
		w = h * play.SnakeW / play.SnakeH
	case play.LinearID:
		h = math.Min(h, w*6/7)
		w = h * 7 / 6
	case play.PachinkoID:
		h = math.Min(h, w*1.3)
		w = h / 1.3
	case play.StackID:
		h = math.Min(h, w*2)
		w = h / 2
	case play.CrossingID:
		h = math.Min(h, w*11/9)
		w = h * 9 / 11
	default:
		h = math.Min(h, w/1.2)
		w = h * 1.2
	}
	x = (available - w) / 2
	return
}
func (g *Game) gameAction(slot int) {
	if slot == 0 && !g.setup && g.games.Board(g.Selected) != nil {
		g.cancelBoardSearch()
	}
	if g.Selected == play.CottageID && !g.setup && !g.paused && !g.restartConfirm {
		s := &g.games.Cottage
		scene := s.Scene
		if s.Act(slot) {
			g.cursor = slot
			if s.Actions()[min(slot, len(s.Actions())-1)] == "" {
				g.cursor = 0
			}
			if s.Scene != scene {
				if s.Scene == cottage.Visit {
					g.shoreBag = shoreInventoryUI{}
					g.cottageView = cottageCamera{}
				}
				g.cursor = 0
			}
			g.saveGames()
		}
		return
	}
	if g.Selected == play.SalvageID && !g.setup && g.salvageUI.open {
		return
	}
	if g.Selected >= play.FlowID && g.Selected != play.SalvageID && !g.setup && g.additionAction(slot) {
		g.saveGames()
		return
	}
	if g.setup {
		switch slot {
		case 0:
			g.startGame()
		case 1:
			g.Back()
		}
		return
	}
	switch slot {
	case 0:
		if g.restartConfirm {
			g.restartConfirm = false
			g.prepareNewGame()
			return
		}
		switch g.Selected {
		case play.SnakeID:
			g.paused = false
			if g.games.Snake.Running {
				g.pauseGame()
			} else if !g.games.Snake.Over {
				g.games.Snake.Running = true
			}
		case play.BounceID:
			g.paused = false
			if g.games.Bounce.Running {
				g.pauseGame()
			} else {
				g.games.Bounce.Serve()
			}
		default:
			g.paused = !g.paused
			if !g.paused && g.Selected == play.CottageID {
				g.games.Cottage.EnterCottage()
			}
		}
	case 1:
		if g.restartConfirm {
			g.restartConfirm = false
		} else {
			g.restartConfirm = true
			g.pauseGame()
		}
	case 2:
		if g.restartConfirm {
			g.restartConfirm = false
			return
		}
		switch g.Selected {
		case play.MergeID:
			g.games.Merge.Undo()
			g.mergeAnimation = 0
			g.mergeQueue = nil
			g.flash = 12
		case play.LinearID:
			if g.games.Linear.Over {
				g.startGame()
			}
		}
	case 3:
		if g.Selected == play.MergeID {
			g.symbols = !g.symbols
		}
	}
	g.saveGames()
}
func (g *Game) direction(d int) {
	if g.setup {
		if g.boardSetup() {
			step := [4]int{-1, 0, 1, 0}[d]
			if d == 1 {
				g.levelFocus = false
			}
			if d == 3 && g.option < 2 {
				g.levelFocus = true
			}
			if g.levelFocus {
				g.boardLevel = max(1, min(len(play.BoardLevels), g.boardLevel+step))
			} else {
				g.option = max(0, min(2, g.option+step))
			}
			return
		}
		if d == 0 || d == 1 {
			g.option = max(0, g.option-1)
		} else {
			g.option = min(g.optionCount()-1, g.option+1)
		}
		if g.choosingCharter() {
			g.showCharter(g.option)
		}
		return
	}
	if (g.paused && g.Selected != play.BloomID) || g.restartConfirm {
		return
	}
	if g.Selected >= play.FlowID {
		if g.Selected == play.CottageID {
			actions := g.games.Cottage.Actions()
			step := 1
			if d <= 1 {
				step = -1
			}
			if g.cottageTwoRows() && (d == 1 || d == 3) {
				step *= 3
			}
			for range actions {
				g.cursor = (g.cursor + step + len(actions)) % len(actions)
				if actions[g.cursor] != "" {
					break
				}
			}
			return
		}
		g.additionDirection(d)
		return
	}
	switch g.Selected {
	case play.MergeID:
		if g.mergeAnimation > 0 {
			if len(g.mergeQueue) < 4 {
				g.mergeQueue = append(g.mergeQueue, d)
			}
			return
		}
		before := g.games.Merge.Cells
		if g.games.Merge.Move(d) {
			g.mergeBefore = before
			g.mergeTargets = g.games.Merge.Travel
			g.mergeAnimation = 12
			g.flash = 14
			g.saveGames()
		}
	case play.SnakeID:
		g.games.Snake.Turn(d)
		if !g.games.Snake.Over {
			g.games.Snake.Running = true
		}
		g.saveGames()
	case play.LinearID:
		if d == 0 {
			g.cursor = max(0, g.cursor-1)
		}
		if d == 2 {
			g.cursor = min(6, g.cursor+1)
		}
	case play.TerritoryID:
		g.cursor = g.games.Territory.Terrain.Neighbor(g.cursor, d)
	case play.BounceID:
		if d == 1 {
			g.games.Bounce.Move(g.games.Bounce.Player - .055)
		}
		if d == 3 {
			g.games.Bounce.Move(g.games.Bounce.Player + .055)
		}
	}
}
func (g *Game) confirmGame() {
	if g.Selected == play.BloomID && (g.bloomPicker || g.bloomPlacing) {
		g.confirmBloomPattern()
		return
	}
	if g.setup {
		g.startGame()
		return
	}
	if g.restartConfirm {
		g.gameAction(0)
		return
	}
	if g.Selected == play.BloomID && g.paused {
		g.games.Bloom.Toggle(g.cursor)
		g.saveGames()
		return
	}
	if g.paused {
		g.gameAction(0)
		return
	}
	if g.Selected >= play.FlowID {
		if g.Selected == play.CottageID {
			g.gameAction(g.cursor)
			return
		}
		g.additionConfirm()
		g.saveGames()
		return
	}
	switch g.Selected {
	case play.SnakeID, play.BounceID:
		g.gameAction(0)
	case play.LinearID:
		g.dropLinear(g.cursor)
	case play.TerritoryID:
		if !g.paused {
			g.games.Territory.Choose(g.cursor)
			g.saveGames()
		}
	}
}
func (g *Game) dropLinear(col int) {
	l := &g.games.Linear
	if !g.paused && !g.restartConfirm && (l.TwoPlayers || l.Turn == l.Human) {
		if l.Drop(col) {
			g.flash = 12
			g.aiClock = 0
			g.saveGames()
		}
	}
}
func (g *Game) optionCount() int {
	if !g.resumeMenu && g.Selected == play.PachinkoID {
		return len(play.Boards)
	}
	if g.resumeMenu {
		return 2
	}
	switch g.Selected {
	case play.MergeID, play.PlanetsID, play.TerritoryID:
		return 3
	}
	return len(g.setupLabels())
}
func (g *Game) playTap(x, y float64) {
	if g.setup && !g.resumeMenu && g.Selected == play.PachinkoID {
		for i := range play.Boards {
			bx, by, w, h := g.boardChoice(i)
			if x >= bx && x < bx+w && y >= by && y < by+h {
				g.option = i
				g.startGame()
				return
			}
		}
		return
	}
	if g.Selected == play.Connect3ID && !g.setup && !g.restartConfirm {
		for i := range iconSets {
			a, b, w, h := g.iconChoice(i)
			if x >= a && x < a+w && y >= b && y < b+h {
				g.icons = i
				return
			}
		}
	}
	if g.tapCottageTools(int(x), int(y)) {
		return
	}
	if g.cottageInside() {
		_, by, _, h := g.gameRect()
		if y >= by+h && y < by+h+35 {
			g.shoreBag = shoreInventoryUI{}
			g.cottageView = cottageCamera{}
			return
		}
	}

	if g.cottageTwoRows() {
		for i := range g.games.Cottage.Actions() {
			if image.Pt(int(x), int(y)).In(g.dressButton(i)) {
				g.gameAction(i)
				return
			}
		}
		if y >= float64(g.height-114) {
			return
		}
	}
	if g.arcBuild.open || g.arcBuild.placing {
		g.builderTap(x, y)
		return
	}
	if !g.arcMenu && !g.setup && g.Selected == play.ArcologyID {
		for i, m := range arcMetrics {
			if image.Pt(int(x), int(y)).In(g.metricRect(i)) {
				g.arcInspect.month = ""
				if m.report == arcTech {
					g.openTech()
				} else {
					g.inspectArc(m.report)
				}
				return
			}
		}
	}
	if g.arcMenu {
		g.arcMenuTap(x, y)
		g.saveGames()
		return
	}
	if g.choosingCharter() {
		g.charterTap(int(x), int(y))
		return
	}
	if g.Selected == play.BloomID && g.bloomPicker {
		g.bloomPickerTap(x, y)
		return
	}
	if g.setup && !g.resumeMenu && g.Selected == play.PlanetsID {
		for i := 0; i < 3; i++ {
			bx, by, bw, bh := g.planetChoiceRect(i)
			if x >= bx && x < bx+bw && y >= by && y < by+bh {
				g.option = i
				g.startGame()
				return
			}
		}
		return
	}
	if g.setup && !g.resumeMenu && g.Selected == play.MergeID {
		for i := 0; i < 3; i++ {
			bx, by, bw, bh := g.mergeChoiceRect(i)
			if x >= bx && x <= bx+bw && y >= by && y <= by+bh {
				g.option = i
				g.startGame()
				return
			}
		}
		return
	}
	if g.setup && !g.resumeMenu && g.Selected == play.TerritoryID {
		g.territorySetupTap(x, y)
		return
	}
	if g.wideSalvage {
		for i := 0; i < 2; i++ {
			if (i == 0 || g.paused || g.restartConfirm) && image.Pt(int(x), int(y)).In(g.salvageFooterButton(i)) {
				g.gameAction(i)
				return
			}
		}
		if g.salvageWalking() {
			g.salvageTap(x, y)
		}
		return
	}
	if g.salvageWalking() && y < float64(g.height-62) {
		g.salvageTap(x, y)
		return
	}
	if g.catalogRail() {
		for slot := 0; slot < 4; slot++ {
			if image.Pt(int(x), int(y)).In(g.railButton(slot)) {
				g.gameAction(slot)
				return
			}
		}
	} else if g.Selected != play.RobinsonID && y >= float64(g.height-62) {
		slot := int(x * 4 / float64(g.width))

		if g.setup && slot == 0 && (g.resumeMenu || g.optionCount() == 1) {
			return
		}

		if slot >= 0 && slot < 4 {
			if g.Selected == play.ArcologyID && !g.setup && !g.restartConfirm {
				slot = [...]int{4, 0, 2, 1}[slot]
			}
			g.gameAction(slot)
		}
		return
	}
	if g.boardSetup() {
		pt := image.Pt(int(x), int(y))
		for i := range 3 {
			if pt.In(g.boardOption(false, i)) {
				g.option = i
				g.levelFocus = false
				return
			}
		}
		if g.option < 2 {
			for i := range play.BoardLevels {
				if pt.In(g.boardOption(true, i)) {
					g.boardLevel = i + 1
					g.levelFocus = true
					return
				}
			}
		}
		return
	}
	if g.setup {
		width := float64(g.width) / float64(g.optionCount())
		index := int(x / width)
		left := float64(index)*width + 8
		if index >= 0 && index < g.optionCount() && x >= left && x < left+width-16 && y >= menu.Header+50 && y < menu.Header+132 {
			g.option = index
			if g.resumeMenu || g.optionCount() == 1 {
				g.startGame()
			}
		}
		return
	}
	if g.Selected >= play.FlowID {
		if g.Selected == play.CottageID {
			return
		}
		g.additionTap(x, y)
		return
	}
	if g.paused || g.restartConfirm {
		return
	}
	bx, by, bw, bh := g.gameRect()

	if x < bx || x > bx+bw || y < by || y > by+bh {
		return
	}
	switch g.Selected {
	case play.LinearID:
		g.cursor = min(6, int((x-bx)*7/bw))
		g.dropLinear(g.cursor)
	case play.TerritoryID:
		g.cursor = g.games.Territory.Terrain.At((x-bx)/bw, (y-by)/bh)
		if !g.paused {
			g.games.Territory.Choose(g.cursor)
			g.saveGames()
		}

	}
}
func (g *Game) updatePlay(up, down, left, right, enter bool) {
	if g.Selected == play.RobinsonID && !g.setup && !g.restartConfirm && !g.paused {
		if g.games.Robinson.Beach() {
			up, down, left, right = false, false, false, false
		} else {
			repeat := func(k ebiten.Key) bool { n := inpututil.KeyPressDuration(k); return n == 1 || n > 12 && n%8 == 0 }
			up = up || repeat(ebiten.KeyW)
			down = down || repeat(ebiten.KeyS)
			left = left || repeat(ebiten.KeyA)
			right = right || repeat(ebiten.KeyD)
		}
	}

	if g.Selected == play.ArcologyID && !g.setup && !g.arcMenu && inpututil.IsKeyJustPressed(ebiten.KeyB) {
		g.openBuilder()
		return
	}
	if g.Selected == play.SalvageID && !g.setup {
		if g.salvageKeys(up, down, enter) {
			return
		}
		if g.salvageWalking() {
			enter = false
		}
	}
	if g.Selected == play.BloomID && inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.toggleBloomPicker()
	}
	if g.setup && !g.resumeMenu && g.Selected == play.TerritoryID {
		g.territorySetupKeys()
	}
	if g.mergeAnimation > 0 && !g.paused {
		g.mergeAnimation--
	}
	if g.mergeAnimation == 0 && len(g.mergeQueue) > 0 && !g.paused && !g.setup && !g.restartConfirm {
		d := g.mergeQueue[0]
		g.mergeQueue = g.mergeQueue[1:]
		g.direction(d)
	}

	if g.flash > 0 {
		g.flash--
	}
	if left {
		g.direction(0)
	}
	if up {
		g.direction(1)
	}
	if right {
		g.direction(2)
	}
	if down {
		g.direction(3)
	}
	if enter {
		g.confirmGame()
	}
	if g.Selected == play.ArcologyID && !g.setup && !g.restartConfirm && inpututil.IsKeyJustPressed(ebiten.KeyP) {
		g.gameAction(4)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.gameAction(0)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.gameAction(1)
	}
	if g.Selected >= play.FlowID {
		if inpututil.IsKeyJustPressed(ebiten.KeyN) {
			g.gameAction(2)
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyV) {
			g.gameAction(3)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyU) && g.Selected == play.MergeID {
		g.gameAction(2)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyS) && g.Selected == play.MergeID {
		g.symbols = !g.symbols
	}

	if g.shoreBag.open != 0 || g.shoreMenu || g.shoreTool.build || g.setup || g.paused || g.restartConfirm || (g.arcMenu && g.arcSpeedMenu) {
		return
	}
	if g.Selected == play.DeductionID {
		g.deductionKeys()
	}
	changed := false
	if g.Selected >= play.FlowID {
		changed = g.updateAddition()
	}
	switch g.Selected {
	case play.SalvageID:
		changed = g.games.Salvage.Tick()
	case play.CottageID:
		g.tickCottage()
		return
	case play.SnakeID:
		changed = g.games.Snake.Tick()
	case play.TerritoryID:
		changed = g.games.Territory.Tick()

	case play.LinearID:
		l := &g.games.Linear
		if !l.TwoPlayers && !l.Over && l.Turn != l.Human {
			g.aiClock++
			if g.aiClock >= 30 {
				l.Drop(l.BestColumn())
				g.aiClock = 0
				g.flash = 12
				changed = true
			}
		}
	case play.BounceID:
		b := &g.games.Bounce
		if ebiten.IsKeyPressed(ebiten.KeyArrowUp) {
			b.Move(b.Player - .012)
		}
		if ebiten.IsKeyPressed(ebiten.KeyArrowDown) {
			b.Move(b.Player + .012)
		}
		for _, id := range ebiten.AppendGamepadIDs(nil) {
			if ebiten.IsStandardGamepadLayoutAvailable(id) {
				if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftTop) {
					b.Move(b.Player - .012)
				}
				if ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom) {
					b.Move(b.Player + .012)
				}
			}
		}
		changed = b.Tick()
	}
	g.persistTick(changed)
}

func (g *Game) persistTick(changed bool) {
	if changed {
		g.snapshot()
		g.saveClock++
		if (g.Selected == play.ArcologyID && g.games.Arcology.DayTick == 0) || g.Selected == play.LinearID || g.saveClock >= 30 || g.games.Snake.Over && g.Selected == play.SnakeID || !g.games.Bounce.Running && g.Selected == play.BounceID {
			g.saveClock = 0
			g.Flush()
		}
	} else if g.saveClock > 0 && (g.Selected >= play.FlowID && g.Selected <= play.ShiftID || g.Selected >= play.PachinkoID) {
		// Persist the final changed tick once when these games become idle.
		g.saveClock = 0
		g.Flush()
	}
}
func (g *Game) statusText() string {
	if g.restartConfirm {
		return "New game? Confirm or cancel."
	}
	if g.setup {
		return "Choose, then start"
	}
	if g.paused {
		if g.Selected == play.BloomID {
			if g.bloomPicker {
				return "Choose a pattern"
			}
			if g.bloomPlacing {
				return play.BloomPatterns[g.bloomChoice].Name + " / choose a cell"
			}
			return "Paint cells / Play / Step"
		}
		return "Paused - press play to resume"
	}
	if g.Selected >= play.FlowID {
		if g.Selected == play.CottageID {
			s := g.games.Cottage
			switch s.Scene {
			case cottage.Dress, cottage.Wardrobe:
				return "Choose your winter look"
			case cottage.Trail:
				if s.Travel != 0 {
					return "Walking the forest path"
				}
				return cottage.Names[s.House]
			case cottage.ForestWalk:
				if s.Doorway > 0 {
					return "Heading out"
				}
				if s.Doorway < 0 {
					return "Coming home"
				}
				return "Snowy forest path"
			case cottage.Arrange:
				return "Place " + cottage.Furniture[s.Item] + " on the floor"
			case cottage.Visit:
				return cottage.Names[s.House] + " / For sale"
			default:
				if s.Reading != 0 {
					return s.ReadingStatus()
				}
				if s.Ritual < cottage.BrewEnd {
					return cottage.Recipes[s.Recipe] + " on the stove"
				}
				if s.Ritual < cottage.WalkEnd {
					if s.Recipe == 1 {
						return "Carrying the soup bowl"
					}
					return "Carrying the mug"
				}
				return "Enjoying " + cottage.Recipes[s.Recipe]
			}
		}
		return g.additionStatus()
	}
	switch g.Selected {
	case play.MergeID:
		m := g.games.Merge
		if m.Over {
			return fmt.Sprintf("%d   No moves - undo or new game", m.Score)
		}
		if m.Won {
			return fmt.Sprintf("%d   2048! Keep merging", m.Score)
		}
		return fmt.Sprintf("%d   /   2048", m.Score)
	case play.SnakeID:
		s := g.games.Snake
		if s.Won {
			return "Board complete!"
		}
		if s.Over {
			return fmt.Sprintf("%d   Round over", s.Score)
		}
		if !s.Running {
			return "Direction or play to start"
		}
		return fmt.Sprint(s.Score)
	case play.TerritoryID:
		t := g.games.Territory
		if t.Winner == 1 {
			return "All territories yours"
		}
		if t.Winner > 1 {
			return fmt.Sprintf("Opponent %d controls the map", t.Winner-1)
		}
		if !t.Alive(1) {
			return "Your forces are defeated"
		}
		return "Choose source, then adjacent destination"

	case play.LinearID:
		l := g.games.Linear
		if l.Winner != 0 {
			return fmt.Sprintf("Player %d wins", l.Winner)
		}
		if l.Over {
			return "Draw"
		}
		return fmt.Sprintf("Player %d", l.Turn)
	case play.BounceID:
		b := g.games.Bounce
		if b.Over {
			if b.Points[0] >= 5 {
				return "You win"
			}
			return "Opponent wins"
		}
		if !b.Running {
			return "Play to serve"
		}
	}
	return ""
}

func (g *Game) territorySwipe(x, y, endX, endY float64) {
	if g.setup || g.paused || g.restartConfirm || g.Settings {
		return
	}
	bx, by, bw, bh := g.gameRect()
	from := play.Point{X: (x - bx) / bw, Y: (y - by) / bh}
	to := play.Point{X: (endX - bx) / bw, Y: (endY - by) / bh}
	if g.games.Territory.OrderBetween(1, from, to) {
		g.saveGames()
	}
}

func (g *Game) tickCottage() {
	if g.games.Cottage.Tick() {
		actions := g.games.Cottage.Actions()
		if g.cursor >= len(actions) || actions[g.cursor] == "" {
			g.cursor = 0
		}
		g.saveGames()
	}
}
