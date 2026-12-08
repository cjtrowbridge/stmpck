// Package view draws the shore board for both live play and bundled preview capture.
package view

import (
	"ebe-boilerplate/robinson"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image"
	"image/color"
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
	DrawRows(dst, c, x, y, w, 0, c.Rows(), style, cursor, panel, edge, warning, ink)
}
func DrawRows(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, first, rows, style, cursor int, panel, edge, warning, ink color.RGBA) {
	atlas := shoreStyle(style)
	cell := w / robinson.Width
	cells := c.Rows() * robinson.Width
	for i := first * robinson.Width; i < (first+rows)*robinson.Width; i++ {
		cx, cy := x+float64(i%robinson.Width)*cell, y+float64(i/robinson.Width-first)*cell
		bg := rgb(0xd5bd89)
		if (i/robinson.Width+i%robinson.Width)%2 == 1 {
			bg = rgb(0xe2c996)
		}
		if i < robinson.Width {
			bg = rgb(0x396e86)
		} else if i >= cells-robinson.Width {
			bg = rgb(0xa2b77b)
		}
		if style == 0 {
			bg = panel
		}
		vector.DrawFilledRect(dst, float32(cx), float32(cy), float32(cell), float32(cell), bg, false)
		if style == 0 {
			vector.StrokeRect(dst, float32(cx), float32(cy), float32(cell), float32(cell), 0.7, edge, false)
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
		draw(terrain)
		if c.Box == i && c.Catch != 0 {
			if c.Catch == 1 {
				draw("crab")
			} else {
				draw("rat")
			}
		}
		if i == c.Player {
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
		if robinson.Near(i, c.Crab) {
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
