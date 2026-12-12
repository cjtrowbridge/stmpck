package view

import (
	"image"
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
		drawPerimeter(dst, c, x, y, cell, left, first, cols, rows, style, animate, panel, edge)
	}
	l, t := max(0, left), max(0, first)
	right, bottom := min(c.Cols(), left+cols), min(c.Rows(), first+rows)
	if right > l && bottom > t {
		DrawWindow(dst, c, x+float64(l-left)*cell, y+float64(t-first)*cell, float64(right-l)*cell, l, t, right-l, bottom-t, style, cursor, animate, panel, edge, warning, ink)
	}
}

// In outward tile coordinates each headland starts at a narrow offshore
// point, widens into a curved shoulder, then joins the wooded mainland.
func headland(row float64, east bool) (inner, outer float64) {
	tip, offset := -3.0, 0.0
	if east {
		tip, offset = -1.5, 1.2
	}
	d := row - tip
	if d <= 0 {
		return 0, 0
	}
	bend := 2.8 + offset + .55*math.Sin(d*1.2+offset)
	inner = math.Max(0, bend-.83*d)
	outer = bend + .9*d + .32*d*d
	if row >= 4 {
		inner = 0
	}
	return
}
func drawPerimeter(dst *ebiten.Image, c *robinson.Camp, x, y, cell float64, left, first, cols, rows, style int, animate bool, panel, edge color.RGBA) {
	forest, sea, glint := rgb(0x355940), rgb(0x266d80), rgb(0x327989)
	if style == 0 {
		forest, sea, glint = panel, panel, edge
	}
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(cell*float64(cols)), float32(cell*float64(rows)), sea, false)
	// Continue the surf around the inner face of each point. These two
	// narrow strips lie inside the inlet, behind the headland silhouettes.
	start, stop := max(0, first), min(robinson.BeachRows, first+rows)
	if start < stop {
		for _, bank := range []int{-3, robinson.BeachWidth} {
			l, r := max(left, bank), min(left+cols, bank+3)
			if l >= r {
				continue
			}
			sx, sy := x+float64(l-left)*cell, y+float64(start-first)*cell
			strip := dst.SubImage(image.Rect(int(math.Floor(sx)), int(math.Floor(sy)), int(math.Ceil(sx+float64(r-l)*cell)), int(math.Ceil(sy+float64(stop-start)*cell)))).(*ebiten.Image)
			beachGround(strip, c, sx, sy, cell, l, start, r-l, stop-start, style, animate, panel, edge)
		}
	}
	south := y + float64(robinson.BeachRows-first)*cell
	if first+rows > robinson.BeachRows {
		vector.DrawFilledRect(dst, float32(x), float32(south), float32(cell*float64(cols)), float32(cell*float64(first+rows-robinson.BeachRows)), forest, false)
	}
	for _, side := range []int{0, robinson.BeachWidth} {
		east := side != 0
		if (!east && left >= 0) || (east && left+cols <= side) {
			continue
		}
		dir := -1.
		if east {
			dir = 1
		}
		im := landingSprite("shore-escarpment", style)
		for r := max(first, -3); r < min(first+rows, robinson.BeachRows); r++ {
			var verts [4]ebiten.Vertex
			var land vector.Path
			for j := 0; j < 2; j++ {
				row := float64(r + j)
				lo, hi := headland(row, east)
				if hi == 0 {
					// Join the two banks at the actual offshore point.
					lo = 2.8
					if east {
						lo = 4.5
					}
					hi = lo
				}
				hi = min(hi, float64(cols+robinson.BeachWidth+4)+math.Abs(float64(left)))
				lip := min(hi, lo+1.55+.33*math.Sin(row*.8+float64(side)))
				wx := func(u float64) float32 { return float32(x + (float64(side-left)+dir*u)*cell) }
				py := float32(y + (row-float64(first))*cell)
				if j == 0 {
					land.MoveTo(wx(hi), py)
					land.LineTo(wx(lo), py)
				} else {
					land.LineTo(wx(lo), py)
					land.LineTo(wx(hi), py)
				}
				for i, u := range [2]float64{lip, lo} {
					verts[j*2+i] = ebiten.Vertex{DstX: wx(u), DstY: py, SrcX: float32(i * im.Bounds().Dx()), SrcY: float32(j * im.Bounds().Dy()), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1}
				}
			}
			land.Close()
			var op vector.DrawPathOptions
			basalt := rgb(0x393b45)
			if style == 0 {
				basalt = panel
			}
			op.ColorScale.ScaleWithColor(basalt)
			vector.FillPath(dst, &land, nil, &op)
			dst.DrawTriangles(verts[:], []uint16{0, 1, 2, 1, 3, 2}, im, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		}
	}
	for row := first - 1; row <= first+rows; row++ {
		for col := left - 1; col <= left+cols; col++ {
			v := edgeNoise(col, row)
			sx, sy := x+float64(col-left)*cell, y+float64(row-first)*cell
			east := col >= robinson.BeachWidth
			out := -float64(col) - .5
			if east {
				out = float64(col-robinson.BeachWidth) + .5
			}
			lo, hi := headland(float64(row)+.5, east)
			if row < robinson.BeachRows && (out < lo+1.4 || out > hi-.55) {
				if row < 2 && v%9 == 0 {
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
			art := "shore-canopy"
			if row < robinson.BeachRows {
				art = "lava-block"
			}
			Entity(dst, art, sx, sy, width, height, style)
		}
	}
}
func edgeNoise(col, row int) uint32 {
	v := uint32(col)*0x9e3779b1 ^ uint32(row)*0x85ebca77
	v ^= v >> 16
	v *= 0x7feb352d
	return v ^ (v >> 15)
}
