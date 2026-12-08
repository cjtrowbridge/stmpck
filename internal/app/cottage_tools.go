package app

import (
	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/menu"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
)

func (g *Game) cottageToolFrame() image.Rectangle {
	w := min(364, g.width-12)
	h := min(274, g.height-menu.Header-8)
	x := (g.width - w) / 2
	y := menu.Header + (g.height-menu.Header-h)/2
	return image.Rect(x, y, x+w, y+h)
}
func (g *Game) cottageToolButton(i int) image.Rectangle {
	if !g.games.Cottage.Panel() {
		return image.Rect(i*g.width/3+3, g.height-58, (i+1)*g.width/3-3, g.height-10)
	}
	r := g.cottageToolFrame().Inset(8)
	row, col := i/2, i%2
	full := i == 6
	if g.games.Cottage.Scene == cottage.Decorate && i >= 2 {
		switch i {
		case 2:
			row, col, full = 1, 0, true
		case 3, 4:
			row, col = 2, i-3
		case 5:
			row, col, full = 3, 0, true
		}
	}
	h := (r.Dy() - 54) / 4
	y := r.Min.Y + 27 + row*h
	if row >= 2 {
		y += 24
	}
	x := r.Min.X + col*r.Dx()/2
	w := r.Dx() / 2
	if full {
		w = r.Dx()
	}
	return image.Rect(x+2, y, x+w-2, y+h-3)
}
func (g *Game) closeCottagePanel() { s := &g.games.Cottage; g.gameAction(len(s.Actions()) - 1) }
func (g *Game) tapCottageTools(x, y int) bool {
	if !g.cottagePlaying() {
		return false
	}
	s := g.games.Cottage
	if s.Scene != cottage.Home && !s.Panel() {
		return false
	}
	for i, name := range s.Actions() {
		if name != "" && image.Pt(x, y).In(g.cottageToolButton(i)) {
			g.gameAction(i)
			return true
		}
	}
	if s.Panel() {
		if !image.Pt(x, y).In(g.cottageToolFrame()) {
			g.closeCottagePanel()
		}
		return true
	}
	return y >= g.height-62
}
func (g *Game) drawCottageTools(dst *ebiten.Image, p palette) bool {
	if !g.cottagePlaying() {
		return false
	}
	s := g.games.Cottage
	if s.Scene != cottage.Home && !s.Panel() {
		return false
	}
	if s.Panel() {
		rect(dst, 0, menu.Header, float64(g.width), float64(g.height-menu.Header), color.RGBA{0, 0, 0, 124})
		r := g.cottageToolFrame()
		rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), p.background)
		title := "Actions"
		if s.Scene == cottage.Decorate {
			title = "Decorate"
			petRow := g.cottageToolButton(3)
			label(dst, "Pets", r.Min.X+12, petRow.Min.Y-7, p.ink)
		}
		label(dst, title, r.Min.X+12, r.Min.Y+24, p.ink)
	}
	for i, name := range s.Actions() {
		if name == "" {
			continue
		}
		r := g.cottageToolButton(i)
		x, y := float64(r.Min.X), float64(r.Min.Y)
		rect(dst, x, y, float64(r.Dx()), float64(r.Dy()), p.panel)
		if i == g.cursor {
			vector.StrokeRect(dst, float32(x), float32(y), float32(r.Dx()), float32(r.Dy()), 2, p.a, false)
		}
		cx, cy := x+float64(r.Dx())/2, y+float64(r.Dy())/2
		if s.Scene == cottage.Home {
			switch i {
			case 0:
				vector.FillCircle(dst, float32(cx), float32(cy-7), 8, p.b, false)
				vector.FillCircle(dst, float32(cx+6), float32(cy-3), 3, p.panel, false)
				for j, c := range []color.RGBA{p.ink, p.a, p.background} {
					vector.FillCircle(dst, float32(cx-4+float64(3*j)), float32(cy-8-float64(j%2)*3), 1.5, c, false)
				}
				cy += 10
			case 2:
				centered(dst, "Suggested", cx, cy-8, p.muted)
				cy += 9
			}
		}
		centered(dst, name, cx, cy, p.ink)
	}
	return true
}
