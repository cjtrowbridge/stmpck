// STMPCK shares deterministic game models between its gallery and live games.
package app

import (
	cottage "ebe-boilerplate/cozy-cottage"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/internal/storage"
	"ebe-boilerplate/robinson"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/opentype"
	"unicode/utf8"
)

type Game struct {
	boardLevel                                                      int
	levelFocus                                                      bool
	boardJob                                                        boardSearch
	cues                                                            gameCues
	icons                                                           int
	radio                                                           radioUI
	albumOpener                                                     func(string)
	cottageMix                                                      cottageMixer
	cottageView                                                     cottageCamera
	cottageCanvas                                                   cottageCanvas
	salvageUI                                                       salvagePanel
	wideSalvage                                                     bool
	shoreResources                                                  shoreResourceHUD
	shoreTool                                                       shoreTools
	shoreClock                                                      shoreAwayClock
	shoreInactive                                                   bool
	shoreBag                                                        shoreInventoryUI
	shoreScale, shorePanX, shorePanY                                float64
	atlas                                                           islandAtlas
	island                                                          islandNavigation
	shoreFX                                                         shoreFeedback
	shoreWalking                                                    bool
	shoreMenu                                                       bool
	shoreChoice                                                     int
	seedCopy                                                        func(string) bool
	seedPaste                                                       func() string
	updateMu                                                        sync.Mutex
	updateCheck                                                     func()
	updateStatus                                                    atomic.Pointer[string]
	embedded                                                        bool
	OffsetX, OffsetY                                                int
	InputScale                                                      float64
	territoryDrafts                                                 [3]play.Territory
	territoryMaps                                                   [3]uint64
	territoryStarts                                                 uint64
	opponents                                                       int
	galleryOrder                                                    []int
	mergeBefore                                                     [36]int
	mergeTargets                                                    [36]int
	mergeAnimation                                                  int
	mergeQueue                                                      []int
	demoMergeAnimation                                              int
	pendingBack                                                     atomic.Uint32
	away                                                            atomic.Bool
	pendingSuspend                                                  atomic.Bool
	focusResume                                                     bool
	saveSnapshot                                                    atomic.Pointer[gameSnapshot]
	flushMu                                                         sync.Mutex
	saveError                                                       atomic.Pointer[string]
	store                                                           *storage.Store
	games                                                           play.Collection
	previews                                                        galleryImages
	resumeMenu, setup, paused, restartConfirm, symbols, wasSettings bool
	option, cursor, aiClock, flash, saveClock                       int
	menu.State
	mockOptions               [4]bool
	width, height             int
	charterScroll             int
	arcChoice                 int
	arcSpeedMenu              bool
	arcFrames                 int
	tech                      techMap
	arcBuild                  arcBuilder
	arcMenu                   bool
	arcCamera                 arcCamera
	pinch                     pinchGesture
	arcReplacing              bool
	arcStair                  int
	arcFocus                  bool
	arcInspect                arcInspection
	arcMenuRow                int
	arcItems                  []arcEntry
	arcLastCell               int
	arcTapTime                time.Time
	tick                      float64
	sparkleSeed               uint64
	pressed                   bool
	touch                     bool
	touchID                   ebiten.TouchID
	sx, sy, lx, ly            float64
	travel                    float64
	wheelCooldown             int
	gesture                   string
	planetDragFrom            int
	bloomPaint                bool
	calibanDragStart          int
	bloomPicker, bloomPlacing bool
	bloomChoice               int
}

func NewGame() *Game { return newGame("") }
func NewEmbedded(root string) *Game {
	g := newGame(root)
	g.embedded = true
	g.CompactGallery = true
	return g
}
func (g *Game) local(x, y int) (int, int) {
	if g.InputScale == 0 {
		return x, y
	}
	return int(float64(x-g.OffsetX) / g.InputScale), int(float64(y-g.OffsetY) / g.InputScale)
}
func newGame(root string) *Game {
	g := &Game{State: menu.New(), albumOpener: platformOpenAlbum, radio: radioUI{volume: .5, roomOnly: true}, mockOptions: [4]bool{false, true, false, false}, sparkleSeed: rand.Uint64(), width: 480, height: 800}
	g.initGames(root)
	return g
}

// RequestBack may be called from the Android UI thread. Navigation stays on the game thread.
func (g *Game) RequestBack() { g.pendingBack.Add(1) }

func (g *Game) Update() error {
	for n := g.pendingBack.Swap(0); n > 0; n-- {
		g.Back()
		g.pressed = false
	}
	suspended := g.pendingSuspend.Swap(false)
	if suspended || g.away.Load() || !ebiten.IsFocused() || g.Settings || g.setup || g.paused || g.restartConfirm || (g.Selected != play.Connect3ID && g.Selected != play.PachinkoID) {
		g.cues.stop()
	}
	if err := g.updateRadio(suspended); err != nil {
		return err
	}
	if err := g.syncCottageAudio(suspended); err != nil {
		return err
	}
	inactive := !ebiten.IsFocused() || ((g.Selected == play.ArcologyID || g.Selected == play.CottageID) && g.away.Load())
	if inactive && !suspended && !g.away.Load() && g.Selected == play.ArcologyID && g.games.Arcology.DontPause && !g.Settings && !g.setup && !g.restartConfirm {
		g.pressed = false
		g.arcTapTime = time.Time{}
		if !g.paused && !(g.arcMenu && g.arcSpeedMenu) {
			g.persistTick(g.updateExpansion())
		}
		return nil
	}
	// Keep the occupied cottage alive beside other desktop windows. A suspended
	// mobile app and the tour retain the ordinary pause behavior.
	if inactive && !suspended && !g.away.Load() && g.Selected == play.CottageID && g.games.Cottage.Scene == cottage.Home && !g.paused && !g.setup && !g.Settings {
		g.pressed = false
		if g.Autoplay() {
			g.tick++
		}
		g.tickCottage()
		return nil
	}
	shoreAway := suspended || inactive || g.away.Load()
	if g.Selected == play.RobinsonID {
		g.advanceAwayShore(time.Now(), shoreAway)
	}
	if g.Selected == play.RobinsonID && shoreAway {
		if !g.shoreInactive {
			g.saveGames()
		}
		g.shoreTool.tapped = time.Time{}
		g.shoreTool.gathering = false
		g.shoreTool.paintTile = 0
		g.gesture = ""
		g.shoreWalking = false
		g.shoreInactive = true
		g.pressed = false
		return nil
	}
	g.shoreInactive = false
	if g.Selected == play.RobinsonID && !g.setup {
		g.shoreFX.trackPickups(g.games.Robinson.Inventory)
		if g.shoreFX.reachFrames > 0 {
			g.shoreFX.reachFrames--
		}
	}
	if suspended || inactive {
		if g.arcBuild.placing {
			g.arcBuild = arcBuilder{}
		}
		if !g.paused && g.Selected >= 0 {
			g.focusResume = g.Selected == play.SalvageID && !g.Settings && !g.setup && !g.restartConfirm
			g.pauseGame()
		}
		g.pressed = false
		if inactive {
			return nil
		}
	}
	if g.saveError.Load() != nil && inpututil.IsKeyJustPressed(ebiten.KeyF2) {
		g.saveGames()
		return nil
	}
	if g.shoreStoryOpen() {
		g.shoreStoryInput()
		return nil
	}
	if g.islandOpen() {
		g.islandInput()
		return nil
	}
	if g.shoreBag.open != robinson.NoContainer {
		g.inventoryInput()
		return nil
	}
	if g.Selected == play.RobinsonID && !g.Settings && !g.setup && !g.paused && !g.restartConfirm {
		if g.shoreTool.keyboardTarget && g.shoreTool.targetPointer != image.Pt(ebiten.CursorPosition()) {
			g.shoreTool.keyboardTarget = false
		}
		if g.shoreTool.build || g.shoreMenu {
			g.shorePanelInput()
			return nil
		}
		if g.games.Robinson.Beach() && inpututil.IsKeyJustPressed(ebiten.KeyM) {
			g.openIsland()
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyE) {
			g.openPack()
			return nil
		}
		if g.games.Robinson.Beach() && inpututil.IsKeyJustPressed(ebiten.KeyQ) {
			x, y := g.local(ebiten.CursorPosition())
			g.pickShoreBuilding(x, y)
			return nil
		}
		if g.games.Robinson.Beach() && inpututil.IsKeyJustPressed(ebiten.KeyP) {
			g.toggleShoreAutoPause()
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyG) {
			g.shoreTool = shoreTools{resource: int(shoreItemOrder[0]) + 1}
			g.shoreMenu = true
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyB) {
			g.openShoreBuild(-1)
			return nil
		}
		ui := &g.shoreTool
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
			ui.tapped = time.Time{}
			ui.gathering = true
			ui.gatherKind = ""
			ui.gatherTile = -1
		}
		if !ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
			ui.gathering = false
		}
		if ui.gathering {
			x, y := g.local(ebiten.CursorPosition())
			tile := g.shoreTile(float64(x), float64(y))
			if g.shoreButtonAt(x, y) || g.shoreResourceAt(x, y) != robinson.ItemCount || (!g.games.Robinson.Beside(tile) && tile != g.games.Robinson.Player) {
				tile = -1
			}
			if tile != ui.gatherTile {
				ui.gatherTile = tile
				if kind := g.games.Robinson.Gather(tile, ui.gatherKind); kind != "" {
					ui.gatherKind = kind
					g.saveGames()
				}
			}
		}
		if !g.shoreTool.tapped.IsZero() && time.Since(g.shoreTool.tapped) > 350*time.Millisecond && !g.pressed {
			tile := g.shoreTool.tapTile
			g.shoreTool.tapped = time.Time{}
			g.shoreInspect(tile)
			if g.shoreMenu || g.shoreBag.open != 0 {
				g.saveGames()
				return nil
			}
		}
	}
	if g.tech.open {
		g.techInput()
		if !g.paused {
			g.persistTick(g.updateExpansion())
		}
		return nil
	}
	if g.Selected == play.ArcologyID && !g.Settings && !g.setup && !g.arcMenu && !g.arcBuild.open && !g.arcBuild.placing && inpututil.IsKeyJustPressed(ebiten.KeyT) {
		g.openTech()
		return nil
	}
	if g.focusResume {
		if g.Selected != play.SalvageID || g.Settings || !g.paused || g.setup || g.restartConfirm {
			g.focusResume = false
		} else if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) || len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 {
			g.paused = false
			g.focusResume = false
			return nil
		}
	}
	if g.Settings && !g.wasSettings && g.Selected >= 0 {
		g.pauseGame()
	}
	if g.Selected == play.ArcologyID && !g.Settings && !g.setup && !g.restartConfirm {
		g.paused = false
	}
	g.wasSettings = g.Settings
	if g.wheelCooldown > 0 {
		g.wheelCooldown--
	}
	if g.Autoplay() {
		g.tick++
		if g.Selected < 0 && !g.Settings {
			g.updatePreviews()
		}
	}
	if g.radioToolbarVisible() && inpututil.IsKeyJustPressed(ebiten.KeyL) {
		g.openAlbum()
		return nil
	}
	if g.Settings {
		for i, k := range [...]ebiten.Key{ebiten.KeyP, ebiten.KeyN, ebiten.KeyV} {
			if inpututil.IsKeyJustPressed(k) {
				g.radioControl(i, false)
				return nil
			}
		}
	}
	if g.cottagePlaying() && g.games.Cottage.Scene == cottage.Home && g.games.Cottage.Radio {
		if inpututil.IsKeyJustPressed(ebiten.KeyB) {
			g.radio.bar.closed = !g.radio.bar.closed
			return nil
		}
		if g.radioToolbarVisible() {
			switch {
			case inpututil.IsKeyJustPressed(ebiten.KeyP):
				g.radioControl(0, true)
				return nil
			case inpututil.IsKeyJustPressed(ebiten.KeyN):
				g.radioControl(1, true)
				return nil
			case inpututil.IsKeyJustPressed(ebiten.KeyX):
				g.radio.bar.closed = true
				return nil
			}
		}
	}
	mixKeys := g.cottageMixerKeys()
	up := inpututil.IsKeyJustPressed(ebiten.KeyArrowUp)
	down := inpututil.IsKeyJustPressed(ebiten.KeyArrowDown)
	left := inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft)
	right := inpututil.IsKeyJustPressed(ebiten.KeyArrowRight)
	enter := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)
	back := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		up = up || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftTop)
		down = down || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftBottom)
		left = left || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftLeft)
		right = right || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftRight)
		enter = enter || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom)
		back = back || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightRight)
		if g.Selected >= 0 && !g.Settings && inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightTop) {
			g.gameAction(0)
		}
		if g.Selected >= play.FlowID && !g.Settings {
			if g.Selected == play.BloomID && inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonFrontTopRight) {
				g.toggleBloomPicker()
			}
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightLeft) {
				g.gameAction(2)
			}
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftStick) {
				g.gameAction(3)
			}
			if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightStick) {
				g.gameAction(1)
			}
		}
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonCenterRight) {
			g.Settings = !g.Settings
		}
	}
	if g.embedded && (g.Selected < 0 || g.Settings) {
		up, down, left, right, enter, back = false, false, false, false, false, false
	}
	if back {
		g.Back()
	}
	if mixKeys {
		up, down, left, right, enter, back = false, false, false, false, false, false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyH) || inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		g.Settings = !g.Settings
	}
	if !g.embedded && g.Settings && (enter || inpututil.IsKeyJustPressed(ebiten.KeyU)) {
		g.checkForUpdate()
	}
	if !g.Settings && g.Selected < 0 && (!g.embedded || !ebiten.IsKeyPressed(ebiten.KeyAlt)) {
		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			g.SetTab(menu.Personal)
		}
		if inpututil.IsKeyJustPressed(ebiten.Key2) {
			g.SetTab(menu.Worldwide)
		}
		if inpututil.IsKeyJustPressed(ebiten.Key3) {
			g.SetTab(menu.Discover)
		}
		if !g.embedded && inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			g.SetTab((g.Tab + 1) % 3)
		}
		for _, id := range ebiten.AppendGamepadIDs(nil) {
			if !g.embedded && ebiten.IsStandardGamepadLayoutAvailable(id) {
				if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonFrontTopRight) {
					g.SetTab((g.Tab + 1) % 3)
				}
				if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonFrontTopLeft) {
					g.SetTab((g.Tab + 2) % 3)
				}
			}
		}
	}
	if !g.Settings && g.Selected >= 0 {
		g.updatePlay(up, down, left, right, enter)
	}
	if !g.Settings && g.Selected < 0 {
		if left {
			g.Cycle(-1)
		}
		if right {
			g.Cycle(1)
		}
		if g.Selected < 0 {
			if up {
				g.Move(-1, g.height)
			}
			if down {
				g.Move(1, g.height)
			}
			if enter {
				g.Open(g.Focus)
			}
			horizontal, wheel := ebiten.Wheel()
			if math.Abs(horizontal) > math.Abs(wheel) {
				if g.wheelCooldown == 0 && horizontal != 0 {
					if horizontal < 0 {
						g.Cycle(1)
					} else {
						g.Cycle(-1)
					}
					g.wheelCooldown = 15
				}
			} else {
				g.Scroll -= wheel * 42
			}
			g.Clamp(g.height)
		}
	}
	if g.choosingCharter() && !g.Settings {
		_, wheel := ebiten.Wheel()
		if wheel != 0 {
			g.scrollCharter(int(-wheel * 36))
		}
	}
	if g.arcBuild.open && g.arcBuild.tab == factoryTab && !g.Settings {
		_, wheel := ebiten.Wheel()
		g.scrollFactories(int(math.Round(-wheel * 45)))
	}
	if !g.cottageMix.open && !(g.cottagePlaying() && g.games.Cottage.Panel()) && g.mapZoomInput() {
		return nil
	}
	// Single-pointer interactions resume once the pinch has fully ended.
	if !g.pressed {
		ids := inpututil.AppendJustPressedTouchIDs(nil)
		if len(ids) > 0 {
			g.touch = true
			g.touchID = ids[0]
			x, y := g.local(ebiten.TouchPosition(g.touchID))
			g.begin(float64(x), float64(y))
		} else if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			g.touch = false
			x, y := g.local(ebiten.CursorPosition())
			g.begin(float64(x), float64(y))
		}
	}
	if g.pressed {
		x, y := g.local(ebiten.CursorPosition())
		held := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		if g.touch {
			held = false
			for _, id := range ebiten.AppendTouchIDs(nil) {
				if id == g.touchID {
					held = true
				}
			}
			if held {
				x, y = g.local(ebiten.TouchPosition(g.touchID))
			} else {
				x, y = int(g.lx), int(g.ly)
			}
		}
		fx, fy := float64(x), float64(y)
		g.travel = math.Max(g.travel, math.Hypot(fx-g.sx, fy-g.sy))
		if g.gesture == "radio-toolbar" {
			g.updateRadioDrag(image.Pt(int(fx), int(fy)), held)
			return nil
		}
		if g.gesture == "cottage-volume" {
			g.changeCottageVolume(fx)
		}
		if g.gesture == "cottage-place" && g.cottageInside() {
			g.placeCottage(fx, fy)
		}
		if g.gesture == "shore-paint" {
			g.paintShore(x, y)
			if !held {
				g.pressed = false
				g.shoreTool.paintTile = 0
			}
			g.lx, g.ly = fx, fy
			return nil
		}
		if g.gesture == "shore-map" && g.travel >= 8 {
			g.gesture = "shore-pan"
			g.shoreTool.tapped = time.Time{}
			g.lx, g.ly = g.sx, g.sy
		}
		if g.gesture == "shore-pan" && !g.games.Robinson.Beach() {
			g.panShore(fx-g.lx, fy-g.ly)
		}
		if g.gesture == "cottage-map" && g.cottageInside() && g.travel >= 4 {
			g.adjustCottage(fx, fy, fx-g.lx, fy-g.ly, 1)
		}
		if (g.gesture == "arc-map" || g.gesture == "arc-pan") && g.travel >= 12 && !g.Settings && !g.arcMenu && !g.arcBuild.open && !g.arcBuild.placing && g.Selected == play.ArcologyID && !g.setup && !g.restartConfirm {
			fromX, fromY := g.lx, g.ly
			if g.gesture == "arc-map" {
				fromX, fromY = g.sx, g.sy
				g.gesture = "arc-pan"
				g.arcTapTime = time.Time{}
			}
			_, _, fw, fh := arcGridFrame(g.gameRect())
			g.arcCamera.pan((fx-fromX)/fw, (fy-fromY)/fh)
		}
		if g.gesture == "" && g.travel >= 12 {
			g.gesture = menu.Gesture(fx-g.sx, fy-g.sy)
		}
		if held && g.choosingCharter() && !g.Settings && g.sy >= menu.Header && g.gesture == "vertical" {
			g.scrollCharter(int(math.Round(g.ly - fy)))
		}
		if held && g.gesture == "vertical" && g.Selected < 0 && !g.Settings && g.sy >= float64(g.HeaderHeight()) {
			g.Scroll -= fy - g.ly
			g.Clamp(g.height)
		}
		if held && g.Selected == play.BounceID && !g.Settings && !g.setup && !g.paused && g.gesture == "vertical" {
			_, _, _, bh := g.gameRect()
			delta := fy - g.ly
			if math.Hypot(g.lx-g.sx, g.ly-g.sy) < 12 {
				delta = fy - g.sy
			}
			g.games.Bounce.Move(g.games.Bounce.Player + delta/bh)
		}

		if held && g.salvageWalking() && g.travel >= 12 {
			_, top, _, height := g.salvageRect()
			dx, dy := fx-g.sx, fy-g.sy
			if g.sy >= top && g.sy < top+height && math.Hypot(dx, dy) > 5 {
				g.salvageWalk(dx, dy)
			}
		}
		if held && g.arcBuild.open && g.travel >= 12 && !g.Settings {
			// A vertical drag on the list scrolls. The illustration remains a
			// handle for dragging a blueprint straight onto the map.
			row, hit := g.blueprintAt(g.sx, g.sy)
			handle := hit && g.arcBuild.visible[g.arcBuild.tab][row] < arcology.RoomCount && g.sx < float64(g.blueprintRect(row).Min.X+68)
			if g.arcBuild.tab == factoryTab && (g.gesture == "factory-scroll" || g.gesture == "vertical" && !handle) && g.sy >= 87 {
				prev := g.ly
				if g.gesture != "factory-scroll" {
					prev = g.sy
				}
				g.gesture = "factory-scroll"
				g.scrollFactories(int(math.Round(prev - fy)))
			} else if n, ok := g.blueprintAt(g.sx, g.sy); ok && g.selectBlueprint(n) {
				g.arcBuild.placing = true
				g.arcBuild.open = false
			}
		}
		if held && g.Selected >= play.FlowID && !g.arcBuild.placing && !g.arcBuild.open {
			g.additionDrag(fx, fy)
		}
		g.lx, g.ly = fx, fy
		if !held {
			g.pressed = false
			if g.gesture == "cottage-map" && g.travel < 4 && g.games.Cottage.Scene == cottage.Home {
				s := &g.games.Cottage
				point := g.cottagePoint(fx, fy)
				chair := s.Location(0)
				radio := s.Location(cottage.RadioItem)
				onChair := point.Sub(chair).In(image.Rect(-12, -15, 13, 3))
				onRadio := s.Radio && point.Sub(radio).In(image.Rect(-9, -15, 10, 4))
				if onChair || onRadio {
					if onRadio && (!onChair || radio.Y >= chair.Y) {
						g.radio.bar.closed = false
						return nil
					} else {
						s.Item = 0
						s.Scene = cottage.Arrange
					}
					g.cursor = 0
					g.saveGames()
				}
			}
			if g.gesture == "shore-pan" || g.gesture == "shore-stick" {
				return nil
			}
			if g.gesture == "cottage-place" {
				g.saveGames()
				return nil
			}
			if g.gesture == "cottage-volume" || g.gesture == "cottage-mixer" {
				return nil
			}
			if g.gesture == "factory-scroll" || g.gesture == "cottage-map" {
				return nil
			}
			if g.arcBuild.placing && g.travel >= 12 && !g.Settings {
				g.dropBlueprint(g.buildTarget(fx, fy))
				return nil
			}
			if g.travel < 12 {
				g.activate(fx, fy)
			} else if g.Selected >= 0 && !g.Settings {
				if g.Selected >= play.DriftID {
					g.expansionSwipe(fx, fy)
				}
				if !g.setup && !g.paused && !g.restartConfirm && g.Selected == play.PlanetsID {
					bx, by, bw, bh := g.gameRect()
					if g.games.Planets.Order(1, g.planetDragFrom, g.games.Planets.At((fx-bx)/bw, (fy-by)/bh)) {
						g.games.Planets.Source = -1
						g.saveGames()
					}
				}
				if g.Selected == play.BloomID {
					g.saveGames()
				}
				dx, dy := fx-g.sx, fy-g.sy
				if g.Selected == play.TerritoryID {
					g.territorySwipe(g.sx, g.sy, fx, fy)
				}
				if g.Selected == play.MergeID || g.Selected == play.SnakeID {
					if math.Abs(dx) > math.Abs(dy) {
						if dx < 0 {
							g.direction(0)
						} else {
							g.direction(2)
						}
					} else {
						if dy < 0 {
							g.direction(1)
						} else {
							g.direction(3)
						}
					}
				}
			} else if g.gesture == "horizontal" && math.Abs(fx-g.sx) > 48 && !g.Settings && g.sy >= float64(g.HeaderHeight()) {
				if fx < g.sx {
					g.Cycle(1)
				} else {
					g.Cycle(-1)
				}
			}
		}
	}
	return nil
}

func (g *Game) begin(x, y float64) {
	if g.retrySaveAt(x, y) {
		return
	}
	if y < 0 || (g.embedded && (x < 0 || x >= float64(g.width) || y >= float64(g.height))) {
		return
	}
	g.pressed = true
	g.sx = x
	g.sy = y
	g.lx = x
	g.ly = y
	g.travel = 0
	g.gesture = ""
	if g.beginCottageMixer(x, y) {
		return
	}
	if g.radioToolbarVisible() && image.Pt(int(x), int(y)).In(g.radioBarBounds()) {
		g.gesture = "radio-toolbar"
		g.radio.bar.grab = image.Pt(int(x), int(y)).Sub(g.radioBarBounds().Min)
		return
	}
	g.planetDragFrom = -1
	g.calibanDragStart = g.games.Caliban.Lane
	if g.Selected >= play.FlowID && !g.setup && !g.Settings {
		bx, by, bw, bh := g.gameRect()
		u, v := (x-bx)/bw, (y-by)/bh
		if u >= 0 && u < 1 && v >= 0 && v < 1 {
			if g.Selected == play.RobinsonID && !g.paused && !g.restartConfirm && !g.shoreButtonAt(int(x), int(y)) && g.shoreResourceAt(int(x), int(y)) == robinson.ItemCount {
				g.gesture = "shore-map"
				if g.shoreTool.blueprint > 0 && g.games.Robinson.Beach() {
					g.gesture = "shore-paint"
					g.shoreTool.paintTile = 0
				}
				if g.touch && image.Pt(int(x), int(y)).In(g.shoreStick()) {
					g.gesture = "shore-stick"
				}
			}
			if g.Selected == play.ArcologyID && !g.arcMenu && !g.arcBuild.open && !g.arcBuild.placing && !g.restartConfirm {
				g.gesture = "arc-map"
			}
			if g.cottageInside() && !g.games.Cottage.Panel() {
				g.gesture = "cottage-map"
				if g.games.Cottage.Scene == cottage.Arrange {
					g.gesture = "cottage-place"
				}
			}
			if g.Selected == play.PlanetsID {
				g.planetDragFrom = g.games.Planets.At(u, v)
			}
			if g.Selected == play.BloomID {
				g.bloomPaint = !g.games.Bloom.Cells[int(v*play.BloomN)*play.BloomN+int(u*play.BloomN)]
			}
		}
	}
}
func (g *Game) activate(x, y float64) {
	if g.retrySaveAt(x, y) {
		return
	}
	if g.Settings {
		for i := 0; i < 3; i++ {
			if image.Pt(int(x), int(y)).In(g.radioSettingsButton(i)) {
				g.radioControl(i, false)
				return
			}
		}
		if y < 52 && (x < 64 || x >= float64(g.width-56)) {
			g.Back()
			return
		}
		if !g.embedded && x >= 16 && x <= float64(g.width-16) && y >= 430 && y < 482 {
			g.checkForUpdate()
			return
		}
		row := int((y - 100) / 58)
		if y >= 100 && row >= 0 && row < len(g.mockOptions) && x >= 16 && x <= float64(g.width-16) {
			g.mockOptions[row] = !g.mockOptions[row]
		}
		return
	}
	if g.arcBuild.open || g.arcBuild.placing {
		g.builderTap(x, y)
		return
	}
	if g.arcMenu {
		g.playTap(x, y)
		return
	}
	if g.salvagePanelOpen() {
		g.salvagePanelTap(x, y)
		return
	}
	if g.embedded && g.Selected < 0 && y < float64(g.HeaderHeight()) {
		for i := 0; i < 6; i++ {
			if image.Pt(int(x), int(y)).In(g.ToolbarRect(i)) {
				switch i {
				case 0:
					g.Cycle(-1)
				case 5:
					g.Cycle(1)
				case 4:
					g.Settings = true
				default:
					g.SetTab(i - 1)
				}
				break
			}
		}
		return
	}
	header, divider := g.HeaderHeight(), 44
	if g.wideSalvage {
		header, divider = 64, 32
	}
	if g.Selected == play.ArcologyID && !g.setup {
		header, divider = 80, 40
	}
	if y < float64(header) {
		if y < float64(divider) {
			switch {
			case x >= float64(g.width-56):
				g.Settings = true
			case x < 64 && g.Selected >= 0:
				g.Back()
			}
		} else if y < menu.Header {
			if x >= 16 && x <= 84 {
				g.Cycle(-1)
			} else if x >= float64(g.width-84) && x <= float64(g.width-16) {
				g.Cycle(1)
			} else if g.Selected < 0 {
				for i := 0; i < 3; i++ {
					if math.Abs(x-(float64(g.width)/2+float64(i-1)*52)) <= 22 {
						g.SetTab(i)
					}
				}
			}
		}

		return
	}
	if g.Selected >= 0 {
		g.playTap(x, y)
		return
	}
	if g.Selected < 0 {
		if index := g.TileAt(x, y, g.width); index >= 0 {
			g.Open(index)
		}
	}

}
func (g *Game) cardBounds() (float64, float64) {
	w := math.Max(1, float64(g.width)-32)
	return (float64(g.width) - w) / 2, w
}
func (g *Game) Layout(w, h int) (int, int) {
	if w < 1 || h < 1 {
		return g.width, g.height
	}
	scale := math.Max(1, float64(w)/800)
	g.wideSalvage = g.Selected == play.SalvageID && !g.setup && !g.Settings && runtime.GOOS != "android" && runtime.GOOS != "ios" && w >= 900 && w > h && h >= 450
	gallery := g.Selected < 0 && !g.Settings
	if gallery {
		// Whole-number desktop scaling keeps the toolbar legible and avoids
		// stretching an 800-wide intermediate gallery across a large window.
		scale = 1
		if w >= 1600 && h >= 900 {
			scale = 2
		}
	} else if g.islandOpen() {
		scale = math.Max(1, float64(w)/1600)
	} else if g.wideSalvage {
		scale = math.Min(scale, 1.5)
	}
	g.width = int(float64(w) / scale)
	g.height = int(float64(h) / scale)
	if gallery {
		g.LayoutGallery(w, g.width, g.height)
	}
	return g.width, g.height
}

func rect(dst *ebiten.Image, x, y, w, h float64, c color.Color) {
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), c, false)
}
func line(dst *ebiten.Image, x, y, x2, y2, width float64, c color.Color) {
	vector.StrokeLine(dst, float32(x), float32(y), float32(x2), float32(y2), float32(width), c, true)
}
func dot(dst *ebiten.Image, x, y, r float64, c color.Color) {
	vector.DrawFilledCircle(dst, float32(x), float32(y), float32(r), c, true)
}

var unicodeLabelFace = sync.OnceValue(func() font.Face {
	f, err := opentype.Parse(gomono.TTF)
	if err != nil {
		panic(err)
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 12, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		panic(err)
	}
	return face
})

func labelFace(s string) font.Face {
	if len(s) != utf8.RuneCountInString(s) {
		return unicodeLabelFace()
	}
	return basicfont.Face7x13
}
func labelWidth(s string) int { return font.MeasureString(labelFace(s), s).Ceil() }
func label(dst *ebiten.Image, s string, x, y int, c color.Color) {
	text.Draw(dst, s, labelFace(s), x, y, c)
}

// ActivateMenu applies the same hit testing as a pointer release in the embedded menu.
func (g *Game) ActivateMenu(x, y float64) { g.activate(x, y) }
