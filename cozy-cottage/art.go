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
	lo, hi := xy[1], xy[1]
	for i := 1; i < len(xy); i += 2 {
		lo = min(lo, xy[i])
		hi = max(hi, xy[i])
	}
	var hits [16]int
	for y := max(p.Rect.Min.Y, lo); y <= min(p.Rect.Max.Y-1, hi); y++ {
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

var walls = [...]int{0x989c99, 0xcda873, 0xbe805e, 0xd7aa88, 0xb16b5a, 0xa7805d, 0x8d9174}

func (p painter) forest(t int) {
	r := p.Rect
	p.box(r.Min.X, r.Min.Y, r.Dx(), r.Dy(), night)
	p.box(r.Min.X, 75, r.Dx(), max(1, r.Max.Y-75), frost)
	p.oval(119, 12, 7, 7, cream)
	for offset := -Width; offset <= Width; offset += Width {
		for i := 0; i < 48; i++ {
			p.box(offset+(13+i*31)%Width, (i*7)%154-116, 1, 1, snow)
		}
		p.poly(0x39425d, offset, 50, offset+34, 21, offset+60, 36, offset+94, 18, offset+Width, 50, offset+Width, 90, offset, 90)
		p.poly(frost, offset, 76, offset+48, 58, offset+112, 69, offset+Width, 76, offset+Width, 91, offset, 91)
		for i := 0; i < 13; i++ {
			p.tree(offset+(i*31+8)%Width, 63+i%4*4, 23+i%5*3, pine)
		}
		for i := 0; i < 80; i++ {
			x := offset + (i*37+t*2)%Width
			y := (i*23+t)%384 - 128
			p.line(x, y, x+2, y+1, snow)
		}
	}
	p.poly(snow, -Width, 256, 72, 77, 92, 72, 85, 85, -45, 256)
}
func (p painter) person(s State, x, y, k, face int, mug, sitting bool, lift int) {
	skin := [...]int{0xf4c6a1, 0xdfa17e, 0xbb805f, 0x98644c, 0x754938}[s.Skin]
	hair := hairColors[s.Hair].rgb
	coat := [...]int{0xa1525a, 0x458381, 0xb78641, 0x756794, 0x44658a}[s.Coat]
	b := func(a, b, w, h, c int) { p.box(x+a*k, y+b*k, w*k, h*k, c) }
	if sitting {
		dx := 2
		if face >= 2 {
			dx = -2
		}
		b(-4+dx, -5, 4, 3, 0x4c4d65)
		b(1+dx, -5, 4, 3, 0x4c4d65)
		b(-4+dx*2, -3, 3, 2, shadow)
		b(1+dx*2, -3, 3, 2, shadow)
	} else {
		stride := 0
		if s.Scene == ForestWalk || (s.Scene == Visit && s.Explore%(ExploreCycle/5) < 140) {
			stride = (s.Explore / 10) % 2
		}
		b(-4, -5, 3, 4, 0x4c4d65)
		b(2, -5, 3, 4, 0x4c4d65)
		b(-4-stride, -3, 3, 3, shadow)
		b(2+stride, -3, 3, 3, shadow)
	}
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
	b(-5, -17, 2, 4, hair)
	switch s.HairStyle {
	case 1: // Chin-length bob, tucked behind the cheek.
		b(-6, -19, 3, 8, hair)
		b(-5, -12, 3, 1, hair)
		b(3, -19, 2, 4, hair)
	case 2:
		for _, curl := range [][2]int{{-6, -19}, {-5, -22}, {-2, -23}, {1, -22}, {4, -20}, {-6, -16}} {
			b(curl[0], curl[1], 3, 3, hair)
		}
	case 3:
		b(-7, -22, 4, 4, hair)
		b(-8, -21, 6, 2, hair)
		b(-5, -19, 2, 1, honey)
	case 4:
		for i := 0; i < 4; i++ {
			b(-6+i%2, -17+i*2, 3, 3, hair)
		}
		b(-5, -9, 2, 1, honey)
	}
	b(-5, -12, 10, 2, honey)
	b(1, -11, 2, 4, honey)
	if face != 1 && face != 2 {
		eye := 2
		if face == 3 {
			eye = -2
		}
		b(eye, -16, 1, 1, eyes[s.EyeColor].rgb)
		b(eye-1, -14, 2, 1, 0xc18272)
	} else {
		b(-4, -18, 8, 5, hair)
	}
	if mug {
		side := 3
		if face >= 2 {
			side = -7
		}
		cup := [...]int{cream, 0xb95e40, 0x8db896, 0x82a5bd}[s.Recipe]
		if s.Recipe == 1 {
			b(side-1, -8-lift, 7, 2, cup)
			b(side, -6-lift, 5, 2, cup)
			b(side+4, -10-lift, 1, 3, cream)
		} else {
			b(side, -8-lift, 5, 4, cup)
		}
		b(side+1, -9-lift, 3, 1, [...]int{umber, 0xe4a24a, 0xb9984d, 0x48332e}[s.Recipe])
	}
}

var seats = [...]image.Point{{61, 82}, {43, 85}, {83, 81}, {70, 98}, {94, 88}, {53, 97}}

func (p painter) room(s State, t int) {
	p.poly(shadow, 13, 74, 72, 45, 132, 74, 132, 79, 72, 116, 13, 79)
	p.poly(umber, 13, 74, 72, 44, 132, 74, 72, 111)
	// The original wall rise was 33 pixels. Keep the furnishings at their original scale.
	p.wall(s.House, 0, 13, 74, 72, 44, 50, true, t, s.doorOpening())
	p.wall(s.House, 1, 72, 44, 132, 74, 50, true, t, s.doorOpening())
	if s.FairyLights {
		p.fairyLights(s.House)
	}
	for i := 1; i < 6; i++ {
		p.line(13+10*i, 74-5*i, 72+10*i, 110-6*i, wood)
	}
	p.furnishing(s, 3, t)
	at, face, sit := s.resident()
	layers := []int{2, 1, 0, 4}
	const radioLayer = 7
	const shelfLayer = 8
	if s.Bookshelf {
		layers = append(layers, shelfLayer)
	}
	if s.Radio {
		layers = append(layers, radioLayer)
	}
	cat := s.catPosition()
	dog, dogDir, dogRest := dogSpot(t)
	crossing := s.Doorway != 0 && s.doorProgress() >= openDoor+20
	if s.Doorway != 0 {
		dogAt, _, _ := dogSpot(0)
		pos, face := s.walkToDoor(dogAt)
		dog = pos.Add(image.Pt(2, 2))
		dogDir = 1
		if face == 3 {
			dogDir = -1
		}
		dogRest = false
	}
	if s.Cat {
		layers = append(layers, 5)
	}
	if s.Dog {
		layers = append(layers, 6)
	}
	depth := func(i int) int {
		if i == shelfLayer {
			return s.Location(ShelfItem).Y
		}
		if i == radioLayer {
			return s.Location(RadioItem).Y
		}
		if i == 5 {
			if s.Feline.Mode == catOnLap || s.Feline.Mode == catJumping {
				return at.Y + 8
			}
			if s.Feline.Bed && (s.Feline.Mode == catNapping || s.Feline.Mode == toNap && cat == s.napSpot()) {
				return max(cat.Y, s.Location(1).Y+1)
			}
			return cat.Y
		}
		if i == 6 {
			return dog.Y
		}
		if i == 4 {
			if sit {
				return at.Y + 7
			}
			return at.Y
		}
		return s.Location(i).Y
	}
	// Stable painter order keeps the resident behind objects nearer the camera.
	for i := 1; i < len(layers); i++ {
		for j := i; j > 0 && depth(layers[j]) < depth(layers[j-1]); j-- {
			layers[j], layers[j-1] = layers[j-1], layers[j]
		}
	}
	for _, i := range layers {
		if i == shelfLayer {
			p.bookshelf(s)
			continue
		}
		if i == radioLayer {
			p.furnishing(s, RadioItem, t)
			continue
		}
		if i == 5 {
			p.cat(s, cat, t)
			continue
		}
		if i == 6 {
			if crossing {
				continue
			}
			p.dog(dog, dogDir, t, dogRest)
			continue
		}
		if i != 4 {
			p.furnishing(s, i, t)
			continue
		}
		if crossing {
			continue
		}
		lift := 0
		mug := s.Reading == 0 && s.Scene == Home && s.Ritual >= BrewEnd
		if mug && sit && t%30 < 5 {
			lift = 4
		}
		p.person(s, at.X, at.Y, 1, face, mug, sit, lift)
		if s.hasBook() {
			p.heldBook(at, face, sit, t)
		}

	}
	p.firelight(s, t)
	if s.Cat && s.Feline.Cue > 0 {
		p.callBubble(at)
	}
	if s.Scene == Arrange {
		q := s.Location(s.Item)
		for _, dx := range []int{-1, 1} {
			p.line(q.X+dx*9, q.Y+2, q.X+dx*13, q.Y, honey)
			p.line(q.X+dx*13, q.Y, q.X+dx*9, q.Y-2, cream)
		}
	}
}

func (s State) resident() (image.Point, int, bool) {
	chair := s.Location(0).Add(image.Pt(0, -4))
	stove := s.Location(2).Add(image.Pt(-11, 5))
	if s.Scene != Visit {
		n := max(0, min(WalkEnd-BrewEnd, s.Ritual-BrewEnd))
		at := stove.Add(chair.Sub(stove).Mul(n).Div(WalkEnd - BrewEnd))
		if s.Reading != 0 {
			pos, face, sit := s.readingPose()
			if s.Doorway == 0 {
				return pos, face, sit
			}
			at = pos
		}
		if s.Doorway != 0 {
			at, face := s.walkToDoor(at)
			return at, face, false
		}
		if s.Ritual >= WalkEnd {
			return at, s.Facing, true
		}
		return at, 0, false
	}
	window, gaze := s.windowSpot()
	stops := [...]image.Point{{45, 87}, window, stove, s.Location(1).Add(image.Pt(2, -3)), chair}
	faces := [...]int{0, gaze, 1, 3, s.Facing}
	const segment = ExploreCycle / len(stops)
	i, n := s.Explore/segment, s.Explore%segment
	next := (i + 1) % len(stops)
	delta := stops[next].Sub(stops[i])
	if n < 140 {
		face := 0
		if delta.X < 0 {
			face = 3
		}
		at := stops[i].Add(delta.Mul(n).Div(140))
		at.Y -= n / 10 % 2
		return at, face, false
	}
	return stops[next], faces[next], next == 3 || next == 4
}

func (s State) windowSpot() (image.Point, int) {
	window := image.Pt(40, 68)
	gaze := 1
	for _, o := range homes[s.House].openings {
		if o.door {
			continue
		}
		if o.face == 0 {
			window = image.Pt(17+59*o.center/100, 78-30*o.center/100)
		} else {
			window = image.Pt(71+58*o.center/100, 50+30*o.center/100)
			gaze = 2
		}
		break
	}
	return window, gaze
}
func (p painter) furnishing(s State, item, t int) {
	// Translate the drawing origin while sharing the original pixel buffer.
	canvas := *p.RGBA
	canvas.Rect = canvas.Rect.Sub(s.Location(item).Sub(origins[item]))
	p.RGBA = &canvas
	switch item {
	case RadioItem:
		q := origins[item]
		x, y := q.X, q.Y
		p.oval(x, y, 8, 2, umber)
		p.line(x+4, y-9, x+7, y-16, cream)
		p.poly(wood, x-8, y-9, x+4, y-10, x+8, y-8, x-4, y-6)
		p.poly(umber, x+4, y-9, x+8, y-8, x+8, y-2, x+4, y)
		p.box(x-8, y-9, 13, 9, 0xa56e46)
		p.box(x-6, y-7, 6, 5, 0x594737)
		for j := 0; j < 3; j++ {
			p.box(x-6, y-7+2*j, 6, 1, 0xbf986d)
		}
		p.box(x+1, y-7, 3, 2, honey)
		p.box(x+2, y-4, 2, 2, cream)
	case 0:
		q := origins[0]
		x, y := q.X, q.Y
		p.oval(x, y, 10, 4, umber)
		back := 8
		if s.Facing >= 2 {
			back = -8
		}
		p.poly(0x965363, x+back-4, y-12, x+back+3, y-15, x+back+4, y-5, x+back-3, y-3)
		p.poly(0xc88382, x-9, y-6, x, y-10, x+9, y-6, x, y-2)
		p.box(x-7, y-3, 2, 4, umber)
		p.box(x+5, y-3, 2, 4, umber)
	case 1:
		// Cot with folded patchwork quilt and a pillow.
		p.poly(umber, 88, 65, 101, 58, 124, 70, 110, 80, 88, 70)
		p.poly(cream, 88, 64, 101, 57, 124, 69, 110, 76)
		p.poly(0x658988, 94, 67, 108, 60, 124, 69, 110, 76)
		p.line(103, 70, 116, 64, honey)
	case 2:
		// Iron stove, firebox and kettle beneath the chimney.
		flueTop := 46 - int(50*wallProfile(s.House, 0, 55./59.))
		p.box(67, flueTop, 4, 52-flueTop, shadow)
		p.box(64, 64, 3, 4, shadow)
		p.box(77, 63, 3, 4, shadow)
		p.box(62, 51, 20, 14, shadow)
		p.box(65, 55, 10, 7, umber)
		p.poly(0xe47f39, 65, 61, 67+t%2, 55+t%3, 70, 58, 72+t%2, 54+t%3, 75, 61)
		p.poly(0xffce74, 67, 61, 69, 58-t%2, 71, 60, 73, 57+t%2, 73, 61)
		p.box(68+t%4, 61, 3, 1, cream)
		p.oval(77, 48, 4, 4, shadow)
		p.oval(77, 48, 2, 2, walls[s.House])
		p.oval(76, 51, 6, 3, 0x586979)
		p.line(71, 51, 68, 48, shadow)
		if s.Scene == Home && s.Ritual < BrewEnd {
			switch s.Recipe {
			case 1:
				p.box(69, 47, 12, 5, 0x905840)
				p.oval(75, 47, 6, 2, honey)
				p.box(72, 46, 2, 1, leaf)
				p.line(79, 46, 81, 41, wood)
			case 2:
				p.oval(76, 50, 6, 3, 0x8ca879)
				p.line(71, 49, 68, 46, 0x8ca879)
				p.box(74, 46, 4, 1, cream)
			case 3:
				p.poly(0xabb8ae, 72, 43, 79, 43, 80, 47, 78, 48, 80, 52, 71, 52, 73, 48)
				p.box(75, 41, 2, 2, shadow)
				p.line(80, 45, 82, 48, shadow)
			}
		}
		if s.Scene == Home && s.Ritual < BrewEnd {
			p.line(71, 44, 69+t%3, 40, cream)
		}
	case 3:
		// A woven rug anchors the chair on the floor.
		p.poly(0x85515d, 34, 83, 60, 69, 94, 86, 68, 101)
		p.poly(0xc68570, 38, 83, 60, 71, 90, 86, 68, 98)
		p.poly(0x985e64, 42, 83, 60, 74, 85, 86, 68, 95)
		for i := 0; i < 8; i++ {
			p.line(35+i*4, 84+i*2, 33+i*4, 85+i*2, honey)
		}

	}
}
func Paint(dst *image.RGBA, s State, style, t int) {
	p := painter{dst, style}
	p.forest(t)
	switch s.Scene {
	case Dress, Wardrobe:
		p.oval(72, 109, 22, 5, 0x819cab)
		p.person(s, 72, 109, 4, 0, false, false, 0)
	case ForestWalk:
		if s.Doorway != 0 {
			s.Explore = s.doorProgress()
			p.room(s, t)
			return
		}
		shift := s.Explore / 3
		for i := -9; i < 16; i++ {
			x := i*28 - shift%(28*5)
			p.tree(x, 82+(i+20)%5*2, 28+(i+20)%5*3, pine)
		}
		p.poly(snow, -144, 120, 25, 94, 120, 87, 288, 80, 288, 95, 120, 97, 25, 106, -144, 147)
		for i := 0; i < 6; i++ {
			p.oval(63-i*6-shift%6, 101+i/2+i%2, 1, 1, frost)
		}
		if s.Dog {
			n := s.Explore / 3 % 48
			dx := n
			if n >= 24 {
				dx = 48 - n
			}
			d := 1
			if n > 24 {
				d = -1
			}
			p.dog(image.Pt(79+dx, 99-abs(4-s.Explore/4%9)), d, s.Explore/4, false)
		}
		p.person(s, 72, 100-s.Explore/10%2, 1, 0, false, false, 0)
	case Trail:
		offset := 0
		if s.Travel != 0 {
			dir := 1
			if s.Travel < 0 {
				dir = -1
			}
			offset = dir * (Steps - abs(s.Travel)) * Width / Steps
			p.exterior((s.House+dir+len(Names))%len(Names), 74+dir*Width-offset, t)
		}
		p.exterior(s.House, 74-offset, t)
		p.person(s, 46, 105-abs(s.Travel)/6%2, 1, 0, false, false, 0)
	default:
		if s.Panel() {
			s.Scene = Home
		}
		p.room(s, t)
	}
}
