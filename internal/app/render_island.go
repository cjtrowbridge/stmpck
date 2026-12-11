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
func (g *Game) islandChart() (x, y, size float64) {
	size = float64(min(g.width, max(1, g.height-96)))
	return (float64(g.width) - size) / 2, (float64(g.height-96)-size)/2 + 36, size
}
func (g *Game) islandPoint(i int) (float64, float64) {
	x, y, size := g.islandChart()
	n := g.atlas.terrain.Places[i]
	return x + float64(n.X)*size/robinson.IslandSize, y + float64(n.Y)*size/robinson.IslandSize
}
func (g *Game) drawIsland(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	g.prepareAtlas()
	dst.Fill(rgb(0x1b4d65))
	if c.FormationPage > 0 {
		g.drawFormation(dst, p)
		return
	}
	x, y, size := g.islandChart()
	g.drawRelief(dst, x, y, size, robinson.FinalIslandFrame)
	for _, trail := range g.atlas.terrain.Trails {
		ink := rgb(0xe7ce94)
		if trail.Game {
			ink = rgb(0xbfa778)
		}
		if g.shoreStyle() == 0 {
			ink = p.ink
		}
		for i := 2; i < len(trail.Points)+2; i += 2 {
			a, b := trail.Points[i-2], trail.Points[min(i, len(trail.Points)-1)]
			zoom := size / robinson.IslandSize
			line(dst, x+float64(a.X)*zoom, y+float64(a.Y)*zoom, x+float64(b.X)*zoom, y+float64(b.Y)*zoom, max(1., zoom*.68), ink)
		}
	}
	for i := range g.atlas.terrain.Places {
		px, py := g.islandPoint(i)
		vector.DrawFilledCircle(dst, float32(px), float32(py), 6, p.panel, true)
		vector.StrokeCircle(dst, float32(px), float32(py), 6, 2, p.ink, true)
		if i == g.island.focus {
			vector.StrokeCircle(dst, float32(px), float32(py), 10, 2, p.a, true)
		}
	}
	px, py := g.islandPoint(c.IslandAt)
	if len(g.island.route) > 0 {
		wx, wy := g.atlas.terrain.TrailPosition(c.IslandAt, g.island.route[0], float64(g.island.frame)/18)
		px, py = x+wx*size/robinson.IslandSize, y+wy*size/robinson.IslandSize
	}
	view.MapCastaway(dst, px, py-6, 22, g.shoreStyle())
	islandControl(dst, image.Rect(4, 3, 66, 35), "Back", p)
	if c.Journeyed {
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
	label(dst, "Choose a stop on the map", 12, g.height-12, p.ink)
	islandControl(dst, image.Rect(g.width-106, g.height-51, g.width-5, g.height-7), status, p)
}
func (g *Game) islandChoose(to int) {
	c := &g.games.Robinson
	g.island.focus = to
	g.island.frame = 0
	g.island.route = g.atlas.terrain.Route(c.IslandAt, to)
}
func (g *Game) islandInput() {
	g.prepareAtlas()
	ui, c := &g.island, &g.games.Robinson
	if c.FormationPage > 0 {
		g.formationInput()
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
		ui.focus = (ui.focus + robinson.IslandStops + step) % robinson.IslandStops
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
		case c.Journeyed && image.Pt(x, y).In(image.Rect(g.width-88, 3, g.width-4, 35)):
			c.FormationPage = 1
			g.island = islandNavigation{focus: c.IslandAt}
			g.saveGames()
			return
		case image.Pt(x, y).In(image.Rect(4, 3, 66, 35)):
			g.closeIsland()
			return
		case image.Pt(x, y).In(image.Rect(g.width-106, g.height-51, g.width-5, g.height-7)):
			activate = true
		default:
			best := 22.
			target := -1
			for i := range g.atlas.terrain.Places {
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
