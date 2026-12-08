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
	{36, 12, 37, 35, []opening{
		{0, 21, 9, 28, 57, "conservatory", false},
		{0, 62, 29, 10, 50, "lancet", false}, {0, 75, 29, 10, 50, "lancet", false}, {0, 87, 29, 10, 50, "lancet", false},
		{1, 49, 0, 49, 72, "lancet", true}, {1, 50, 94, 17, 17, "round", false},
	}},
	{33, 12, 33, 27, []opening{
		{0, 18, 24, 25, 41, "casement", false}, {0, 51, 0, 24, 71, "square", true}, {0, 83, 24, 23, 41, "casement", false},
		{1, 49, 25, 45, 43, "casement", false}, {1, 50, 107, 26, 35, "casement", false},
	}},
	{35, 3, 36, 67, []opening{{0, 72, 0, 33, 36, "lancet", true}, {1, 31, 21, 28, 15, "slit", false}}},
	{32, 9, 33, 41, []opening{{0, 53, 0, 41, 57, "arch", true}, {0, 17, 26, 17, 19, "round", false}, {1, 54, 20, 39, 30, "round", false}}},
	{26, 11, 30, 33, []opening{{0, 26, 0, 25, 70, "arch", true}, {0, 72, 24, 27, 48, "arch", false}, {1, 47, 26, 38, 46, "arch", false}}},
	{30, 8, 32, 31, []opening{{0, 40, 26, 52, 37, "square", false}, {1, 51, 0, 38, 67, "square", true}}},
	{39, 22, 42, 33, []opening{{0, 50, 1, 39, 76, "round", true}, {0, 16, 25, 17, 30, "round", false}, {0, 84, 25, 17, 30, "round", false}}},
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
		if face == 1 {
			return 1 + .64*(1-math.Abs(2*u-1))
		}
		return 1 + max(0., .39*(1-math.Abs((u-.73)/.27)))
	case 1:
		if face == 1 {
			return 1 + 1.03*(1-math.Abs(2*u-1))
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
		return .60 + .40*math.Sin(math.Pi*u) + .11*math.Sin(2*math.Pi*u)*math.Sin(2*math.Pi*u)
	}
	return 1
}

func (p painter) wall(house, face, x0, y0, x1, y1, rise int, inside bool, t, doorOpen int) {
	model := homes[house]
	apertureRise := float64(rise)
	if house == 6 && face == 0 {
		// Round joinery keeps its proportions as the wall gets taller inside.
		apertureRise = float64(model.rise*(x1-x0)) / float64(model.left+model.corner)
	}
	for x := x0; x < x1; x++ {
		u := float64(x-x0) / float64(x1-x0)
		base := y0 + (y1-y0)*(x-x0)/(x1-x0)
		top := int(math.Round(float64(rise) * wallProfile(house, face, u)))
		for k := 0; k <= top; k++ {
			z := float64(k) * 100 / apertureRise
			c := walls[house]
			if face == 1 {
				c = (c&0xfefefe)>>1 + (c&0xfcfcfc)>>2
			}
			outline := k == top || k == 0 || x == x0 || x == x1-1
			switch house {
			case 0:
				row := k / 4
				col := (x - x0 + row%2*4) / 9
				v := [4]int{0x969b98, 0xa4a7a0, 0x8d9391, 0xb0b0a6}[(row*3+col*7)%4]
				if face == 1 {
					v = (v&0xfefefe)>>1 + (v&0xfcfcfc)>>2
				}
				c = v
				if k%4 == 0 || (x-x0+row%2*4)%9 == 0 {
					c = 0x696e70
				}
			case 4:
				if k%7 == 0 || (x+(k/7%2)*6)%13 == 0 {
					c = umber
				}
			case 1:
				c = 0xcdbd9c
				if face == 1 {
					c = 0xb6a485
				}
				switch {
				case k < 5:
					c = 0x838175
					if k == 0 || (x+k/3*4)%8 == 0 {
						c = 0x565a54
					}
				case k == 5 || k == 6 || x-x0 < 2 || x1-x < 3 || k == rise-2 || face == 0 && (u > .34 && u < .39 || u > .66 && u < .71):
					c = 0x634b3b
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
				if face == 1 && !inside {
					c = winterTurf(x-x0+model.corner, base-k)
				} else {
					// Plaster, structural posts and the bowed lintel are the same
					// finish on either side of the entrance. Moss climbs the earth wall.
					c = 0xbc9b71
					if k >= top-3 || (u > .27 && u < .30) || (u > .70 && u < .73) {
						c = 0x68513d
					}
					if inside && face == 1 {
						c = 0xa18e6f
						if k > top-6 || (x*3+k/3)%23 < 6 {
							c = sodColor(x, k)
						}
					}
				}
			}
			if k == top && !inside && house != 6 {
				c = snow
			}
			for _, o := range model.openings {
				if o.face != face {
					continue
				}
				if house == 6 && o.contains(u*100, z, -4) && !o.contains(u*100, z, 0) {
					c = sodArchStone(o, u*100, z)
					outline = true
					break
				}
				if !o.contains(u*100, z, 0) {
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
				if o.shape == "casement" && (math.Abs(u*100-float64(o.center)) < 2 || math.Abs(z-float64(o.sill)-float64(o.height)*.55) < 2) {
					c = 0x5b493b
					outline = true
				}
				if house == 6 && !outline {
					if o.door {
						c = 0x397667
						if (x-x0)%4 == 0 {
							c = 0x2d6157
						}
						if math.Abs(u*100-float64(o.center)) < 2 && math.Abs(z-float64(o.height)*.50) < 4 {
							c = 0xc6a464
						}
					} else if math.Abs(u*100-float64(o.center)) < 1.4 || math.Abs(z-float64(o.sill)-float64(o.height)*.5) < 2 {
						c = 0x495347
						outline = true
					}
				}
				if !o.door && o.shape != "round" && o.width >= 26 && math.Abs(u*100-float64(o.center)) < 1.9 {
					c = wood
					if house == 0 {
						c = 0x707771
					}
					outline = true
				}
				if o.door && doorOpen > 0 && !outline {
					// Project the leaf toward its hinge within the original aperture.
					hinge := float64(o.center) - float64(o.width)/2
					leafU := hinge + (u*100-hinge)/(1-.93*float64(doorOpen)/100)
					if !o.contains(leafU, z, 1) {
						c = 0x28394b
						if k < 4 {
							c = frost
						} else if k < 8+(x*7)%5 {
							c = pine
						}
						if (x*3+k*7+t)%61 == 0 {
							c = snow
							outline = true
						}
					} else {
						c = wood
						if house == 6 {
							c = 0x397667
						}
						if int(leafU-hinge)%7 < 2 {
							c = umber
						}
						if math.Abs(leafU-float64(o.center+o.width/4)) < 3 && math.Abs(z-float64(o.height)*.46) < 3 {
							c = honey
						}
					}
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
	if house == 0 && face == 0 && inside {
		for _, o := range model.openings {
			if o.shape == "conservatory" {
				p.sunNook(o, x0, y0, x1, y1, rise, inside)
			}
		}
	}
}
func (p painter) exterior(h, x, t int) {
	m := homes[h]
	p.oval(x, 88, m.left+1, 6, 0x819cab)
	if h == 0 {
		p.follyRoof(x, m)
	}
	if h == 6 {
		p.sodBank(x)
	}
	p.wall(h, 0, x-m.left, 81, x+m.corner, 89, m.rise, false, 0, 0)
	p.wall(h, 1, x+m.corner, 89, x+m.right, 80, m.rise, false, 0, 0)
	switch h {
	case 0:
		for _, pier := range follyPiers {
			p.buttress(x+pier.x, pier.y, pier.rise)
		}
		for _, o := range m.openings {
			if o.shape == "conservatory" {
				p.sunNook(o, x-m.left, 81, x+m.corner, 89, m.rise, false)
			}
		}
	case 6:
		p.sodEaves(x, m)
	case 1:
		p.thatchRoof(x, m)
	case 4, 5:
		l, r, c := x-m.left-3, x+m.right+3, x+m.corner
		y := 81 - m.rise
		p.poly(shadow, l, y, c, y+8, r, y-1, r-9, y-15, l+12, y-18)
		p.poly(snow, l, y, l+12, y-18, r-9, y-15, c, y+8)
	}
	flue := chimneys[h]
	cx := x + flue.offset
	p.box(cx-flue.width/2, flue.top, flue.width, flue.height, flue.color)
	if h == 1 || h == 6 {
		for k := 3; k < flue.height; k += 4 {
			p.line(cx-2, flue.top+k, cx+2, flue.top+k, 0x65685e)
			p.box(cx-1+k%3, flue.top+k-2, 1, 2, 0x727469)
		}
	}
	if flue.width > 3 && h != 6 {
		p.line(cx-flue.width/2-1, flue.top, cx+flue.width/2+1, flue.top, snow)
	}
	p.box(cx-1, flue.top, 2, 1, shadow)
	p.smoke(cx, flue.top, t)
}

// The earthen pyramid vents directly through the peak. Other roofs carry a
// short chimney with its base set into the corresponding roof surface.
var chimneys = [...]struct{ offset, top, width, height, color int }{
	{-26, 13, 5, 15, 0x858985}, {-14, 18, 6, 15, 0x929286}, {3, 22, 3, 2, wood},
	{-8, 38, 3, 12, 0xb78b6d}, {20, 27, 5, 11, 0x98594c}, {-16, 28, 4, 14, shadow}, {-14, 30, 5, 15, 0x7b7d74},
}

func (p painter) smoke(x, y, t int) {
	ink := p.ink(0xd1c8c2)
	for z := 1; z <= 24; z++ {
		u := float64(z) / 24
		bend := math.Sin(float64(z)*.38 - float64(t)*.22)
		center := float64(x) + 15*u*u + u*2*bend
		radius := 1.2 + u*(3.5+.9*bend)
		for px := int(center - radius); px <= int(center+radius); px++ {
			alpha := (1 - u) * (.25 + .48*(1-math.Abs(float64(px)-center)/radius))
			if alpha <= 0 {
				continue
			}
			pixel := p.RGBAAt(px, y-z)
			pixel.R = uint8(float64(pixel.R)*(1-alpha) + float64(ink.R)*alpha)
			pixel.G = uint8(float64(pixel.G)*(1-alpha) + float64(ink.G)*alpha)
			pixel.B = uint8(float64(pixel.B)*(1-alpha) + float64(ink.B)*alpha)
			p.SetRGBA(px, y-z, pixel)
		}
	}
}
