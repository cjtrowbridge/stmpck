package app

import (
	"image"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/lofiradio"
	"github.com/hajimehoshi/ebiten/v2"
)

type radioToolbar struct {
	closed       bool
	offset, grab image.Point
}

func (g *Game) radioToolbarVisible() bool {
	return g.cottagePlaying() && g.games.Cottage.Radio && g.games.Cottage.Scene == cottage.Home && !g.radio.bar.closed
}

// Keep the transport, speaker button and bottom actions reachable after a resize.
func (g *Game) radioBarBounds() image.Rectangle {
	w := max(1, min(210, g.width-64))
	h := 76
	x := 4 + min(max(0, g.radio.bar.offset.X), max(0, g.width-w-60))
	y := menu.Header + 4 + min(max(0, g.radio.bar.offset.Y), max(0, g.height-menu.Header-70-h))
	return image.Rect(x, y, x+w, y+h)
}

func (g *Game) updateRadioDrag(point image.Point, held bool) {
	b := g.radioBarBounds()
	if g.travel >= 5 {
		pos := point.Sub(g.radio.bar.grab)
		g.radio.bar.offset = pos.Sub(image.Pt(4, menu.Header+4))
		g.radio.bar.offset = g.radioBarBounds().Min.Sub(image.Pt(4, menu.Header+4))
	} else if !held && point.In(b) {
		local := point.Sub(b.Min)
		if local.Y >= 44 {
			g.openAlbum()
		} else {
			switch local.X * 3 / b.Dx() {
			case 0:
				g.radioControl(0, true)
			case 1:
				g.radioControl(1, true)
			case 2:
				g.radio.bar.closed = true
			}
		}
	}
	g.lx, g.ly = float64(point.X), float64(point.Y)
	g.pressed = held
}

// Draw the standard play/pause, next-track and close glyphs at every intensity.
func (g *Game) drawRadioToolbar(dst *ebiten.Image, p palette) {
	b := g.radioBarBounds()
	x, y, w := float64(b.Min.X), float64(b.Min.Y), float64(b.Dx())
	rect(dst, x, y, w, float64(b.Dy()), p.panel)
	for i := 0; i < 3; i++ {
		cx, cy := x+w*(float64(i)+.5)/3, y+21
		switch i {
		case 0:
			if g.radio.station.On {
				rect(dst, cx-7, cy-8, 5, 16, p.a)
				rect(dst, cx+2, cy-8, 5, 16, p.a)
			} else {
				triangle(dst, cx-6, cy-8, 14, p.a)
			}
		case 1:
			triangle(dst, cx-10, cy-7, 11, p.b)
			triangle(dst, cx-3, cy-7, 11, p.b)
			rect(dst, cx+9, cy-7, 2, 14, p.b)
		case 2:
			line(dst, cx-6, cy-6, cx+6, cy+6, 2, p.ink)
			line(dst, cx-6, cy+6, cx+6, cy-6, 2, p.ink)
		}
	}
	label(dst, lofiradio.Artist, b.Min.X+8, b.Min.Y+53, p.muted)
	label(dst, g.radio.station.Title(), b.Min.X+8, b.Min.Y+69, p.ink)
}
