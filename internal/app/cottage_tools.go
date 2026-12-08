package app

import (
	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/menu"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
)

func (g *Game) cottageToolFrame() image.Rectangle {
	w := min(364, g.width-12)
	height := 274
	if g.games.Cottage.Scene == cottage.Decorate {
		height += 48
	}
	if g.games.Cottage.Scene == cottage.CatPicker {
		height = 342
		w = min(420, g.width-12)
	}
	if g.games.Cottage.Scene == cottage.CatReturn {
		height = 126
	}
	h := min(height, g.height-menu.Header-8)
	x := (g.width - w) / 2
	y := menu.Header + (g.height-menu.Header-h)/2
	return image.Rect(x, y, x+w, y+h)
}
func (g *Game) cottageToolButton(i int) image.Rectangle {
	if !g.games.Cottage.Panel() {
		return image.Rect(i*g.width/3+3, g.height-58, (i+1)*g.width/3-3, g.height-10)
	}
	r := g.cottageToolFrame().Inset(8)
	if g.games.Cottage.Scene == cottage.CatPicker {
		if i >= cottage.CatCardCount {
			x := r.Min.X + (i-cottage.CatCardCount)*r.Dx()/2
			return image.Rect(x+2, r.Max.Y-40, x+r.Dx()/2-2, r.Max.Y)
		}
		h := (r.Dy() - 68) / cottage.CatCardCount
		return image.Rect(r.Min.X, r.Min.Y+27+i*h, r.Max.X, r.Min.Y+27+(i+1)*h-3)
	}
	if g.games.Cottage.Scene == cottage.CatReturn {
		x := r.Min.X + i*r.Dx()/2
		return image.Rect(x+2, r.Max.Y-44, x+r.Dx()/2-2, r.Max.Y)
	}
	row, col := i/2, i%2
	full := false
	if g.games.Cottage.Scene == cottage.Decorate && i >= 2 {
		switch i {
		case 2, 7:
			row, col = 1, 0
			if i == 7 {
				col = 1
			}
		case 3, 4:
			row, col = 3, i-3
		case 5:
			row, col, full = 4, 0, !g.games.Cottage.Cat
			if !full {
				col = 1
			}
		case 6:
			row, col = 4, 0
		case 8:
			row, col, full = 2, 0, true
		}
	}
	rows, section := 4, 2
	if g.games.Cottage.Scene == cottage.Decorate {
		rows, section = 5, 3
	}
	h := (r.Dy() - 54) / rows
	y := r.Min.Y + 27 + row*h
	if row >= section {
		y += 24
	}
	x := r.Min.X + col*r.Dx()/2
	w := r.Dx() / 2
	if full {
		w = r.Dx()
	}
	return image.Rect(x+2, y, x+w-2, y+h-3)
}
func (g *Game) closeCottagePanel() {
	s := g.games.Cottage
	switch s.Scene {
	case cottage.CatReturn:
		g.gameAction(0)
	case cottage.Decorate:
		g.gameAction(5)
	default:
		g.gameAction(len(s.Actions()) - 1)
	}
}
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
		if s.Scene == cottage.CatPicker {
			title = "Choose your cat"
		}
		if s.Scene == cottage.CatReturn {
			title = "Return " + s.CatName() + "?"
			label(dst, "You can adopt again later.", r.Min.X+12, r.Min.Y+48, p.muted)
		}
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
		if s.Scene == cottage.CatPicker && i < cottage.CatCardCount {
			g.drawCatCard(dst, r, i, p)
			continue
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

func (g *Game) drawCatCard(dst *ebiten.Image, r image.Rectangle, i int, p palette) {
	cat := g.games.Cottage.CatCard(i)
	left, top := r.Min.X+8, r.Min.Y
	// A little pointed-ear portrait uses the same coat and bib as the room sprite.
	cy := top + r.Dy()/2 - 5
	fur, mark := rgb(uint32(cat.Fur)), rgb(uint32(cat.Mark))
	if g.Theme == menu.Wireframe {
		fur, mark = p.muted, p.ink
	}
	rect(dst, float64(left+5), float64(cy-6), 19, 15, fur)
	for n := 0; n < 4; n++ {
		rect(dst, float64(left+5), float64(cy-10+n), float64(1+n), 1, fur)
		rect(dst, float64(left+23-n), float64(cy-10+n), float64(n+1), 1, fur)
	}
	rect(dst, float64(left+11), float64(cy+4), 8, 6, mark)
	rect(dst, float64(left+8), float64(cy), 2, 2, p.background)
	rect(dst, float64(left+19), float64(cy), 2, 2, p.background)
	label(dst, cat.Name, left+30, cy+5, p.ink)
	start := left + max(77, r.Dx()/4)
	meter := start + 87
	end := r.Max.X - 31
	for j, v := range [...]struct {
		name  string
		level int
	}{{"Affection", cat.Affection}, {"Energy", cat.Energy}, {"Dog-friendly", cat.Dogs}} {
		y := top + (2*j+1)*r.Dy()/6
		label(dst, v.name, start, y+4, p.ink)
		width := max(1, (end-meter)/5)
		for k := 0; k < 5; k++ {
			ink := p.edge
			if k < v.level {
				ink = p.a
			}
			rect(dst, float64(meter+k*width), float64(y-3), float64(max(1, width-2)), 6, ink)
		}
		label(dst, fmt.Sprintf("%d/5", v.level), end+3, y+4, p.muted)
	}
}
