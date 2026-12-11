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

var shoreSprites [3]map[string]*ebiten.Image

func shoreStyle(style int) map[string]*ebiten.Image {
	if shoreSprites[style] != nil {
		return shoreSprites[style]
	}
	colors := map[rune]color.RGBA{'w': rgb(0x855332), 'a': rgb(0x1b8eaa), 'b': rgb(0x35648c), 'i': rgb(0xf7e8c8), 'r': rgb(0xc74d39), 'g': rgb(0x397144)}
	if style == 2 {
		colors['g'] = rgb(0x32ab6c)
		colors['r'] = rgb(0xf84f68)
		colors['a'] = rgb(0x37cad9)
	}
	m := map[string]*ebiten.Image{}
	for name, rows := range robinson.Art {
		im := image.NewRGBA(image.Rect(0, 0, 8, 8))
		for y, row := range rows {
			for x, ch := range row {
				if ch == '.' {
					continue
				}
				ink := colors[ch]
				if style == 0 {
					ink = rgb(0xffffff)
				}
				im.SetRGBA(x, y, ink)
			}
		}
		m[name] = ebiten.NewImageFromImage(im)
	}
	shoreSprites[style] = m
	return m
}
func rgb(v uint32) color.RGBA { return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }
func Draw(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, style, cursor int, panel, edge, warning, ink color.RGBA) {
	DrawWindow(dst, c, x, y, w, 0, 0, c.Cols(), c.Rows(), style, cursor, panel, edge, warning, ink)
}
func DrawWindow(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, left, first, cols, rows, style, cursor int, panel, edge, warning, ink color.RGBA) {
	atlas := shoreStyle(style)
	cell := w / float64(cols)
	cells := c.Rows() * c.Cols()
	if c.Beach() {
		dst = dst.SubImage(image.Rect(int(x), int(y), int(math.Ceil(x+w)), int(math.Ceil(y+float64(rows)*cell)))).(*ebiten.Image)
		beachGround(dst, x, y, cell, left, first, cols, rows, style, panel, edge)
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
				if im := atlas[name]; im != nil {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Scale(cell/9, cell/9)
					op.GeoM.Translate(cx+cell/18, cy+cell/18)
					dst.DrawImage(im, op)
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
				draw(terrain)
			}
			if c.Box == i && c.Catch != 0 {
				if c.Catch == 1 {
					draw("crab")
				} else {
					draw("rat")
				}
			}
			if i == c.Player && !c.Beach() {
				draw("person")
			}
			if i == c.Rat {
				draw("rat")
			}
			if i == c.Crab {
				draw("crab")
			}
			if (i == c.Player || i == c.Crab || i == c.Rat) && (terrain == "fruit" || terrain == "crop" || i == c.Box && c.Catch != 0) {
				size := float32(cell * .31)
				vector.DrawFilledRect(dst, float32(cx+1), float32(cy+1), size, size, panel, false)
				if im := atlas[terrain]; im != nil {
					op := &ebiten.DrawImageOptions{}
					op.GeoM.Scale(float64(size)/8, float64(size)/8)
					op.GeoM.Translate(cx+1, cy+1)
					dst.DrawImage(im, op)
				}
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

		drawLanding(dst, "wreck", x+float64(robinson.BeachWidth/2-1-left)*cell, y+(2.05-float64(first))*cell, 3*cell, 1.94*cell, style)
		cx := x + float64(c.Player%c.Cols()-left)*cell
		cy := y + float64(c.Player/c.Cols()-first)*cell
		drawLanding(dst, "castaway", cx-cell*.52, cy-cell*.15, cell*2.3, cell*1.22, style)
	}
}

// Paint the tide line continuously across tile boundaries using fixed world coordinates.
func beachGround(dst *ebiten.Image, x, y, cell float64, left, first, cols, rows, style int, panel, edge color.RGBA) {
	sand := rgb(0xecd09a)
	if style == 0 {
		sand = panel
	}
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(cell*float64(cols)), float32(cell*float64(rows)), sand, false)
	bands := [...]struct {
		depth float64
		ink   color.RGBA
	}{
		{3.93, rgb(0xd9c199)}, {3.72, rgb(0xc4bf98)}, {3.47, rgb(0xf0e2c2)}, {3.41, rgb(0x75b7b2)}, {3.17, rgb(0x529e9f)}, {2.83, rgb(0x39898f)}, {2.27, rgb(0x2b7988)}, {1.64, rgb(0x266d80)},
	}
	if first >= 5 {
		return
	}
	for index, b := range bands {
		if style == 0 && index != 2 && index != 5 {
			continue
		}
		var path vector.Path
		if style != 0 {
			path.MoveTo(float32(x), float32(y))
			path.LineTo(float32(x+float64(cols)*cell), float32(y))
		}
		for k := cols * 2; k >= 0; k-- {
			col := float64(left) + float64(k)/2
			shore := b.depth + .23*math.Sin(col*.43) + .12*math.Sin(col*1.27+b.depth) + .045*math.Cos(col*3.1)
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
