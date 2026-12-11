package view

import (
	_ "embed"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed heart.svg
var heartSVG []byte

// The bundled SVG uses a single polygon in a 20-unit viewBox.
var outline = func() [][2]float32 {
	var art struct {
		Polygon struct {
			Points string `xml:"points,attr"`
		} `xml:"polygon"`
	}
	if err := xml.Unmarshal(heartSVG, &art); err != nil {
		panic(err)
	}
	var points [][2]float32
	for _, pair := range strings.Fields(art.Polygon.Points) {
		var p [2]float32
		if _, err := fmt.Sscanf(pair, "%f,%f", &p[0], &p[1]); err != nil {
			panic(err)
		}
		points = append(points, p)
	}
	return points
}()

func Hearts(dst *ebiten.Image, right, top float32, units, capacity int, lift float32, ink color.Color) {
	var paint vector.DrawPathOptions
	paint.AntiAlias = true
	paint.ColorScale.ScaleWithColor(ink)
	for i := 0; i < capacity; i++ {
		var path vector.Path
		left := right - 20 - float32(capacity-1-i)*24
		y := top
		if i%2 == 0 {
			y += lift
		} else {
			y -= lift
		}
		for j, p := range outline {
			if j == 0 {
				path.MoveTo(left+p[0], y+p[1])
			} else {
				path.LineTo(left+p[0], y+p[1])
			}
		}
		path.Close()
		if 2*i+2 <= units {
			vector.FillPath(dst, &path, nil, &paint)
		} else {
			if 2*i+1 == units {
				clipped := dst.SubImage(image.Rect(int(left), int(y)-1, int(left+10), int(y+21))).(*ebiten.Image)
				vector.FillPath(clipped, &path, nil, &paint)
			}
			vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 1.6}, &paint)
		}
	}
}
