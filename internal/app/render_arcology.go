package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
)

const arcLeft, arcTop, arcWidth, arcHeight = .035, .10, .93, .82

func arcCell(u, v float64) int {
	u = (u - arcLeft) / arcWidth
	v = (v - arcTop) / arcHeight
	if u < 0 || u >= 1 || v < 0 || v >= 1 {
		return -1
	}
	return int(v*a.Rows)*a.Cols + int(u*a.Cols)
}
func (g *Game) arcCycle() {
	s := &g.games.Arcology
	n := len(s.Options(g.cursor))
	if s.Rooms[g.cursor] == a.Apartment {
		for _, r := range s.People {
			if r.Home == g.cursor {
				n++
			}
		}
	}
	if s.Rooms[g.cursor] == a.Beds && s.Harvested {
		n = 3
	}
	if n > 0 {
		g.arcChoice = (g.arcChoice + 1) % n
	}
}
func (g *Game) arcVerb() string {
	s := &g.games.Arcology
	switch s.Rooms[g.cursor] {
	case a.Empty:
		if len(s.Options(g.cursor)) > 0 {
			return "Build"
		}
	case a.Well:
		if s.WellDepth < s.Table() {
			return "Redrill"
		}
	case a.Center, a.Board:
		return "Trade"
	case a.Apartment:
		return "Resident"
	}
	return ""
}
func (g *Game) arcUse() {
	s := &g.games.Arcology
	switch s.Rooms[g.cursor] {
	case a.Center, a.Board:
		s.Export = !s.Export
	case a.Well:
		s.Redrill()
	case a.Apartment:
		g.arcCycle()
	case a.Empty:
		opts := s.Options(g.cursor)
		if len(opts) > 0 && s.Build(g.cursor, opts[g.arcChoice%len(opts)]) {
			g.arcChoice = 0
		}
	}
}
func (g *Game) arcDetails(dst *ebiten.Image, y float64, p palette) {
	s := &g.games.Arcology
	l := s.Last
	r := s.Rooms[g.cursor]
	title, detail := r.Name(), ""
	switch r {
	case a.Empty:
		opts := s.Options(g.cursor)
		if len(opts) == 0 {
			detail = "Extend the lift to this floor"
		} else {
			v := opts[g.arcChoice%len(opts)]
			name := v.Name()
			if s.BudgetVersion == 1 {
				switch v {
				case a.Apartment:
					name = "12 apartments"
				case a.Tank:
					name = fmt.Sprintf("%d m3 rain tank", a.TankUnits)
				case a.Well:
					name = fmt.Sprintf("%dm well + pump", s.Table()+3)
				case a.Biogas, a.Treatment:
					name = fmt.Sprintf("%s %d m3/day", v.Name(), a.TreatmentLoads*a.SewageLitresPerResident/a.WaterLitresPerUnit)
				}
			}
			title = fmt.Sprintf("%s   %s", name, arcDollars(s.Quote(v)))
			detail = "Build in selected bay"
			if len(opts) > 1 {
				detail = "Tap bay or Enter to change blueprint"
			}
			if s.Cash < s.Quote(v) {
				detail = "Insufficient cash"
			}
		}
	case a.Center, a.Board:
		rival := "co-op"
		if s.Coop {
			rival = "partnership"
		}
		title = fmt.Sprintf("Rival %s: %d residents", rival, len(g.games.Rival.People))
		detail = "Trade policy: store surplus"
		if s.Export {
			detail = "Trade policy: export surplus"
		}
	case a.Apartment:
		homes := 0
		for _, r := range s.People {
			if r.Home == g.cursor {
				homes++
			}
		}
		if homes > 0 {
			pick := g.arcChoice % homes
			for _, r := range s.People {
				if r.Home != g.cursor {
					continue
				}
				if pick == 0 {
					title = fmt.Sprintf("#%d %s   $%d", r.ID, r.Job, r.Cash)
					detail = fmt.Sprintf("Wage $%d   Rent $%d   Meal $%d", r.Wage, r.Rent, r.Meal)
					break
				}
				pick--
			}
		} else {
			detail = "Vacant / arrivals enter next day"
		}
	case a.Well:
		title = fmt.Sprintf("Well %dm / water table %dm", s.WellDepth, s.Table())
		detail = fmt.Sprintf("Pumped %d today", l.Pumped)
		if s.Table() > s.WellDepth {
			detail = fmt.Sprintf("Redrill to %dm for %s", s.Table()+3, arcDollars(s.DrillCost()))
		}
	case a.Tank:
		detail = fmt.Sprintf("Collected %d rain / %d water stored", l.Rain, s.Water)
	case a.Beds:
		detail = fmt.Sprintf("Harvest %d   Pantry %d   Served %d", l.Harvest, s.Food, l.Served)
		if s.Harvested {
			switch g.arcChoice % 3 {
			case 0:
				title = "Roof beds / tap for unlocks"
			case 1:
				title = "Available: recycling center"
				detail = "Add water for charter sewage works"
			case 2:
				title = "Unlocked farm designs"
				detail = "Mycoculture / Chemicals / Hydroponics"
			}
		}
	case a.Kitchen, a.Franchise:
		detail = fmt.Sprintf("Served %d   Sales $%d   Owners $%d", l.Served, l.Sales, l.Dividends)
	case a.Chamber:
		detail = fmt.Sprintf("Import %d   Export %d   Duties $%d", l.Imported, l.Exported, l.Duties)
	case a.Biogas, a.Treatment, a.Recycler:
		detail = fmt.Sprintf("Treated %d   Recycling %d   Power %d", l.Treated, s.Recycling, l.Power)
	case a.Lift:
		detail = "Select a bay beside the lift"
		if s.Departure != "" {
			detail = s.Departure
		}
	}
	cx := float64(g.width) / 2
	centered(dst, title, cx, y+14, p.ink)
	centered(dst, detail, cx, y+33, p.muted)
	centered(dst, fmt.Sprintf("In %d   Out %d   Meals %d   Stock %d", l.Imported, l.Exported, l.Served, s.Food), cx, y+53, p.a)
}
func (g *Game) arcScene(dst *ebiten.Image, s *a.Settlement, x, y, w, h float64, p palette, active bool) {
	box := func(u, v, bw, bh float64, c color.Color) { rect(dst, x+u*w, y+v*h, bw*w, bh*h, c) }
	dot := func(u, v, r float64, c color.Color) {
		vector.FillCircle(dst, float32(x+u*w), float32(y+v*h), float32(r*math.Min(w, h)), c, false)
	}
	box(0, 0, 1, 1, p.panel)
	dot(.86, .12, .046, p.b)
	ground := arcTop + arcHeight*4/5
	for i := 0; i < 48; i++ {
		u := float64(i) / 48
		v := .51 + .06*math.Sin(8*u) + .045*math.Cos(16*u)
		box(u, v, 1./48, ground-v, p.edge)
	}
	box(0, ground, 1, 1-ground, p.background)
	box(0, ground-.009, 1, .015, p.muted)
	cw, ch := arcWidth/a.Cols, arcHeight/a.Rows
	// The founding shell supports the roof before its open floors are fitted out.
	roof := arcTop + ch
	for col := 0; col <= a.Cols; col++ {
		u := arcLeft + float64(col)*cw
		box(u, roof, .006, ground-roof, p.muted)
	}
	for level := 0; level < 3; level++ {
		box(arcLeft, roof+float64(level)*ch, arcWidth, .009, p.muted)
	}
	for i, r := range s.Rooms {
		u, v := arcLeft+float64(i%4)*cw, arcTop+float64(i/4)*ch
		aw, ah := cw*w, ch*h
		if active {
			aw = math.Min(aw, ah*1.65)
			ah = math.Min(ah, aw/1.4)
		}
		b := func(dx, dy, dw, dh float64, c color.Color) {
			rect(dst, x+u*w+(cw*w-aw)/2+dx*aw, y+v*h+(ch*h-ah)/2+dy*ah, dw*aw, dh*ah, c)
		}
		if r == a.Empty {
			if active {
				if len(s.Options(i)) > 0 {
					mx, my := x+(u+cw/2)*w, y+(v+ch/2)*h
					line(dst, mx-4, my, mx+4, my, 1, p.muted)
					line(dst, mx, my-4, mx, my+4, 1, p.muted)
				}
			}
		} else {
			g.gameBox(dst, x+u*w, y+v*h, cw*w-1, ch*h-1, p.edge)
			b(.03, .88, .94, .08, p.muted)
			switch r {
			case a.Beds:
				for j := 0; j < 4; j++ {
					k := .10 + float64(j)*.22
					b(k, .46, .035, .32, p.a)
					b(k-.055, .53, .13, .07, p.a)
					b(k+.025, .39, .065, .11, p.a)
				}
				b(.05, .76, .90, .11, p.b)
			case a.Tank, a.Biogas, a.Treatment:
				b(.18, .25, .60, .52, p.muted)
				b(.24, .34, .48, .33, p.panel)
				b(.24, .52, .48, .15, p.a)
				b(.12, .73, .72, .07, p.b)
			case a.Lift:
				b(.21, .05, .035, .84, p.muted)
				b(.74, .05, .035, .84, p.muted)
				b(.28, .31, .4, .45, p.a)
				b(.35, .35, .26, .23, p.panel)
			case a.Apartment:
				for j := 0; j < 3; j++ {
					k := .09 + .29*float64(j)
					b(k, .21, .22, .48, p.panel)
					b(k+.025, .25, .14, .24, p.b)
				}
			case a.Well:
				b(.20, .18, .58, .17, p.b)
				b(.42, .32, .11, .54, p.muted)
				b(.32, .72, .31, .08, p.a)
			case a.Recycler:
				for j := 0; j < 3; j++ {
					b(.1+.27*float64(j), .3+.08*float64(j), .2, .38, p.a)
				}
				b(.07, .74, .84, .07, p.b)
			case a.Kitchen, a.Franchise:
				b(.12, .21, .76, .17, p.b)
				for j := 0; j < 3; j++ {
					b(.18+float64(j)*.25, .36, .12, .10, p.a)
				}
				b(.12, .64, .76, .14, p.muted)
			default:
				b(.13, .5, .74, .12, p.b)
				for j := 0; j < 3; j++ {
					b(.20+.23*float64(j), .23, .10, .18, p.a)
					b(.20+.23*float64(j), .66, .10, .16, p.muted)
				}
			}
		}
		if active && r != a.Empty && ch*h >= 44 {
			name := r.Name()
			if r == a.Center {
				name = "Commons"
			} else if r == a.Apartment {
				name = "Homes"
			}
			if float64(len(name)*7+6) <= cw*w {
				nx := x + (u+cw/2)*w
				ny := y + (v+ch)*h - 8
				rect(dst, nx-float64(len(name)*7+4)/2, ny-6, float64(len(name)*7+4), 13, p.panel)
				centered(dst, name, nx, ny, p.ink)
			}
		}
		if active && i == g.cursor {
			vector.StrokeRect(dst, float32(x+u*w+1), float32(y+v*h+1), float32(cw*w-2), float32(ch*h-2), 2, p.a, false)
		}
	}
	t := float64(s.Motion) / 90
	person := func(u, v float64) { dot(u, v-.026, .008, p.b); box(u-.007, v-.020, .014, .020, p.ink) }
	shaft := arcLeft + cw/2
	point := func(i int) (float64, float64) { return arcLeft + (float64(i%4)+.5)*cw, arcTop + (float64(i/4)+.8)*ch }
	lerp := func(from, to, f float64) float64 { return from + (to-from)*min(1., max(0., f)) }
	if s.Last.Arrivals > 0 && len(s.People) > 0 {
		hx, hy := point(s.People[len(s.People)-1].Home)
		u := lerp(.015, shaft, 3*t) + lerp(0, hx-shaft, 3*t-2)
		v := lerp(ground-.012, hy, 3*t-1)
		person(u, v)
	}
	if s.Last.Departures > 0 {
		person(.25+.73*t, ground-.012)
	}
	cart := func(u, v float64, c color.Color) {
		box(u, v-.046, .047, .027, c)
		dot(u+.009, v-.012, .007, p.ink)
		dot(u+.038, v-.012, .007, p.ink)
	}
	if s.Last.Imported > 0 {
		cart(.005+.18*t, ground, p.b)
	}
	if s.Last.Exported > 0 {
		cart(shaft+.75*t, ground, p.a)
	}
	if s.Last.Harvest > 0 && s.Last.Served > 0 {
		bed, kitchen := -1, -1
		for i, r := range s.Rooms {
			if r == a.Beds && bed < 0 {
				bed = i
			}
			if (r == a.Kitchen || r == a.Franchise) && kitchen < 0 {
				kitchen = i
			}
		}
		if bed >= 0 && kitchen >= 0 {
			bx, by := point(bed)
			kx, ky := point(kitchen)
			u := lerp(bx, shaft, 3*t) + lerp(0, kx-shaft, 3*t-2)
			v := lerp(by, ky, 3*t-1)
			box(u-.012, v-.018, .025, .025, p.a)
		}
	}
	if active {
		centered(dst, fmt.Sprintf("Day %d   %d residents   Cash %s", s.Day, len(s.People), arcDollars(s.Cash)), x+w/2, y+10, p.ink)
		hint := "Select a bay"
		if s.Day == 0 && !s.Has(a.Apartment) {
			hint = "Build apartments for the first arrivals"
		} else if s.Day == 0 && (s.Coop || s.Has(a.Franchise)) {
			hint = "Next day: welcome your first resident"
		} else if s.Day == 0 {
			hint = "Open a franchise to serve meals"
		} else if s.Last.Harvest > 0 {
			hint = fmt.Sprintf("Roof harvest  +%d meals", s.Last.Harvest)
		} else if s.Last.Departures > 0 {
			hint = s.Departure
		}
		centered(dst, hint, x+w/2, y+.94*h, p.ink)
	}
}
