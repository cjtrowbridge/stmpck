package app

import (
	"fmt"
	"image"
	"time"

	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/lofiradio"
	"github.com/hajimehoshi/ebiten/v2"
)

type radioUI struct {
	station     lofiradio.Radio
	roomOnly    bool
	level       int
	creditUntil time.Time
}

func (g *Game) radioControl(slot int, room bool) {
	r := &g.radio
	switch slot {
	case 0:
		r.station.On = !r.station.On
		if r.station.On {
			r.roomOnly = room
		} else {
			r.creditUntil = time.Time{}
		}
	case 1:
		if r.station.On {
			r.station.Skip()
		}
	case 2:
		r.level = (r.level + 1) % 4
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
		return fmt.Sprintf("Vol %d%%", (g.radio.level+1)*25)
	}
}

func (g *Game) updateRadio(suspended bool) error {
	r := &g.radio
	audible := !suspended && !g.away.Load()
	if r.roomOnly {
		audible = audible && g.games.Cottage.Radio && (g.cottageInside() || g.cottagePlaying() && g.games.Cottage.Scene == cottage.Wardrobe)
	}
	started, err := r.station.Update(audible, float64(r.level+1)*.125)
	if started {
		r.creditUntil = time.Now().Add(5 * time.Second)
	}
	return err
}

func (g *Game) creditBounds() image.Rectangle {
	if g.radio.creditUntil.IsZero() || !time.Now().Before(g.radio.creditUntil) {
		return image.Rectangle{}
	}
	y := 100
	if g.height < 320 {
		y = 50
	}
	w := min(g.width-8, max(130, 20+7*(len(lofiradio.Artist)+3+len(g.radio.station.Title()))))
	return image.Rect((g.width-w)/2, y, (g.width+w)/2, y+40)
}
func (g *Game) drawRadioCredit(dst *ebiten.Image, p palette) {
	b := g.creditBounds()
	if b.Empty() {
		return
	}
	rect(dst, float64(b.Min.X), float64(b.Min.Y), float64(b.Dx()), float64(b.Dy()), p.panel)
	text := lofiradio.Artist + " - " + g.radio.station.Title()
	if len(text)*7+8 > b.Dx() {
		centered(dst, lofiradio.Artist, float64(g.width)/2, float64(b.Min.Y+11), p.muted)
		centered(dst, g.radio.station.Title(), float64(g.width)/2, float64(b.Min.Y+28), p.ink)
	} else {
		centered(dst, text, float64(g.width)/2, float64(b.Min.Y+20), p.ink)
	}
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
