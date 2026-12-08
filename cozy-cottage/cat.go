package cottage

import (
	"image"
	"math/rand/v2"
	"slices"
)

type CatProfile struct {
	Name                    string
	Affection, Energy, Dogs int // Five pips per trait.
	Fur, Mark               int
}

var Cats = [...]CatProfile{
	{"Ember", 5, 1, 4, 0xcd8353, 0xffcf91},
	{"Miso", 3, 5, 5, 0x565664, 0xf2ddbb},
	{"Fern", 2, 3, 1, 0x9298aa, 0xdddde1},
	{"Maple", 4, 2, 2, 0xbe895d, 0xf1dfbd},
	{"Pip", 2, 5, 4, 0xe6d8be, 0x6b5956},
	{"Clover", 5, 3, 5, 0x8a7564, 0xf4dec9},
	{"Soot", 3, 1, 3, 0x494853, 0x858190},
	{"Birch", 4, 4, 1, 0xd6d5cc, 0x898e91},
	{"Honey", 1, 2, 4, 0xdcaf6a, 0xf8e5bd},
}

const CatCardCount = 3

// Zero-valued lineups in earlier saves show the original three cats.
func (s State) catIDs() [CatCardCount]int {
	if s.Candidates == ([CatCardCount]int{}) {
		return [CatCardCount]int{1, 2, 3}
	}
	return s.Candidates
}
func (s State) CatCard(slot int) CatProfile { return Cats[s.catIDs()[slot]-1] }
func (s State) CatName() string {
	if s.Feline.Profile == 0 {
		return "your cat"
	}
	return s.Feline.profile().Name
}

func (s *State) shuffleCats() {
	old := s.catIDs()
	pool := make([]int, 0, len(Cats)-len(old))
	for i := range Cats {
		id := i + 1
		if !slices.Contains(old[:], id) {
			pool = append(pool, id)
		}
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	copy(s.Candidates[:], pool)
}

const (
	catUnsettled = iota
	toNap
	catNapping
	toWindow
	catWatching
	toGreet
	catNuzzling
	catLooking
	catStretching
	toLap
	catJumping
	catOnLap
)

type CatLife struct {
	Profile              int // One-based. Earlier saves have an orange cat with no chosen profile.
	Mode, Left, Dir, Cue int
	At                   image.Point
	Bed, Accept          bool
	Seed                 uint32
}

func (c CatLife) profile() CatProfile { return Cats[max(0, c.Profile-1)] }
func (c CatLife) valid() bool {
	return (c.Mode != catJumping || c.Left <= 36) && c.Profile >= 0 && c.Profile <= len(Cats) && c.Mode >= 0 && c.Mode <= catOnLap && c.Dir >= -1 && c.Dir <= 1 && c.Cue >= 0 && c.Cue <= 96 && c.Left >= 0 && c.Left <= 10*60*60 && c.At.In(image.Rect(-30, -20, 170, 145))
}
func (c *CatLife) roll(n int) int {
	// Keep decisions reproducible across local saves and gallery captures.
	c.Seed = c.Seed*1664525 + 1013904223
	return int(uint64(c.Seed) * uint64(n) >> 32)
}
func (s *State) catNap() {
	c := &s.Feline
	bedChance := 45
	if s.Dog {
		bedChance = 95 - 12*c.profile().Dogs
	}
	c.Bed = c.roll(100) < bedChance
	c.Mode = toNap
	c.Left = 0
}
func (s State) napSpot() image.Point {
	if s.Feline.Bed {
		return s.Location(1).Add(image.Pt(-4, -5))
	}
	return s.Location(2).Add(image.Pt(-1, 9))
}

// EnterCottage runs once on game resume, rather than on every room redraw.
func (s *State) EnterCottage() {
	if !s.Cat || s.Scene == ForestWalk {
		return
	}
	c := &s.Feline
	if c.At == (image.Point{}) {
		c.At = s.napSpot()
	}
	if c.Mode >= catLooking {
		return
	}
	c.Left = 0
	if c.roll(100) < 15+9*c.profile().Affection {
		c.Mode = toGreet
		return
	}
	if c.roll(10) < c.profile().Energy {
		c.Mode = toWindow
		return
	}
	s.catNap()
}
func (s *State) callCat() {
	c := &s.Feline
	s.Scene = Home
	at, _, _ := s.resident()
	c.face(at)
	c.Cue = 96
	// Repeated calls during a response never reroll that response.
	if c.Mode >= catLooking {
		return
	}
	if c.At == (image.Point{}) {
		c.At = s.napSpot()
	}
	c.Accept = c.roll(15) < c.profile().Affection
	c.Mode = catLooking
	c.Left = 96
}
func (c *CatLife) face(at image.Point) {
	if at.X < c.At.X {
		c.Dir = -1
	} else if at.X > c.At.X || c.Dir == 0 {
		c.Dir = 1
	}
}
func (c *CatLife) move(to image.Point) bool {
	if c.At == to {
		return true
	}
	if c.Left > 0 {
		c.Left--
		return false
	}
	c.Left = 4
	c.face(to)
	c.At.X += max(-1, min(1, to.X-c.At.X))
	c.At.Y += max(-1, min(1, to.Y-c.At.Y))
	return c.At == to
}
func (s *State) leaveLap() {
	c := &s.Feline
	if s.Cat && c.Mode >= catLooking {
		s.catNap()
		c.Cue = 0
	}
}
func (s *State) tickCat() {
	c := &s.Feline
	if c.Cue > 0 {
		c.Cue--
	}
	resident, _, seated := s.resident()
	switch c.Mode {
	case catUnsettled:
		s.EnterCottage()
	case toNap:
		if c.move(s.napSpot()) {
			c.Mode = catNapping
			c.Left = 60 * (260 - 25*c.profile().Energy + c.roll(90))
		}
	case catNapping:
		if c.At != s.napSpot() {
			c.Mode = toNap
			c.Left = 0
			return
		}
		c.Left--
		if c.Left <= 0 {
			if c.roll(7) < c.profile().Energy {
				c.Mode = toWindow
			} else {
				s.catNap()
			}
		}
	case toWindow:
		window, _ := s.windowSpot()
		if c.move(window) {
			c.Mode = catWatching
			c.Left = 60 * (22 + 4*c.profile().Energy + c.roll(25))
		}
	case catWatching, catNuzzling:
		c.Left--
		if c.Left <= 0 {
			s.catNap()
		}
	case toGreet, toLap:
		if !c.move(resident.Add(image.Pt(-6, 2))) {
			return
		}
		c.face(resident)
		if c.Mode == toGreet {
			c.Mode = catNuzzling
			c.Left = 5 * 60
			return
		}
		if seated {
			c.Mode = catJumping
			c.Left = 36
		}
	case catLooking:
		c.face(resident)
		c.Left--
		if c.Left <= 0 {
			if c.Accept {
				c.Mode = catStretching
				c.Left = 80
			} else {
				s.catNap()
			}
		}
	case catStretching:
		c.Left--
		if c.Left <= 0 {
			c.Mode = toLap
		}
	case catJumping:
		c.Left--
		if !seated {
			s.leaveLap()
		} else if c.Left <= 0 {
			c.Mode = catOnLap
			c.At = resident.Add(image.Pt(0, -7))
		}
	case catOnLap:
		if !seated {
			s.leaveLap()
		} else {
			c.At = resident.Add(image.Pt(0, -7))
		}
	}
}

func (s State) catPosition() image.Point {
	c := s.Feline
	if c.Mode == catJumping {
		at, _, _ := s.resident()
		n := 36 - c.Left
		pos := c.At.Add(at.Add(image.Pt(0, -7)).Sub(c.At).Mul(n).Div(36))
		pos.Y -= n * (36 - n) / 55
		return pos
	}
	if c.At == (image.Point{}) {
		return s.napSpot()
	}
	return c.At
}

func (p painter) cat(s State, at image.Point, t int) {
	c := s.Feline
	profile := c.profile()
	fur, mark := profile.Fur, profile.Mark
	x, y := at.X, at.Y
	d := c.Dir
	if d == 0 {
		d = 1
	}
	if c.Mode == catNapping || c.Mode == catOnLap {
		hx := x + 3*d
		p.oval(x-d, y-2, 5, 3, umber)
		p.oval(x-d, y-3, 5, 3, fur)
		p.oval(hx, y-4, 3, 2, mark)
		p.poly(fur, hx-2, y-4, hx-2, y-8, hx+1, y-5)
		p.poly(fur, hx+1, y-5, hx+3, y-8, hx+3, y-4)
		p.line(hx, y-4, hx+d, y-4, shadow)
		if c.Cue > 0 {
			p.box(hx+d, y-5, 1, 1, shadow)
		}
		p.line(x-5*d, y-3, x-4*d, y-1, mark)
		p.line(x-4*d, y-1, x+d, y-1, mark)
		return
	}
	if c.Mode == catStretching {
		p.oval(x-2*d, y-5, 4, 3, fur)
		p.line(x-3*d, y-5, x-4*d, y-1, mark)
		p.oval(x+3*d, y-3, 3, 2, fur)
		p.line(x+2*d, y-1, x+7*d, y, mark)
		p.line(x-4*d, y-6, x-7*d, y-10, fur)
		p.poly(fur, x+2*d, y-3, x+3*d, y-7, x+5*d, y-4)
		return
	}
	if c.Mode == catWatching {
		p.oval(x, y-3, 4, 4, fur)
		p.oval(x+d, y-7, 3, 3, fur)
		p.poly(fur, x+d-3, y-8, x+d-2, y-12, x+d, y-9)
		p.poly(fur, x+d, y-9, x+d+2, y-12, x+d+3, y-8)
		p.line(x-3*d, y-1, x-6*d, y-2, mark)
		p.box(x+2*d, y-8, 1, 1, shadow)
		return
	}
	moving := c.Mode == toNap || c.Mode == toWindow || c.Mode == toLap || c.Mode == toGreet
	step := 0
	if moving {
		step = t % 2
	}
	p.oval(x, y-4, 5, 3, fur)
	p.box(x-3+step, y-2, 2, 3, fur)
	p.box(x+2-step, y-2, 2, 3, mark)
	hx := x + 4*d
	p.oval(hx, y-7, 3, 3, fur)
	p.poly(fur, hx-3, y-8, hx-2, y-12, hx, y-9)
	p.poly(fur, hx, y-9, hx+2, y-12, hx+3, y-8)
	p.box(hx+d, y-8, 1, 1, shadow)
	p.box(hx+d, y-6, 2, 1, mark)
	p.line(x-4*d, y-4, x-7*d, y-8, fur)
	p.line(x-7*d, y-8, x-6*d, y-10, mark)
	if c.Mode == catNuzzling {
		p.line(x+5, y-16, x+7, y-14, 0xcb7881)
		p.line(x+7, y-14, x+9, y-16, 0xcb7881)
	}
}

// A small pixel speech bubble stays attached to the resident without an audio cue.
func (p painter) callBubble(at image.Point) {
	x, y := at.X-14, at.Y-31
	p.box(x-1, y-1, 28, 9, shadow)
	p.box(x, y, 26, 7, cream)
	p.poly(cream, x+11, y+6, x+14, y+10, x+15, y+6)
	for i, ch := range "pspsps" {
		glyph := [5]int{7, 5, 7, 4, 4}
		if ch == 's' {
			glyph = [5]int{7, 4, 7, 1, 7}
		}
		for row, bits := range glyph {
			for col := 0; col < 3; col++ {
				if bits&(4>>col) != 0 {
					p.box(x+1+i*4+col, y+1+row, 1, 1, shadow)
				}
			}
		}
	}
}

// TrimCatForPaint removes invisible timers from the renderer's copy of the save.
func (s *State) TrimCatForPaint(still bool) {
	if still && s.Cat {
		// Use settled poses instead of interpolating the walk and jump.
		switch s.Feline.Mode {
		case toNap, toWindow, toGreet:
			s.Feline.Mode = catNapping
			s.Feline.At = s.napSpot()
		case toLap, catJumping:
			at, _, _ := s.resident()
			s.Feline.Mode = catLooking
			s.Feline.At = at.Add(image.Pt(-6, 2))
		}
	}
	s.Feline.Seed = 0
	s.Feline.Accept = false
	s.Feline.Cue = min(1, s.Feline.Cue)
	if s.Feline.Mode != catJumping {
		s.Feline.Left = 0
	} else {
		s.Feline.Left = s.Feline.Left / 3 * 3
	}
}
