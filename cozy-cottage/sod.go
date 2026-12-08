package cottage

import "math"

func sodColor(x, y int) int {
	tones := [...]int{0x617650, 0x536b48, 0x748154, 0x647849, 0x586f48}
	return tones[abs(x*13+y*7+(x/3)*(y/4))%len(tones)]
}

func sodArchStone(o opening, u, z float64) int {
	a := (u - float64(o.center)) / float64(o.width)
	b := (z - float64(o.sill) - float64(o.height)/2) / float64(o.height)
	angle := math.Atan2(b, a)
	tones := [...]int{0xa47858, 0xb58b67, 0x996e53}
	joint := (angle + math.Pi) * 18 / math.Pi
	if joint-math.Floor(joint) < .16 {
		return 0x655644
	}
	return tones[int(joint)%len(tones)]
}

// Drifts settle along the tilted shoulders. The turf above the dwelling and
// chimney stays clear. Coordinates are shared by the bank, side and eaves.
func winterTurf(x, y int) int {
	c := sodColor(x, y)
	if abs(x) < 22 || y < 54 {
		return c
	}
	for _, patch := range [...]struct{ x, y, w, h, tilt int }{{-38, 62, 14, 4, -1}, {-45, 75, 13, 5, -1}, {30, 62, 14, 4, 1}, {44, 73, 15, 6, 1}, {50, 84, 9, 4, 1}} {
		dx := x - patch.x
		dy := y - patch.y - dx*patch.tilt/2
		if dx*dx*patch.h*patch.h+dy*dy*patch.w*patch.w <= patch.w*patch.w*patch.h*patch.h {
			if dy > patch.h/3 {
				return frost
			}
			return snow
		}
	}
	return c
}

func (p painter) sodBank(x int) {
	// The bank extends past both ends of the exposed wall into the snow.
	for i := -52; i <= 57; i++ {
		u := float64(i+52) / 109
		crest := 88 - int(48*math.Pow(max(0., math.Sin(math.Pi*u)), .80)) + int(2*math.Sin(u*11))
		base := 87 + int(5*math.Sin(math.Pi*u))
		for y := crest; y <= base; y++ {
			p.SetRGBA(x+i, y, p.ink(winterTurf(i, y)))
		}
	}
}

func (p painter) sodEaves(x int, m building) {
	l, r := x-m.left, x+m.corner
	// Sweep turf back over the lintel, leaving the arched recess exposed.
	for a := l; a <= r; a++ {
		u := float64(a-l) / float64(r-l)
		y := 81 + int(u*8) - int(math.Round(float64(m.rise)*wallProfile(6, 0, u)))
		for j := 0; j < 9; j++ {
			c := winterTurf(a+j/3-x, y-j)
			if j == 0 {
				c = 0x503e31
			}
			p.SetRGBA(a+j/3, y-j, p.ink(c))
		}
	}
	// Low winter planting clusters against the bank. Leave the lights and
	// door clear, with a winding line of snow-dusted steps to the path.
	for _, q := range [][3]int{{-38, 81, 8}, {-29, 85, 5}, {14, 87, 6}, {25, 84, 8}, {37, 81, 5}} {
		cx, y, w := x+q[0], q[1], q[2]
		p.oval(cx, y, w, 4, 0x465f45)
		p.oval(cx-1, y-2, w-2, 3, leaf)
		p.line(cx-w+2, y-3, cx-2, y-4, snow)
		p.box(cx+2, y-1, 1, 1, 0xb76b62)
		p.box(cx, y, 1, 1, 0xa95e58)
	}
	for i := 0; i < 4; i++ {
		cx := x - 8 - i*5 + i%2*2
		y := 87 + i*4
		w := 5 + i
		p.oval(cx, y, w, 2, 0x737b75)
		p.line(cx-w+1, y-1, cx+w-2, y-1, 0xc1c8b8)
	}
}
