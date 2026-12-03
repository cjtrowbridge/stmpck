package view

import (
	_ "embed"
	"encoding/xml"
	"fmt"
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

func Hearts(dst *ebiten.Image, right, top float32, health int, ink color.Color) {
	var paint vector.DrawPathOptions
	paint.AntiAlias = true
	paint.ColorScale.ScaleWithColor(ink)
	for i := 0; i < 3; i++ {
		var path vector.Path
		left := right - 20 - float32(2-i)*24
		for j, p := range outline {
			if j == 0 {
				path.MoveTo(left+p[0], top+p[1])
			} else {
				path.LineTo(left+p[0], top+p[1])
			}
		}
		path.Close()
		if i < health {
			vector.FillPath(dst, &path, nil, &paint)
		} else {
			vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 1.6}, &paint)
		}
	}
}
