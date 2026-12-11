package app

import (
	"image"
	"time"

	"ebe-boilerplate/robinson"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) shoreAutoPauseBox() image.Rectangle {
	bottom := g.height - 27
	if g.touch {
		bottom -= 72
	}
	return image.Rect(5, bottom-30, 113, bottom)
}
func (g *Game) drawShoreAutoPause(dst *ebiten.Image, p palette) {
	box := g.shoreAutoPauseBox()
	x, y := float64(box.Min.X), float64(box.Min.Y)
	rect(dst, x, y, float64(box.Dx()), 30, p.panel)
	rect(dst, x+6, y+7, 16, 16, p.ink)
	rect(dst, x+8, y+9, 12, 12, p.panel)
	if !g.games.Robinson.ContinueUnfocused {
		vector.StrokeLine(dst, float32(x+9), float32(y+15), float32(x+13), float32(y+19), 2, p.a, true)
		vector.StrokeLine(dst, float32(x+13), float32(y+19), float32(x+20), float32(y+10), 2, p.a, true)
	}
	label(dst, "Auto-pause", box.Min.X+28, box.Min.Y+20, p.ink)
}
func (g *Game) toggleShoreAutoPause() {
	c := &g.games.Robinson
	c.ContinueUnfocused = !c.ContinueUnfocused
	g.shoreClock = shoreAwayClock{}
	g.shoreTool.tapped = time.Time{}
	g.saveGames()
}

// Some window systems stop delivering frames while hidden. Measure only the
// live session's unfocused intervals and repay missed frames in bounded batches.
type shoreAwayClock struct {
	last time.Time
	owed time.Duration
	away bool
}

func (g *Game) advanceAwayShore(now time.Time, away bool) {
	c := &g.games.Robinson
	clock := &g.shoreClock
	if !c.ContinueUnfocused || !c.Beach() {
		*clock = shoreAwayClock{}
		return
	}
	if g.paused || g.Settings || g.setup || g.restartConfirm || g.shoreBag.open != robinson.NoContainer || g.shoreTool.build || g.shoreMenu {
		clock.last = time.Time{}
		clock.away = false
		return
	}
	if !clock.last.IsZero() && (away || clock.away) {
		clock.owed += now.Sub(clock.last)
	}
	clock.last, clock.away = now, away
	const frame = time.Second / 60
	n := min(300, int(clock.owed/frame))
	clock.owed -= time.Duration(n) * frame
	changed := false
	for range n {
		if c.Tick() {
			changed = true
		}
	}
	if changed {
		g.persistTick(true)
	}
}
