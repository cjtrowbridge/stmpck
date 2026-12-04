package app

import (
	"ebe-boilerplate/internal/play"
	sc "ebe-boilerplate/salvagecorps"
	"testing"
)

func TestDesktopDeckCameraAndControls(t *testing.T) {
	g := idleGame(t, play.SalvageID)
	yard := &g.games.Salvage
	yard.Enter(sc.Site{Slot: sc.Shuttle})
	g.Layout(3840, 2160)
	x, y, w, h := g.salvageRect()
	camera, scale := g.salvageCamera(yard, w, h, true)
	if h/float64(g.height) < .85 || !g.wideSalvage {
		t.Fatal("desktop viewport too short")
	}
	b := yard.DeckBounds()
	if float64(b.Dx())*scale > w || float64(b.Dy())*scale > h {
		t.Fatal("shuttle cropped")
	}
	yard.Cabin = sc.Point{X: -3, Y: -2}
	next, _ := g.salvageCamera(yard, w, h, true)
	if next != camera {
		t.Fatal("camera moved on a fully framed deck")
	}
	g.salvageTap(x+w/2+(-4-camera.X)*scale, y+h/2+(-2-camera.Y)*scale)
	if !g.salvageUI.open || g.salvageUI.target.Kind != "Autodoc" {
		t.Fatal("off-center picking missed the autodoc")
	}
	g.salvageUI.open = false
	tap := func(i int) { b := g.salvageFooterButton(i); g.playTap(float64(b.Min.X+4), float64(b.Min.Y+4)) }
	tap(0)
	if !g.paused {
		t.Fatal("pause")
	}
	tap(1)
	if !g.restartConfirm {
		t.Fatal("new yard confirmation")
	}
	tap(1)
	tap(0)
	if g.paused || g.restartConfirm {
		t.Fatal("resume")
	}
	g.Layout(480, 800)
	pos, _ := g.salvageCamera(yard, 472, 580, true)
	if g.wideSalvage || pos != yard.Cabin {
		t.Fatal("phone camera")
	}
}
