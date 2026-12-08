package app

import (
	"fmt"
	"image"
	"math"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/lofiradio"
	"github.com/hajimehoshi/ebiten/v2"
)

type radioUI struct {
	bar      radioToolbar
	station  lofiradio.Radio
	roomOnly bool
	volume   float64
}

func (g *Game) radioControl(slot int, room bool) {
	r := &g.radio
	switch slot {
	case 0:
		r.station.On = !r.station.On
		if r.station.On {
			r.roomOnly = room
			if r.volume == 0 {
				r.volume = .5
			}
		}
	case 1:
		r.station.Skip()
	case 2:
		r.volume = float64((int(math.Floor(r.volume*4+1e-9))%4)+1) / 4
	}
}

func (g *Game) radioLabel(i int) string {
	switch i {
	case 0:
		if g.radio.station.On {
			return "Pause"
		}
		return "Play"
	case 1:
		return "Skip"
	default:
		return fmt.Sprintf("Vol %d%%", int(math.Round(g.radio.volume*100)))
	}
}

func (g *Game) updateRadio(suspended bool) error {
	r := &g.radio
	if g.radioToolbarVisible() {
		r.station.Cue()
	}
	audible := !suspended && !g.away.Load()
	if r.roomOnly {
		audible = audible && g.games.Cottage.Radio && (g.cottageInside() || g.cottagePlaying() && g.games.Cottage.Scene == cottage.Wardrobe)
	}
	_, err := r.station.Update(audible, r.volume*.5)
	return err
}

func (g *Game) radioSettingsButton(i int) image.Rectangle {
	left := min(104, g.width/4)
	width := (g.width - left - 8) / 3
	return image.Rect(left+i*width+1, 48, left+(i+1)*width-1, 86)
}
func (g *Game) drawRadioSettings(dst *ebiten.Image, p palette) {
	label(dst, "Lofi radio", 8, 71, p.ink)
	for i := 0; i < 3; i++ {
		b := g.radioSettingsButton(i)
		rect(dst, float64(b.Min.X), float64(b.Min.Y), float64(b.Dx()), float64(b.Dy()), p.panel)
		centered(dst, g.radioLabel(i), float64(b.Min.X+b.Max.X)/2, 67, p.ink)
	}
}

func (g *Game) openAlbum() {
	g.updateMu.Lock()
	open := g.albumOpener
	g.updateMu.Unlock()
	if open != nil {
		open(lofiradio.AlbumURL)
	}
}
func (g *Game) SetAlbumOpener(open func(string)) {
	g.updateMu.Lock()
	defer g.updateMu.Unlock()
	g.albumOpener = open
}
