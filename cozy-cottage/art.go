// The cottage diorama is painted on a small pixel canvas at integer coordinates.
package cottage

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
)

const Width, Height = 144, 128
const (
	night  = 0x1d233d
	pine   = 0x294346
	frost  = 0x93b6cb
	snow   = 0xcdd9de
	shadow = 0x373349
	umber  = 0x714b46
	wood   = 0xa86e52
	honey  = 0xe9ad72
	cream  = 0xffdfae
	leaf   = 0x718255
)

type painter struct {
	*image.RGBA
	style int
}

func (p painter) ink(v int) color.RGBA {
	r, g, b := v>>16, (v>>8)&255, v&255
	if p.style == 0 {
		l := (r*3 + g*5 + b*2) / 10
		return color.RGBA{uint8(l), uint8(l), uint8(l), 255}
	}
	if p.style == 2 {
		r = min(255, r*11/10)
		b = min(255, b*11/10)
	}
	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}
func (p painter) box(x, y, w, h, c int) {
	draw.Draw(p.RGBA, image.Rect(x, y, x+w, y+h), &image.Uniform{p.ink(c)}, image.Point{}, draw.Src)
}
func (p painter) line(x, y, a, b, c int) {
	n := max(1, max(abs(a-x), abs(b-y)))
	ink := p.ink(c)
	for i := 0; i <= n; i++ {
		p.SetRGBA(x+(a-x)*i/n, y+(b-y)*i/n, ink)
	}
}
func abs(i int) int {
	if i < 0 {
		return -i
	}
	return i
}
func (p painter) poly(c int, xy ...int) {
	lo, hi := Height, 0
	for i := 1; i < len(xy); i += 2 {
		lo = min(lo, xy[i])
		hi = max(hi, xy[i])
	}
	var hits [16]int
	for y := max(0, lo); y <= min(Height-1, hi); y++ {
		n := 0
		for i := 0; i < len(xy); i += 2 {
			j := (i + 2) % len(xy)
			a, b := xy[i+1], xy[j+1]
			if (a <= y && y < b) || (b <= y && y < a) {
				hits[n] = xy[i] + (xy[j]-xy[i])*(y-a)/(b-a)
				n++
			}
		}
		sort.Ints(hits[:n])
		for i := 0; i+1 < n; i += 2 {
			fill := c
			if p.style == 0 {
				fill = night
			}
			p.box(hits[i], y, hits[i+1]-hits[i]+1, 1, fill)
		}
	}
	if p.style == 0 {
		for i := 0; i < len(xy); i += 2 {
			j := (i + 2) % len(xy)
			p.line(xy[i], xy[i+1], xy[j], xy[j+1], snow)
		}
	}
}
func (p painter) oval(x, y, w, h, c int) {
	for i := -h; i <= h; i++ {
		r := int(float64(w) * math.Sqrt(max(0, 1-float64(i*i)/float64(h*h))))
		p.box(x-r, y+i, r*2+1, 1, c)
	}
}
func (p painter) tree(x, y, h, c int) {
	p.box(x-1, y-h/2, 3, h/2, umber)
	for i := 0; i < 3; i++ {
		top := y - h + i*h/5
		w := h * (i + 2) / 14
		p.poly(c, x, top, x+w, top+h/2, x-w, top+h/2)
		p.line(x, top, x-w/2, top+h/4, frost)
	}
}

var walls = [...]int{0x888098, 0xcda873, 0xbe805e, 0xd7aa88, 0xb16b5a, 0xa7805d, 0x8d9174}

func (p painter) forest(t int) {
	p.box(0, 0, Width, Height, night)
	p.oval(119, 12, 7, 7, cream)
	for i := 0; i < 19; i++ {
		x := (13 + i*31) % Width
		p.box(x, (i*7)%35, 1, 1, snow)
	}
	p.poly(0x39425d, 0, 50, 34, 21, 60, 36, 94, 18, 143, 43, 143, 90, 0, 90)
	p.poly(frost, 0, 76, 48, 58, 112, 69, 143, 57, 143, 128, 0, 128)
	for i := 0; i < 13; i++ {
		x := (i*31 + 8) % 150
		p.tree(x, 63+i%4*4, 23+i%5*3, pine)
	}
	p.poly(snow, 0, 124, 72, 77, 92, 72, 85, 85, 43, 128, 0, 128)
	for i := 0; i < 28; i++ {
		x := (i*37+t*2)%150 - 3
		y := (i*23 + t) % 124
		p.line(x, y, x+2, y+1, snow)
	}
}
func (p painter) exterior(h, x int) {
	c := walls[h]
	p.oval(x, 89, 33, 7, 0x819cab)
	switch h {
	case 0:
		// A stone folly with a high lancet window and a crenellated tower.
		p.poly(c, x-22, 81, x-22, 39, x+1, 30, x+1, 88)
		p.poly(0x68687b, x+1, 30, x+18, 38, x+18, 82, x+1, 88)
		for i := 0; i < 4; i++ {
			a := x - 22 + i*6
			b := 38 - i*2
			p.box(a, b-5, 4, 7, c)
			p.box(a, b-5, 4, 2, snow)
		}
		p.poly(cream, x-16, 60, x-16, 48, x-12, 41, x-8, 46, x-8, 57)
		p.line(x-12, 46, x-12, 58, shadow)
	case 2:
		p.poly(c, x, 24, x+36, 81, x+3, 91, x-31, 82)
		p.poly(wood, x, 24, x+36, 81, x+3, 91)
		for i := 1; i < 5; i++ {
			y := 26 + i*11
			p.line(x-i*6, y, x+i/2, y+i*2, honey)
		}
		p.line(x-1, 23, x-5, 18, frost)
		p.line(x-5, 18, x-12, 16, frost)
	case 3, 6:
		if h == 3 {
			p.oval(x+20, 73, 18, 16, c)
			p.oval(x-4, 72, 25, 27, c)
			p.line(x-8, 46, x-16, 49, snow)
		} else {
			p.oval(x, 81, 36, 20, leaf)
			p.oval(x, 69, 31, 10, snow)
			p.oval(x, 82, 11, 10, umber)
		}
	default:
		p.poly(c, x-26, 56, x+10, 60, x+10, 87, x-26, 80)
		p.poly(umber, x+10, 60, x+28, 50, x+28, 79, x+10, 87)
		if h == 5 || h == 4 {
			for i := 0; i < 5; i++ {
				p.line(x-26, 59+i*4, x+9, 63+i*4, umber)
				if h == 4 {
					for j := 0; j < 3; j++ {
						a := x - 24 + j*12 + i%2*5
						p.line(a, 60+i*4, a, 62+i*4, umber)
					}
				}
			}
		}
		top := 43
		if h == 0 {
			top = 25
		}
		p.poly(shadow, x-32, 57, x-14, top, x+16, top+4, x+32, 51, x+10, 65)
		p.poly(snow, x-32, 57, x-14, top, x+16, top+4, x+6, 60)
		if h == 1 {
			p.poly(0xb49159, x-32, 57, x+7, 61, x+31, 51, x+30, 56, x+10, 68, x-32, 61)
			for i := 0; i < 19; i++ {
				a := x - 31 + i*2
				b := 58 + i/3
				p.line(a, b, a-1, b+3, honey)
			}
		}
		if h == 4 || h == 5 {
			p.box(x+11, 39, 5, 10, umber)
		}
	}
	if h != 6 {
		p.box(x-4, 72, 8, 14, umber)
	}
	p.box(x+1, 79, 1, 2, honey)
	for _, dx := range []int{-16, 15} {
		p.box(x+dx-1, 70, 8, 8, shadow)
		p.box(x+dx, 71, 6, 5, cream)
		p.box(x+dx+3, 71, 1, 5, wood)
	}
}
func (p painter) person(s State, x, y, k, face int, mug bool, lift int) {
	skin := [...]int{0xf4c6a1, 0xdfa17e, 0xbb805f, 0x98644c, 0x754938}[s.Skin]
	hair := [...]int{0x45323a, 0x955735, 0xc59b65, 0x9992a0}[s.Hair]
	coat := [...]int{0xa1525a, 0x458381, 0xb78641, 0x756794, 0x44658a}[s.Coat]
	b := func(a, b, w, h, c int) { p.box(x+a*k, y+b*k, w*k, h*k, c) }
	b(-4, -5, 3, 4, 0x4c4d65)
	b(2, -5, 3, 4, 0x4c4d65)
	b(-4, -3, 3, 3, shadow)
	b(2, -3, 3, 3, shadow)
	b(-5, -12, 10, 10, coat)
	b(-6, -11, 2, 6, coat)
	b(5, -11, 2, 6, coat)
	b(-6, -6, 2, 2, skin)
	b(5, -6, 2, 2, skin)
	b(0, -7, 1, 1, honey)
	b(-4, -19, 8, 8, skin)
	b(-4, -21, 7, 2, hair)
	b(-5, -20, 10, 3, hair)
	b(2, -18, 2, 2, hair)
	b(-2, -17, 1, 2, hair)
	b(-5, -17, 2, 4+s.Hair, hair)
	b(-5, -12, 10, 2, honey)
	b(1, -11, 2, 4, honey)
	if face != 1 && face != 2 {
		eye := 2
		if face == 3 {
			eye = -2
		}
		b(eye, -16, 1, 1, shadow)
		b(eye-1, -14, 2, 1, 0xc18272)
	} else {
		b(-4, -18, 8, 5, hair)
	}
	if mug {
		side := 3
		if face >= 2 {
			side = -7
		}
		b(side, -8-lift, 5, 4, cream)
		b(side+1, -9-lift, 3, 1, umber)
	}
}

var seats = [...]image.Point{{61, 82}, {43, 85}, {83, 81}, {70, 98}, {94, 88}, {53, 97}}

func (p painter) room(s State, t int) {
	c := walls[s.House]
	p.poly(shadow, 13, 74, 72, 45, 132, 74, 132, 79, 72, 116, 13, 79)
	p.poly(umber, 13, 74, 72, 44, 132, 74, 72, 111)
	p.poly(c, 13, 74, 13, 41, 72, 11, 72, 44)
	p.poly(c, 72, 11, 132, 41, 132, 74, 72, 44)
	for i := 1; i < 6; i++ {
		p.line(13+10*i, 74-5*i, 72+10*i, 110-6*i, wood)
	}
	for i := 0; i < 5; i++ {
		y := 21 + i*6
		switch s.House {
		case 0, 2, 4, 5:
			p.line(73, y, 130, y+29, umber)
		case 6:
			for j := 0; j < 4; j++ {
				x := 78 + j*11
				p.oval(x, y+j*5, 3+i%2, 2, leaf)
			}
		case 1:
			p.line(80+i*10, 16+i*5, 80+i*10, 40+i*5, wood)
		case 3:
			p.oval(118, y+24, 4, 2, honey)
		}
	}
	// A woven rug anchors the chair on the floor.
	p.poly(0x85515d, 34, 83, 60, 69, 94, 86, 68, 101)
	p.poly(0xc68570, 38, 83, 60, 71, 90, 86, 68, 98)
	p.poly(0x985e64, 42, 83, 60, 74, 85, 86, 68, 95)
	for i := 0; i < 8; i++ {
		p.line(35+i*4, 84+i*2, 33+i*4, 85+i*2, honey)
	}
	p.line(13, 72, 72, 42, wood)
	p.line(72, 42, 132, 72, wood)
	p.poly(shadow, 25, 42, 51, 29, 51, 51, 25, 64)
	p.poly(0x34465c, 27, 43, 49, 32, 49, 50, 27, 61)
	p.poly(pine, 30, 57, 34, 45, 39, 53, 43, 40, 48, 49)
	for i := 0; i < 6; i++ {
		x := 28 + (i*7+t)%20
		p.box(x, 45-(x-28)/2+(i*3+t)%10, 1, 1, snow)
	}
	p.line(38, 38, 38, 56, wood)
	p.line(26, 52, 50, 40, wood)
	// Iron stove, firebox and kettle beneath the chimney.
	p.box(67, 18, 4, 34, shadow)
	p.box(64, 64, 3, 4, shadow)
	p.box(77, 63, 3, 4, shadow)
	p.box(62, 51, 20, 14, shadow)
	p.box(65, 55, 10, 7, umber)
	p.poly(honey, 66, 61, 69, 55, 71, 58, 74, 56, 74, 61)
	p.oval(77, 48, 4, 4, shadow)
	p.oval(77, 48, 2, 2, c)
	p.oval(76, 51, 6, 3, 0x586979)
	p.line(71, 51, 68, 48, shadow)
	// Cot with folded patchwork quilt and a pillow.
	p.poly(umber, 88, 65, 101, 58, 124, 70, 110, 80, 88, 70)
	p.poly(cream, 88, 64, 101, 57, 124, 69, 110, 76)
	p.poly(0x658988, 94, 67, 108, 60, 124, 69, 110, 76)
	p.line(103, 70, 116, 64, honey)
	q := seats[s.Chair]
	x, y := q.X, q.Y
	p.oval(x, y, 10, 4, umber)
	back := 8
	if s.Facing >= 2 {
		back = -8
	}
	drawBack := func() { p.poly(0x965363, x+back-4, y-12, x+back+3, y-15, x+back+4, y-5, x+back-3, y-3) }
	drawBack()
	p.poly(0xc88382, x-9, y-6, x, y-10, x+9, y-6, x, y-2)
	p.box(x-7, y-3, 2, 4, umber)
	p.box(x+5, y-3, 2, 4, umber)
	px, py, face := 43, 91, 0
	if s.Scene == Home {
		px, py = 59, 69
		if s.Ritual >= BrewEnd {
			n := min(WalkEnd-BrewEnd, s.Ritual-BrewEnd)
			px += (x - px) * n / (WalkEnd - BrewEnd)
			py += (y - 4 - py) * n / (WalkEnd - BrewEnd)
		}
		if s.Ritual >= WalkEnd {
			face = s.Facing
		}
	}
	lift := 0
	if s.Scene == Home && s.Ritual >= WalkEnd && t%30 < 5 {
		lift = 4
	}
	p.person(s, px, py, 1, face, s.Scene == Home && s.Ritual >= BrewEnd, lift)
	if s.Scene == Home && s.Ritual < BrewEnd {
		p.line(62, 57, 66+t%3, 54, honey)
		p.line(71, 44, 69+t%3, 40, cream)
	}
	if s.Scene == Home && s.Ritual >= WalkEnd && (face == 1 || face == 2) {
		drawBack()
	}
}
func Paint(dst *image.RGBA, s State, style, t int) {
	p := painter{dst, style}
	p.forest(t)
	switch s.Scene {
	case Dress:
		p.oval(72, 109, 22, 5, 0x819cab)
		p.person(s, 72, 109, 4, 0, false, 0)
	case Trail:
		offset := 0
		if s.Travel != 0 {
			dir := 1
			if s.Travel < 0 {
				dir = -1
			}
			offset = dir * (Steps - abs(s.Travel)) * Width / Steps
			p.exterior((s.House+dir+len(Names))%len(Names), 74+dir*Width-offset)
		}
		p.exterior(s.House, 74-offset)
		p.person(s, 46, 105-abs(s.Travel)/6%2, 1, 0, false, 0)
	default:
		p.room(s, t)
	}
}
