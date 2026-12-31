package app

import (
	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/robinson"

	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"math"
	"time"
)

func (g *Game) expansionAction(slot int) bool {
	if g.restartConfirm {
		return false
	}
	if b := g.games.Board(g.Selected); b != nil && b.Players < 2 && (slot == 2 || slot == 3) {
		if g.boardJob.failed {
			g.cancelBoardSearch()
			return true
		}
		step := 1
		if slot == 2 {
			step = -1
		}
		next := max(1, min(len(play.BoardLevels), b.Difficulty+step))
		if next != b.Difficulty {
			b.Difficulty = next
			g.cancelBoardSearch()
		}
		return true
	}
	if g.Selected == play.PachinkoID || g.Selected == play.Connect3ID {
		if slot == 3 {
			g.cues.enabled = !g.cues.enabled
			if !g.cues.enabled {
				g.cues.stop()
			} else if !g.paused {
				g.cues.play(selectIcon)
			}
			return true
		}
		if slot == 2 {
			if g.Selected == play.Connect3ID {
				g.icons = (g.icons + 1) % len(iconSets)
			} else if !g.paused {
				g.games.Pachinko.Drop()
			}
			return true
		}
	}
	if g.Selected == play.RobinsonID && slot == 1 {
		g.setup, g.resumeMenu = true, true
		g.option = 0
		g.shoreTool = shoreTools{}
		return true
	}
	if g.Selected == play.RobinsonID && (slot == 2 || slot == 3) {
		if !g.paused {
			if slot == 2 {
				g.shoreCycle()
			} else {
				g.shoreUse()
			}
		}
		return true
	}
	if g.Selected == play.ArcologyID {
		if g.arcBuild.open || g.arcBuild.placing {
			return true
		}
		if slot == 4 && !g.arcMenu {
			g.games.Arcology.DontPause = !g.games.Arcology.DontPause
			return true
		}
		if slot == 1 && !g.arcMenu {
			g.openBuilder()
			return true
		}
		g.arcTapTime = time.Time{}
		if slot == 0 {
			if !g.arcMenu {
				g.openArcSpeedMenu()
			}
			return true
		}
		if !g.paused && !g.arcMenu {
			if slot == 3 {
				g.openArcMenu()
			} else if slot == 2 && g.arcVerb() != "" {
				g.arcUse()
			}
		}
		return true
	}
	if slot == 2 {
		switch g.Selected {
		case play.DriftID:
			if g.games.Drift.Cleared {
				g.games.Drift.NextWave()
			} else {
				g.games.Drift.Thrust = !g.games.Drift.Thrust
			}
		case play.StackID:
			if !g.paused {
				g.games.Stack.Drop()
			}
		case play.DeductionID:
			g.games.Deduction.Undo()
		case play.ClusterID:
			if !g.paused {
				g.games.Cluster.Fire()
			}
		case play.WaveID:
			g.games.Wave.NextWave()
		case play.CrossingID:
			g.games.Crossing.NextLevel()
		case play.ShiftID:
			g.games.Shift.Undo()
		}
		return true
	}
	if slot == 3 {
		switch g.Selected {
		case play.StackID:
			g.games.Stack.Pace = (g.games.Stack.Pace + 1) % 3
			g.games.Stack.Clock = 0
		case play.DeductionID:
			g.games.Deduction.Set(g.cursor, 0)
		case play.ShiftID:
			g.games.Shift.Replay()
		}
		return true
	}
	return false
}
func (g *Game) expansionDirection(d int) {
	if b := g.games.Board(g.Selected); b != nil && b.Promote >= 0 {
		step := 2
		if d < 2 {
			step = -2
		}
		g.cursor = 32 + max(0, min(6, g.cursor%8+step))
		return
	}

	if g.Selected == play.ArcologyID {
		if g.arcBuild.open {
			b := &g.arcBuild
			switch d {
			case 0, 2:
				g.setBuildTab((b.tab + d - 1 + len(arcTabs)) % len(arcTabs))
				return
			case 1:
				b.row = max(0, b.row-1)
			case 3:
				b.row = min(max(0, len(b.visible[b.tab])-1), b.row+1)
			}
			g.revealFactoryRow()
			return
		}
		if g.arcMenu {
			delta := 1
			if d < 2 {
				delta = -1
			}
			for n := g.arcMenuRow + delta; n >= 0 && n < len(g.arcItems); n += delta {
				if g.arcItems[n].choice != arcInfoLine {
					g.arcMenuRow = n
					break
				}
			}
			return
		}
		g.arcTapTime = time.Time{}
		g.arcFocus = true
		x, y := g.cursor%arcology.Cols, g.cursor/arcology.Cols
		s := &g.games.Arcology
		if g.arcStair != 0 {
			col := s.StairWest
			if g.arcStair == eastStair {
				col = s.StairEast + 1
			}
			if d == 0 {
				col--
			} else if d != 2 {
				return
			}
			if col >= 0 && col < arcology.Cols {
				g.cursor = s.RoomAnchor(y*arcology.Cols + col)
				g.arcStair = 0
			}
			return
		}
		if (d == 0 && x == s.StairWest || d == 2 && x == s.StairWest-1) && y >= arcStairTopRow(s, s.StairWest) && y <= s.BasementBottom(s.StairWest) {
			g.arcStair = westStair
			return
		}
		if (d == 0 && x == s.StairEast+1 || d == 2 && s.RoomAnchor(y*arcology.Cols+s.StairEast) == g.cursor) && y >= arcStairTopRow(s, s.StairEast) && y <= s.BasementBottom(s.StairEast) {
			g.arcStair = eastStair
			return
		}
		g.cursor = max(0, min(arcology.Cols-1, x+[4]int{-1, 0, 1, 0}[d])) + arcology.Cols*max(0, min(s.Floors(), y+[4]int{0, -1, 0, 1}[d]))
		g.cursor = g.games.Arcology.RoomAnchor(g.cursor)
		g.arcChoice = 0
		return
	}
	if g.Selected == play.RobinsonID {
		c := &g.games.Robinson
		g.shoreTool.tapped = time.Time{}
		g.shoreTool.keyboardTarget = false
		g.cursor = c.Neighbor(c.Player, d)
		c.Apply(g.cursor, "Walk")
		g.shoreMenu = false
		g.shoreChoice = 0
		return
	}
	switch g.Selected {
	case play.Connect3ID, play.ChessID, play.CheckersID:
		x, y := g.cursor%8, g.cursor/8
		g.cursor = max(0, min(7, y+[4]int{0, -1, 0, 1}[d]))*8 + max(0, min(7, x+[4]int{-1, 0, 1, 0}[d]))
	case play.PachinkoID:
		p := &g.games.Pachinko
		if d < 2 {
			p.SetAim(p.Aim - 3)
		} else {
			p.SetAim(p.Aim + 3)
		}
	case play.DriftID:
		if d == 0 {
			g.games.Drift.Turn(-.12)
		}
		if d == 2 {
			g.games.Drift.Turn(.12)
		}
		if d == 3 {
			g.games.Drift.VX *= .8
			g.games.Drift.VY *= .8
		}
	case play.StackID:
		s := &g.games.Stack
		switch d {
		case 0:
			s.Move(-1)
		case 1:
			s.Rotate()
		case 2:
			s.Move(1)
		case 3:
			s.Down()
		}
	case play.DeductionID:
		x, y := g.cursor%9, g.cursor/9
		x += [4]int{-1, 0, 1, 0}[d]
		y += [4]int{0, -1, 0, 1}[d]
		g.cursor = max(0, min(8, y))*9 + max(0, min(8, x))
	case play.ClusterID:
		delta := .08
		if d < 2 {
			delta = -delta
		}
		g.games.Cluster.SetAim(g.games.Cluster.Aim + delta)
	case play.WaveID:
		if d == 0 {
			g.games.Wave.Move(g.games.Wave.Player - .05)
		}
		if d == 2 {
			g.games.Wave.Move(g.games.Wave.Player + .05)
		}
	case play.CrossingID:
		g.games.Crossing.Move(d)
	case play.ShiftID:
		g.games.Shift.Direction(d)
	}
}
func (g *Game) expansionConfirm() {
	if g.arcBuild.open {
		if g.factoryRowAction(g.arcBuild.row) {
			return
		}
		if g.selectBlueprint(g.arcBuild.row) {
			g.arcBuild.open = false
			g.arcBuild.placing = true
		}
		return
	}
	if g.arcBuild.placing {
		i := g.cursor
		if g.arcStair != 0 {
			i = g.stairExtension()
		}
		g.dropBlueprint(i)
		return
	}
	if g.Selected == play.ArcologyID {
		if g.arcMenu {
			g.chooseArcEntry(g.arcMenuRow)
		} else {
			g.openArcMenu()
		}
		return
	}
	if g.Selected == play.RobinsonID {
		g.shoreUse()
		return
	}
	switch g.Selected {
	case play.ChessID, play.CheckersID:
		g.boardChoose(g.cursor)
	case play.Connect3ID:
		g.connectInput(g.cursor, -1)
	case play.PachinkoID:
		g.games.Pachinko.Drop()
	case play.DriftID:
		g.games.Drift.Thrust = !g.games.Drift.Thrust
	case play.StackID:
		g.games.Stack.Rotate()
	case play.DeductionID:
		g.games.Deduction.Set(g.cursor, (g.games.Deduction.Cells[g.cursor]+1)%10)
	case play.ClusterID:
		g.games.Cluster.Fire()
	case play.WaveID:
		g.games.Wave.NextWave()
	case play.CrossingID:
		g.games.Crossing.NextLevel()
	}
}
func (g *Game) expansionTap(x, y float64) bool {
	bx, by, bw, bh := g.gameRect()
	u, v := (x-bx)/bw, (y-by)/bh
	if g.Selected == play.DeductionID {
		for digit := 1; digit <= 9; digit++ {
			rx, ry, rw, rh := g.deductionDigitRect(digit)
			if x >= rx && x < rx+rw && y >= ry && y < ry+rh {
				return g.games.Deduction.Set(g.cursor, digit)
			}
		}
	}
	if u < 0 || u >= 1 || v < 0 || v >= 1 {
		return false
	}
	switch g.Selected {
	case play.ChessID, play.CheckersID:
		b := g.games.Board(g.Selected)
		if b.Promote >= 0 && (v < .375 || v >= .625) {
			return false
		}
		return g.boardChoose(int(v*8)*8 + int(u*8))

	case play.ArcologyID:
		gx, gy, gw, gh := g.arcCamera.frame(bx, by, bw, bh)
		gx, gy, gw, gh = settlementFrame(&g.games.Arcology, gx, gy, gw, gh)
		v := (y - gy) / gh
		arrow, i, stair, down := g.extensionArrow(x, y, gx, gy, gw, gh)
		if image.Pt(int(x), int(y)).In(arrow) {
			g.extendTransport(i, stair, down)
			return false
		}
		target := arcTarget(&g.games.Arcology, (x-gx)/gw, v)
		if target >= 0 && target < len(g.games.Arcology.Rooms) {
			s := &g.games.Arcology
			col, row := target%arcology.Cols, target/arcology.Cols
			// The number and its empty backing remain the same touch target.
			if s.BuiltStop(col, row) && (x-gx)/gw < arcBayLeft(s, col)+arcBay*.55 {
				s.ToggleStop(col, row)
				g.cursor = target
				g.arcFocus = true
				g.arcStair = 0
				g.saveGames()
				return false
			}
		}
		if target == eastStair || target == westStair {
			row := int((v - arcTop) * arcology.Rows / arcHeight)
			if row != g.cursor/arcology.Cols {
				g.arcTapTime = time.Time{}
			}
			g.cursor = row * arcology.Cols
		}
		g.tapArcCell(target, time.Now())
		g.arcInspect.tapX = x
		g.arcInspect.tapY = y
	case play.RobinsonID:
		if g.games.Robinson.Beach() && image.Pt(int(x), int(y)).In(g.islandButton()) {
			g.openIsland()
			return false
		}
		if g.games.Robinson.Beach() && image.Pt(int(x), int(y)).In(g.shoreAutoPauseBox()) {
			g.toggleShoreAutoPause()
			return false
		}
		if !g.games.Robinson.Beach() && image.Pt(int(x), int(y)).In(g.packBox()) {
			g.openPack()
			return false
		}
		if item := g.shoreResourceAt(int(x), int(y)); item != robinson.ItemCount {
			g.shoreTool = shoreTools{resource: int(item) + 1}
			g.shoreMenu = true
			g.pressed = false
			return false
		}
		if image.Pt(int(x), int(y)).In(g.hammerBox()) {
			g.openShoreBuild(-1)
			return false
		}
		g.shoreTap(g.shoreTile(x, y), time.Now(), ctrlDown())
	case play.Connect3ID:
		g.cursor = int(v*8)*8 + int(u*8)
		g.connectInput(g.cursor, -1)
	case play.PachinkoID:
		g.games.Pachinko.SetAim(u * 100)
		g.games.Pachinko.Drop()
	case play.DriftID:
		g.games.Drift.Angle = math.Atan2(v-g.games.Drift.Y, u-g.games.Drift.X)
	case play.StackID:
		return g.games.Stack.Rotate()
	case play.DeductionID:
		g.cursor = int(v*9)*9 + int(u*9)
		return false
	case play.ClusterID:
		g.games.Cluster.SetAim(math.Atan2(u-.5, .93-v))
		return g.games.Cluster.Fire()
	case play.WaveID:
		g.games.Wave.Move(u)
	case play.CrossingID:
		dx, dy := u*9-g.games.Crossing.X, v*11-float64(g.games.Crossing.Y)-.5
		d := 3
		if math.Abs(dx) > math.Abs(dy) {
			d = 2
			if dx < 0 {
				d = 0
			}
		} else if dy < 0 {
			d = 1
		}
		g.games.Crossing.Move(d)
	case play.ShiftID:
		return g.games.Shift.Move(int(v*4)*4 + int(u*4))
	}
	return true
}
func (g *Game) expansionDrag(x, y float64) {
	if g.paused || g.travel < 12 {
		return
	}
	_, _, bw, _ := g.gameRect()
	switch g.Selected {
	case play.PachinkoID:
		if g.startedOnBoard() {
			bx, _, _, _ := g.gameRect()
			g.games.Pachinko.SetAim((x - bx) * 100 / bw)
		}
	case play.DriftID:
		dx, dy := x-g.lx, y-g.ly
		if math.Hypot(dx, dy) > 1 {
			g.games.Drift.Angle = math.Atan2(dy, dx)
			g.games.Drift.Thrust = true
		}
	case play.WaveID:
		delta := x - g.lx
		if math.Hypot(g.lx-g.sx, g.ly-g.sy) < 12 {
			delta = x - g.sx
		}
		g.games.Wave.Move(g.games.Wave.Player + delta/bw)
	case play.ClusterID:
		g.games.Cluster.SetAim(g.games.Cluster.Aim + (x-g.lx)*2/bw)
	}
}
func (g *Game) expansionSwipe(x, y float64) {
	if g.setup || g.paused || g.restartConfirm {
		return
	}
	switch g.Selected {
	case play.ArcologyID:
		g.arcTapTime = time.Time{}
		return
	case play.PachinkoID:
		if g.startedOnBoard() {
			bx, _, w, _ := g.gameRect()
			g.games.Pachinko.SetAim((x - bx) * 100 / w)
			g.games.Pachinko.Drop()
		}
	case play.Connect3ID:
		if !g.startedOnBoard() {
			return
		}
		bx, by, w, h := g.gameRect()
		a := int((g.sy-by)*8/h)*8 + int((g.sx-bx)*8/w)
		dx, dy := x-g.sx, y-g.sy
		if math.Abs(dx) == math.Abs(dy) {
			return
		}
		step := 1
		if math.Abs(dy) > math.Abs(dx) {
			step = 8
			dx = dy
		}
		if dx < 0 {
			step = -step
		}
		g.cursor = a
		g.connectInput(a, a+step)
	case play.DriftID:
		g.games.Drift.Thrust = false
	case play.ClusterID:
		g.games.Cluster.Fire()
	case play.StackID, play.CrossingID, play.ShiftID:
		dx, dy := x-g.sx, y-g.sy
		d := 3
		if math.Abs(dx) > math.Abs(dy) {
			d = 2
			if dx < 0 {
				d = 0
			}
		} else if dy < 0 {
			d = 1
		}
		g.expansionDirection(d)
	}
	g.saveGames()
}
func heldDirection() (left, right, up, down bool) {
	left = ebiten.IsKeyPressed(ebiten.KeyArrowLeft)
	right = ebiten.IsKeyPressed(ebiten.KeyArrowRight)
	up = ebiten.IsKeyPressed(ebiten.KeyArrowUp)
	down = ebiten.IsKeyPressed(ebiten.KeyArrowDown)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		left = left || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft)
		right = right || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftRight)
		up = up || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftTop)
		down = down || ebiten.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom)
	}
	return
}
func (g *Game) updateExpansion() bool {
	if b := g.games.Board(g.Selected); b != nil {
		return g.tickBoard(b)
	}
	if g.Selected == play.RobinsonID {
		c := &g.games.Robinson
		moving := false
		if c.Beach() && !ctrlDown() {
			l, r, u, d := heldDirection()
			dx, dy := 0., 0.
			if l || ebiten.IsKeyPressed(ebiten.KeyA) {
				dx--
			}
			if r || ebiten.IsKeyPressed(ebiten.KeyD) {
				dx++
			}
			if u || ebiten.IsKeyPressed(ebiten.KeyW) {
				dy--
			}
			if d || ebiten.IsKeyPressed(ebiten.KeyS) {
				dy++
			}
			if g.pressed && g.gesture == "shore-stick" {
				b := g.shoreStick()
				dx, dy = g.lx-float64(b.Min.X+b.Dx()/2), g.ly-float64(b.Min.Y+b.Dy()/2)
				if math.Hypot(dx, dy) < 5 {
					dx, dy = 0, 0
				}
			}
			stick, paint, paired := g.shorePaintTouches()
			if paired {
				pad := g.shoreStick()
				dx, dy = float64(stick.X-pad.Min.X-pad.Dx()/2), float64(stick.Y-pad.Min.Y-pad.Dy()/2)
				if math.Hypot(dx, dy) < 5 {
					dx, dy = 0, 0
				}
			}
			moving = c.Walk(dx, dy)
			if paired {
				g.paintShore(paint.X, paint.Y)
			}
			if moving {
				g.shoreTool.tapped = time.Time{}
				g.shoreTool.keyboardTarget = false
				g.cursor = c.Player
			}
		}
		stopped := g.shoreWalking && !moving
		g.shoreWalking = moving
		dead := c.Hearts == 0
		if !g.shoreFX.initialized {
			g.shoreFX.previous = c.HealthUnits()
			g.shoreFX.initialized = true
		}
		changed := c.Tick()
		g.shoreFX.update(c)
		if dead && c.Hearts > 0 {
			g.shorePanX, g.shorePanY = 0, 0
			g.cursor = c.Player
		}
		if stopped || dead != (c.Hearts == 0) || c.FormationPage > 0 {
			g.saveGames()
		}
		return changed
	}
	if g.Selected == play.ArcologyID {
		if n := g.games.Arcology.ExpandSky(); n > 0 {
			g.cursor += n * arcology.Cols
			g.arcTapTime = time.Time{}
			if g.arcBuild.open || g.arcBuild.placing {
				g.refreshBlueprints()
			}
		}
		g.games.Rival.ExpandSky()
		for range g.games.Arcology.Rate() {
			g.games.Rival.RivalTick()
			g.games.TickRegion()
		}
		g.arcFrames = (g.arcFrames + 1) % 60
		if g.arcFrames == 0 && (g.arcBuild.open || g.arcBuild.placing) {
			g.refreshBlueprints()
		}
		if g.arcFrames == 0 && g.arcMenu && g.arcInspect.title != "" {
			page, selected := g.arcInspect.page, g.arcItems[g.arcMenuRow]
			g.inspectArc(g.arcInspect.resident)
			g.arcInspect.page = page
			g.showArcInspection()
			for n, item := range g.arcItems {
				if item.choice == selected.choice && item.build == selected.build {
					g.arcMenuRow = n
					break
				}
			}
		}
		return g.arcFrames == 0
	}
	switch g.Selected {
	case play.Connect3ID:
		return g.tickConnect()
	case play.PachinkoID:
		return g.tickPachinko()
	case play.DriftID:
		d := &g.games.Drift
		if d.Over || d.Cleared {
			return false
		}
		left, right, up, down := heldDirection()
		if left {
			d.Turn(-.045)
		}
		if right {
			d.Turn(.045)
		}
		if down {
			d.VX *= .98
			d.VY *= .98
		}
		thrust := d.Thrust
		d.Thrust = d.Thrust || up
		d.Tick()
		d.Thrust = thrust
	case play.ShiftID:
		if g.games.Shift.TravelTicks > 0 {
			g.games.Shift.TravelTicks--
		}
		return false
	case play.StackID:
		changed := !g.games.Stack.Over && !g.games.Stack.Won
		g.games.Stack.Tick()
		return changed
	case play.ClusterID:
		return g.games.Cluster.Tick()
	case play.WaveID:
		before := g.games.Wave.Player
		left, right, _, _ := heldDirection()
		if left {
			g.games.Wave.Move(g.games.Wave.Player - .012)
		}
		if right {
			g.games.Wave.Move(g.games.Wave.Player + .012)
		}
		changed := !g.games.Wave.Over && !g.games.Wave.Cleared
		g.games.Wave.Tick()
		return changed || before != g.games.Wave.Player
	case play.CrossingID:
		changed := !g.games.Crossing.Over && !g.games.Crossing.Won
		g.games.Crossing.Tick()
		return changed
	default:
		return false
	}
	return true
}
func (g *Game) deductionKeys() {
	for i, key := range []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5, ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9} {
		if inpututil.IsKeyJustPressed(key) {
			g.games.Deduction.Set(g.cursor, i+1)
			g.saveGames()
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) || inpututil.IsKeyJustPressed(ebiten.KeyDelete) || inpututil.IsKeyJustPressed(ebiten.Key0) {
		g.games.Deduction.Set(g.cursor, 0)
		g.saveGames()
	}
}
func (g *Game) deductionDigitRect(digit int) (x, y, w, h float64) {
	bx, by, bw, bh := g.gameRect()
	if g.catalogRail() {
		left := float64(g.railLeft())
		w = float64(g.width-g.railLeft()-12) / 3
		top := float64(menu.Header + 32)
		h = math.Min(44, math.Max(1, (float64(g.height-108)-top)/3))
		return left + 6 + float64((digit-1)%3)*w, top + float64((digit-1)/3)*h, w, h
	}
	w = bw / 9
	h = 40
	x = bx + float64(digit-1)*w
	y = by + bh + 36
	return
}
func (g *Game) expansionFooter(names []string) {
	if b := g.games.Board(g.Selected); b != nil && b.Players < 2 {
		if g.boardJob.failed {
			names[2] = "Retry"
			return
		}
		if b.Difficulty > 1 {
			names[2] = "Easier"
		}
		if b.Difficulty < len(play.BoardLevels) {
			names[3] = "Harder"
		}
		return
	}
	if g.Selected == play.ArcologyID {
		names[0] = "Don't Pause"
		names[1] = fmt.Sprintf("Speed %dx", g.games.Arcology.Rate())
		names[3] = "Build"
		if !g.paused {
			names[2] = g.arcVerb()
		}
		return
	}
	switch g.Selected {
	case play.Connect3ID, play.PachinkoID:
		names[2] = "Drop"
		if g.Selected == play.Connect3ID {
			names[2] = iconSets[g.icons]
		} else if len(g.games.Pachinko.Balls) == g.games.Pachinko.Limit() {
			names[2] = "Full"
		}
		names[3] = "Sound off"
		if g.cues.enabled {
			names[3] = "Sound on"
		}
	case play.DriftID:
		if g.games.Drift.Cleared {
			if g.games.Drift.Level < 3 {
				names[2] = "Next"
			}
		} else {
			names[2] = "Thrust"
			if g.games.Drift.Thrust {
				names[2] = "Coast"
			}
		}
	case play.StackID:
		names[2] = "Drop"
		names[3] = []string{"Slow", "Medium", "Fast"}[g.games.Stack.Pace]
	case play.DeductionID:
		names[2] = "Undo"
		names[3] = "Erase"
	case play.ClusterID:
		names[2] = "Fire"
	case play.WaveID:
		if g.games.Wave.Cleared && g.games.Wave.Level < 3 {
			names[2] = "Next"
		}
	case play.CrossingID:
		if g.games.Crossing.Won && g.games.Crossing.Level < 3 {
			names[2] = "Next"
		}
	case play.ShiftID:
		names[2] = "Undo"
		names[3] = "Replay"
	}
}
func (g *Game) expansionStatus() string {
	if b := g.games.Board(g.Selected); b != nil {
		if g.boardJob.failed {
			return "Search failed"
		}
		moves := b.Moves()
		if result := b.Result(moves); result != "" {
			return result
		}
		side := "White"
		if b.Checkers {
			side = "Red"
		}
		if b.Turn < 0 {
			side = "Black"
		}
		if b.Promote >= 0 {
			return "Choose promotion"
		}
		if b.InCheck(b.Turn) {
			return side + " in check"
		}
		if b.Chain >= 0 {
			return side + " jump again"
		}
		if b.Checkers && moves[0].To/8-moves[0].From/8 != b.Turn && moves[0].From/8-moves[0].To/8 != b.Turn {
			return side + " must jump"
		}
		if b.Players < 2 {
			return side + " to move / " + play.BoardLevels[b.Difficulty-1]
		}
		return side + " to move"
	}
	if g.Selected == play.RobinsonID {
		c := &g.games.Robinson
		if c.Hearts == 0 {
			if c.Beach() {
				return "Recover your pack from the skull"
			}
			return "Camp lost - New to retry"
		}
		if c.Journeyed && c.Beach() {
			return "Forest reached · shore level complete"
		}
		if c.Complete && !c.Beach() {
			return fmt.Sprintf("Camp established   Turn %d", c.Turn)
		}
		return fmt.Sprintf("Turn %d    Crab meat %d", c.Turn, c.Meat)
	}
	switch g.Selected {
	case play.PachinkoID:
		return play.Boards[g.games.Pachinko.Board]
	case play.Connect3ID:
		c := &g.games.Connect3
		if c.Phase == play.Shuffling {
			return "Shuffle"
		}
		if c.Phase == play.Returning {
			return "Try another pair"
		}
		if c.Chain < 2 {
			return fmt.Sprintf("%d cleared", c.Total)
		}
		return fmt.Sprintf("%d cleared   ×%d", c.Total, c.Chain)
	case play.DriftID:
		d := g.games.Drift
		if d.Over {
			return "Round over"
		}
		if d.Cleared {
			return "Wave clear!"
		}
		return fmt.Sprintf("%d / 3     %d", d.Level, d.Lives)
	case play.StackID:
		s := g.games.Stack
		if s.Won {
			return "40!"
		}
		if s.Over {
			return "No room"
		}
		return fmt.Sprintf("%d / 40", s.Lines)
	case play.DeductionID:
		if g.games.Deduction.Won {
			return "Complete!"
		}
		return ""
	case play.ClusterID:
		c := g.games.Cluster
		if c.Won {
			return "Clear!"
		}
		if c.Over {
			return "No room"
		}
		return fmt.Sprint(c.Score)
	case play.WaveID:
		w := g.games.Wave
		if w.Over {
			return "Round over"
		}
		if w.Cleared {
			return "Wave clear!"
		}
		return fmt.Sprintf("%d / 3     %d", w.Level, w.Lives)
	case play.CrossingID:
		c := g.games.Crossing
		if c.Over {
			return "Round over"
		}
		if c.Won {
			return "Across!"
		}
		return fmt.Sprintf("%d / 3     %d", c.Level, c.Lives)
	case play.ShiftID:
		if g.games.Shift.Won {
			return "Complete!"
		}
		return fmt.Sprint(g.games.Shift.Moves)
	}
	return ""
}

func (g *Game) startedOnBoard() bool {
	x, y, w, h := g.gameRect()
	return g.sx >= x && g.sy >= y && g.sx < x+w && g.sy < y+h
}

func (g *Game) boardChoose(i int) bool {
	b := g.games.Board(g.Selected)
	g.cursor = i
	changed := b.Choose(i)
	if b.Promote >= 0 {
		g.cursor = 32
	}
	return changed
}
