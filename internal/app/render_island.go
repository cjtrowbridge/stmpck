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
	n := robinson.IslandPlaces[i]
	return x + float64(n.X)*size/64, y + float64(n.Y)*size/64
}
func (g *Game) drawIsland(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	ocean := rgb(0x254f60)
	if g.shoreStyle() == 0 {
		ocean = p.background
	}
	dst.Fill(ocean)
	x, y, size := g.islandChart()
	view.Entity(dst, "island-relief", x, y, size, size, g.shoreStyle())
	for _, edge := range robinson.IslandTrails {
		ax, ay := g.islandPoint(edge[0])
		bx, by := g.islandPoint(edge[1])
		line(dst, ax, ay, bx, by, 3, p.panel)
		steps := max(1, int(math.Hypot(bx-ax, by-ay)/7))
		for j := 0; j < steps; j++ {
			t := float64(j) / float64(steps)
			vector.DrawFilledCircle(dst, float32(ax+(bx-ax)*t), float32(ay+(by-ay)*t), 1.25, p.ink, true)
		}
	}
	for i := range robinson.IslandPlaces {
		px, py := g.islandPoint(i)
		vector.DrawFilledCircle(dst, float32(px), float32(py), 6, p.panel, true)
		vector.StrokeCircle(dst, float32(px), float32(py), 6, 2, p.ink, true)
		if i == g.island.focus {
			vector.StrokeCircle(dst, float32(px), float32(py), 10, 2, p.a, true)
		}
	}
	px, py := g.islandPoint(c.IslandAt)
	if len(g.island.route) > 0 {
		bx, by := g.islandPoint(g.island.route[0])
		t := float64(g.island.frame) / 18
		px += (bx - px) * t
		py += (by - py) * t
	}
	view.MapCastaway(dst, px, py-6, 22, g.shoreStyle())
	islandControl(dst, image.Rect(4, 3, 66, 35), "Back", p)
	centered(dst, "Island map", float64(g.width)/2, 20, p.ink)
	name := robinson.IslandPlaces[g.island.focus].Name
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
	g.island.route = robinson.IslandRoute(c.IslandAt, to)
}
func (g *Game) islandInput() {
	ui, c := &g.island, &g.games.Robinson
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyM) {
		g.closeIsland()
		return
	}
	if len(ui.route) > 0 {
		ui.frame++
		for len(ui.route) > 0 && (ui.frame >= 18 || !g.Autoplay()) {
			c.TravelIsland(ui.route[0])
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
		ui.focus = (ui.focus + len(robinson.IslandPlaces) + step) % len(robinson.IslandPlaces)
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
		case image.Pt(x, y).In(image.Rect(4, 3, 66, 35)):
			g.closeIsland()
			return
		case image.Pt(x, y).In(image.Rect(g.width-106, g.height-51, g.width-5, g.height-7)):
			activate = true
		default:
			best := 22.
			target := -1
			for i := range robinson.IslandPlaces {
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
