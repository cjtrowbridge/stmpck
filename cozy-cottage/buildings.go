package cottage

import "math"

// Openings use wall coordinates: horizontal position along the face and
// elevation above its sloping baseline, both in hundredths of the face.
type opening struct {
	face, center, sill, width, height int
	shape                             string
	door                              bool
}
type building struct {
	left, corner, right, rise int
	openings                  []opening
}

var homes = [...]building{
	{22, 2, 18, 51, []opening{{0, 34, 34, 26, 45, "lancet", false}, {1, 54, 0, 48, 44, "lancet", true}}},
	{31, 9, 29, 28, []opening{{0, 25, 18, 31, 37, "square", false}, {0, 76, 0, 26, 66, "square", true}, {1, 53, 27, 33, 29, "square", false}}},
	{35, 3, 36, 67, []opening{{0, 72, 0, 33, 36, "lancet", true}, {1, 31, 21, 28, 15, "slit", false}}},
	{32, 9, 33, 41, []opening{{0, 53, 0, 41, 57, "arch", true}, {0, 17, 26, 17, 19, "round", false}, {1, 54, 20, 39, 30, "round", false}}},
	{26, 11, 30, 33, []opening{{0, 26, 0, 25, 70, "arch", true}, {0, 72, 24, 27, 48, "arch", false}, {1, 47, 26, 38, 46, "arch", false}}},
	{30, 8, 32, 31, []opening{{0, 40, 26, 52, 37, "square", false}, {1, 51, 0, 38, 67, "square", true}}},
	{37, 22, 35, 30, []opening{{0, 50, 0, 33, 67, "round", true}, {0, 17, 25, 18, 27, "round", false}, {0, 83, 25, 18, 27, "round", false}}},
}

func (o opening) contains(u, z, inset float64) bool {
	a := (u - float64(o.center)) / (float64(o.width)/2 - inset)
	b := (z - float64(o.sill) - inset) / (float64(o.height) - 2*inset)
	if math.Abs(a) > 1 || b < 0 || b > 1 {
		return false
	}
	switch o.shape {
	case "round":
		return a*a+(2*b-1)*(2*b-1) <= 1
	case "arch":
		return b < .64 || a*a+math.Pow((b-.64)/.36, 2) <= 1
	case "lancet":
		return b <= 1-.38*math.Abs(a)
	}
	return true
}

// The same profile bounds the wall and every opening cut into it in both views.
func wallProfile(house, face int, u float64) float64 {
	switch house {
	case 0:
		if int(u*8)%2 == 1 {
			return .90
		}
	case 2:
		if face == 0 {
			return u
		}
		return 1 - u
	case 3:
		return (.35 + .65*math.Sqrt(max(0., 1-math.Pow(2*u-1, 2)))) * [2]float64{1, .73}[face]
	case 6:
		if face == 1 {
			return .78*(1-u) + .14
		}
		return .80 + .20*math.Sin(math.Pi*u)
	}
	return 1
}

func (p painter) wall(house, face, x0, y0, x1, y1, rise int, inside bool, t int) {
	model := homes[house]
	for x := x0; x < x1; x++ {
		u := float64(x-x0) / float64(x1-x0)
		base := y0 + (y1-y0)*(x-x0)/(x1-x0)
		top := int(math.Round(float64(rise) * wallProfile(house, face, u)))
		for k := 0; k <= top; k++ {
			z := float64(k) * 100 / float64(rise)
			c := walls[house]
			if face == 1 {
				c = (c&0xfefefe)>>1 + (c&0xfcfcfc)>>2
			}
			outline := k == top || k == 0 || x == x0 || x == x1-1
			switch house {
			case 0, 4:
				if k%7 == 0 || (x+(k/7%2)*6)%13 == 0 {
					c = umber
				}
			case 1:
				if (x-x0)%15 == 0 || k == top-2 {
					c = wood
				}
			case 2:
				if k%9 < 2 {
					c = honey
				}
			case 3:
				if k%6 == 0 {
					c = wood
				}
			case 5:
				if k%6 == 0 {
					c = umber
				} else if k%6 == 5 {
					c = honey
				}
			case 6:
				if k > top-4 || inside && (x*3+k/3)%19 < 4 {
					c = leaf
				}
			}
			if k == top && !inside {
				c = snow
			}
			for _, o := range model.openings {
				if o.face != face || !o.contains(u*100, z, 0) {
					continue
				}
				// Reveals replace masonry in the aperture, including its jambs.
				outline = !o.contains(u*100, z, 2)
				switch {
				case outline:
					c = shadow
				case o.door:
					c = wood
					if (x-x0)%5 == 0 {
						c = umber
					}
					if math.Abs(u*100-float64(o.center+o.width/4)) < 2 && math.Abs(z-float64(o.height)*.46) < 3 {
						c = honey
					}
				case inside:
					c = 0x34465c
					if z < float64(o.sill)+float64(o.height)*(.29+.20*math.Sin(u*58)) {
						c = pine
					}
					if (x*3+k*7+t)%37 == 0 {
						c = snow
					}
				default:
					c = cream
				}
				if !o.door && o.shape != "round" && o.width >= 26 && math.Abs(u*100-float64(o.center)) < 1.9 {
					c = wood
					outline = true
				}
				break
			}
			if p.style == 0 {
				if outline {
					c = snow
				} else {
					c = night
				}
			}
			p.SetRGBA(x, base-k, p.ink(c))
		}
	}
}
func (p painter) exterior(h, x int) {
	m := homes[h]
	p.oval(x, 88, m.left+1, 6, 0x819cab)
	p.wall(h, 0, x-m.left, 81, x+m.corner, 89, m.rise, false, 0)
	p.wall(h, 1, x+m.corner, 89, x+m.right, 80, m.rise, false, 0)
	switch h {
	case 1, 4, 5:
		l, r, c := x-m.left-3, x+m.right+3, x+m.corner
		y := 81 - m.rise
		p.poly(shadow, l, y, c, y+8, r, y-1, r-9, y-15, l+12, y-18)
		p.poly(snow, l, y, l+12, y-18, r-9, y-15, c, y+8)
		if h == 1 {
			p.poly(0xb49159, l, y-1, c, y+7, r, y-2, r, y+1, c, y+10, l, y+2)
		}
		if h == 4 {
			p.box(r-13, y-21, 5, 10, umber)
			p.box(r-14, y-21, 7, 2, snow)
		}
	case 2:
		tip := x + m.corner
		p.box(tip-1, 89-m.rise, 3, 2, shadow)
		p.line(tip, 20, tip-6, 16, frost)
		p.line(tip-6, 16, tip-12, 15, frost)
	}
}
