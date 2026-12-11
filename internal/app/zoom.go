package app

import (
	"ebe-boilerplate/arcology"
	cottagegame "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"math"
	"time"
)

type pinchGesture struct {
	pinching   bool
	pinchIDs   [2]ebiten.TouchID
	pinchSpan  float64
	midX, midY float64
}

type arcCamera struct{ scale, left, top, depth, height float64 }

// Leave room to drag at the default scale while keeping part of the map in reach.
func (c *arcCamera) constrain() {
	low, high := min(0., 1-c.scale)-.45, max(0., 1-c.scale)+.45
	c.left = max(low, min(high, c.left))
	c.top = max(low-c.depth*c.scale, min(high+c.height*c.scale, c.top))
}
func (c *arcCamera) pan(dx, dy float64) {
	if c.scale == 0 {
		c.scale = 1
	}
	c.left += dx
	c.top += dy
	c.constrain()
}

func (c arcCamera) showLabels() bool { return c.scale == 0 || c.scale >= 1-1e-12 }

func (c arcCamera) frame(x, y, w, h float64) (float64, float64, float64, float64) {
	x, y, w, h = arcGridFrame(x, y, w, h)
	if c.scale == 0 {
		return x, y, w, h
	}
	return x + c.left*w, y + c.top*h, w * c.scale, h * c.scale
}

// Keep the indicated point fixed as the grid changes scale. Offsets use
// fitted-frame units so resizing the window preserves the camera position.
func (c *arcCamera) zoom(u, v, factor float64) {
	if c.scale == 0 {
		c.scale = 1
	}
	z := max(.5, min(3., c.scale*factor))
	c.left = u - (u-c.left)*z/c.scale
	c.top = v - (v-c.top)*z/c.scale
	c.scale = z
	c.constrain()
}

func (g *Game) mapZoomInput() bool {
	ui := &g.pinch
	shore := g.Selected == play.RobinsonID && !g.shoreMenu
	arc := g.Selected == play.ArcologyID
	cottage := g.cottageInside()
	if g.arcBuild.open || g.arcBuild.placing || g.Settings || g.setup || g.restartConfirm || !(shore || cottage || arc && !g.arcMenu || g.Selected == play.SalvageID && !g.salvageUI.open) {
		ui.pinching = false
		return false
	}
	bx, by, w, h := g.salvageRect()
	if cottage || shore {
		bx, by, w, h = g.gameRect()
	}
	if arc {
		bx, by, w, h = g.gameRect()
		g.arcCamera.height = float64(g.games.Arcology.UpperRows) * arcHeight / arcology.Rows
		g.arcCamera.depth = float64(g.games.Arcology.Floors()+1-arcology.Rows-g.games.Arcology.UpperRows) * arcHeight / arcology.Rows
	}
	if g.tech.open {
		bx, by, w, h = 0, 0, float64(g.width), float64(g.height)
	}
	zoom := func(x, y, factor float64) {
		if shore {
			g.zoomShore(factor)
			return
		}
		if cottage {
			g.adjustCottage(x, y, 0, 0, factor)
			return
		}
		if g.tech.open {
			g.tech.scale(x, y, factor)
			return
		}
		if arc {
			gx, gy, gw, gh := arcGridFrame(bx, by, w, h)
			g.arcCamera.zoom((x-gx)/gw, (y-gy)/gh, factor)
			g.arcTapTime = time.Time{}
		} else {
			g.scaleZoom(factor)
		}
	}
	inMap := func(x, y int) bool {
		if g.radioToolbarVisible() && image.Pt(x, y).In(g.radioBarBounds()) {
			return false
		}
		return float64(x) >= bx && float64(x) < bx+w && float64(y) >= by && float64(y) < by+h
	}
	cx, cy := g.local(ebiten.CursorPosition())
	if inMap(cx, cy) {
		if _, wheel := ebiten.Wheel(); wheel != 0 {
			zoom(float64(cx), float64(cy), math.Pow(1.2, math.Max(-1, math.Min(1, wheel))))
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		zoom(bx+w/2, by+h/2, 1.2)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		zoom(bx+w/2, by+h/2, 1/1.2)
	}
	if cottage {
		if g.games.Cottage.Scene == cottagegame.Arrange {
			for _, v := range [...]struct {
				k      ebiten.Key
				dx, dy int
			}{{ebiten.KeyW, 0, -1}, {ebiten.KeyA, -1, 0}, {ebiten.KeyS, 0, 1}, {ebiten.KeyD, 1, 0}} {
				if n := inpututil.KeyPressDuration(v.k); n == 1 || n > 12 && n%4 == 0 {
					s := &g.games.Cottage
					if s.Place(s.Location(s.Item).Add(image.Pt(v.dx, v.dy))) {
						g.saveGames()
					}
				}
			}
		}
		for key, delta := range cottagePanKeys {
			if ebiten.IsKeyPressed(key) {
				g.adjustCottage(bx+w/2, by+h/2, delta[0]*w/100, delta[1]*h/100, 1)
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
			g.cottageView = cottageCamera{}
		}
	}
	if shore {
		if _, _, painting := g.shorePaintTouches(); painting {
			return false
		}
	}
	ids := ebiten.AppendTouchIDs(nil)
	if ui.pinching && len(ids) < 2 {
		if len(ids) == 0 {
			ui.pinching = false
		}
		return true
	}
	if len(ids) < 2 {
		return false
	}
	a, b := ids[0], ids[1]
	x1, y1 := g.local(ebiten.TouchPosition(a))
	x2, y2 := g.local(ebiten.TouchPosition(b))
	if !ui.pinching && (!inMap(x1, y1) || !inMap(x2, y2)) {
		return false
	}
	span := math.Hypot(float64(x2-x1), float64(y2-y1))
	pair := [2]ebiten.TouchID{min(a, b), max(a, b)}
	mx, my := float64(x1+x2)/2, float64(y1+y2)/2
	if ui.pinching && pair == ui.pinchIDs && ui.pinchSpan >= 4 && span >= 4 {
		if cottage {
			g.adjustCottage(ui.midX, ui.midY, mx-ui.midX, my-ui.midY, span/ui.pinchSpan)
		} else {
			zoom(mx, my, span/ui.pinchSpan)
		}
	}
	ui.midX, ui.midY = mx, my
	ui.pinchIDs = pair
	ui.pinchSpan = span
	ui.pinching = true
	if arc {
		g.arcTapTime = time.Time{}
	}
	g.pressed = false
	return true
}

var cottagePanKeys = map[ebiten.Key][2]float64{ebiten.KeyI: {0, 1}, ebiten.KeyK: {0, -1}, ebiten.KeyJ: {1, 0}, ebiten.KeyL: {-1, 0}}
