package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"math"
	"strings"
)

func (g *Game) toggleBloomPicker() {
	if g.setup || g.restartConfirm {
		return
	}
	if g.bloomPicker {
		g.bloomPicker = false
		return
	}
	g.pauseGame()
	g.bloomPlacing = false
	g.bloomPicker = true
}
func (g *Game) moveBloomChoice(d int) {
	columns := g.bloomColumns()
	x, y := g.bloomChoice%columns, g.bloomChoice/columns
	x += [4]int{-1, 0, 1, 0}[d]
	y += [4]int{0, -1, 0, 1}[d]
	last := len(play.BloomPatterns) - 1
	g.bloomChoice = min(last, max(0, min(last/columns, y))*columns+max(0, min(columns-1, x)))
}
func (g *Game) confirmBloomPattern() {
	if g.bloomPicker {
		g.bloomPicker = false
		g.bloomPlacing = true
		g.cursor = play.BloomN/2*play.BloomN + play.BloomN/2
		return
	}
	if g.bloomPlacing {
		g.games.Bloom.Stamp(g.bloomChoice, g.cursor)
		g.bloomPlacing = false
		g.saveGames()
	}
}
func (g *Game) bloomPatternAction(slot int) {
	switch slot {
	case 0:
		g.confirmBloomPattern()
	case 1:
		g.bloomPicker = false
		g.bloomPlacing = false
	}
}
func (g *Game) bloomButtonRect() (x, y, w, h float64) {
	bx, by, bw, bh := g.gameRect()
	w = 112
	h = 40
	x = bx + (bw-w)/2
	y = by + bh + 42
	if g.catalogRail() {
		cx, cy := g.gameDetailPoint()
		x = cx - w/2
		y = cy + 23
	}
	return
}
func (g *Game) bloomPickerRect() (x, y, w, h float64) {
	w = math.Min(440, float64(g.width)-24)
	if g.bloomColumns() == 4 {
		w = math.Min(680, float64(g.width)-24)
	}
	h = math.Min(420, float64(g.height-menu.Header-86))
	h = math.Max(120, h)
	x = (float64(g.width) - w) / 2
	y = menu.Header + 8
	return
}
func (g *Game) bloomColumns() int {
	if g.width >= 600 && g.width > g.height {
		return 4
	}
	if g.width >= 400 || g.width > g.height {
		return 3
	}
	return 2
}
func (g *Game) bloomChoiceRect(i int) (x, y, w, h float64) {
	bx, by, bw, bh := g.bloomPickerRect()
	columns := g.bloomColumns()
	rows := (len(play.BloomPatterns) + columns - 1) / columns
	w = (bw-8)/float64(columns) - 8
	h = (bh-8)/float64(rows) - 8
	x = bx + 8 + float64(i%columns)*(w+8)
	y = by + 8 + float64(i/columns)*(h+8)
	return
}
func (g *Game) bloomPickerTap(x, y float64) {
	if y >= float64(g.height-62) {
		g.gameAction(int(x * 4 / float64(g.width)))
		return
	}
	for i := range play.BloomPatterns {
		rx, ry, rw, rh := g.bloomChoiceRect(i)
		if x >= rx && x < rx+rw && y >= ry && y < ry+rh {
			g.bloomChoice = i
			g.confirmBloomPattern()
			return
		}
	}
}
func (g *Game) drawBloomButton(dst *ebiten.Image, p palette) {
	if g.bloomPicker {
		return
	}
	x, y, w, h := g.bloomButtonRect()
	rect(dst, x, y, w, h, p.panel)
	centered(dst, "Patterns", x+w/2, y+h/2, p.ink)
}
func (g *Game) drawBloomPlacement(dst *ebiten.Image, p palette) {
	if !g.bloomPlacing {
		return
	}
	x, y, w, _ := g.gameRect()
	cell := w / play.BloomN
	for _, i := range play.BloomPatternCells(g.bloomChoice, g.cursor) {
		cx, cy := x+float64(i%play.BloomN)*cell, y+float64(i/play.BloomN)*cell
		vector.StrokeRect(dst, float32(cx+1), float32(cy+1), float32(cell-2), float32(cell-2), 1.5, p.b, true)
		dot(dst, cx+cell/2, cy+cell/2, math.Max(1, cell*.12), p.ink)
	}
}
func (g *Game) drawBloomPicker(dst *ebiten.Image, p palette) {
	x, y, w, h := g.bloomPickerRect()
	rect(dst, x-4, y-4, w+8, h+8, p.background)
	rect(dst, x, y, w, h, p.edge)
	for i, pattern := range play.BloomPatterns {
		cx, cy, cw, ch := g.bloomChoiceRect(i)
		rect(dst, cx, cy, cw, ch, p.panel)
		if i == g.bloomChoice {
			vector.StrokeRect(dst, float32(cx), float32(cy), float32(cw), float32(ch), 2, p.a, true)
		}
		labelHeight := 24.0
		first, last := "", pattern.Name
		if len(pattern.Name)*7+4 > int(cw) && strings.Contains(pattern.Name, " ") {
			first, last, _ = strings.Cut(pattern.Name, " ")
			labelHeight += 14
		}
		cols, rows := len(pattern.Rows[0]), len(pattern.Rows)
		cell := math.Min(10, math.Min((cw-20)/float64(cols), math.Max(1, ch-labelHeight-4)/float64(rows)))
		left := cx + (cw-float64(cols)*cell)/2
		top := cy + (ch-labelHeight-float64(rows)*cell)/2
		for row, line := range pattern.Rows {
			for col, v := range line {
				if v == 'O' {
					g.gameBox(dst, left+float64(col)*cell, top+float64(row)*cell, math.Max(1, cell-1), math.Max(1, cell-1), p.a)
				}
			}
		}
		if first != "" {
			centered(dst, first, cx+cw/2, cy+ch-27, p.ink)
		}
		centered(dst, last, cx+cw/2, cy+ch-13, p.ink)
	}
}
