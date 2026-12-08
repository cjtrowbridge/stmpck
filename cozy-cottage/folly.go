package cottage

// The steep slate roof runs from the rear gable to the gable over the door.
// The cross gable on the long wall rises in front of this plane.
func (p painter) follyRoof(x int, m building) {
	l, c, r := x-m.left, x+m.corner, x+m.right
	eave := 89 - m.rise
	ridgeX := (c + r) / 2
	ridgeY := 84 - m.rise*164/100
	backX, backY := ridgeX-(c-l), ridgeY-8
	p.poly(0x424852, l-3, eave-8, backX, backY, ridgeX, ridgeY, c+2, eave+2)
	// Slate courses follow each eave. Offset the short joints on alternate rows.
	for i := 0; i < 7; i++ {
		a := l + (backX-l)*i/7
		b := eave - 8 + (backY-eave+8)*i/7
		nextA := l + (backX-l)*(i+1)/7
		nextB := eave - 8 + (backY-eave+8)*(i+1)/7
		p.line(a, b, a+c-l, b+8, 0x667079)
		for j := 3 + i%2*4; j < c-l; j += 9 {
			p.line(a+j, b+j*8/(c-l), nextA+j, nextB+j*8/(c-l), 0x525a64)
		}
	}
	p.line(backX, backY, ridgeX, ridgeY, snow)

	// The perpendicular ridge dies into the main pitch. At each height the
	// valley clips the tile course to the triangle on that side of the ridge.
	peak := l + (c-l)*73/100
	peakY := 81 + 8*73/100 - int(float64(m.rise)*wallProfile(0, 0, .73))
	backPeak, backPeakY := peak+11, peakY-7
	for side, foot := range [2]int{l + (c-l)*46/100, c} {
		footY := 81 + (foot-l)*8/(c-l) - m.rise
		tone, edge := 0x47505a, 0x79818a
		if side == 1 {
			tone, edge = 0x65626a, 0x96949c
		}
		p.poly(tone, foot, footY, peak, peakY, backPeak, backPeakY)
		for row := 1; row <= 5; row++ {
			u, v := foot+(peak-foot)*row/5, footY+(peakY-footY)*row/5
			endX, endY := foot+(backPeak-foot)*row/5, footY+(backPeakY-footY)*row/5
			p.line(u, v, endX, endY, edge)
			if row >= 3 {
				jointX := u + (endX-u)*(1+row%2)/3
				jointY := v + (endY-v)*(1+row%2)/3
				p.line(jointX, jointY, foot+(jointX-foot)*(row-1)/row, footY+(jointY-footY)*(row-1)/row, edge)
			}
		}
	}
	p.line(peak, peakY, backPeak, backPeakY, snow)
}

// Positions are relative to the folly origin. The bay projects beyond the
// left corner, so its support is the bay plinth. The masonry buttresses stand
// between the bay and lancets, at the corner, and beyond the entrance.
var follyPiers = [...]struct{ x, y, rise int }{{-13, 85, 24}, {13, 89, 30}, {35, 81, 25}}

const pierLeft, pierRight = 4, 3

func (p painter) buttress(x, y, h int) {
	const stone = 0xaaa99e
	p.poly(0x64696b, x, y-h, x+3, y-h+1, x+3, y-11, x+pierRight, y-9, x+pierRight, y, x, y+2)
	p.poly(stone, x, y-h, x, y+2, x-pierLeft, y+1, x-pierLeft, y-10, x-3, y-12, x-2, y-h+2)
	p.line(x-pierLeft, y-10, x-1, y-9, snow)
	p.line(x-3, y-h+2, x, y-h, 0xd2d2c7)
}

// Project a shallow, three-sided glass bay out of its opening. The cutaway
// looks into the same bay, past the sill and iron glazing bars to the forest.
func (p painter) sunNook(o opening, x0, y0, x1, y1, rise int, inside bool) {
	l := x0 + (x1-x0)*(o.center-o.width/2)/100
	r := x0 + (x1-x0)*(o.center+o.width/2)/100
	floor := func(x int) int { return y0 + (y1-y0)*(x-x0)/(x1-x0) - o.sill*rise/100 }
	b, e := floor(l), floor(r)
	h := rise * o.height / 100
	const iron = 0x385954
	const glint = 0xc2ded8
	if inside {
		p.poly(0x7d7466, l, b, r, e, r+2, e+2, l+3, b+3)
		for i := 1; i <= 3; i++ {
			x := l + (r-l)*i/4
			y := floor(x)
			p.line(x, y-h+2, x, y-1, iron)
		}
		p.line(l, b-h*2/3, r, e-h*2/3, glint)
		x := (l + r) / 2
		y := floor(x)
		p.poly(0xb87856, x-3, y-5, x+3, y-5, x+2, y, x-2, y)
		p.line(x, y-5, x, y-11, leaf)
		p.oval(x-2, y-8, 2, 1, 0x71916e)
		p.oval(x+2, y-10, 2, 1, 0x8aa784)
		return
	}
	// A hipped glazed roof rests on a faceted front and brick plinth.
	fl, fr := l-6, r-7
	p.poly(0x92bcb4, fl, b+4-h+4, fr, e+5-h+4, fr, e+5, fl, b+4)
	p.poly(0x627f7b, fr, e+9-h, r, e-h, r, e, fr, e+5)
	p.poly(0xc0d3c4, l, b-h-2, r, e-h-2, fr, e+9-h, fl, b+8-h)
	for i := 0; i <= 3; i++ {
		x := fl + (fr-fl)*i/3
		y := b + 4 + (e+5-b-4)*i/3
		p.line(x, y-h+4, x, y, iron)
		p.line(x, y-h+4, l+(r-l)*i/3, floor(l+(r-l)*i/3)-h-2, iron)
	}
	p.line(fl+2, b+9-h, fl+4, b+8-h, glint)
	p.line(fr-4, e+12-h, fr-2, e+10-h, glint)
	p.line(l+2, b-h-2, l+2, b-h-5, iron)
	p.line(fl, b+8-h, fr, e+9-h, iron)
	p.line(fr, e+9-h, r, e-h-2, iron)
	p.line(l, b-h-3, r, e-h-3, glint)
	p.line(fl, b+4-h/2, fr, e+5-h/2, iron)
	p.poly(0x838784, fl, b+4, fr, e+5, r, e, r, e+3, fr, e+8, fl, b+7)
	p.line(fl, b+4, fr, e+5, glint)
}
