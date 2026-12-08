package app

import (
	a "ebe-boilerplate/arcology"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// All tools, loads and goods are drawn in the same interior coordinates as food producers.
func drawManufacturing(dst *ebiten.Image, r a.Room, x, y, w, h float64, p palette, tick int, wire, active bool, recipe int) {
	d := industryDrawing{dst, x, y, w, h, wire, p}
	t := float64(tick%a.DayTicks) / a.DayTicks
	if !active {
		t = 0
	}
	steel := d.tint(0x9fb4bd, p.ink)
	dark := d.tint(0x344958, p.edge)
	shell := d.tint(0x233039, p.background)
	gold := d.tint(0xd1a35c, p.a)
	hot := d.tint(0xf59946, p.a)
	blue := d.tint(0x65c7ca, p.a)
	wood := d.tint(0xb78859, p.muted)
	ore := gold
	if r >= a.CopperMine {
		ore = d.tint([]uint32{0x71ac8e, 0xb2ada2, 0xaf6753, 0xce8b53, 0xe1dbb9, 0xbb937a}[r-a.CopperMine], p.a)
	}
	d.box(.015, .025, .97, .94, shell)
	d.box(.025, .90, .95, .04, dark)
	if r == a.WireMill || r == a.CableWorks || r == a.MotorWorks {
		// Factory cards are taller than the three-bay room. Keep its machinery in proportion.
		d.h = min(h, w/2.1)
		d.y += (h - d.h) / 2
		d.electricalLine(r, t, recipe)
		return
	}
	feed := stage(t, 0, .19)
	work := stage(t, .2, .68)
	dispatch := stage(t, .70, .98)
	swing := math.Sin(work * math.Pi * 6)
	pulse := (1 + math.Sin(work*math.Pi*8)) / 2
	rail := func(x, y, w float64) {
		d.box(x, y, w, .03, steel)
		for j := 0; j < 6; j++ {
			d.oval(x+w*(float64(j)+.5)/6, y+.035, .012, .018, dark)
		}
	}
	post := func(x, y, h float64) { d.box(x, y, .025, h, steel) }
	bin := func(x, y float64, c color.Color) {
		d.box(x, y, .13, .14, dark)
		d.box(x+.012, y+.035, .105, .045, c)
		d.box(x-.008, y, .145, .017, steel)
	}
	screen := func(x, y, w, h float64) { d.box(x, y, w, h, dark); d.box(x+.012, y+.02, w-.024, h-.04, blue) }
	furnace := func(x, y, w, h float64) {
		d.box(x, y, w, h, steel)
		d.box(x+.025, y+.04, w-.05, h-.07, dark)
		d.box(x+.038, y+h*.43, w-.076, h*.42, hot)
		d.box(x+w*.15, y-.18, .045, .18, steel)
	}
	reel := func(x, y, rx, ry float64, c color.Color) {
		d.oval(x, y, rx, ry, steel)
		d.oval(x, y, rx*.8, ry*.78, c)
		d.stroke(x, y, x+rx*.7*math.Cos(work*24), y+ry*.7*math.Sin(work*24), .015, dark)
		d.oval(x, y, .012, .018, dark)
	}
	frame := func(x, y, w, h float64) {
		d.box(x, y, w, .025, steel)
		d.box(x, y+h, w, .025, steel)
		post(x, y, h)
		post(x+w-.025, y, h)
	}
	switch {
	case r >= a.CopperMine:
		for j := 0; j < 5; j++ {
			dx := float64(j) * .038
			d.box(.02+dx, .12+dx, .084, .74-dx, ore)
			d.stroke(.04+dx, .22+dx, .10+dx, .60+dx, .02, dark)
		}
		rail(.34, .64, .50)
		bin(.80, .66, ore)
		switch r {
		case a.CopperMine, a.IronMine:
			d.box(.32, .56, .17, .13, gold)
			d.stroke(.39, .57, .27, .35, .055, steel)
			d.stroke(.27, .35, .16+.045*pulse, .47, .04, steel)
		case a.TinMine, a.SilicaMine:
			for j := 0; j < 3; j++ {
				u := float64(j) * .042
				d.stroke(.21, .34+u, .55, .49+u+.012*swing, .022, steel)
			}
		case a.BauxiteMine, a.ClayMine:
			d.stroke(.24, .68, .45, .28, .065, steel)
			for j := 0; j < 5; j++ {
				f := math.Mod(work+float64(j)/5, 1)
				d.box(.23+f*.21, .67-f*.40, .055, .047, gold)
			}
		}
		if active {
			for j := 0; j < 4; j++ {
				f := math.Mod(work+float64(j)/4, 1)
				d.oval(.34+.45*f, .61, .014, .025, ore)
			}
		}
	case r.Fab():
		grade := int(r - a.Fab1000)
		for k := 0; k < grade+2; k++ {
			px := .06 + .80*float64(k)/float64(grade+2)
			width := .68 / float64(grade+2)
			d.box(px, .37, width, .45, steel)
			d.box(px+.012, .43, width-.024, .16, dark)
			d.oval(px+width*.5, .50, .014, .029, blue)
		}
		rail(.06, .31, .84)
		if grade >= 2 {
			d.stroke(.48, .77, .48+.10*swing, .55, .034, gold)
			d.stroke(.48+.10*swing, .55, .55+.11*swing, .49, .03, steel)
		}
		d.box(.07+.69*work, .25, .105, .061, gold)
		screen(.66, .07, .25, .16)
		for k := 0; k < grade+2; k++ {
			u := float64(k) * .182 / float64(grade+2)
			d.stroke(.69+u, .10, .69+u, .188, .009, dark)
		}
	case r == a.WaferShop:
		d.box(.08, .55, .25, .15, steel)
		d.oval(.33, .625, .025, .075, blue)
		d.stroke(.36, .28, .36, .62+.09*pulse, .025, steel)
		rail(.33, .74, .54)
		for k := 0; k < 5; k++ {
			d.oval(.45+float64(k)*.075, .68-.025*math.Sin(work*10+float64(k)), .037, .017, blue)
		}
	case r == a.MaskShop:
		screen(.16, .34, .58, .38)
		for k := 0; k < 5; k++ {
			z := .21 + float64(k)*.09
			d.stroke(z, .42, z, .61, .015, dark)
			d.stroke(z, .61, z+.055, .61, .015, dark)
		}
		d.box(.19+.44*work, .27, .10, .09, steel)
		bin(.78, .71, blue)
	case r == a.PackagingShop:
		rail(.08, .73, .8)
		screen(.65, .30, .20, .22)
		d.stroke(.33, .32, .38+.12*swing, .57, .04, steel)
		d.stroke(.38+.12*swing, .57, .43+.12*swing, .64, .018, gold)
		for j := 0; j < 4; j++ {
			d.box(.18+.14*float64(j), .68, .064, .038, gold)
		}
	case r == a.PrintShop:
		for j := 0; j < 2; j++ {
			xx := .07 + .40*float64(j)
			frame(xx, .29, .32, .53)
			reel(xx+.07, .22, .055, .084, gold)
			rail(xx+.02, .72, .26)
			d.box(xx+.11, .70-.21*work, .14, .21*work, blue)
			d.box(xx+.14+.081*swing, .53-.12*work, .046, .1, steel)
		}
	case r == a.LaserShop:
		frame(.12, .37, .69, .40)
		d.box(.16, .50, .62, .20, wood)
		d.box(.18+.47*work, .36, .055, .15, steel)
		d.stroke(.21+.47*work, .51, .21+.47*work, .62, .013, hot)
		for j := 0; j < int(work*5); j++ {
			d.box(.22+.09*float64(j), .54, .06, .09, dark)
		}
	case r == a.MetalShop:
		rail(.08, .72, .69)
		d.box(.27, .22, .19, .36, steel)
		d.box(.31, .55, .11, .07+.07*pulse, gold)
		frame(.55, .44, .23, .24)
		bin(.79, .76, steel)
	case r == a.WoodShop:
		rail(.06, .61, .43)
		reel(.35, .55, .057, .084, steel)
		d.box(.08+.1*feed, .51, .25, .05, wood)
		d.box(.55, .60, .20, .06, wood)
		d.box(.55, .39, .025, .46, wood)
		d.box(.72, .65, .025, .20, wood)
		d.box(.55, .39, .15, .05, wood)
		bin(.79, .75, gold)
	case r == a.Pottery:
		reel(.28, .77, .13, .036, steel)
		d.oval(.28, .67, .044+.045*work, .092, wood)
		d.oval(.28, .58, .043, .02, dark)
		furnace(.56, .30, .26, .53)
	case r == a.BronzeForge || r == a.Metalworks || r == a.Smelter || r == a.Foundry:
		bin(.055, .40, ore)
		bin(.22, .36, steel)
		furnace(.38, .26, .29, .50)
		rail(.57, .79, .34)
		if r == a.Smelter {
			for j := 0; j < 4; j++ {
				d.box(.37+.07*float64(j), .16, .036, .21, blue)
			}
		}
		if r == a.Foundry {
			frame(.085, .23, .10, .13)
		}
		if work > .24 && work < .8 {
			d.stroke(.65, .56, .73, .74, .028, hot)
		}
		for j := 0; j < 3; j++ {
			u := .62 + .08*float64(j)
			d.box(u, .72, .069, .063, dark)
			d.box(u+.008, .727, .05, .027, gold)
		}
	case r == a.Glassworks:
		furnace(.09, .31, .30, .44)
		rail(.38, .75, .42)
		d.box(.36, .65, .36, .044, blue)
		for j := 0; j < 3; j++ {
			u := .69 + .055*float64(j)
			d.stroke(u, .74, u+.08, .33, .025, blue)
		}
	case r == a.PumpWorks:
		rail(.09, .77, .71)
		d.oval(.45, .58, .13, .18, steel)
		d.oval(.45, .58, .056, .083, blue)
		d.stroke(.45, .41, .66, .41, .05, blue)
		d.stroke(.66, .41, .66, .67, .05, blue)
		d.stroke(.66, .67, .51, .67, .044, blue)
	case r == a.ApplianceWorks:
		frame(.19, .31, .34, .46)
		screen(.23, .38, .26, .17)
		d.box(.56, .35, .21, .42, steel)
		screen(.59, .40, .15, .20)
	case r == a.TransitWorks:
		rail(.07, .17, .85)
		d.stroke(.41+.12*swing, .20, .41+.12*swing, .40, .012, steel)
		frame(.25+.16*dispatch, .45, .48, .24)
		d.box(.25+.16*dispatch, .66, .48, .08, blue)
		for _, u := range []float64{.31, .62} {
			reel(u+.16*dispatch, .76, .043, .061, dark)
		}
	}
	if active {
		if t < .20 {
			d.box(.035+.18*feed, .77, .075, .095, gold)
		}
		if t > .68 && r != a.TransitWorks {
			px := .62 + .25*dispatch
			switch r.ProcessName(recipe) {
			case "frame", "shelving":
				frame(px, .64, .11, .15)
				if r == a.WoodShop {
					d.box(px, .71, .11, .018, wood)
				}
			case "furniture":
				d.box(px, .69, .105, .034, wood)
				post(px, .72, .09)
				post(px+.085, .72, .09)
				d.box(px, .60, .023, .10, wood)
			case "wafer", "optical blank":
				for j := 0; j < 3; j++ {
					d.oval(px+.05, .76-.023*float64(j), .06, .022, blue)
				}
			case "aluminum kg", "steel":
				for j := 0; j < 3; j++ {
					d.box(px+.01*float64(j), .76-.036*float64(j), .10, .032, steel)
				}
			case "wire", "cable":
				reel(px+.05, .71, .045, .071, gold)
			case "ceramics", "planters":
				d.oval(px+.045, .72, .048, .065, wood)
				d.oval(px+.045, .67, .038, .018, dark)
			default:
				d.tote(px, .78, stage(t, .68, .76), steel, ore)
			}
		}
	}
}

// Rotating face and two feet ground a drum on the shop floor. Radius is in
// room heights so the drum stays round at different viewport scales.
func (d industryDrawing) shopDrum(x, y, radius, turns float64, rim, winding, hub color.Color) {
	rx := radius * d.h / d.w
	d.stroke(x-rx*.76, .86, x, y, .065, rim)
	d.stroke(x+rx*.76, .86, x, y, .065, rim)
	d.oval(x, y, rx, radius, rim)
	d.oval(x, y, rx*.84, radius*.84, winding)
	d.oval(x, y, rx*.70, radius*.70, hub)
	d.oval(x, y, rx*.64, radius*.64, winding)
	d.oval(x, y, rx*.42, radius*.42, hub)
	for i := range 3 {
		angle := turns*2*math.Pi + float64(i)*2*math.Pi/3
		d.stroke(x, y, x+rx*.70*math.Cos(angle), y+radius*.70*math.Sin(angle), .031, rim)
	}
	d.oval(x, y, rx*.18, radius*.18, rim)
}

func (d industryDrawing) electricalLine(room a.Room, t float64, recipe int) {
	body := d.tint(0x617e8c, d.p.muted)
	steel := d.tint(0xbccbd0, d.p.ink)
	dark := d.tint(0x263841, d.p.edge)
	copper := d.tint(0xe28a51, d.p.a)
	jacket := d.tint(0x51bbae, d.p.a)
	yellow := d.tint(0xe9bc62, d.p.ink)
	work := stage(t, .12, .73)
	out := stage(t, .78, .98)
	d.box(.025, .85, .95, .075, dark)
	d.box(.025, .85, .95, .025, steel)
	switch room {
	case a.WireMill:
		// Rod enters a drawbench. Each die reduces the wire before the take-up drum.
		if recipe == 1 {
			// Electrorefining order: copper plates hang from busbars in the bath.
			d.box(.17, .39, .57, .40, body)
			d.box(.19, .43, .53, .19, jacket)
			for j := range 5 {
				x := .23 + .09*float64(j)
				d.box(x, .31, .034, .29, copper)
			}
			d.box(.15, .28, .61, .045, steel)
			d.box(.67, .12, .045, .73, body)
			d.box(.43, .12, .40, .045, yellow)
			x := .49 + .33*out
			y := .40 - .18*stage(t, .57, .74) + .34*out
			d.stroke(x, .16, x, y, .025, steel)
			d.box(x-.035, y, .070, .21, copper)
			d.box(.76, .78, .19, .06, body)
			return
		}
		d.shopDrum(.115, .61, .20, -work*2, body, copper, dark)
		d.box(.23, .61, .46, .21, body)
		d.box(.22, .82, .49, .045, steel)
		d.stroke(.11, .41, .33, .46, .057, copper)
		for j := range 3 {
			x := .30 + float64(j)*.135
			d.box(x, .39, .052, .24, steel)
			d.box(x+.009, .40, .033, .082, dark)
			if j < 2 {
				d.stroke(x+.026, .46, x+.160, .46, .042-float64(j)*.012, copper)
			}
			d.box(x-.025, .67, .085, .081, dark)
			d.box(x-.014, .684, .038, .018, yellow)
		}
		x := .83 + .077*out
		if out == 0 {
			d.stroke(.598, .46, .83, .36, .019, copper)
		}
		d.shopDrum(x, .59, .235, work*4, steel, copper, dark)
	case a.CableWorks:
		// Three coloured conductors converge at the strander, then a pellet
		// hopper feeds the extrusion head that applies the outer sheath.
		for j, c := range []color.Color{copper, steel, yellow} {
			y := .27 + float64(j)*.20
			rx := .09 * d.h / d.w
			d.box(.07, y, .025, .85-y, body)
			d.oval(.088, y, rx, .09, c)
			d.oval(.088, y, rx*.35, .032, dark)
			d.stroke(.09+rx, y, .32, .52, .028, c)
		}
		d.box(.29, .42, .09, .26, body)
		d.box(.30, .68, .055, .18, steel)
		for j := range 3 {
			x := .382 + .045*float64(j)
			dy := .023 * math.Sin(34*work+float64(j)*2)
			d.stroke(x, .52+dy, x+.045, .52-dy, .035, copper)
		}
		d.box(.51, .44, .15, .23, body)
		d.box(.55, .67, .06, .18, steel)
		d.box(.505, .18, .156, .13, jacket)
		d.stroke(.513, .30, .574, .45, .068, jacket)
		d.stroke(.653, .30, .592, .45, .068, jacket)
		d.box(.67, .56, .105, .11, body)
		d.box(.68, .55, .085, .04, jacket)
		d.box(.69, .67, .024, .18, body)
		if out == 0 {
			d.stroke(.655, .52, .856, .39, .064, dark)
			d.stroke(.655, .50, .856, .37, .027, jacket)
		}
		d.shopDrum(.855+.057*out, .60, .225, -work*3, steel, jacket, dark)
	case a.MotorWorks:
		// The winding head builds the stator on the left. A hoist lowers the
		// rotor onto the centerline, then the assembled motor runs on a test bed.
		d.box(.05, .72, .25, .13, body)
		d.box(.075, .22, .037, .50, steel)
		d.box(.08, .22, .13, .041, steel)
		d.stroke(.19, .25, .19+.023*math.Sin(35*work), .41, .036, copper)
		d.oval(.18, .53, .085, .18, body)
		d.oval(.18, .53, .061, .127, copper)
		d.oval(.18, .53, .039, .081, dark)
		d.box(.33, .12, .49, .044, yellow)
		d.box(.34, .16, .022, .69, body)
		d.box(.43, .76, .52, .08, steel)
		x := .70 + .13*out
		d.box(x-.13, .68, .045, .078, body)
		d.box(x+.07, .68, .045, .078, body)
		d.box(x-.12, .43, .22, .27, jacket)
		d.oval(x+.10, .565, .035, .134, body)
		d.oval(x+.118, .565, .019, .077, dark)
		for _, dy := range []float64{-.089, .089} {
			d.oval(x+.10, .565+dy, .006, .014, steel)
		}
		for j := range 3 {
			d.box(x-.103, .46+.070*float64(j), .17, .023, dark)
		}
		d.box(x-.06, .36, .083, .073, body)
		pos := stage(t, .13, .60)
		rx := .45 + .23*pos
		ry := .32 + .24*stage(t, .17, .38)
		if pos < 1 {
			d.stroke(rx, .17, rx, ry-.047, .019, steel)
			d.box(rx-.053, ry-.047, .106, .094, copper)
			d.stroke(rx-.087, ry, rx+.082, ry, .031, steel)
		}
		d.stroke(x+.12, .565, x+.17, .565, .051, steel)
		d.box(.86, .20, .10, .115, body)
		d.box(.87, .22, .076, .069, dark)
		angle := -1.15 + 2.1*stage(t, .6, .73)*(1-out)
		d.stroke(.907, .277, .907+.026*math.Sin(angle), .277-.052*math.Cos(angle), .02, yellow)
	}
}
