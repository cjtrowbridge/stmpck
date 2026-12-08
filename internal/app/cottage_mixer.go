package app

import (
	"bytes"
	cottage "ebe-boilerplate/cozy-cottage"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"embed"
	"encoding/binary"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"math"
)

//go:embed ambience/*.ulaw
var cottageSounds embed.FS
var soundNames = [...]string{"Wind", "Fire", "Radio"}
var soundFiles = [...]string{"wind", "fire"}

type cottageMixer struct {
	open     bool
	selected int
	volume   [len(soundFiles)]float64
	players  [len(soundFiles)]*audio.Player
	enabled  [len(soundFiles)]bool
}

func (g *Game) cottagePlaying() bool {
	return g.Selected == play.CottageID && !g.Settings && !g.setup && !g.paused && !g.restartConfirm
}

func newAmbiencePlayer(i int) (*audio.Player, error) {
	data, err := cottageSounds.ReadFile("ambience/" + soundFiles[i] + ".ulaw")
	if err != nil {
		return nil, err
	}
	pcm := make([]byte, len(data)*4)
	for n, b := range data {
		v := ^b
		sample := ((int(v&15)*8 + 132) << ((v >> 4) & 7)) - 132
		if v&128 != 0 {
			sample = -sample
		}
		binary.LittleEndian.PutUint16(pcm[n*4:], uint16(sample))
		binary.LittleEndian.PutUint16(pcm[n*4+2:], uint16(sample))
	}
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(22050)
	}
	return ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(pcm), int64(len(pcm))))
}

// The lower half retains its quiet range. Full volume reaches twice the original gain.
func ambienceGain(v float64) float64 { return .32 * max(v, 3*v-1) }

func (g *Game) syncCottageAudio(suspended bool) error {
	m := &g.cottageMix
	playing := g.cottagePlaying() && !suspended && !g.away.Load()
	if !playing {
		m.open = false
	}
	inside := g.cottageInside() || g.games.Cottage.Scene == cottage.Wardrobe
	for i := range soundFiles {
		gain := ambienceGain(m.volume[i])
		if inside && i == 0 {
			gain *= .55
		}
		if i == 1 && !inside {
			gain = 0
		}
		p := m.players[i]
		if !playing || !m.enabled[i] || gain == 0 {
			if p != nil && p.IsPlaying() {
				p.Pause()
			}
			continue
		}
		if p == nil {
			var err error
			p, err = newAmbiencePlayer(i)
			if err != nil {
				return err
			}
			m.players[i] = p
		}
		if p.Volume() != gain {
			p.SetVolume(gain)
		}
		if !p.IsPlaying() {
			p.Play()
		}
	}
	return nil
}
func (g *Game) mixerButton() image.Rectangle {
	return image.Rect(g.width-52, menu.Header+4, g.width-4, menu.Header+48)
}

const radioSource = 2

func (g *Game) mixerSources() []string {
	if g.games.Cottage.Radio || !g.radio.roomOnly && (g.radio.station.Title() != "" || g.radio.station.On) {
		return soundNames[:]
	}
	return soundNames[:radioSource]
}
func (g *Game) sourceLevel(i int) (float64, bool) {
	if i == radioSource {
		return g.radio.volume, g.radio.station.On
	}
	return g.cottageMix.volume[i], g.cottageMix.enabled[i]
}
func (g *Game) setSourceLevel(i int, v float64) {
	v = max(0., min(1., v))
	if i == radioSource {
		if (v > 0) != g.radio.station.On {
			g.toggleSource(i)
		}
		g.radio.volume = v
		return
	}
	g.cottageMix.volume[i] = v
	g.cottageMix.enabled[i] = v > 0
}
func (g *Game) mixerPanel() image.Rectangle {
	b := g.mixerButton()
	return image.Rect(max(2, g.width-248), b.Max.Y, g.width-4, b.Max.Y+len(g.mixerSources())*44)
}
func (g *Game) toggleSource(i int) {
	if i == radioSource {
		room := g.radio.roomOnly || g.radio.station.Title() == "" && g.games.Cottage.Radio
		g.radioControl(0, room)
		return
	}
	m := &g.cottageMix
	m.enabled[i] = !m.enabled[i]
	if m.enabled[i] && m.volume[i] == 0 {
		m.volume[i] = .4
	}
}
func (g *Game) changeCottageVolume(x float64) {
	r := g.mixerPanel()
	i := g.cottageMix.selected
	v := max(0., min(1., (x-float64(r.Min.X+96))/float64(max(1, r.Dx()-119))))
	g.setSourceLevel(i, v)
}
func (g *Game) beginCottageMixer(x, y float64) bool {
	if !g.cottagePlaying() || g.games.Cottage.Panel() {
		return false
	}
	pos := image.Pt(int(x), int(y))
	m := &g.cottageMix
	if pos.In(g.mixerButton()) {
		m.open = !m.open
		g.gesture = "cottage-mixer"
		return true
	}
	if !m.open {
		return false
	}
	g.gesture = "cottage-mixer"
	r := g.mixerPanel()
	if !pos.In(r) {
		m.open = false
		return true
	}
	m.selected = (pos.Y - r.Min.Y) / 44
	if pos.X < r.Min.X+90 {
		g.toggleSource(m.selected)
	} else {
		g.gesture = "cottage-volume"
		g.changeCottageVolume(x)
	}
	return true
}
func (g *Game) cottageMixerKeys() bool {
	if !g.cottagePlaying() || g.games.Cottage.Panel() {
		return false
	}
	m := &g.cottageMix
	m.selected = min(m.selected, len(g.mixerSources())-1)
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		m.open = !m.open
		return true
	}
	if !m.open {
		return false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) {
		m.selected = (m.selected + 1) % len(g.mixerSources())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
		m.selected = (m.selected + len(g.mixerSources()) - 1) % len(g.mixerSources())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.toggleSource(m.selected)
	}
	for _, v := range []struct {
		k ebiten.Key
		d float64
	}{{ebiten.KeyArrowLeft, -.1}, {ebiten.KeyArrowRight, .1}} {
		if inpututil.IsKeyJustPressed(v.k) {
			i := m.selected
			level, _ := g.sourceLevel(i)
			g.setSourceLevel(i, level+v.d)
		}
	}
	return true
}

// Pixel emoji stay legible with the game's bundled bitmap font on every target.
var soundIcons = [...][]string{
	{"....##.", ".....##", "######.", ".......", "####...", "....##.", "...##.."},
	{"...#...", "..##...", ".###.#.", ".#####.", "###+###", "##+++##", ".##+##."},
	{"....##.", "..##...", "#######", "#...#.#", "###.#.#", "#...###", "#######"},
	{"...#...", "..##.#.", "####..#", "####..#", "####..#", "..##.#.", "...#..."},
}

func drawSoundIcon(dst *ebiten.Image, id int, x, y float64, p palette) {
	col := p.ink
	if id == 1 {
		col = p.b
	}
	for j, row := range soundIcons[id] {
		for k, v := range row {
			if v == '.' {
				continue
			}
			c := col
			if v == '+' {
				c = p.ink
			}
			rect(dst, x+float64(k*2), y+float64(j*2), 2, 2, c)
		}
	}
}
func (g *Game) drawCottageMixer(dst *ebiten.Image, p palette) {
	if !g.cottagePlaying() || g.games.Cottage.Panel() {
		return
	}
	b := g.mixerButton()
	rect(dst, float64(b.Min.X), float64(b.Min.Y), float64(b.Dx()), float64(b.Dy()), p.panel)
	drawSoundIcon(dst, 3, float64(b.Min.X+17), float64(b.Min.Y+14), p)
	m := &g.cottageMix
	if !m.open {
		return
	}
	r := g.mixerPanel()
	rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), p.panel)
	for i, name := range g.mixerSources() {
		level, enabled := g.sourceLevel(i)
		x, y := r.Min.X, r.Min.Y+i*44
		if i == m.selected {
			rect(dst, float64(x), float64(y+4), 2, 36, p.a)
		}
		drawSoundIcon(dst, i, float64(x+7), float64(y+15), p)
		label(dst, name, x+29, y+18, p.ink)
		status := "Muted"
		if enabled {
			status = fmt.Sprintf("%d%%", int(math.Round(level*100)))
		}
		label(dst, status, x+29, y+35, p.muted)
		start, end := x+96, r.Max.X-23
		rect(dst, float64(start), float64(y+21), float64(end-start), 3, p.muted)
		thumb := float64(start) + level*float64(end-start)
		rect(dst, thumb-4, float64(y+13), 8, 19, p.ink)
	}
}
