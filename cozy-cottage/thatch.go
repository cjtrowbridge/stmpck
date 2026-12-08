package cottage

import "math"

// Lay bundles of reeds down the pitch, from the narrow crown to the broad,
// slightly scalloped eave. The gable at the right end rises behind the verge.
func (p painter) thatchRoof(x int, m building) {
	left, corner, right := x-m.left-5, x+m.corner+1, x+m.right+5
	eave := 81 - m.rise
	ridgeLeft, ridgeRight := left+18, (corner+right)/2
	crown := 84 - 2*m.rise
	// Take a point across the roof and down its curved surface.
	surface := func(u, v float64) (int, int) {
		topX := float64(ridgeLeft) + u*float64(ridgeRight-ridgeLeft)
		footX := float64(left) + u*float64(corner-left)
		curve := v*v*.32 + v*.68
		px := topX + (footX-topX)*curve
		py := float64(crown-8) + u*8 + v*float64(eave+10-crown) + v*v*(1+math.Sin(u*15))
		return int(math.Round(px)), int(math.Round(py))
	}
	p.poly(0x69543a, corner, eave+11, ridgeRight, crown-2, right, eave-1, right, eave+3, ridgeRight, crown+5, corner, eave+14)
	tones := [...]int{0xae8a57, 0xc0a071, 0xa98958, 0xaa895d, 0xb79664}
	for layer, tone := range tones {
		v := float64(layer) / 5
		w := float64(layer+1) / 5
		a, b := surface(0, v)
		c, d := surface(1, v)
		e, f := surface(1, w)
		g, h := surface(0, w)
		p.poly(tone, a, b, c, d, e, f, g, h)
		for j := 0; j <= 46; j++ {
			u := float64(j) / 46
			lo := v + .025*float64((j+layer)%4)
			hi := w + .023*float64((j*7+layer)%4)
			xx, yy := surface(u, lo)
			ex, ey := surface(u, hi)
			ink := [...]int{0x91754f, 0xc8ab77, 0xb79969, 0x9b8056}[(j*3+layer)%4]
			p.line(xx, yy, ex, ey, ink)
		}
	}
	// The woven ridge cap follows the crown; snow catches on its upper edge.
	for j := 0; j <= ridgeRight-ridgeLeft; j++ {
		u := float64(j) / float64(ridgeRight-ridgeLeft)
		rx, ry := surface(u, 0)
		p.line(rx, ry-1, rx-1, ry+2, 0x887045)
		if j%5 < 3 {
			p.box(rx, ry-1, 1, 1, snow)
		}
	}
	for j := 0; j < 12; j++ {
		u := float64(j) / 12
		a, b := surface(u, .14)
		c, d := surface(u+.04, .20)
		e, f := surface(u+.08, .14)
		p.line(a, b, c, d, 0x846a46)
		p.line(c, d, e, f, 0x846a46)
	}
	// Two stones sit immediately outside the sheltered, central doorway.
	p.oval(x-13, 88, 5, 2, 0x95978b)
	p.oval(x-19, 92, 4, 2, 0xa9ada4)
}
