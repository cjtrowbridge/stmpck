package app

import (
	a "ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/menu"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"image/color"
	"math"
	"slices"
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
			detail = "Extend the shaft from the lobby first"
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
				detail = "Double-tap for blueprints"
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
				title = "Roof beds / harvest"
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
		count, wait := 0, 0
		for _, resident := range s.People {
			tr := resident.Travel
			if tr.Level+a.Street == g.cursor/a.Cols && tr.Wait > 0 {
				count++
				wait = max(wait, tr.Wait)
			}
		}
		if count > 0 {
			detail = fmt.Sprintf("%d waiting   Longest wait %ds", count, wait/60)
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
			case a.Kitchen:
				// Steam above a lidded pot, a serving counter and a dining booth.
				b(.06, .53, .43, .25, p.b)
				b(.04, .49, .47, .05, p.ink)
				b(.13, .33, .23, .15, p.muted)
				b(.10, .29, .29, .04, p.ink)
				b(.21, .25, .06, .04, p.ink)
				b(.14, .12, .025, .10, p.a)
				b(.30, .08, .025, .13, p.a)
				b(.56, .55, .39, .06, p.ink)
				b(.73, .61, .05, .20, p.muted)
				for _, seat := range []float64{.53, .88} {
					b(seat, .63, .09, .08, p.b)
					b(seat, .70, .04, .12, p.muted)
				}
				b(.61, .51, .10, .025, p.a)
				b(.81, .51, .10, .025, p.a)
			case a.Center:
				// A wall-mounted whiteboard above one shared table, with seats on all sides.
				b(.18, .04, .64, .29, p.muted)
				b(.20, .06, .60, .23, color.RGBA{241, 243, 230, 255})
				b(.26, .13, .21, .025, p.edge)
				b(.26, .19, .13, .025, p.edge)
				b(.57, .29, .12, .025, p.a)
				for _, cx := range []float64{.30, .51, .72} {
					b(cx-.06, .39, .12, .11, p.a)
					b(cx-.06, .73, .12, .11, p.a)
				}
				b(.07, .55, .10, .15, p.a)
				b(.83, .55, .10, .15, p.a)
				b(.16, .51, .68, .23, p.muted)
				b(.20, .47, .60, .28, p.b)
				b(.15, .52, .70, .18, p.b)
				b(.31, .54, .075, .065, p.ink)
				b(.62, .63, .075, .065, p.ink)
			case a.Lift:
				// Rails and car span all connected lift bays below.
			case a.Franchise:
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
		if active && r != a.Empty && r != a.Lift && ch*h >= 44 {
			name := r.Name()
			if r == a.Center && float64(len(name)*7+6) > cw*w && cw*w >= 69 {
				nx := x + (u+cw/2)*w
				ny := y + (v+ch)*h - 8
				rect(dst, nx-34, ny-18, 68, 24, p.panel)
				centered(dst, "Community", nx, ny-12, p.ink)
				centered(dst, "center", nx, ny, p.ink)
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
	first, last := a.Street, a.Street
	for row := 0; row < a.Rows; row++ {
		if s.Rooms[row*a.Cols] == a.Lift {
			first = min(first, row)
			last = max(last, row)
		}
	}
	top := arcTop + float64(first)*ch
	height := float64(last-first+1) * ch
	mid := arcLeft + cw/2
	box(mid-.23*cw, top, .46*cw, height, p.panel)
	for _, side := range []float64{-.23, .21} {
		box(mid+side*cw, top, .02*cw, height, p.muted)
	}
	floor := float64(a.Street) + float64(s.CarPosition)/a.FloorTicks
	car := arcTop + (floor+.22)*ch
	box(mid-.012*cw, top, .024*cw, car-top, p.muted)
	box(mid-.19*cw, car, .38*cw, .55*ch, p.b)
	box(mid-.15*cw, car+.09*ch, .30*cw, .41*ch, p.muted)
	box(mid-.01*cw, car+.09*ch, .02*cw, .41*ch, p.panel)
	t := float64(s.DayTick) / a.DayTicks
	person := func(u, v float64) { dot(u, v-.026, .008, p.b); box(u-.007, v-.020, .014, .020, p.ink) }
	shaft := arcLeft + cw/2
	point := func(i int) (float64, float64) { return arcLeft + (float64(i%4)+.5)*cw, arcTop + (float64(i/4)+.8)*ch }
	lerp := func(from, to, f float64) float64 { return from + (to-from)*min(1., max(0., f)) }
	// Alternate the direction of successive flights so adjacent landings meet.
	stairX := func(row int, progress float64) float64 {
		// Three short switchbacks fit beside the shaft in a tall portrait bay.
		k := progress * 3
		leg := min(2, int(k))
		run := k - float64(leg)
		if (row+leg)%2 != 0 {
			run = 1 - run
		}
		return arcLeft + (.015+.255*run)*cw
	}
	for row := 0; row < a.Rows-1; row++ {
		if !a.LobbyStairs(row) || !a.LobbyStairs(row+1) {
			continue
		}
		for step := 0; step < 12; step++ {
			k := float64(step) / 12
			u0, u1 := stairX(row, k), stairX(row, float64(step+1)/12)
			v := arcTop + (float64(row)+.82+k)*ch
			line(dst, x+u0*w, y+v*h, x+u1*w, y+v*h, 1.5, p.muted)
			line(dst, x+u1*w, y+v*h, x+u1*w, y+(v+ch/12)*h, 1, p.muted)
			if step%4 == 0 {
				end := stairX(row, float64(step+4)/12)
				line(dst, x+u0*w, y+(v-.055*ch)*h, x+end*w, y+(v+(.333-.055)*ch)*h, 1, p.muted)
			}
		}
	}
	var queue []a.Passenger
	aboard := 0
	for _, resident := range s.People {
		tr := resident.Travel
		switch {
		case tr.StairTick > 0:
			row := tr.Level + a.Street
			progress := float64(tr.StairTick-1) / a.StairFloorTicks
			if tr.Destination < row {
				row--
				progress = 1 - progress
			}
			person(stairX(row, progress), arcTop+(float64(row)+.82+progress)*ch)
		case tr.Wait > 0:
			queue = append(queue, tr)
		case tr.Riding:
			aboard++
		case tr.EntryTicks > 0:
			u := lerp(.015, shaft, 1-float64(tr.EntryTicks)/a.EntryWalk)
			person(u, ground-.012)
		}
	}
	for i := 0; i < aboard; i++ {
		dot(mid+(.08*float64(i)-.12)*cw, car+.26*ch, .005, p.ink)
	}
	slices.SortStableFunc(queue, func(l, r a.Passenger) int { return r.Wait - l.Wait })
	var counts [a.Rows]int
	for _, tr := range queue {
		row := tr.Level + a.Street
		n := counts[row]
		counts[row]++
		if n >= 12 {
			continue
		}
		u := mid + (.31+.095*float64(n))*cw
		v := arcTop + (float64(row)+.82)*ch
		age := min(1., float64(tr.Wait-1)/240)
		shade := color.RGBA{R: uint8(235 * age), A: 255}
		if g.Theme == menu.Wireframe {
			shade.G = shade.R
			shade.B = shade.R
		}
		// Pale silhouettes keep freshly queued passengers visible on dark landings.
		box(u-.028*cw, v-.18*ch, .056*cw, .18*ch, p.ink)
		box(u-.020*cw, v-.16*ch, .04*cw, .15*ch, shade)
		dot(u, v-.21*ch, .010, p.ink)
		dot(u, v-.21*ch, .0075, shade)
	}
	if active {
		for row, n := range counts {
			if n > 12 {
				label(dst, fmt.Sprintf("+%d", n-12), int(x+(mid+1.5*cw)*w), int(y+(arcTop+(float64(row)+.82)*ch)*h), p.ink)
			}
		}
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
		centered(dst, fmt.Sprintf("Day %d  %02d:%02d   %d residents   %s", s.Day, s.DayTick*24/a.DayTicks, s.DayTick*1440/a.DayTicks%60, len(s.People), arcDollars(s.Cash)), x+w/2, y+10, p.ink)
		hint := "Select a bay"
		if !s.Has(a.Apartment) {
			hint = "Build apartments for the first arrivals"
		} else if s.Day == 0 && (s.Coop || s.Has(a.Franchise)) {
			hint = "Awaiting first arrival"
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
