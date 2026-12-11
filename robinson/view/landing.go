package view

import (
	"bytes"
	_ "embed"
	"encoding/xml"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"image/png"
	"strings"
	"sync"
)

//go:embed landing.svg
var landingSVG []byte

//go:embed island.svg
var islandSVG []byte
var islandSprites [3]map[string]*ebiten.Image

//go:embed skull.png
var skullPNG []byte
var skullSprite = sync.OnceValue(func() *ebiten.Image {
	im, err := png.Decode(bytes.NewReader(skullPNG))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(im)
})

var landingSprites [3]map[string]*ebiten.Image

func landingSprite(name string, style int) *ebiten.Image {
	if name == "skull" {
		return skullSprite()
	}
	sprites, source := &landingSprites[style], landingSVG
	if name == "island-relief" {
		sprites, source = &islandSprites[style], islandSVG
	}
	if *sprites == nil {
		var doc struct {
			Groups []struct {
				ID       string `xml:"id,attr"`
				Scale    int    `xml:"scale,attr"`
				Polygons []struct {
					Points string `xml:"points,attr"`
					Fill   string `xml:"fill,attr"`
				} `xml:"polygon"`
			} `xml:"g"`
		}
		if err := xml.Unmarshal(source, &doc); err != nil {
			panic(err)
		}
		*sprites = map[string]*ebiten.Image{}
		for _, g := range doc.Groups {
			w := 64
			if g.ID == "wreck" {
				w = 120
			}
			scale := max(1, g.Scale)
			im := ebiten.NewImage(w*scale, 64*scale)
			for _, poly := range g.Polygons {
				var path vector.Path
				for i, p := range strings.Fields(poly.Points) {
					var x, y float32
					if _, err := fmt.Sscanf(p, "%f,%f", &x, &y); err != nil {
						panic(err)
					}
					x *= float32(scale)
					y *= float32(scale)
					if i == 0 {
						path.MoveTo(x, y)
					} else {
						path.LineTo(x, y)
					}
				}
				path.Close()
				c := color.RGBA{A: 255}
				if _, err := fmt.Sscanf(poly.Fill, "#%02x%02x%02x", &c.R, &c.G, &c.B); err != nil {
					panic(err)
				}
				var op vector.DrawPathOptions
				op.AntiAlias = true
				if style == 0 {
					op.ColorScale.ScaleWithColor(color.White)
					vector.StrokePath(im, &path, &vector.StrokeOptions{Width: wireWidth(g.ID) * float32(scale)}, &op)
				} else {
					if style == 2 {
						c.R = uint8(min(255, int(c.R)+15))
					}
					op.ColorScale.ScaleWithColor(c)
					vector.FillPath(im, &path, nil, &op)
				}
			}
			(*sprites)[g.ID] = im
		}
	}
	return (*sprites)[name]
}

func drawLanding(dst *ebiten.Image, name string, x, y, w, h float64, style int) {
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(w/120, h/64)
	op.GeoM.Translate(x, y)
	dst.DrawImage(landingSprite(name, style), &op)
}

// Entity draws the same editable tile illustration on the shore and in the catalog.
func Entity(dst *ebiten.Image, name string, x, y, w, h float64, style int) bool {
	im := landingSprite(name, style)
	if im == nil {
		return false
	}
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(w/float64(im.Bounds().Dx()), h/float64(im.Bounds().Dy()))
	op.GeoM.Translate(x, y)
	dst.DrawImage(im, &op)
	return true
}

func wireWidth(name string) float32 {
	if name == "island-relief" {
		return .18
	}
	return 2
}
