package view

import (
	"image/color"
	"math"

	"ebe-boilerplate/robinson"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The camera may look past any edge. Only the intersection with the playable
// grid goes to the board renderer; scenery never aliases a real tile.
func DrawViewport(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, left, first, cols, rows, style, cursor int, animate bool, panel, edge, warning, ink color.RGBA) {
	cell := w / float64(cols)
	if c.Beach() && (left < 0 || first < 0 || left+cols > c.Cols() || first+rows > c.Rows()) {
		drawPerimeter(dst, x, y, cell, left, first, cols, rows, style, panel, edge)
	}
	l, t := max(0, left), max(0, first)
	right, bottom := min(c.Cols(), left+cols), min(c.Rows(), first+rows)
	if right > l && bottom > t {
		DrawWindow(dst, c, x+float64(l-left)*cell, y+float64(t-first)*cell, float64(right-l)*cell, l, t, right-l, bottom-t, style, cursor, animate, panel, edge, warning, ink)
	}
}

// Outside the board a continuous canopy backs both scarps. Crowns overlap
// tile boundaries, with stable size and position as the camera moves.
func drawPerimeter(dst *ebiten.Image, x, y, cell float64, left, first, cols, rows, style int, panel, edge color.RGBA) {
	forest, sea, glint := rgb(0x355940), rgb(0x266d80), rgb(0x327989)
	if style == 0 {
		forest, sea, glint = panel, panel, edge
	}
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(cell*float64(cols)), float32(cell*float64(rows)), forest, false)
	oceanLeft := x + float64(max(left, 0)-left)*cell
	oceanCols := min(left+cols, robinson.BeachWidth) - max(left, 0)
	if first < 0 && oceanCols > 0 {
		vector.DrawFilledRect(dst, float32(oceanLeft), float32(y), float32(float64(oceanCols)*cell), float32(float64(-first)*cell), sea, false)
	}
	for row := first - 1; row <= first+rows; row++ {
		for col := left - 1; col <= left+cols; col++ {
			v := edgeNoise(col, row)
			sx, sy := x+float64(col-left)*cell, y+float64(row-first)*cell
			if col >= 0 && col < robinson.BeachWidth && row < robinson.BeachRows {
				if row < 0 && v%9 == 0 {
					vector.StrokeLine(dst, float32(sx+cell*.23), float32(sy+cell*.65), float32(sx+cell*.62), float32(sy+cell*.63), 1, glint, true)
				}
				continue
			}
			width := cell * (1.25 + float64(v&255)/255*.85)
			height := width * (.7 + float64(v>>8&255)/255*.35)
			sx += cell*(float64(v>>16&255)/255-.5)*.7 + (cell-width)*.5
			sy += cell*(float64(v>>24)/255-.5)*.7 + (cell-height)*.5
			if v&1 != 0 {
				sx += width
				width = -width
			}
			Entity(dst, "shore-canopy", sx, sy, width, height, style)
		}
	}
	for _, side := range []int{0, robinson.BeachWidth} {
		if side < left-3 || side > left+cols+3 {
			continue
		}
		direction := -1.
		if side != 0 {
			direction = 1
		}
		for row := first; row < min(first+rows, robinson.BeachRows); row++ {
			// Match the lip at both ends of each slice to its neighbor.
			lip := func(r int) float64 {
				return 1.5 + .45*math.Sin(float64(r)*.77+float64(side)) + .25*math.Sin(float64(r)*1.71)
			}
			foot := x + float64(side-left)*cell
			top := y + float64(row-first)*cell
			im := landingSprite("shore-escarpment", style)
			vertices := [4]ebiten.Vertex{}
			for j := range vertices {
				r := j / 2
				vx := foot
				if j%2 == 0 {
					vx += direction * lip(row+r) * cell
				}
				vertices[j] = ebiten.Vertex{DstX: float32(vx), DstY: float32(top + float64(r)*cell), SrcX: float32((j % 2) * im.Bounds().Dx()), SrcY: float32(r * im.Bounds().Dy()), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
			}
			dst.DrawTriangles(vertices[:], []uint16{0, 1, 2, 1, 3, 2}, im, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		}
	}
}
func edgeNoise(col, row int) uint32 {
	v := uint32(col)*0x9e3779b1 ^ uint32(row)*0x85ebca77
	v ^= v >> 16
	v *= 0x7feb352d
	return v ^ (v >> 15)
}
