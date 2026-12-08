package app

import (
	"ebe-boilerplate/internal/play"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"testing"
)

func TestEchoOnlyPaintedPadsAcceptInput(t *testing.T) {
	g := idleGame(t, play.EchoID)
	for _, size := range [][2]int{{390, 844}, {844, 390}} {
		g.Layout(size[0], size[1])
		x, y, w, _ := g.gameRect()
		before := g.saveSnapshot.Load()
		for _, pt := range [][2]float64{{.49, .2}, {.8, .5}, {.99, .99}, {.01, .2}} {
			g.playTap(x+w*pt[0], y+w*pt[1])
			if g.games.Echo.Phase != play.EchoInput || g.saveSnapshot.Load() != before {
				t.Fatal("gap consumed input or saved")
			}
		}
		for i := 0; i < 4; i++ {
			g.games.Echo.Phase = play.EchoInput
			g.games.Echo.Input = 0
			g.games.Echo.Sequence = []int{i}
			px, py, side := echoPadRect(x, y, w, i)
			g.playTap(px+side/2, py+side/2)
			if g.games.Echo.Phase != play.EchoSuccess {
				t.Fatal("missed pad", i)
			}
		}
		g.games.Echo.Phase = play.EchoInput
	}
}
func TestLandscapeKeypadTargetsAndBoard(t *testing.T) {
	g := idleGame(t, play.DeductionID)
	g.Layout(844, 390)
	x, _, w, h := g.gameRect()
	if w < 240 || h != w {
		t.Fatal("landscape board", w, h)
	}
	for i, clue := range g.games.Deduction.Clues {
		if clue == 0 {
			g.cursor = i
			break
		}
	}
	for i := 1; i <= 9; i++ {
		dx, dy, dw, dh := g.deductionDigitRect(i)
		if dx < x+w || dw < 40 || dh < 36 {
			t.Fatal("digit geometry", i, dx, dw, dh)
		}
		g.playTap(dx+dw/2, dy+dh/2)
		if g.games.Deduction.Cells[g.cursor] != i {
			t.Fatal("digit target", i)
		}
	}
}
func TestAccentedNameFace(t *testing.T) {
	name := "Renée"
	f := labelFace(name)
	if _, _, _, _, ok := f.Glyph(fixed.P(0, 0), 'é'); !ok {
		t.Fatal("missing accented glyph")
	}
	if labelWidth(name) != font.MeasureString(f, name).Ceil() {
		t.Fatal("measurement differs from drawing")
	}
}
