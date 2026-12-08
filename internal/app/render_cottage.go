package app

import (
	"image"
	"math"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/menu"
	"github.com/hajimehoshi/ebiten/v2"
)

type cottageCanvas struct {
	pixels       *image.RGBA
	texture      *ebiten.Image
	state        cottage.State
	style, frame int
}

func (g *Game) drawCottage(dst *ebiten.Image, s cottage.State, x, y, w, h float64, active bool) {
	style := 1
	if g.Theme == menu.Wireframe {
		style = 0
	} else if g.Theme >= menu.Vivid {
		style = 2
	}
	t := s.Ritual
	if active {
		t = int(g.tick)
	}
	frame := t / 10 % 744
	if g.Theme <= menu.Still {
		frame = 0
	}
	s.Ritual = min(cottage.WalkEnd, s.Ritual/5*5)
	v := &g.cottageCanvas
	if v.texture == nil {
		v.pixels = image.NewRGBA(image.Rect(0, 0, cottage.Width, cottage.Height))
		v.texture = ebiten.NewImage(cottage.Width, cottage.Height)
		v.style = -1
	}
	if v.state != s || v.style != style || v.frame != frame {
		cottage.Paint(v.pixels, s, style, frame)
		v.texture.WritePixels(v.pixels.Pix)
		v.state, v.style, v.frame = s, style, frame
	}
	scale := math.Min(w/cottage.Width, h/cottage.Height)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x+(w-cottage.Width*scale)/2, y+(h-cottage.Height*scale)/2)
	dst.DrawImage(v.texture, &op)
}
