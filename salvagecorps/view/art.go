// Package view draws the polygon subset used by the bundled SVG atlas.
package view

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
	"strings"
)

//go:embed yard.svg
var source []byte

type layer struct {
	path vector.Path
	ink  color.RGBA
}

// Ship inspection sheets enlarge hull symbols beyond yard sprite size.
func atlasScale(id string) int {
	switch id {
	case "shuttle", "stealth", "donor", "survey", "hauler", "towship", "corvette", "battleship":
		return 4
	}
	return 1
}

var art = func() map[string][]layer {
	var doc struct {
		Groups []struct {
			ID    string `xml:"id,attr"`
			Polys []struct {
				Fill   string `xml:"fill,attr"`
				Points string `xml:"points,attr"`
			} `xml:"polygon"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(source, &doc); err != nil {
		panic(err)
	}
	all := map[string][]layer{}
	for _, g := range doc.Groups {
		for _, poly := range g.Polys {
			var l layer
			l.ink.A = 255
			if _, err := fmt.Sscanf(poly.Fill, "#%02x%02x%02x", &l.ink.R, &l.ink.G, &l.ink.B); err != nil {
				panic(err)
			}
			for i, p := range strings.Fields(poly.Points) {
				var x, y float32
				if _, err := fmt.Sscanf(p, "%f,%f", &x, &y); err != nil {
					panic(err)
				}
				x *= float32(atlasScale(g.ID))
				y *= float32(atlasScale(g.ID))
				if i == 0 {
					l.path.MoveTo(x, y)
				} else {
					l.path.LineTo(x, y)
				}
			}
			l.path.Close()
			all[g.ID] = append(all[g.ID], l)
		}
	}
	return all
}()
var cache [3]map[string]*ebiten.Image

func Draw(dst *ebiten.Image, id string, x, y, w, h float64, style int) {
	DrawTurn(dst, id, x, y, w, h, style, 0)
}
func DrawTurn(dst *ebiten.Image, id string, x, y, w, h float64, style, turn int) {
	orientation := 0
	switch id {
	case "ladder-east", "roof-ladder-east":
		orientation = 1
	case "ladder-south", "roof-ladder-south":
		orientation = 2
	case "ladder-west", "roof-ladder-west":
		orientation = 3
	}
	if orientation != 0 {
		turn += orientation
		id = id[:strings.LastIndexByte(id, '-')]
	}

	if turn%2 != 0 {
		x += (w - h) / 2
		y += (h - w) / 2
		w, h = h, w
	}
	draw(dst, id, x, y, w, h, style, float64(turn)*math.Pi/2, color.White)
}

var coats = [8]color.RGBA{{212, 156, 105, 255}, {189, 184, 170, 255}, {238, 198, 130, 255}, {153, 183, 100, 255}, {122, 214, 221, 255}, {206, 145, 239, 255}, {241, 136, 179, 255}, {155, 164, 245, 255}}

func DrawDog(dst *ebiten.Image, pose string, facing, coat int, x, y, size float64, style int) {
	var tint color.Color = color.White
	if style != 0 {
		tint = coats[coat]
	}
	draw(dst, "hound-"+pose, x, y, size, size, style, float64(facing)*math.Pi/4, tint)
}
func draw(dst *ebiten.Image, id string, x, y, w, h float64, style int, angle float64, tint color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	if cache[style] == nil {
		cache[style] = map[string]*ebiten.Image{}
	}
	im := cache[style][id]
	if im == nil {
		side := 64 * atlasScale(id)
		im = ebiten.NewImage(side, side)
		for _, l := range art[id] {
			var op vector.DrawPathOptions
			op.AntiAlias = true
			c := l.ink
			if style == 0 {
				c = color.RGBA{208, 221, 215, 255}
				if id == "smear" {
					c = color.RGBA{65, 70, 69, 255}
				}
				if id == "floor" || id == "chartback" {
					c = color.RGBA{23, 31, 30, 255}
				}
			} else if style == 2 {
				c.R = uint8(min(255, int(c.R)*6/5))
				c.B = uint8(min(255, int(c.B)*5/4))
			}
			op.ColorScale.ScaleWithColor(c)
			if style == 0 && id != "floor" && id != "bar" && id != "chartback" && id != "smear" {
				vector.StrokePath(im, &l.path, &vector.StrokeOptions{Width: 1.8 * float32(atlasScale(id))}, &op)
			} else {
				vector.FillPath(im, &l.path, nil, &op)
			}
		}
		cache[style][id] = im
	}
	var op ebiten.DrawImageOptions
	side := float64(im.Bounds().Dx())
	op.GeoM.Scale(w/side, h/side)
	op.GeoM.Translate(-w/2, -h/2)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(x+w/2, y+h/2)
	op.ColorScale.ScaleWithColor(tint)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(im, &op)
}
