package app

import (
	"math"
	"testing"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/play"
)

func TestCottageViewportAndPinch(t *testing.T) {
	for _, size := range [][2]int{{360, 800}, {1024, 600}, {2400, 500}} {
		g := Game{}
		g.Selected = play.CottageID
		g.games.Cottage.Scene = cottage.Home
		g.width, g.height = size[0], size[1]
		x, y, w, h := g.gameRect()
		if x != 0 || w != float64(g.width) || y+h != float64(g.height-98) {
			t.Fatal("unused play area", size)
		}
		s, cx, cy := g.cottageView.framing(w, h, cottage.Home)
		if cx-w/(2*s) < -144.0001 || cx+w/(2*s) > 288.0001 || cy-h/(2*s) < -128.0001 || cy+h/(2*s) > 256.0001 {
			t.Fatal("visible world ends inside viewport", size)
		}
		mx, my := x+w*.53, y+h*.52
		beforeX, beforeY := cx+(mx-x-w/2)/s, cy+(my-y-h/2)/s
		g.adjustCottage(mx, my, 8, -6, 1.5)
		z, cx, cy := g.cottageView.framing(w, h, cottage.Home)
		if math.Abs(beforeX-(cx+(mx+8-x-w/2)/z)) > .0001 || math.Abs(beforeY-(cy+(my-6-y-h/2)/z)) > .0001 {
			t.Fatal("pinch lost world point", size)
		}
	}
}

func TestDressingFocus(t *testing.T) {
	g := Game{}
	g.Selected = play.CottageID
	g.games.Cottage = cottage.New()
	g.direction(0)
	if g.cursor != 5 {
		t.Fatal("set out not reachable", g.cursor)
	}
	g.direction(1)
	if g.cursor != 2 {
		t.Fatal("up from set out should reach hair style", g.cursor)
	}
	g.direction(3)
	if g.cursor != 5 {
		t.Fatal("down should return to set out", g.cursor)
	}
}

func TestCottageRadioMixer(t *testing.T) {
	g := Game{radio: radioUI{volume: .5}}
	g.games.Cottage.Radio = true
	g.toggleSource(1)
	g.setSourceLevel(radioSource, .37)
	if !g.radio.station.On || !g.radio.roomOnly || g.radioLabel(2) != "Vol 37%" {
		t.Fatal("slider did not start local station at selected gain")
	}
	g.toggleSource(radioSource)
	if g.radio.station.On || !g.cottageMix.enabled[1] || g.radio.volume != .37 {
		t.Fatal("radio mute changed gain or fire")
	}
	g.toggleSource(radioSource)
	g.radioControl(2, true)
	if v, on := g.sourceLevel(radioSource); !on || v != .5 {
		t.Fatal(v, on)
	}
	g.setSourceLevel(radioSource, 0)
	if g.radio.station.On {
		t.Fatal("zero slider should silence radio")
	}
	g.toggleSource(radioSource)
	if g.radio.volume == 0 || !g.radio.station.On {
		t.Fatal("unmute after zero")
	}
}

func TestAmbienceGainRange(t *testing.T) {
	for _, v := range []float64{0, .1, .4, .5} {
		if ambienceGain(v) != .32*v {
			t.Fatal(v)
		}
	}
	if ambienceGain(1) != .64 || ambienceGain(.75) <= .32*.75 {
		t.Fatal("upper range")
	}
}
