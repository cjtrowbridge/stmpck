package app

import (
	a "ebe-boilerplate/arcology"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Coordinates follow the room's full interior, including the space above the equipment.
type industryDrawing struct {
	dst        *ebiten.Image
	x, y, w, h float64
	wire       bool
	p          palette
}

func (d industryDrawing) box(x, y, w, h float64, c color.Color) {
	if w > 0 && h > 0 {
		rect(d.dst, d.x+x*d.w, d.y+y*d.h, w*d.w, h*d.h, c)
	}
}
func (d industryDrawing) stroke(x, y, u, v, width float64, c color.Color) {
	line(d.dst, d.x+x*d.w, d.y+y*d.h, d.x+u*d.w, d.y+v*d.h, max(.65, width*d.h), c)
}
func (d industryDrawing) oval(x, y, rx, ry float64, c color.Color) {
	if rx <= 0 || ry <= 0 {
		return
	}
	var path vector.Path
	cx, cy := float32(d.x+x*d.w), float32(d.y+y*d.h)
	w, h := float32(rx*d.w), float32(ry*d.h)
	const k = .55228475
	path.MoveTo(cx+w, cy)
	path.CubicTo(cx+w, cy+k*h, cx+k*w, cy+h, cx, cy+h)
	path.CubicTo(cx-k*w, cy+h, cx-w, cy+k*h, cx-w, cy)
	path.CubicTo(cx-w, cy-k*h, cx-k*w, cy-h, cx, cy-h)
	path.CubicTo(cx+k*w, cy-h, cx+w, cy-k*h, cx+w, cy)
	path.Close()
	vector.FillPath(d.dst, &path, nil, &vector.DrawPathOptions{ColorScale: colorScale(c), AntiAlias: true})
}
func (d industryDrawing) tint(v uint32, fallback color.Color) color.Color {
	if d.wire {
		return fallback
	}
	return rgb(v)
}
func stage(t, start, end float64) float64 { return min(1., max(0., (t-start)/(end-start))) }
func (d industryDrawing) spray(x, y, span, depth, t float64, c color.Color) {
	for n := 0; n < 7; n++ {
		f := math.Mod(t*12+float64(n)*.381, 1)
		u := (float64(n)/3 - 1) * span
		d.stroke(x+u*f, y+depth*f, x+u*(f+.10), y+depth*(f+.10), .011, c)
	}
}
func (d industryDrawing) tote(x, y, load float64, frame, goods color.Color) {
	d.box(x, y, .103, .087, frame)
	d.box(x+.008, y+.009, .087, .044, d.p.background)
	d.box(x+.012, y+.047-load*.039, .078, load*.037, goods)
	d.stroke(x-.008, y, x+.109, y, .022, frame)
	for _, u := range []float64{.019, .084} {
		d.oval(x+u, y+.102, .009, .014, d.p.muted)
	}
}

func drawIndustryCycle(dst *ebiten.Image, r a.Room, x, y, w, h float64, p palette, tick int, wire, preview, active, waiting bool) {
	d := industryDrawing{dst, x, y, w, h, wire, p}
	t := float64(tick%a.DayTicks) / a.DayTicks
	clock := float64(tick) / a.DayTicks
	if !active && !preview {
		t = 0
	}
	steel := d.tint(0x91aba9, p.muted)
	dark := d.tint(0x334a4c, p.edge)
	water := d.tint(0x93e2df, p.ink)
	var goods color.Color
	switch r {
	case a.Mycoculture:
		goods = d.mushrooms(t, steel, dark, water)
	case a.Hydroponics:
		goods = d.hydro(t, clock, steel, dark, water)
	case a.Aquaculture:
		goods = d.fish(t, clock, tick/a.DayTicks, steel, dark, water)
	case a.ChemicalFactory:
		d.chemical(t, steel, dark, water)
		return
	case a.Spirulina:
		goods = d.algae(t, clock, steel, dark, water)
	}
	// Finished bins remain parked through the operator's approach. The delivery
	// sprite carries the load from here once the pickup stage completes.
	if (t >= .39 && t < .5) || waiting || (preview && t >= .5 && t < .65) {
		travel := stage(t, .43, .5)
		if waiting && t < .39 {
			travel = 1
		}
		load := stage(t, .39, .46)
		if waiting {
			load = 1
		}
		d.tote(.69+.175*travel, .85, load, steel, goods)
	}
}

func (d industryDrawing) mushrooms(t float64, steel, dark, mist color.Color) color.Color {
	shade := d.tint(0x30252d, d.p.background)
	wood := d.tint(0x865644, d.p.edge)
	cream := d.tint(0xf2d3a0, d.p.ink)
	blush := d.tint(0xc48b79, d.p.muted)
	d.box(.015, .025, .97, .95, shade)
	d.box(.05, .055, .72, .022, steel)
	for _, x := range []float64{.08, .48, .78} {
		d.box(x, .14, .015, .75, dark)
	}
	for tier := 0; tier < 2; tier++ {
		y := .48 + float64(tier)*.345
		d.box(.045, y, .75, .033, steel)
		d.box(.045, y+.034, .75, .036, dark)
		for n := 0; n < 5; n++ {
			x := .078 + float64(n)*.141
			delay := float64((tier*3+n)%5) * .009
			if t < .07+delay || t > .56+delay {
				continue
			}
			d.box(x, y-.095, .12, .09, wood)
			d.stroke(x+.005, y-.075, x+.11, y-.075, .012, blush)
			growth := stage(t, .16+delay, .32+delay) * (1 - stage(t, .37+delay, .40+delay))
			for j := 0; j < 3; j++ {
				cx := x + .032 + .025*float64(j)
				cy := y - .095 - growth*(.076+.04*float64(j%2))
				d.stroke(cx, y-.09, cx+.008*growth, cy, .015*growth, cream)
				d.oval(cx, cy, .032*growth, .035*growth, blush)
				d.oval(cx, cy-.009*growth, .033*growth, .024*growth, cream)
			}
		}
	}
	if t > .10 && t < .22 || t > .60 && t < .82 {
		u := stage(t, .10, .22)
		if t > .60 {
			u = 1 - stage(t, .60, .82)
		}
		x := .09 + .64*u
		d.box(x-.035, .07, .07, .07, steel)
		d.spray(x, .14, .085, .22, t, mist)
	}
	// A low loading trolley brings substrate to the two growing shelves.
	if t > .02 && t < .16 {
		x := .77 - .59*stage(t, .02, .14)
		d.tote(x, .84, 1, steel, wood)
	}
	return cream
}

func (d industryDrawing) hydro(t, clock float64, steel, dark, water color.Color) color.Color {
	leaf := d.tint(0x60ae5d, d.p.muted)
	tip := d.tint(0xc4e471, d.p.ink)
	d.box(.015, .025, .97, .95, d.tint(0x193d3b, d.p.background))
	d.box(.025, .13, .75, .027, steel)
	for _, x := range []float64{.18, .52} {
		d.stroke(x, .03, x, .17, .014, steel)
		d.box(x-.11, .17, .22, .031, tip)
	}
	for row := 0; row < 2; row++ {
		y := .48 + float64(row)*.31
		d.box(.04, y, .72, .047, steel)
		d.box(.055, y+.047, .68, .045, dark)
		d.stroke(.746, y+.025, .78, y+.07, .025, water)
		for j := 0; j < 10; j++ {
			x := .075 + .069*float64(j)
			if t < .055+.005*float64(j) || t > .62 {
				continue
			}
			size := .15 + .85*stage(t, .11+.003*float64(j), .28+.015*float64(row))
			if stage(t, .31, .44) > (x-.04)/.72 {
				size = .10
			}
			d.stroke(x, y, x, y-.095*size, .014, leaf)
			d.oval(x-.012*size, y-.066*size, .023*size, .04*size, leaf)
			d.oval(x+.012*size, y-.108*size, .019*size, .053*size, tip)
		}
	}
	d.box(.785, .52, .17, .25, steel)
	d.box(.798, .55, .145, .19, d.tint(0x20697b, d.p.edge))
	for j := 0; j < 4; j++ {
		u := .80 + float64(j)*.031
		d.box(u, .58+.012*math.Sin(clock*18+float64(j)), .03, .014, water)
	}
	// The cutter and attached collection hopper cross both rows.
	x := .05 + .65*stage(t, .31, .44)*(1-stage(t, .69, .84))
	d.box(x, .09, .062, .066, dark)
	d.stroke(x+.029, .15, x+.029, .74, .016, steel)
	if t >= .31 && t < .45 {
		d.box(x-.015, .421, .077, .024, tip)
		d.box(x-.015, .731, .077, .024, tip)
	}
	if t > .62 && t < .78 {
		d.spray(x, .24, .06, .41, t, water)
	}
	return tip
}

func (d industryDrawing) fish(t, clock float64, day int, steel, dark, water color.Color) color.Color {
	silver := d.tint(0xecba74, d.p.ink)
	deep := d.tint(0x1a5362, d.p.edge)
	d.box(.015, .025, .97, .95, d.tint(0x18333e, d.p.background))
	for pool := 0; pool < 2; pool++ {
		x := .035 + .46*float64(pool)
		d.box(x, .25, .437, .55, steel)
		d.box(x+.014, .275, .409, .494, dark)
		cycle := pool == day%2
		level := 1.
		fish := 1.
		if cycle {
			level = stage(t, .045, .13) * (1 - stage(t, .55, .69))
			fish = stage(t, .13, .17) * (1 - stage(t, .36, .435))
		}
		ht := .465 * level
		d.box(x+.016, .753-ht, .406, ht, deep)
		if ht > .01 {
			d.box(x+.016, .753-ht, .406, .013, water)
		}
		if cycle && t > .17 && t < .3 {
			for j := 0; j < 7; j++ {
				f := math.Mod(clock*5+float64(j)*.19, 1)
				d.oval(x+.10+.018*math.Sin(float64(j)), .20+.34*f, .006, .009, silver)
			}
		}
		gather := 0.
		sweep := 0.
		if cycle {
			gather = stage(t, .18, .24) * (1 - stage(t, .26, .33))
			sweep = stage(t, .31, .42)
		}
		for j := 0; j < int(math.Ceil(7*fish)); j++ {
			phase := clock*8 + float64(j)*1.73
			u := .20 + .14*math.Sin(phase)
			v := .48 + .13*math.Sin(phase*.72+float64(j))
			u = u*(1-gather) + (.107+.025*math.Sin(phase))*gather
			u = u*(1-sweep) + .36*sweep
			size := .85
			if cycle {
				size = .38 + .62*stage(t, .17, .31)
			}
			facing := math.Copysign(1, math.Cos(phase))
			d.oval(x+u, v, .028*size, .019*size, silver)
			d.stroke(x+u-facing*.027*size, v, x+u-facing*.044*size, v-.018*size, .015, silver)
		}
		if cycle && t > .31 && t < .45 {
			u := x + .035 + .32*sweep
			d.stroke(u, .29, u, .75, .013, steel)
			for j := 0; j < 4; j++ {
				d.stroke(u, .36+.09*float64(j), u+.018, .38+.09*float64(j), .008, water)
			}
		}
		for j := 0; j < 4 && level > .6; j++ {
			f := math.Mod(clock*5+float64(j)*.26, 1)
			d.oval(x+.35+.008*math.Sin(f*9), .73-.36*f, .005+.003*f, .008, water)
		}
		d.box(x+.065, .075, .08, .075, dark)
		d.box(x+.085, .15, .039, .043, steel)
		if cycle && t > .69 && t < .85 {
			u := x + .04 + .34*stage(t, .69, .85)
			d.stroke(u, .30, u, .74, .017, steel)
			d.spray(u, .43, .036, .23, t, water)
		}
	}
	return silver
}

func (d industryDrawing) chemical(t float64, steel, dark, rinse color.Color) {
	brass := d.tint(0xc99858, d.p.muted)
	liquid := d.tint(0xdba454, d.p.ink)
	glass := d.tint(0x263f48, d.p.background)
	d.box(.015, .025, .97, .95, d.tint(0x222e39, d.p.background))
	tank := func(x, y, w, h, fill float64) {
		d.oval(x+w/2, y, w/2, .04, steel)
		d.box(x, y, w, h, steel)
		d.oval(x+w/2, y+h, w/2, .035, dark)
		d.box(x+.012, y+.014, w-.024, h-.032, glass)
		ht := (h - .05) * fill
		d.box(x+.017, y+h-.025-ht, w-.034, ht, liquid)
		for k := 1; k < 5; k++ {
			d.box(x+w-.039, y+float64(k)*h/5, .022, .009, steel)
		}
	}
	fill := stage(t, .06, .17)
	transfer := stage(t, .26, .36)
	drain := stage(t, .38, .48)
	tank(.063, .41, .287, .38, fill*(1-transfer))
	tank(.425, .12, .106, .66, stage(t, .25, .30)*(1-stage(t, .32, .37)))
	tank(.615, .39, .18, .40, transfer*(1-drain))
	// Continuous copper pipe links the mixer, column and receiver.
	d.stroke(.029, .28, .18, .28, .029, brass)
	d.stroke(.18, .28, .18, .40, .029, brass)
	d.stroke(.35, .69, .425, .69, .035, brass)
	d.stroke(.478, .09, .694, .09, .028, brass)
	d.stroke(.694, .09, .694, .37, .028, brass)
	d.stroke(.79, .61, .91, .61, .025, brass)
	d.stroke(.91, .61, .91, .70, .025, brass)
	if t > .06 && t < .17 {
		d.stroke(.18, .4, .18, .74-.32*fill, .018, liquid)
	}
	d.box(.193, .32, .052, .065, dark)
	d.stroke(.219, .385, .219, .69, .013, steel)
	swing := .067
	if t > .17 && t < .26 {
		swing *= math.Cos(t * 190)
	}
	d.stroke(.219-swing, .64, .219+swing, .69, .023, brass)
	if t > .38 && t < .48 {
		d.stroke(.91, .70, .91, .83, .015, liquid)
	}
	if t > .56 && t < .77 {
		d.spray(.218, .43, .085, .27, t, rinse)
		d.stroke(.21, .79, .21, .90, .015, rinse)
	}
	d.box(.77, .932, .22, .032, steel)
	if t > .34 && t < .50 {
		x := .794 + .085*stage(t, .34, .38) + .063*stage(t, .46, .50)
		d.box(x, .78, .063, .147, brass)
		d.box(x+.006, .79, .051, .12, glass)
		h := .11 * drain
		d.box(x+.009, .907-h, .046, h, liquid)
		d.box(x, .82, .063, .012, steel)
		d.box(x, .89, .063, .012, steel)
	}
}

func (d industryDrawing) algae(t, clock float64, steel, dark, rinse color.Color) color.Color {
	glass := d.tint(0x123d37, d.p.background)
	broth := d.tint(0x368852, d.p.muted)
	foam := d.tint(0xa8d964, d.p.ink)
	dry := d.tint(0xb9bb68, d.p.muted)
	d.box(.012, .012, .976, .976, d.tint(0x233637, d.p.background))
	d.box(.065, .12, .51, .66, steel)
	d.oval(.32, .78, .255, .05, dark)
	d.box(.085, .13, .47, .63, glass)
	d.box(.093, .212, .452, .53, broth)
	d.oval(.319, .212, .226, .031, foam)
	d.oval(.32, .12, .255, .044, steel)
	d.oval(.32, .107, .18, .024, dark)
	d.stroke(.22, .15, .22, .68, .009, steel)
	for j := 0; j < 3; j++ {
		for n := 1; n <= 12; n++ {
			u := float64(n-1) / 12
			v := float64(n) / 12
			y := .30 + .151*float64(j)
			phase := clock*2*math.Pi*6 + float64(j)*1.4
			d.stroke(.11+.416*u, y+.032*math.Sin(phase+u*5), .11+.416*v, y+.032*math.Sin(phase+v*5), .011, foam)
		}
	}
	d.stroke(.56, .185, .78, .185, .032, steel)
	d.stroke(.78, .185, .78, .254, .030, steel)
	d.box(.66, .4, .021, .44, steel)
	d.box(.923, .4, .020, .44, steel)
	for j := 0; j < 3; j++ {
		d.box(.645, .455+float64(j)*.145, .315, .022, steel)
	}
	// Follow each tray from its filling station, down the rack, across the
	// tipping rail, then back under the rinse nozzle.
	for j := 0; j < 3; j++ {
		offset := float64(j) * .044
		load := stage(t, .10+offset, .16+offset)
		down := stage(t, .16+offset, .21+offset)
		tip := stage(t, .37+offset, .405+offset)
		empty := stage(t, .39+offset, .425+offset)
		back := stage(t, .54+offset, .70+offset)
		y := .32 + (.12+.145*float64(j))*down - .12*tip
		x := .68 + .052*tip - .052*back
		if t < .09+offset || t > .53+offset {
			y = .44 + .145*float64(j) - (.12+.145*float64(j))*back
		}
		if t > .10+offset && t < .16+offset {
			d.stroke(.78, .258, .78, .31, .021, broth)
		}
		dy := .067 * tip * (1 - back)
		d.stroke(x, y, x+.224, y+dy, .017, steel)
		if load > 0 && empty < 1 {
			c := broth
			if t > .295+offset {
				c = dry
			}
			d.stroke(x+.007, y-.014, x+.007+.21*load*(1-empty), y+dy-.014, .021, c)
		}
		if t > .39+offset && t < .425+offset {
			d.spray(.91, y+dy, .018, max(.02, .84-y-dy), t, dry)
		}
	}
	if t > .64 && t < .84 {
		d.spray(.80, .255, .07, .08, t, rinse)
	}
	return dry
}
