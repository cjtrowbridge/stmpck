package app

import (
	"fmt"
	"image/color"
	"math"

	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func (g *Game) boardChoice(i int) (x, y, w, h float64) {
	cols := 2
	if g.width > g.height {
		cols = 4
	}
	rows := 8 / cols
	w = float64(g.width-12) / float64(cols)
	h = float64(g.height-menu.Header-8) / float64(rows)
	x = 8 + float64(i%cols)*w
	if i/cols == rows-1 {
		x += w / 2
	}
	return x, menu.Header + 4 + float64(i/cols)*h, w - 5, h - 5
}

func (g *Game) drawBoards(dst *ebiten.Image, p palette) {
	for i, name := range play.Boards {
		x, y, w, h := g.boardChoice(i)
		rect(dst, x, y, w, h, p.panel)
		if g.option == i {
			vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(h), 2, p.a, true)
		}
		b := play.NewPachinko(i)
		r := math.Min(w-10, (h-27)/1.3)
		if r > 12 {
			g.drawPachinko(dst, &b, x+(w-r)/2, y+4, r, r*1.3, p, false)
		}
		centered(dst, name, x+w/2, y+h-13, p.ink)
	}
}

var sceneColors = [7][3]uint32{
	{0x103633, 0x56c691, 0xff938a}, {0x103648, 0x78ce43, 0xffcf54}, {0x371949, 0xef4884, 0xffdb54},
	{0x142445, 0x5982d0, 0xffb34b}, {0x072346, 0x1cc3bd, 0xff7199}, {0x362642, 0xc67851, 0xffdf71}, {0x241746, 0x44c599, 0xff834b},
}

// The diorama and ball paths share a 100 by 130 coordinate system.
func (g *Game) drawPachinko(dst *ebiten.Image, b *play.Pachinko, x, y, w, h float64, p palette, active bool) {
	s := math.Min(w/100, h/130)
	x += (w - 100*s) / 2
	y += (h - 130*s) / 2
	colors := sceneColors[b.Board]
	bg, body, trim := rgb(colors[0]), rgb(colors[1]), rgb(colors[2])
	wire := g.Theme == menu.Wireframe
	if wire {
		bg, body, trim = p.background, p.muted, p.ink
	}
	ink := rgb(0xfff9da)
	if wire {
		ink = p.ink
	}
	box := func(a, d, width, height float64, c color.RGBA) { rect(dst, x+a*s, y+d*s, width*s, height*s, c) }
	disk := func(a, d, r float64, c color.RGBA) { dot(dst, x+a*s, y+d*s, r*s, c) }
	stroke := func(a, d, u, v, r float64, c color.RGBA) { line(dst, x+a*s, y+d*s, x+u*s, y+v*s, r*s, c) }
	ring := func(a, d, r, t float64, c color.RGBA) {
		vector.StrokeCircle(dst, float32(x+a*s), float32(y+d*s), float32(r*s), float32(t*s), c, true)
	}
	box(0, 0, 100, 130, bg)
	if g.Theme >= menu.Vivid {
		for i := range 42 {
			disk(float64(3+i*37%94), float64(9+i*29%108), .48, trim)
		}
	}
	eyes := func(a, d, r float64) {
		for _, side := range []float64{-1, 1} {
			cx := a + side*r*1.1
			disk(cx, d, r*1.23, body)
			disk(cx, d, r, ink)
			dx, dy := 0., .3*r
			if len(b.Balls) > 0 && g.Autoplay() {
				ball := b.Balls[0]
				theta := math.Atan2(ball.Y-d, ball.X-cx)
				dx, dy = .5*r*math.Cos(theta), .5*r*math.Sin(theta)
			}
			disk(cx+dx, d+dy, r*.48, bg)
			disk(cx+dx-r*.14, d+dy-r*.14, r*.13, ink)
		}
	}
	wheel := func(cx, cy, r, angle float64) {
		ring(cx, cy, r, 1, trim)
		for j := range 8 {
			a := angle + float64(j)*math.Pi/4
			u, v := cx+r*math.Cos(a), cy+r*math.Sin(a)
			stroke(cx, cy, u, v, .7, body)
			disk(u, v, 2.1, trim)
		}
		disk(cx, cy, 3, ink)
		disk(cx, cy, 1.5, body)
	}
	city := func(base float64) {
		for i := range 12 {
			u, height := float64(3+8*i), float64(5+(i*13)%16)
			box(u, base-height, 6, height, body)
			for j := 3.; j < height; j += 4 {
				box(u+1, base-j, 1.6, 1.4, trim)
				box(u+4, base-j, 1.2, 1.4, bg)
			}
		}
	}
	train := func(cx, cy float64) {
		cx = max(10., min(90., cx))
		box(cx-9, cy-5, 18, 7, trim)
		for i := -6.; i <= 6; i += 4 {
			box(cx+i-1, cy-4, 2.6, 3, bg)
		}
		for _, dx := range []float64{-6, 6} {
			disk(cx+dx, cy+2, 1.8, ink)
			disk(cx+dx, cy+2, .85, bg)
		}
	}
	switch b.Board {
	case 0:
		for j := range 5 {
			cx := float64(10 + j*20)
			cy := float64(85 - 12*(j%2))
			stroke(cx, 112, cx, cy, 1.2, body)
			for k := range 3 {
				disk(cx+float64(2*(k%2)-1)*3, cy+7+float64(k)*5, 3, body)
			}
			r := 2.5
			if b.Cups[j] > 0 {
				r = 5
			}
			for i := range 6 {
				a := float64(i) * math.Pi / 3
				disk(cx+r*math.Cos(a), cy+r*math.Sin(a), r*.82, trim)
			}
			disk(cx, cy, r, ink)
		}
	case 1:
		for _, cx := range []float64{21, 79} {
			disk(cx, 41, 16, body)
			eyes(cx, 30, 7)
			stroke(cx-7, 42, cx, 45, 1.3, bg)
			stroke(cx, 45, cx+7, 42, 1.3, bg)
			disk(cx-10, 40, 2, trim)
			disk(cx+10, 40, 2, trim)
			for j := range 3 {
				stroke(cx-14, 55+float64(j)*9, cx+14, 55+float64(j)*9, .65, body)
			}
		}
		for j := range 4 {
			cx := float64(13 + j*24)
			tilt := float64(1 - 2*(b.Switch+j)%4)
			stroke(cx-10, 52-tilt, cx+10, 52+tilt, 3, trim)
		}
	case 2:
		stroke(28, 91, 50, 51, 3, body)
		stroke(72, 91, 50, 51, 3, body)
		wheel(50, 51, 29, b.Angle())
		stroke(50, 51, 50+13*math.Cos(b.Angle()), 51+13*math.Sin(b.Angle()), 2, ink)
		for j := range 8 {
			a := b.Angle() + float64(j)*math.Pi/4
			u, v := 50+29*math.Cos(a), 51+29*math.Sin(a)
			box(u-3, v+1, 6, 4, body)
			box(u-2, v+2, 4, 1.5, ink)
		}
		for j := range 5 {
			cx := float64(10 + j*20)
			stroke(cx-9, 93, cx, 83, 2, trim)
			stroke(cx, 83, cx+9, 93, 2, body)
		}
	case 3:
		disk(79, 21, 10, ink)
		disk(75, 18, 9, bg)
		city(49)
		for j := range 15 {
			box(float64(7*j), 50, 2, 7, body)
		}
		stroke(0, 50, 100, 50, 1, ink)
		stroke(0, 56, 100, 56, 1, ink)
		if b.Transit == 0 {
			train(50, 50)
		}
		for _, cx := range []float64{18, 82} {
			stroke(cx, 77, cx, 87, 2, body)
			disk(cx, 81, 4, body)
			if b.Switch == 1 && cx == 18 || b.Switch == 2 && cx == 82 {
				disk(cx, 81, 3, trim)
			}
		}
	case 4:
		for j := range 6 {
			cx := float64(10 + 16*j)
			for k := range 11 {
				disk(cx+4*math.Sin(float64(k+j)), 53+float64(k)*3.7, 4-.2*float64(k), body)
			}
		}
		disk(50, 40, 24, body)
		eyes(50, 31, 9)
		disk(50, 48, 8, bg)
		ring(50, 48, 8, 1.5, trim)
		for j := range 2 {
			cx := float64(18 + 64*j)
			disk(cx, 52, 8, trim)
			if b.Switch == j+1 {
				disk(cx, 52, 6, bg)
			}
			disk(cx, 52, 3, ink)
		}
	case 5:
		for _, cx := range []float64{23, 77} {
			wheel(cx, 45, 16, float64(b.Load)*.5)
		}
		stroke(50, 77, 50, 91, 3, body)
		tilt := float64(b.Load) * 3
		stroke(12, 85-tilt, 88, 85+tilt, 2.5, trim)
		for _, side := range []float64{-1, 1} {
			cx, cy := 50+side*36, 85+side*tilt
			stroke(cx, cy, cx-7, cy+9, .8, body)
			stroke(cx, cy, cx+7, cy+9, .8, body)
			box(cx-8, cy+8, 16, 3, trim)
			for n := 0; n < int(side)*b.Load; n++ {
				disk(cx, cy+6-float64(n)*3, 1.6, ink)
			}
		}
		for i := range 4 {
			disk(float64(41+6*i), 19, 6, ink)
		}
		box(45, 25, 10, 5, trim)
	case 6:
		city(44)
		stroke(1, 46, 99, 46, 1, trim)
		tram := 11.
		if b.Switch == 1 {
			tram += 78 * (1 - float64(b.Transit)/play.RideTicks)
		} else if b.Switch >= 2 {
			tram = 89
		}
		train(tram, 43)
		// Flippers, shell plates and the crystal passage below the bridge.
		for _, cx := range []float64{24, 65} {
			disk(cx, 100, 8, body)
			disk(cx-3, 106, 6, body)
			disk(cx, 67, 8, body)
			disk(cx-3, 61, 6, body)
		}
		disk(46, 83, 30, body)
		ring(46, 83, 27, 1, bg)
		for j := range 6 {
			a := float64(j) * math.Pi / 3
			u, v := 46+math.Cos(a)*17, 83+math.Sin(a)*17
			ring(u, v, 8, 1, bg)
		}
		disk(46, 83, 12, bg)
		for j := range 5 {
			cx := 36 + float64(5*j)
			stroke(cx, 91, cx, 86-float64(j%3)*3, 2.2, trim)
			disk(cx, 85-float64(j%3)*3, 1.5, ink)
		}
		disk(81, 78, 15, body)
		eyes(81, 72, 6)
		stroke(76, 82, 84, 84, 1, bg)
		stroke(84, 84, 90, 81, 1, bg)
		lift := 0.
		if b.Switch == 2 || b.Switch == 3 {
			lift = 11
		}
		stroke(12, 87, 46, 87-lift, 3, trim)
		stroke(54, 87-lift, 88, 87, 3, trim)
		if b.Switch == 4 {
			stroke(26, 93, 50, 76, 4, trim)
			stroke(50, 76, 64, 93, 4, trim)
			for i := range 9 {
				disk(float64(36+i*3), float64(57+i*7%15), 1.3, trim)
			}
		}
	}
	b.Pegs(func(u, v float64) {
		disk(u, v, 1.9, bg)
		disk(u, v, 1.3, ink)
		if s > 1.5 {
			disk(u, v, .65, bg)
		}
	})
	for i, total := range b.Cups {
		u := float64(i * 20)
		box(u+1, 119, 18, 10, body)
		box(u+2, 120, 16, 8, bg)
		if active && s > 1.4 {
			g.icon(dst, 3, i, x+(u+10)*s, y+116*s, 3.8*s, p)
			label := fmt.Sprint(total)
			if total >= 10000 {
				label = fmt.Sprintf("%dk", total/1000)
			}
			centered(dst, label, x+(u+10)*s, y+124*s, ink)
		} else {
			disk(u+10, 124, 2, trim)
		}
	}
	stroke(3, 5, 97, 5, 1, body)
	if len(b.Balls) < b.Limit() {
		target := 119.
		b.Pegs(func(u, v float64) {
			if dx := math.Abs(u - b.Aim); dx < 3.5 {
				target = math.Min(target, v-math.Sqrt(12.25-dx*dx))
			}
		})
		if active {
			for d := 10.; d < target; d += 3.5 {
				disk(b.Aim, d, .4, ink)
			}
			ring(b.Aim, target, 1.7, .5, ink)
		}
		disk(b.Aim, 5, 3.2, trim)
		disk(b.Aim, 5, 1.7, ink)
	}
	for _, ball := range b.Balls {
		if ball.Ride > 0 {
			if b.Board == 3 {
				train(ball.X, ball.Y+4)
			} else {
				ring(ball.X, ball.Y, 4.5, 1.3, trim)
			}
		}
		if g.Theme >= menu.Vivid && g.Autoplay() {
			for j := 4.; j > 0; j-- {
				disk(ball.X-ball.VX*j*.6, ball.Y-ball.VY*j*.6, 2.1-j*.39, trim)
			}
		}
		disk(ball.X, ball.Y, 3.1, bg)
		disk(ball.X, ball.Y, 2.5, ink)
		disk(ball.X, ball.Y, 1.8, trim)
		disk(ball.X-.65, ball.Y-.65, .8, ink)
	}
}
