package robinson

import (
	"image"
	"image/color"
	"math"
)

// PaintChart samples the simulation at the display resolution. Keep the
// simulation grid and saved stop coordinates independent of screen size.
func (s *Island) PaintChart(dst, relief *image.RGBA, style int) {
	side := dst.Rect.Dx()
	step := float64(IslandSize) / float64(side)

	for py := 0; py < side; py++ {
		y := float64(py) * step
		for px := 0; px < side; px++ {
			x := float64(px) * step

			h := shoreHash(s.Seed + uint32(px)*3571 + uint32(py)*93481)
			// Small irregularities break up contour edges without shifting routes.
			rough := noise(s.Seed, x*1.3, y*1.3)
			fx := max(0., min(IslandSize-1.01, x+.55*rough))
			fy := max(0., min(IslandSize-1.01, y+.5*rough))
			i, j := int(fx), int(fy)
			a, b := fx-float64(i), fy-float64(j)
			sample := func(dx, dy int) (pigment, float64, float64) {
				p := relief.RGBAAt(i+dx, j+dy)
				c := s.cells[(j+dy)*IslandSize+i+dx]
				z := float64(c.bed)
				if c.lake {
					z -= s.lowLake
				}
				wet := 0.
				if c.pond || c.river {
					wet = 1
				}
				return pigment{float64(p.R), float64(p.G), float64(p.B)}, z, wet
			}
			nw, z0, w0 := sample(0, 0)
			ne, z1, w1 := sample(1, 0)
			sw, z2, w2 := sample(0, 1)
			se, z3, w3 := sample(1, 1)
			water := (1-b)*(w0+(w1-w0)*a) + b*(w2+(w3-w2)*a)
			col := mix(mix(nw, ne, a), mix(sw, se, a), b)
			z := (1-b)*(z0+(z1-z0)*a) + b*(z2+(z3-z2)*a)
			c := s.cells[int(fy+.5)*IslandSize+int(fx+.5)]
			light := float64(int(h%11) - 5)
			switch {
			case z <= 0:
				col = seaColor(-z, rough)
			case c.lava:
				shade := rockFace(x, y, s.Seed) + 24*rough + 48*noise(s.Seed+17, x/7, y/6)
				if c.river {
					col = pigment{75, 154, 164}
					break
				}
				col = pigment{65 + shade, 66 + shade, 75 + shade}
				if math.Abs(noise(s.Seed, x/2, y/3)) < .048 {
					col = pigment{44, 46, 53}
				}
			case water > .4 && c.sand:
				col = pigment{60, 158, 166}
			case c.sand:
				col = mix(pigment{207, 166, 105}, pigment{249, 222, 160}, z/1.5)
			case water > .4 && c.pond:
				col = mix(pigment{53, 128, 153}, pigment{105, 202, 183}, .48+rough)
			case water > .4:
				col = pigment{68, 165, 167}
			case z < 1.1 && !c.lake && !c.crag && !c.lava:
				col = mix(pigment{251, 229, 169}, col, z*.55)
			case c.crag:
				light += rockFace(x, y, s.Seed)
			case c.growth > 0 && c.growth <= 200:
				// Break up the canopy with two scales of irregular sunlit foliage.
				light += 48*noise(s.Seed+9, x*.74, y*.74) + 28*rough
				if rough < -.28 {
					light -= 12
				}
			}
			channel := func(n float64) uint8 { return uint8(max(0., min(255., n+light))) }
			r, g, blue := channel(col.r), channel(col.g), channel(col.b)
			if style == 0 {
				l := uint8((int(r) + 2*int(g) + int(blue)) / 4)
				r, g, blue = l, l, l
			}
			dst.SetRGBA(px, py, color.RGBA{r, g, blue, 255})
		}
	}
}

func seaColor(depth, rough float64) pigment {
	d := depth + .25*rough
	if d < .22 {
		return pigment{213, 244, 218}
	}
	c := mix(pigment{72, 191, 177}, pigment{24, 91, 118}, d/5)
	c = mix(c, pigment{27, 77, 101}, (d-5)/6)
	if d < 8 && math.Abs(math.Mod(d, 1.6)-.7) < .075 {
		c = mix(c, pigment{164, 227, 208}, .23)
	}
	return c
}
func rockFace(x, y float64, seed uint32) float64 {
	// Fractures follow overlapping bands of weathered basalt.
	f := noise(seed+7, x/4, y/3)*2.8 + noise(seed+11, x/13, y/11)*3 + x*.09 + y*.04
	return 44*(f-math.Floor(f)-.5) + 32*noise(seed+2, x*.76, y*.48)
}

// Coast returns the outer surf edges across a strip of columns, or
// rows for side labels. Include shallow water and offshore rocks in the outline.
func (s *Island) Coast(first, last int, sideways bool) (near, far int) {
	near, far = IslandSize, -1
	land := func(u, v int) bool {
		if sideways {
			u, v = v, u
		}
		return s.cells[v*IslandSize+u].bed >= -1.6
	}
	for u := max(0, first); u <= min(last, IslandSize-1); u++ {
		for v := 0; v < near; v++ {
			if land(u, v) {
				near = v
				break
			}
		}
		for v := IslandSize - 1; v > far; v-- {
			if land(u, v) {
				far = v
				break
			}
		}
	}
	return
}
