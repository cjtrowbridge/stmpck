package cottage

import "image"

// Use the wall silhouette to hang two short swags on either side of the corner.
// The tapered ends of the pyramid and sod bank have no headroom for a strand.
func (p painter) fairyLights(house int) {
	var ceiling, floor, cord [Width]int
	for x := 13; x < 132; x++ {
		face, u := 0, float64(x-13)/59
		floor[x] = 74 - 30*(x-13)/59
		if x >= 72 {
			face, u = 1, float64(x-72)/60
			floor[x] = 44 + 30*(x-72)/60
		}
		ceiling[x] = floor[x] - int(50*wallProfile(house, face, u))
	}
	first, last := 16, 128
	for floor[first]-ceiling[first] < 18 {
		first++
	}
	for floor[last]-ceiling[last] < 18 {
		last--
	}
	pins := [...]int{first, (first + 72) / 2, 72, (72 + last) / 2, last}
	var bulbs [16]image.Point
	for span := 0; span < 4; span++ {
		a, b := pins[span], pins[span+1]
		at := func(x int) int { return max(ceiling[x]+5, floor[x]-43) }
		start, end := at(a), at(b)
		if a == 72 {
			start = max(start, at(71))
		}
		if b == 72 {
			end = max(end, at(71))
		}
		for x := a; x <= b; x++ {
			n, w := x-a, b-a
			cord[x] = max(ceiling[x]+2, start+(end-start)*n/w+16*n*(w-n)/(w*w))
		}
		for j := 0; j < 4; j++ {
			x := a + (2*j+1)*(b-a)/8
			bulbs[4*span+j] = image.Pt(x, cord[x]+2)
		}
	}
	if p.style != 0 {
		for _, b := range bulbs {
			for x := max(13, b.X-5); x <= min(131, b.X+5); x++ {
				for y := max(ceiling[x], b.Y-5); y <= min(floor[x], b.Y+5); y++ {
					dx, dy := x-b.X, y-b.Y
					weight := 26 - dx*dx - dy*dy
					if weight <= 0 {
						continue
					}
					c := p.RGBAAt(x, y)
					c.R += uint8((255 - int(c.R)) * weight / 46)
					c.G += uint8(max(0, 196-int(c.G)) * weight / 52)
					c.B -= uint8(int(c.B) * weight / 120)
					p.SetRGBA(x, y, c)
				}
			}
		}
	}
	for x := first + 1; x <= last; x++ {
		p.line(x-1, cord[x-1], x, cord[x], 0x675544)
	}
	for i, b := range bulbs {
		p.box(b.X, b.Y-1, 1, 1, 0x947342)
		p.box(b.X, b.Y, 1, 2, [...]int{0xffce78, 0xffdfa3, 0xffbc6b}[i%3])
		p.box(b.X, b.Y, 1, 1, 0xffeaba)
	}
}
