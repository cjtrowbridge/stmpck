// Package view draws the shore board for both live play and bundled preview capture.
package view

import (
	"ebe-boilerplate/robinson"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
	"math"
)

func rgb(v uint32) color.RGBA { return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }
func Draw(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, style, cursor int, panel, edge, warning, ink color.RGBA) {
	DrawWindow(dst, c, x, y, w, 0, 0, c.Cols(), c.Rows(), style, cursor, false, panel, edge, warning, ink)
}
func DrawWindow(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, left, first, cols, rows, style, cursor int, animate bool, panel, edge, warning, ink color.RGBA) {
	cell := w / float64(cols)
	cells := c.Rows() * c.Cols()
	if c.Beach() {
		dst = dst.SubImage(image.Rect(int(x), int(y), int(math.Ceil(x+w)), int(math.Ceil(y+float64(rows)*cell)))).(*ebiten.Image)
		beachGround(dst, c, x, y, cell, left, first, cols, rows, style, animate, panel, edge)
		beachStream(dst, c, x, y, cell, left, first, cols, rows, style, animate, panel, edge)
		driftwood(dst, c, x, y, cell, left, first, cols, rows, style, animate)
	}
	for row := first; row < first+rows; row++ {
		for col := left; col < left+cols; col++ {
			i := row*c.Cols() + col
			cx, cy := x+float64(col-left)*cell, y+float64(row-first)*cell
			if !c.Beach() {
				bg := rgb(0xd5bd89)
				if (row+col)%2 == 1 {
					bg = rgb(0xe2c996)
				}
				if row == 0 {
					bg = rgb(0x396e86)
				} else if i >= cells-c.Cols() {
					bg = rgb(0xa2b77b)
				}
				if style == 0 {
					bg = panel
				}
				vector.DrawFilledRect(dst, float32(cx), float32(cy), float32(cell), float32(cell), bg, false)
				if style == 0 {
					vector.StrokeRect(dst, float32(cx), float32(cy), float32(cell), float32(cell), .7, edge, false)
				}
			}
			draw := func(name string) {
				if name != "" {
					Entity(dst, name, cx, cy, cell, cell, style)
				}
			}
			terrain := c.Terrain(i)
			if c.Beach() && terrain == "" && (i*31+i/7)%9 == 0 {
				grain := rgb(0xc9aa7c)
				if style == 0 {
					grain = edge
				}
				vector.StrokeLine(dst, float32(cx+cell*.22), float32(cy+cell*.71), float32(cx+cell*.36), float32(cy+cell*.68), 1, grain, true)
			}
			if !c.Beach() || terrain != "wreck" && terrain != "surf" {
				if terrain == "compost-working" || terrain == "compost-ready" {
					draw("pile")
					draw(terrain)
					mark := "compost-steam"
					if terrain == "compost-ready" {
						mark = "compost-check"
					}
					offset := 0.
					if animate {
						phase := float64(c.Frame+60*(c.Turn%2)) / 120
						offset = cell * .055 * math.Sin(2*math.Pi*phase)
					}
					Entity(dst, mark, cx, cy-offset, cell, cell, style)
				} else if terrain == "boulder" {
					// Keep the collision tile legible while varying silhouette, size and footing.
					v := uint32(i)*2654435761 ^ c.Wrack.Seed
					v ^= v >> 16
					name := [...]string{"boulder", "boulder-low", "boulder-split"}[v%3]
					w := cell * (.83 + .17*float64(v>>8&15)/15)
					h := cell * (.78 + .22*float64(v>>12&15)/15)
					Entity(dst, name, cx+(cell-w)*float64(v>>16&15)/15, cy+(cell-h)*.72, w, h, style)
				} else {
					draw(terrain)
				}
			}
			if c.TrapCatch(i) != 0 {
				if c.TrapCatch(i) == 1 {
					if !c.Beach() || float64(i/c.Cols())+.5 > c.Waterline(float64(i%c.Cols())+.5, animate) {
						crab(dst, robinson.ActorPose{}, cx+cell/2, cy+cell/2, cell, style, false)
					}
				} else if c.TrapCatch(i) == 2 {
					draw("rat")
				}
			}
			if i == c.Player && !c.Beach() {
				castaway(dst, c.CastawayPose, cx+cell/2, cy+cell/2, cell, style, false)
			}
			if i == c.Rat && !c.Beach() {
				draw("rat")
			}
			if i == c.Crab && !c.Beach() {
				crab(dst, c.CrabPose, cx+cell/2, cy+cell/2, cell, style, false)
			}
			if (i == c.Player || i == c.Crab || i == c.Rat) && (terrain == "fruit" || terrain == "crop" || c.TrapCatch(i) != 0) {
				size := float32(cell * .31)
				vector.DrawFilledRect(dst, float32(cx+1), float32(cy+1), size, size, panel, false)
				Entity(dst, terrain, cx+1, cy+1, float64(size), float64(size), style)
			}
			if c.Near(i, c.Crab) {
				vector.StrokeLine(dst, float32(cx+2), float32(cy+cell-4), float32(cx+cell*.24), float32(cy+cell-4), 2, warning, true)
			}
			if c.RatBite == i+1 {
				for _, off := range [...]float64{.68, .82} {
					vector.StrokeLine(dst, float32(cx+cell*off), float32(cy+cell*.84), float32(cx+cell*(off+.06)), float32(cy+cell*.71), 1.5, warning, false)
				}
			}
			if cursor == i {
				vector.StrokeRect(dst, float32(cx+2), float32(cy+2), float32(cell-4), float32(cell-4), 2, ink, false)
			}
		}
	}
	if c.Beach() {

		if c.Wrack.BrokeAt == 0 {
			drawLanding(dst, "wreck", x+float64(robinson.BeachWidth/2-1-left)*cell, y+(2.05-float64(first))*cell, 3*cell, 1.94*cell, style)
		}
		drawWave(dst, c, x, y, cell, left, first, cols, rows, style, animate)
		for tile := range c.Graves {
			col, row := tile%c.Cols()-left, tile/c.Cols()-first
			if col >= 0 && col < cols && row >= 0 && row < rows {
				Entity(dst, "skull", x+(float64(col)+.1)*cell, y+(float64(row)+.1)*cell, .8*cell, .8*cell, style)
			}
		}
		if c.Rat >= 0 {
			wx, wy := c.RatPosition()
			Entity(dst, "rat", x+(wx-float64(left)-.5)*cell, y+(wy-float64(first)-.5)*cell, cell, cell, style)
		}
		if c.Hearts > 0 {
			wx, wy := c.Position()
			castaway(dst, c.CastawayPose, x+(wx-float64(left))*cell, y+(wy-float64(first))*cell, cell, style, animate)
		}
		if c.Crab >= 0 {
			wx, wy := c.CrabPosition()
			if wy > c.Waterline(wx, animate) {
				crab(dst, c.CrabPose, x+(wx-float64(left))*cell, y+(wy-float64(first))*cell, cell, style, animate)
			}
		}
	}
}

// Paint the tide line continuously across tile boundaries using fixed world coordinates.
func beachGround(dst *ebiten.Image, c *robinson.Camp, x, y, cell float64, left, first, cols, rows, style int, animate bool, panel, edge color.RGBA) {
	sand := rgb(0xecd09a)
	if style == 0 {
		sand = panel
	}
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(cell*float64(cols)), float32(cell*float64(rows)), sand, false)
	bands := [...]struct {
		depth float64
		ink   color.RGBA
	}{
		{0, rgb(0xd7bc8b)}, {3.93, rgb(0xcbb589)}, {3.72, rgb(0xc4bf98)}, {3.47, rgb(0xf0e2c2)}, {3.41, rgb(0x75b7b2)}, {3.17, rgb(0x529e9f)}, {2.83, rgb(0x39898f)}, {2.27, rgb(0x2b7988)}, {1.64, rgb(0x266d80)},
	}
	if first >= 7 {
		return
	}

	// Half-tile samples describe every band. Reuse them across the nine fills.
	var high, water [2*robinson.BeachWidth + 1]float64
	for k := 0; k <= 2*cols; k++ {
		col := float64(left) + float64(k)/2
		high[k] = robinson.HighWater(col)
		water[k] = c.Waterline(col, animate)
	}
	for index, b := range bands {
		if style == 0 && index != 0 && index != 3 && index != 6 {
			continue
		}
		var path vector.Path
		if style != 0 {
			path.MoveTo(float32(x), float32(y))
			path.LineTo(float32(x+float64(cols)*cell), float32(y))
		}
		for k := cols * 2; k >= 0; k-- {
			shore := high[k] + .15
			if index > 0 {
				shore = water[k] + (b.depth - 3.47)
			}
			px, py := float32(x+float64(k)*cell/2), float32(y+(shore-float64(first))*cell)
			if style == 0 && k == cols*2 {
				path.MoveTo(px, py)
			} else {
				path.LineTo(px, py)
			}
		}
		var op vector.DrawPathOptions
		op.AntiAlias = true
		if style == 0 {
			op.ColorScale.ScaleWithColor(edge)
			vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 1.25}, &op)
		} else {
			path.Close()
			op.ColorScale.ScaleWithColor(b.ink)
			vector.FillPath(dst, &path, nil, &op)
		}
	}
}

// A shallow ford is part of the ground. It follows the tide and leaves
// movement, collecting and saved structures on the same walkable tiles.
func beachStream(dst *ebiten.Image, c *robinson.Camp, x, y, cell float64, left, first, cols, rows, style int, animate bool, panel, edge color.RGBA) {
	if left > 14 || left+cols < 7 {
		return
	}
	seed := c.IslandSeed()
	mouth := c.Waterline(robinson.StreamX(seed, 2), animate)
	start := max(mouth-.31, float64(first)-1)
	end := min(float64(robinson.BeachRows), float64(first+rows+1))
	if start >= end {
		return
	}
	var path vector.Path
	point := func(row float64) (float32, float32) {
		return float32(x + (robinson.StreamX(seed, row)-float64(left))*cell), float32(y + (row-float64(first))*cell)
	}
	path.MoveTo(point(start))
	for r := start + .25; r < end; r += .25 {
		path.LineTo(point(r))
	}
	path.LineTo(point(end))
	bands := []struct {
		width float64
		ink   color.RGBA
	}{{1.35, rgb(0xc9aa79)}, {1.13, rgb(0xf3e1b6)}, {1.02, rgb(0x81c6b7)}, {.69, rgb(0x4fa5a5)}}
	if style == 0 {
		bands = bands[:2]
		bands[0].ink = edge
		bands[1].ink = panel
	}
	for _, b := range bands {
		var op vector.DrawPathOptions
		op.AntiAlias = true
		op.ColorScale.ScaleWithColor(b.ink)
		vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: float32(cell * b.width), LineJoin: vector.LineJoinRound}, &op)
	}
	if style == 0 {
		return
	}
	phase := 0.
	if animate {
		phase = float64(c.Turn%2*60+c.Frame) / 120
	}
	for n := 0; n < robinson.BeachRows; n++ {
		r := float64(n) + 1 - phase
		if r < start || r > end {
			continue
		}
		px, py := point(r)
		px += float32(cell * .19 * math.Sin(float64(n)*4))
		vector.StrokeLine(dst, px-float32(cell*.08), py, px+float32(cell*.08), py-1, 1, rgb(0xc5efe0), true)
	}
}
