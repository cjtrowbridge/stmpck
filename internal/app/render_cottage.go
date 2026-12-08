package app

import (
	"image"
	"math"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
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
	if s.Doorway != 0 {
		step := 4
		if g.Theme <= menu.Still {
			step = 40
		}
		// Keep the room visible through the last stride in both directions.
		if s.Doorway > 0 {
			s.Doorway = max(1, s.Doorway/step*step)
		} else {
			s.Doorway = min(-1, s.Doorway/step*step)
		}
	}
	s.Explore = s.Explore / 5 * 5
	if g.Theme <= menu.Still {
		s.Explore = 0
	}
	s.Ritual = min(cottage.WalkEnd, s.Ritual/5*5)
	s.TrimReadingForPaint(g.Theme <= menu.Still)
	s.TrimCatForPaint(g.Theme <= menu.Still)
	s.Wait = 0
	s.Suggested = 0
	s.Recency = [5]int{} // Activity history does not change the artwork.
	v := &g.cottageCanvas
	bounds := image.Rect(0, -8, cottage.Width, cottage.Height)
	if s.House == 0 && (s.Scene == cottage.Home || s.Scene == cottage.Visit) {
		bounds.Min.Y = -28
	}
	scale := math.Min(w/float64(bounds.Dx()), h/float64(bounds.Dy()))
	cx, cy := float64(bounds.Min.X+bounds.Max.X)/2, float64(bounds.Min.Y+bounds.Max.Y)/2
	if active {
		camera := cottageCamera{}
		if g.cottageInside() {
			camera = g.cottageView
		}
		scale, cx, cy = camera.framing(w, h, s.Scene)
		// Round the visible world out to blocks so short pans reuse the canvas.
		low := func(v float64) int { return int(math.Floor(v/32)) * 32 }
		high := func(v float64) int { return int(math.Ceil(v/32)) * 32 }
		bounds = image.Rect(low(cx-w/(2*scale)-1), low(cy-h/(2*scale)-1), high(cx+w/(2*scale)+1), high(cy+h/(2*scale)+1)).Intersect(image.Rect(-144, -128, 288, 256))
	}
	if v.texture == nil || v.pixels.Rect != bounds {
		if v.texture == nil || v.pixels.Rect.Size() != bounds.Size() {
			if v.texture != nil {
				v.texture.Deallocate()
			}
			v.pixels = image.NewRGBA(bounds)
			v.texture = ebiten.NewImage(bounds.Dx(), bounds.Dy())
		} else {
			v.pixels.Rect = bounds
		}
		v.style = -1
	}
	if v.state != s || v.style != style || v.frame != frame {
		cottage.Paint(v.pixels, s, style, frame)
		v.texture.WritePixels(v.pixels.Pix)
		v.state, v.style, v.frame = s, style, frame
	}
	if active {
		dst = dst.SubImage(image.Rect(int(x), int(y), int(x+w), int(y+h))).(*ebiten.Image)
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x+w/2+(float64(bounds.Min.X)-cx)*scale, y+h/2+(float64(bounds.Min.Y)-cy)*scale)
	dst.DrawImage(v.texture, &op)
}

func (g *Game) cottageDressing() bool {
	return g.Selected == play.CottageID && !g.setup && !g.paused && !g.restartConfirm && g.games.Cottage.Dressing()
}
func (g *Game) cottageTwoRows() bool {
	return g.cottageDressing()
}
func (g *Game) dressButton(i int) image.Rectangle {
	y := g.height - 110 + (i/3)*52
	return image.Rect((i%3)*g.width/3+4, y, (i%3+1)*g.width/3-4, y+48)
}
