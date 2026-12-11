package view

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"strings"
)

//go:embed landing.svg
var landingSVG []byte

var landingSprites [3]map[string]*ebiten.Image

func landingSprite(name string, style int) *ebiten.Image {
	if landingSprites[style] == nil {
		var doc struct {
			Groups []struct {
				ID       string `xml:"id,attr"`
				Polygons []struct {
					Points string `xml:"points,attr"`
					Fill   string `xml:"fill,attr"`
				} `xml:"polygon"`
			} `xml:"g"`
		}
		if err := xml.Unmarshal(landingSVG, &doc); err != nil {
			panic(err)
		}
		landingSprites[style] = map[string]*ebiten.Image{}
		for _, g := range doc.Groups {
			w := 64
			if g.ID == "wreck" {
				w = 120
			}
			im := ebiten.NewImage(w, 64)
			for _, poly := range g.Polygons {
				var path vector.Path
				for i, p := range strings.Fields(poly.Points) {
					var x, y float32
					if _, err := fmt.Sscanf(p, "%f,%f", &x, &y); err != nil {
						panic(err)
					}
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
					vector.StrokePath(im, &path, &vector.StrokeOptions{Width: 2}, &op)
				} else {
					if style == 2 {
						c.R = uint8(min(255, int(c.R)+15))
					}
					op.ColorScale.ScaleWithColor(c)
					vector.FillPath(im, &path, nil, &op)
				}
			}
			landingSprites[style][g.ID] = im
		}
	}
	return landingSprites[style][name]
}

func drawLanding(dst *ebiten.Image, name string, x, y, w, h float64, style int) {
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(w/120, h/64)
	op.GeoM.Translate(x, y)
	dst.DrawImage(landingSprite(name, style), &op)
}
