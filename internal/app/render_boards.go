package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Nine-pixel silhouettes stay legible on the twelve-pixel preview squares.
var chessIcons = [7][9]string{
	play.Pawn:   {"", "   ###", "  #####", "  #####", "   ###", "   ###", "  #####", " #######", ""},
	play.Knight: {"  #  #", "  #####", " ### ###", "########", "###  ###", "    ####", "   #####", "  ######", " ########"},
	play.Bishop: {"    #", "   ##", "  ### #", " ### ###", " #######", "  #####", "   ###", "  #####", "#########"},
	play.Rook:   {"## ### ##", "## ### ##", "#########", " #######", "  #####", "  #####", "  #####", " #######", "#########"},
	play.Queen:  {"    #", "#   #   #", "# # # # #", "#########", " #######", "  #####", "  #####", " #######", "#########"},
	play.King:   {"    #", "  #####", "    #", " ### ###", "#########", " #######", "  #####", " #######", "#########"},
}

func drawPiece(dst *ebiten.Image, v int8, checker bool, x, y, s float64, p palette) {
	fill, rim := p.ink, p.background
	if v < 0 {
		fill, rim = rim, p.ink
		v = -v
	} else if checker {
		fill = rgb(0xff7966)
		if p == palettes[0] {
			fill = p.ink
		}
	}
	if checker {
		dot(dst, x, y, s*.41, rim)
		dot(dst, x, y, s*.36, fill)
		vector.StrokeCircle(dst, float32(x), float32(y), float32(s*.268), float32(s*.04), rim, true)
		if v != play.King {
			return
		}
		v = play.Queen
		s *= .55
		fill = rim
	}
	u := s / 12
	for _, border := range []bool{true, false} {
		ink, pad := fill, 0.
		if border {
			if checker {
				continue
			}
			ink, pad = rim, u*.55
		}
		for row, line := range chessIcons[v] {
			for i := 0; i < len(line); {
				if line[i] != '#' {
					i++
					continue
				}
				start := i
				for i < len(line) && line[i] == '#' {
					i++
				}
				rect(dst, x+(float64(start)-4.5)*u-pad, y+(float64(row)-4.5)*u-pad, float64(i-start)*u+2*pad, u+2*pad, ink)
			}
		}
	}
}

func (g *Game) drawClassic(dst *ebiten.Image, b *play.BoardGame, x, y, w float64, p palette, active bool) {
	s := w / 8
	var targets [64]bool
	if b.Selected >= 0 {
		for _, m := range b.Moves() {
			if m.From == b.Selected {
				targets[m.To] = true
			}
		}
	}
	for i, v := range b.Cells {
		left, top := x+float64(i%8)*s, y+float64(i/8)*s
		cx, cy := left+s/2, top+s/2
		tile := p.muted
		if (i/8+i%8)%2 != 0 {
			tile = p.edge
		}
		if g.Theme == menu.Wireframe && tile == p.muted {
			tile = p.panel
		}
		if i == b.LastFrom || i == b.LastTo {
			tile = p.b
		}
		if i == b.Selected {
			tile = p.a
		}
		rect(dst, left, top, s, s, tile)
		if v != 0 {
			drawPiece(dst, v, b.Checkers, cx, cy, s, p)
		}
		if targets[i] {
			if v == 0 {
				dot(dst, cx, cy, s*.16, p.background)
				dot(dst, cx, cy, s*.115, p.a)
			} else {
				vector.StrokeCircle(dst, float32(cx), float32(cy), float32(s*.445), float32(s*.09), p.a, true)
			}
		}
		if active && !b.ComputerTurn() && i == g.cursor && b.Promote < 0 {
			vector.StrokeRect(dst, float32(left+1), float32(top+1), float32(s-2), float32(s-2), 2, p.ink, false)
		}
	}
	if b.Promote >= 0 {
		for i, name := range []string{"Queen", "Rook", "Bishop", "Knight"} {
			xx := x + float64(i)*2*s
			bg := p.panel
			if i == g.cursor%8/2 {
				bg = p.edge
			}
			rect(dst, xx, y+3*s, 2*s, 2*s, bg)
			drawPiece(dst, int8((play.Queen-i)*b.Turn), false, xx+s, y+3.75*s, s*1.35, p)
			if s >= 25 {
				centered(dst, name, xx+s, y+4.66*s, p.ink)
			}
		}
	}
}
