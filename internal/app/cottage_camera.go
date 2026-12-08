package app

import (
	"image"
	"math"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/play"
)

type cottageCamera struct{ zoom, dx, dy float64 }

func (g *Game) cottageInside() bool {
	return g.Selected == play.CottageID && !g.setup && !g.paused && !g.Settings && !g.restartConfirm && (g.games.Cottage.Doorway != 0 || g.games.Cottage.Scene == cottage.Visit || g.games.Cottage.Scene == cottage.Home || g.games.Cottage.Scene == cottage.Arrange || g.games.Cottage.Panel())
}

// All camera offsets are in painted pixels, independent of device density.
func (c cottageCamera) framing(w, h float64, scene int) (scale, cx, cy float64) {
	zoom := c.zoom
	if zoom == 0 {
		zoom = 1
	}
	base := math.Min(math.Max(w/132, h/135), math.Min(w/102, h/112))
	cy = 55
	if scene == cottage.Trail || scene == cottage.Dress || scene == cottage.Wardrobe {
		base = math.Min(w/92, h/105)
		cy = 65
	}
	cover := math.Max(w/432, h/384)
	scale = math.Max(math.Max(base, cover)*zoom, cover)
	cx = 72 + c.dx
	cy += c.dy
	cx = max(-144+w/(2*scale), min(288-w/(2*scale), cx))
	cy = max(-128+h/(2*scale), min(256-h/(2*scale), cy))
	return
}
func (g *Game) adjustCottage(x, y, dx, dy, factor float64) {
	bx, by, w, h := g.gameRect()
	c := &g.cottageView
	s, cx, cy := c.framing(w, h, g.games.Cottage.Scene)
	if c.zoom == 0 {
		c.zoom = 1
	}
	c.zoom = max(.65, min(3.5, c.zoom*factor))
	z, _, _ := c.framing(w, h, g.games.Cottage.Scene)
	c.dx = max(-65., min(65., cx-72+(x-bx-w/2)*(1/s-1/z)-dx/z))
	c.dy = max(-62., min(62., cy-55+(y-by-h/2)*(1/s-1/z)-dy/z))
}

func (g *Game) cottagePoint(x, y float64) image.Point {
	bx, by, w, h := g.gameRect()
	scale, cx, cy := g.cottageView.framing(w, h, g.games.Cottage.Scene)
	return image.Pt(int(math.Round(cx+(x-bx-w/2)/scale)), int(math.Round(cy+(y-by-h/2)/scale)))
}
func (g *Game) placeCottage(x, y float64) { g.games.Cottage.Place(g.cottagePoint(x, y)) }
