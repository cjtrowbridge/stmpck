package app

import (
	"embed"
	"encoding/binary"
	"math"

	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2/audio"
)

//go:embed cues/*.pcm
var cueFiles embed.FS

const (
	pegHit = iota
	cupHit
	selectIcon
	swapIcons
	returnIcons
	settleIcons
	shuffleIcons
	wavePop
)

type gameCues struct {
	enabled  bool
	cooldown int
	players  [wavePop + 5]*audio.Player
}

func (s *gameCues) stop() {
	for _, p := range s.players {
		if p != nil && p.IsPlaying() {
			p.Pause()
		}
	}
	s.cooldown = 0
}

// A mono contact with a short pitched tail. Keep a single reusable player
// per cue, muting all previous notes in a cascade when the next wave begins.
func cuePCM(id int) []byte {
	name, gain, hz := "click_001", .18, 0.
	switch id {
	case pegHit:
		name, gain = "impactMetal_light_000", .115
	case cupHit:
		name, gain, hz = "chip-lay-1", .2, 660
	case swapIcons:
		hz = 490
	case returnIcons:
		hz = 270
	case settleIcons:
		name, gain, hz = "chip-lay-1", .12, 330
	case shuffleIcons:
		hz = 750
	default:
		if id >= wavePop {
			name, gain, hz = "p_1", 1.6, []float64{523, 587, 659, 784, 880}[id-wavePop]
		}
	}
	data, err := cueFiles.ReadFile("cues/" + name + ".pcm")
	if err != nil {
		panic(err)
	}
	samples := len(data) / 2
	if hz != 0 {
		samples = max(samples, 4410)
	}
	pcm := make([]byte, samples*4)
	for i := range samples {
		var v float64
		if i < len(data)/2 {
			v = float64(int16(binary.LittleEndian.Uint16(data[2*i:]))) * gain
		}
		if hz != 0 {
			t := float64(i) / 22050
			freq := hz
			if id == returnIcons {
				freq -= 350 * t
			}
			v += 3000 * math.Sin(2*math.Pi*t*freq) * math.Exp(-24*t)
		}
		sample := uint16(int16(max(-30000., min(30000., v))))
		binary.LittleEndian.PutUint16(pcm[i*4:], sample)
		binary.LittleEndian.PutUint16(pcm[i*4+2:], sample)
	}
	return pcm
}

func (s *gameCues) play(id int) {
	if !s.enabled {
		return
	}
	if id >= wavePop {
		for _, p := range s.players[wavePop:] {
			if p != nil {
				p.Pause()
			}
		}
	}
	p := s.players[id]
	if p == nil {
		ctx := audio.CurrentContext()
		if ctx == nil {
			ctx = audio.NewContext(22050)
		}
		p = ctx.NewPlayerFromBytes(cuePCM(id))
		s.players[id] = p
	}
	p.Pause()
	if err := p.Rewind(); err != nil {
		s.enabled = false
		s.stop()
		return
	}
	p.Play()
}

func (g *Game) connectInput(a, b int) {
	c := &g.games.Connect3
	if c.Phase != play.Ready3 {
		return
	}
	if b < 0 {
		c.Choose(a)
	} else if !c.Swap(a, b) {
		return
	}
	if c.Phase == play.Swapping {
		g.cues.play(swapIcons)
	} else {
		g.cues.play(selectIcon)
	}
}

func (g *Game) tickConnect() bool {
	c := &g.games.Connect3
	if c.Phase == play.Ready3 {
		return false
	}
	before := c.Phase
	c.Tick()
	if before != c.Phase {
		switch c.Phase {
		case play.Returning:
			g.cues.play(returnIcons)
		case play.Clearing:
			g.cues.play(wavePop + min(4, c.Chain-1))
		case play.Shuffling:
			g.cues.play(shuffleIcons)
		case play.Ready3:
			if before == play.Falling {
				g.cues.play(settleIcons)
			}
		}
	}
	return true
}

func (g *Game) tickPachinko() bool {
	p := &g.games.Pachinko
	moving := len(p.Balls) > 0 || p.Transit > 0
	if !moving && p.Board != 2 {
		return false
	}
	impact, cup := p.Tick()
	if g.cues.cooldown > 0 {
		g.cues.cooldown--
	}
	if cup >= 0 {
		g.cues.play(cupHit)
	} else if impact > .5 && g.cues.cooldown == 0 {
		g.cues.play(pegHit)
		g.cues.cooldown = 3
	}
	return moving
}
