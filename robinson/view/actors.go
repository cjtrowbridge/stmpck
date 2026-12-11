package view

import (
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"math"
)

// The actor and wood layers share a 64-unit local frame. Pivots stay in that
// frame so a change to the shirt, boots or claws follows every activity.
func part(dst *ebiten.Image, id string, style int, x, y, size, px, py, angle, dx, dy, mirror, turn float64) {
	var op ebiten.DrawImageOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Translate(-px, -py)
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(px+dx-32, py+dy-32)
	op.GeoM.Scale(mirror, 1)
	op.GeoM.Rotate(turn)
	op.GeoM.Scale(size/64, size/64)
	op.GeoM.Translate(x, y)
	dst.DrawImage(landingSprite(id, style), &op)
}
func actorPosition(p robinson.ActorPose, x, y, cell float64, animate bool) (float64, float64) {
	if animate && (p.Action == robinson.Walking || p.Action == robinson.Scuttling) {
		d := (1 - p.Progress()) * cell
		switch p.Facing {
		case 0:
			y -= d
		case 1:
			x += d
		case 2:
			y += d
		case 3:
			x -= d
		}
	}
	return x, y
}
func castaway(dst *ebiten.Image, p robinson.ActorPose, x, y, cell float64, style int, animate bool) {
	x, y = actorPosition(p, x, y, cell, animate)
	t := p.Progress()
	if !animate {
		t = .46
	}
	wave := math.Sin(t * 2 * math.Pi)
	lift := math.Sin(t * math.Pi)
	stride, reach, bob := 0., 0., 0.
	mirror := 1.
	if p.Facing == 1 {
		mirror = -1
	}
	head, coat := "hat-front", "coat"
	switch p.Facing {
	case 1, 3:
		head = "hat-side"
	case 2:
		head = "hat-back"
		coat = "coat-back"
	}
	switch p.Action {
	case robinson.Walking:
		stride = wave * .48
		bob = -math.Abs(wave) * 2
	case robinson.Eating:
		reach = -1.9 * lift
		bob = lift
	case robinson.Working:
		reach = -1.1 * lift
		bob = lift * 4
	}
	size := cell * 1.24
	draw := func(id string, px, py, a, dx, dy float64) {
		part(dst, id, style, x, y, size, px, py, a, dx, dy, mirror, 0)
	}
	draw("boot", 31, 39, -stride, 7, 0)
	draw("sleeve", 22, 25, -stride*.6, 17, bob)
	draw("boot", 31, 39, stride, -3, 0)
	draw(coat, 31, 38, 0, 0, bob)
	draw(head, 31, 21, 0, 0, bob)
	draw("sleeve", 22, 25, stride*.6+reach, 0, bob)
	if p.Action == robinson.Eating || p.Action == robinson.Working {
		// Attach the carried object to the rotating hand.
		dx, dy := -4., 20.
		hx := 22 + dx*math.Cos(reach) - dy*math.Sin(reach)
		hy := 25 + dx*math.Sin(reach) + dy*math.Cos(reach)
		id := "fruit-hand"
		if p.Action == robinson.Working {
			id = "tool-hand"
		}
		draw(id, 31, 29, 0, hx-31, hy-29+bob)
	}
}
func crab(dst *ebiten.Image, p robinson.ActorPose, x, y, cell float64, style int, animate bool) {
	x, y = actorPosition(p, x, y, cell, animate)
	t := p.Progress()
	if !animate {
		t = .46
	}
	drawCrabBody(dst, p, x, y, cell, style, t)
}
func drawCrabBody(dst *ebiten.Image, p robinson.ActorPose, x, y, cell float64, style int, t float64) {
	turn := []float64{math.Pi, -math.Pi / 2, 0, math.Pi / 2}[p.Facing]
	stride, pinch, lunge := 0., 0., 0.
	switch p.Action {
	case robinson.Scuttling:
		stride = .32 * math.Sin(t*6*math.Pi)
	case robinson.Eating:
		pinch = .7 * (.5 - .5*math.Cos(t*4*math.Pi))
	case robinson.Striking:
		lunge = 9 * math.Sin(t*math.Pi)
		pinch = -.55 * math.Sin(t*2*math.Pi)
	}
	x += math.Sin(turn) * lunge * cell / 64
	y -= math.Cos(turn) * lunge * cell / 64
	for _, mirror := range [...]float64{-1, 1} {
		for j := 0; j < 4; j++ {
			sign := mirror
			if j%2 == 0 {
				sign = -sign
			}
			part(dst, "crab-leg", style, x, y, cell, 20, 29, float64(j-2)*-.15+sign*stride, 0, float64(j*4-3), mirror, turn)
		}
	}
	part(dst, "crab-shell", style, x, y, cell, 32, 32, 0, 0, 0, 1, turn)
	for _, mirror := range [...]float64{-1, 1} {
		part(dst, "pincer", style, x, y, cell, 20, 27, pinch, 0, 0, mirror, turn)
	}
	part(dst, "crab-eyes", style, x, y, cell, 32, 32, 0, 0, 0, 1, turn)
}

var woodParts = [10]string{}
var twigParts = [5]string{}

func init() {
	for i := range woodParts {
		woodParts[i] = fmt.Sprint("wood-", i)
	}
	for i := range twigParts {
		twigParts[i] = fmt.Sprint("twig-", i)
	}
}
func driftwood(dst *ebiten.Image, c *robinson.Camp, x, y, cell float64, left, first, cols, rows, style int, animate bool) {
	for i, p := range c.Wrack.Pieces {
		if p.State == robinson.Empty {
			continue
		}
		wx, wy, angle := c.PiecePosition(i, animate)
		wx -= float64(left)
		wy -= float64(first)
		if wx < -1 || wy < -1 || wx > float64(cols)+1 || wy > float64(rows)+1 {
			continue
		}
		drawBranch(dst, x+wx*cell, y+wy*cell, cell, angle, int(p.Variant), style)
	}
	if first+rows >= robinson.BeachRows-3 {
		for i := left; i < min(left+cols, robinson.ForestBranches); i++ {
			wx, wy, v, ok := c.Debris(i)
			if !ok {
				continue
			}
			drawBranch(dst, x+(wx-float64(left))*cell, y+(wy-float64(first))*cell, cell*.83, float64(v%13-6)*.17, v, style)
		}
	}
	if c.Wrack.BrokeAt != 0 && first <= 6 && first+rows >= 2 {
		t := c.WreckTravel()
		for n := 0; n < robinson.WreckPlanks; n++ {
			wx, wy, v, ok := c.Debris(robinson.ForestBranches + n)
			if !ok {
				continue
			}
			if t < 1 {
				startX := float64(robinson.BeachWidth/2) + .5 + float64(v%9-4)*.21
				wx = startX + (wx-startX)*t
				wy = 3.4 + (wy-3.4)*t
				if animate {
					wy -= math.Sin(math.Pi*t) * float64(2+v%5) * .12
				}
			}
			wx -= float64(left)
			wy -= float64(first)
			if wx < -1 || wx > float64(cols)+1 {
				continue
			}
			angle := float64(v%17-8) * .17
			part(dst, plankParts[v%len(plankParts)], style, x+wx*cell, y+wy*cell, cell*(.38+.09*float64(v%6)), 32, 32, 0, 0, 0, 1, angle)
		}
	}
}

var plankParts = [...]string{"plank-long", "plank-short", "plank-split"}

func drawBranch(dst *ebiten.Image, x, y, cell, angle float64, v, style int) {

	size := cell * (.66 + float64(v%7)*.08)
	cx, cy := x, y+size*.12
	joinY := [10]float64{20, 15, 28, 25, 21, 19, 24, 26, 23, 24}
	part(dst, twigParts[v/10], style, cx, cy, size, 32, 24, 0, 0, joinY[v%10]-24, 1, angle)
	part(dst, woodParts[v%10], style, cx, cy, size, 32, 24, 0, 0, 0, 1, angle)
}

// All crabs borrow the same SVG poses. A frame draws one cached image per visible crab.
var waveSprites [3][4][6][6]*ebiten.Image

func drawWave(dst *ebiten.Image, c *robinson.Camp, x, y, cell float64, left, first, cols, rows, style int, animate bool) {
	for i, at := range c.Wave.Tiles {
		if at == 0 {
			continue
		}
		tile := int(at) - 1
		col, row := tile%robinson.BeachWidth-left, tile/robinson.BeachWidth-first
		if col < -1 || row < -1 || col > cols || row > rows {
			continue
		}
		p := c.WavePose(i)
		px, py := actorPosition(p, x+(float64(col)+.5)*cell, y+(float64(row)+.5)*cell, cell, animate)
		worldY := float64(first) + (py-y)/cell
		if worldY < 7 && worldY <= c.Waterline(float64(left)+(px-x)/cell, animate) {
			continue
		}
		frame := min(5, int(p.Progress()*6))
		if !animate {
			frame = 2
		}
		if p.Action == robinson.Resting {
			frame = 0
		}
		sprite := &waveSprites[style][p.Facing][p.Action][frame]
		if *sprite == nil {
			*sprite = ebiten.NewImage(80, 80)
			drawCrabBody(*sprite, p, 40, 40, 64, style, (float64(frame)+.5)/6)
		}
		size := cell * (.69 + .055*float64(i%5))
		var op ebiten.DrawImageOptions
		op.Filter = ebiten.FilterLinear
		if tile/robinson.BeachWidth == robinson.BeachRows-1 && animate {
			op.ColorScale.ScaleAlpha(float32(max(0., 1.-float64(c.Frame)/52)))
		}
		op.GeoM.Translate(-40, -40)
		op.GeoM.Scale(size/64, size/64)
		op.GeoM.Translate(px, py)
		dst.DrawImage(*sprite, &op)
	}
}
