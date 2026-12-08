package cottage

import "image"

// Tint only pixels inside the two wall profiles and the exposed floor.
func (p painter) firelight(s State, frame int) {
	if p.style == 0 {
		return
	}
	stove := s.Location(2).Add(image.Pt(-2, -7))
	for x := max(13, stove.X-64); x < min(132, stove.X+64); x++ {
		face, u := 0, float64(x-13)/59
		if x >= 72 {
			face, u = 1, float64(x-72)/60
		}
		base := 44 + abs(x-72)/2
		top := base - int(50*wallProfile(s.House, face, u))
		bottom := 111 - abs(x-72)*36/60
		for y := max(top, stove.Y-52, p.Rect.Min.Y); y < min(bottom, stove.Y+52, p.Rect.Max.Y); y++ {
			dx, dy := x-stove.X, y-stove.Y
			power := 4096 - dx*dx - dy*dy*3/2
			if power <= 0 {
				continue
			}
			strength := power * (78 + frame%5) / 4096
			c := p.RGBAAt(x, y)
			c.R += uint8((255 - int(c.R)) * strength / 255)
			c.G += uint8(max(0, 169-int(c.G)) * strength / 320)
			c.B -= uint8(int(c.B) * strength / 400)
			p.SetRGBA(x, y, c)
		}
	}
}

func petSpot(dog bool, t int) (image.Point, int, bool) {
	route := [...]image.Point{{45, 86}, {64, 71}, {87, 85}, {70, 97}}
	if dog {
		route = [...]image.Point{{58, 95}, {90, 83}, {77, 69}, {41, 80}}
		t += 17
	}
	const leg = 42
	i := t / leg % 4
	n := t % leg
	from, to := route[i], route[(i+1)%4]
	d := 1
	if to.X < from.X {
		d = -1
	}
	return from.Add(to.Sub(from).Mul(min(26, n)).Div(26)), d, n >= 26
}
func (p painter) pet(at image.Point, dog bool, dir, t int, rest bool) {
	x, y := at.X, at.Y
	fur, light := 0xcf8958, 0xffcf93
	if dog {
		fur, light = 0xa16b45, 0xe7c597
	}
	if !dog && rest {
		p.oval(x, y-2, 5, 3, fur)
		p.poly(fur, x+1, y-3, x+2, y-7, x+4, y-3)
		p.line(x-4, y-1, x, y, light)
		return
	}
	if !rest {
		y -= t % 2
	}
	p.oval(x, y-4, 5, 3, fur)
	step := 0
	if !rest {
		step = t % 2
	}
	p.box(x-3+step, y-2, 2, 3, fur)
	p.box(x+2-step, y-2, 2, 3, light)
	hx, hy := x+dir*4, y-7
	if dog && rest {
		hy += 3
	}
	p.oval(hx, hy, 3, 3, fur)
	if dog {
		p.box(hx-dir*2-1, hy-2, 2, 4, umber)
		p.box(hx+dir*3-1, hy, 3, 2, light)
		p.box(hx+dir*4, hy, 1, 1, shadow)
	} else {
		p.poly(fur, hx-3, hy-1, hx-2, hy-5, hx, hy-2)
		p.poly(fur, hx, hy-2, hx+2, hy-5, hx+3, hy-1)
	}
	p.box(hx+dir, hy-1, 1, 1, shadow)
	tailX := x - dir*7
	tailY := y - 7
	if dog {
		tailY += t % 3
	}
	p.line(x-dir*4, y-4, tailX, tailY, fur)
	p.line(tailX, tailY, tailX+dir, tailY-2, light)
}
