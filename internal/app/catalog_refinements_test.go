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

func TestQueuedMergeAndUndoAcrossPresentations(t *testing.T) {
	for _, theme := range []int{0, 1, 2} {
		for _, symbols := range []bool{false, true} {
			g := idleGame(t, play.MergeID)
			g.Theme = theme
			g.symbols = symbols
			start := play.NewMerge(6, 31)
			start.Cells = [36]int{0, 2, 2, 0, 8}
			g.games.Merge = start
			expected := start
			expected.Move(0)
			first := expected.MergePosition
			expected.Move(2)
			g.direction(0)
			g.direction(2)
			for range 25 {
				g.updatePlay(false, false, false, false, false)
			}
			if g.games.Merge.MergePosition != expected.MergePosition || len(g.mergeQueue) != 0 {
				t.Fatal("queued move changed result", theme, symbols)
			}
			g.gameAction(2)
			if g.games.Merge.MergePosition != first {
				t.Fatal("undo changed score, spawn RNG or board")
			}
		}
	}
}
