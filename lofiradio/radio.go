package lofiradio

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Radio streams one song and keeps a shuffle bag across pauses and skips.
// Its zero value is silent. All transport methods run on the game thread.
type Radio struct {
	On      bool
	player  *audio.Player
	queue   []string
	current string
	running bool
}

func (r *Radio) next() string {
	if len(r.queue) == 0 {
		r.queue = append(r.queue, tracks...)
		rand.Shuffle(len(r.queue), func(i, j int) { r.queue[i], r.queue[j] = r.queue[j], r.queue[i] })
		if len(r.queue) > 1 && r.queue[0] == r.current {
			r.queue[0], r.queue[1] = r.queue[1], r.queue[0]
		}
	}
	name := r.queue[0]
	r.queue = r.queue[1:]
	return name
}

func (r *Radio) Title() string { return title(r.current) }

// Cue selects the first shuffled track without starting audio.
func (r *Radio) Cue() {
	if r.current == "" {
		r.current = r.next()
	}
}

func (r *Radio) Skip() {
	if r.player != nil {
		r.player.Close()
		r.player = nil
	}
	r.running = false
	r.current = r.next()
}

// Update reports the start of a new track. Resume continues at the paused position.
func (r *Radio) Update(audible bool, volume float64) (bool, error) {
	if !r.On || !audible {
		if r.running {
			r.player.Pause()
			r.running = false
		}
		return false, nil
	}
	if r.running && !r.player.IsPlaying() {
		r.Skip()
	}
	newTrack := r.player == nil
	if newTrack {
		r.Cue()
		source, err := openTrack(r.current)
		if err != nil {
			return false, err
		}
		ctx := audio.CurrentContext()
		if ctx == nil {
			ctx = audio.NewContext(22050)
		}
		p, err := ctx.NewPlayer(audio.ResampleReader(source, 0, sampleRate, ctx.SampleRate()))
		if err != nil {
			return false, err
		}
		r.player = p
	}
	if r.player.Volume() != volume {
		r.player.SetVolume(volume)
	}
	if !r.running {
		r.player.Play()
		r.running = true
	}
	return newTrack, nil
}
