package app

import (
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/robinson"
	"ebe-boilerplate/robinson/view"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"math"
)

type islandNavigation struct {
	seedInfo     bool
	seedNote     string
	filmTick     int
	focus, frame int
	route        []int
}

func (g *Game) islandOpen() bool {
	return g.Selected == play.RobinsonID && !g.setup && !g.Settings && !g.paused && !g.restartConfirm && g.games.Robinson.IslandMap
}
func (g *Game) openIsland() {
	g.games.Robinson.IslandMap = true
	g.island = islandNavigation{focus: g.games.Robinson.IslandAt}
	g.shoreTool = shoreTools{}
	g.pressed = false
	g.gesture = ""
	g.saveGames()
}
func (g *Game) closeIsland() {
	g.games.Robinson.IslandMap = false
	g.island = islandNavigation{}
	g.pressed = false
	g.gesture = ""
	g.saveGames()
}
func (g *Game) islandButton() image.Rectangle {
	b := g.hammerBox()
	return image.Rect(b.Min.X, b.Min.Y-42, b.Max.X, b.Min.Y-4)
}
func islandControl(dst *ebiten.Image, b image.Rectangle, s string, p palette) {
	rect(dst, float64(b.Min.X), float64(b.Min.Y), float64(b.Dx()), float64(b.Dy()), p.edge)
	centered(dst, s, float64(b.Min.X+b.Max.X)/2, float64(b.Min.Y+b.Max.Y)/2, p.ink)
}

// Keep the nameplates entirely outside the square of generated terrain.
func (g *Game) sideLabels() bool { return g.width >= g.height+110 }

func (g *Game) islandChart() (x, y, size float64) {
	top, bottom, margin := 36+78, 60+46, 0
	if g.sideLabels() {
		// Leave room for the landing banner above the northern coast.
		top, bottom, margin = 36+max(0, 70-(g.height-96)/10), 60, 146
	}
	size = float64(max(1, min(g.width-2*margin, g.height-top-bottom)))
	return (float64(g.width) - size) / 2, (float64(g.height-top-bottom)-size)/2 + float64(top), size
}
func (g *Game) islandPoint(i int) (float64, float64) {
	x, y, size := g.islandChart()
	n := g.atlas.terrain.Places[i]
	return x + float64(n.X)*size/robinson.IslandSize, y + float64(n.Y)*size/robinson.IslandSize
}

func (g *Game) chartLabel(id int) image.Rectangle {
	px, py := g.islandPoint(id)
	x, y, size := g.islandChart()
	w := labelWidth(g.atlas.terrain.Places[id].Name) + 22
	left := g.atlas.terrain.Places[robinson.LavaBarrens].X < g.atlas.terrain.Places[0].X
	if id == 0 {
		left = !left
	}
	var l, top int
	if g.sideLabels() {
		if id == robinson.PirateBase {
			left = px < float64(g.width)/2
		}
		gap := min(44, int(x)-w-6)
		l = int(x+size) + gap
		if left {
			l = int(x) - gap - w
		}
		top = int(py) - 15
	} else {
		l = int(x+size*.82) - w/2
		if left {
			l = int(x+size*.18) - w/2
		}
		top = int(y) - 76
		if id == robinson.PirateBase {
			l, top = int(px)-w/2, int(y+size)+8
		}
	}
	l = max(6, min(g.width-w-6, l))
	return image.Rect(l, top, l+w, top+30)
}

func (g *Game) drawChartLabel(dst *ebiten.Image, id int) {
	r := g.chartLabel(id)
	px, py := g.islandPoint(id)
	x, y := float64(r.Min.X), float64(r.Min.Y)
	w, h := float64(r.Dx()), float64(r.Dy())
	anchor := x + w/2
	ink, paper := rgb(0x312537), rgb(0xffe9ba)
	if id == g.island.focus {
		paper = rgb(0xffcb72)
	}
	line(dst, px, py, anchor, y+h/2, 4, ink)
	line(dst, px, py, anchor, y+h/2, 2, paper)
	rect(dst, x-2, y-2, w+4, h+4, ink)
	rect(dst, x, y, w, h, paper)
	centered(dst, g.atlas.terrain.Places[id].Name, x+w/2, y+h/2, ink)
}

func (g *Game) drawIsland(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	g.prepareAtlas()
	dst.Fill(rgb(0x1b4d65))
	if c.FormationPage > 0 {
		g.drawFormation(dst, p)
		if g.island.seedInfo {
			g.drawSeedPanel(dst, p)
		}
		return
	}
	x, y, size := g.islandChart()
	g.drawRelief(dst, x, y, size, robinson.FinalIslandFrame)
	g.drawChartTracks(dst, x, y, size)
	for _, i := range [...]int{0, robinson.LavaBarrens, robinson.PirateBase} {
		g.drawChartLabel(dst, i)
		px, py := g.islandPoint(i)
		vector.DrawFilledCircle(dst, float32(px), float32(py), 6, rgb(0xffe5fe), true)
		vector.StrokeCircle(dst, float32(px), float32(py), 6, 2, rgb(0x513458), true)
		if i == g.island.focus {
			vector.StrokeCircle(dst, float32(px), float32(py), 10, 2, p.a, true)
		}
	}
	px, py := g.islandPoint(c.IslandAt)
	if len(g.island.route) > 0 {
		wx, wy := g.atlas.terrain.TrailPosition(c.IslandAt, g.island.route[0], float64(g.island.frame)/18)
		px, py = x+wx*size/robinson.IslandSize, y+wy*size/robinson.IslandSize
	}
	hx, hy := g.islandPoint(robinson.PirateBase)
	view.ChartMark(dst, true, hx-16, hy-31, 32)
	view.MapCastaway(dst, px, py-8, 38, g.shoreStyle())
	if c.IslandAt == 0 && !c.LeftLanding && len(g.island.route) == 0 {
		bannerX := px - 10
		if !g.sideLabels() && g.chartLabel(0).Min.X > int(px) {
			bannerX = px - 110
		}
		view.ChartMark(dst, false, max(1, min(float64(g.width)-123, bannerX)), max(36., py-64), 122)
	}
	islandControl(dst, image.Rect(44, 3, 98, 35), "Back", p)
	if c.Journeyed {
		vector.DrawFilledCircle(dst, 22, 19, 15, p.panel, true)
		vector.StrokeCircle(dst, 22, 19, 14, 2, p.ink, true)
		centered(dst, "i", 22, 19, p.ink)
		islandControl(dst, image.Rect(g.width-88, 3, g.width-4, 35), "Formation", p)
	}
	centered(dst, "Island map", float64(g.width)/2, 20, p.ink)
	name := g.atlas.terrain.Places[g.island.focus].Name
	status := "Visit"
	if len(g.island.route) > 0 {
		status = "Traveling"
	} else if g.island.focus == c.IslandAt {
		status = "Unbuilt"
		if c.IslandAt == 0 {
			status = "Enter shore"
		}
	}
	label(dst, name, 12, g.height-33, p.ink)
	label(dst, "Choose a trail stop", 12, g.height-12, p.ink)
	islandControl(dst, image.Rect(g.width-106, g.height-51, g.width-5, g.height-7), status, p)
	if g.island.seedInfo {
		g.drawSeedPanel(dst, p)
	}
}
func (g *Game) islandChoose(to int) {
	c := &g.games.Robinson
	if to != c.IslandAt {
		c.LeftLanding = true
		g.saveGames()
	}
	g.island.focus = to
	g.island.frame = 0
	g.island.route = g.atlas.terrain.Route(c.IslandAt, to)
}
func (g *Game) islandInput() {
	g.prepareAtlas()
	ui, c := &g.island, &g.games.Robinson
	if ui.seedInfo {
		g.seedInput()
		return
	}
	if c.FormationPage > 0 {
		g.formationInput()
		return
	}
	if c.Journeyed && inpututil.IsKeyJustPressed(ebiten.KeyI) {
		ui.seedInfo = true
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.closeIsland()
		return
	}
	if len(ui.route) > 0 {
		ui.frame++
		for len(ui.route) > 0 && (ui.frame >= 18 || !g.Autoplay()) {
			c.IslandAt = ui.route[0]
			ui.route = ui.route[1:]
			ui.frame = 0
			g.saveGames()
		}
	}
	step := 0
	padActivate := false
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightRight) {
			g.closeIsland()
			return
		}
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftLeft) {
			step = -1
		}
		if inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonLeftRight) {
			step = 1
		}
		padActivate = padActivate || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		step = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) || inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		step = 1
	}
	if step != 0 {
		ui.focus = robinson.LavaBarrens - ui.focus
	}
	activate := padActivate || inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	x, y := ebiten.CursorPosition()
	hit := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		x, y = ebiten.TouchPosition(ids[0])
		hit = true
	}
	if hit {
		x, y = g.local(x, y)
		switch {
		case c.Journeyed && image.Pt(x, y).In(image.Rect(4, 3, 40, 35)):
			ui.seedInfo = true
			return
		case c.Journeyed && image.Pt(x, y).In(image.Rect(g.width-88, 3, g.width-4, 35)):
			c.FormationPage = 1
			g.island = islandNavigation{focus: c.IslandAt}
			g.saveGames()
			return
		case image.Pt(x, y).In(image.Rect(44, 3, 98, 35)):
			g.closeIsland()
			return
		case image.Pt(x, y).In(image.Rect(g.width-106, g.height-51, g.width-5, g.height-7)):
			activate = true
		default:
			if image.Pt(x, y).In(g.chartLabel(robinson.PirateBase)) {
				return
			}
			best := 22.
			target := -1
			for _, i := range [...]int{0, robinson.LavaBarrens} {
				if image.Pt(x, y).In(g.chartLabel(i)) {
					g.islandChoose(i)
					return
				}
				px, py := g.islandPoint(i)
				d := math.Hypot(px-float64(x), py-float64(y))
				if d < best {
					best = d
					target = i
				}
			}
			if target >= 0 {
				g.islandChoose(target)
			}
		}
	}
	if activate && len(ui.route) == 0 {
		if ui.focus != c.IslandAt {
			g.islandChoose(ui.focus)
		} else if c.IslandAt == 0 {
			g.closeIsland()
		}
	}
}

// The routes stay fixed until the seed or viewport changes. Rasterize their
// curves once at chart resolution, then reuse them during travel.
func (g *Game) drawChartTracks(dst *ebiten.Image, x, y, size float64) {
	a := &g.atlas
	side := min(1536, int(size))
	if a.tracks == nil || a.tracks.Bounds().Dx() != side {
		if a.tracks != nil {
			a.tracks.Deallocate()
		}
		a.tracks = ebiten.NewImage(side, side)
		layer := a.tracks
		size := float64(side)
		zoom := size / robinson.IslandSize
		var tracks vector.Path
		for _, trail := range g.atlas.terrain.Trails {
			pts := trail.Points
			at := func(i int) (float32, float32) {
				return float32(float64(pts[i].X) * zoom), float32(float64(pts[i].Y) * zoom)
			}
			ax, ay := at(0)
			tracks.MoveTo(ax, ay)
			for j := 3; j < len(pts)-1; j += 3 {
				ax, ay = at(j)
				bx, by := at(min(j+3, len(pts)-1))
				tracks.QuadTo(ax, ay, (ax+bx)/2, (ay+by)/2)
			}
			ax, ay = at(len(pts) - 1)
			tracks.LineTo(ax, ay)
		}
		width := float32(max(2.3, min(4.8, zoom*1.7)))
		var op vector.DrawPathOptions
		op.AntiAlias = true
		op.ColorScale.ScaleWithColor(rgb(0x4c354b))
		vector.StrokePath(layer, &tracks, &vector.StrokeOptions{Width: width + 2, LineJoin: vector.LineJoinRound}, &op)
		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(rgb(0xffe5fe))
		vector.StrokePath(layer, &tracks, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound}, &op)

	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(size/float64(side), size/float64(side))
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(a.tracks, &op)
}
