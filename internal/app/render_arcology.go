package app

import (
	a "ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/menu"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
	"image"
	"image/color"
	"math"
	"slices"
)

const (
	arcShellLeft  = 1.0 / 6
	arcShellWidth = 2.0 / 3
	arcStairWidth = arcShellWidth / 6
	arcLeft       = arcShellLeft + arcStairWidth
	arcWidth      = arcShellWidth - 2*arcStairWidth
	arcTop        = .10
	arcHeight     = .82
	westStair     = math.MaxInt - 1
	eastStair     = math.MaxInt
)

// Fit the buildable grid with the same pixel pitch on both axes.
func arcGridFrame(x, y, w, h float64) (float64, float64, float64, float64) {
	cell := min(w*arcWidth/4, h*arcHeight/a.Rows)
	fw, fh := cell*4/arcWidth, cell*a.Rows/arcHeight
	return x + (w-fw)/2, y + (h-fh)/2, fw, fh
}

func arcFloorName(row int) string {
	if row > a.Street {
		return fmt.Sprintf("B%d", row-a.Street)
	}
	return fmt.Sprint(a.Street - row + 1)
}
func arcModuleLabel(dst *ebiten.Image, names []string, cx, top, width, height float64, p palette) float64 {
	scale := min(1., height*.35/(float64(len(names))*12))
	for _, name := range names {
		scale = min(scale, (width-3)/float64(len(name)*7))
	}
	if scale <= 0 {
		return 0
	}
	for n, name := range names {
		ny := top + float64(n)*12*scale
		tw := float64(len(name)*7) * scale
		left := cx - tw/2
		rect(dst, left-1, ny, tw+2, 12*scale, p.panel)
		op := &ebiten.DrawImageOptions{}
		op.Filter = ebiten.FilterLinear
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(left, ny+10*scale)
		op.ColorScale.ScaleWithColor(p.ink)
		text.DrawWithOptions(dst, name, basicfont.Face7x13, op)
	}
	return float64(len(names)) * 12 * scale
}

const arcBay = arcWidth / 4

func settlementFrame(s *a.Settlement, x, y, w, h float64) (float64, float64, float64, float64) {
	n := float64(s.East - s.West + 1)
	z := 9 / (5 + n)
	return x + w/2 - w*z*(arcLeft+n*arcBay/2), y + h*(1-z)/2 - h*z*float64(s.UpperRows)*arcHeight/a.Rows, w * z, h * z
}
func arcBayLeft(s *a.Settlement, col int) float64 {
	u := arcLeft + float64(col-s.West)*arcBay
	if col < s.StairWest {
		return u - arcBay
	}
	if col > s.StairEast {
		return u + arcBay
	}
	return u
}
func (g *Game) arcCycle() {
	s := &g.games.Arcology
	n := len(s.Options(g.cursor))
	if s.Rooms[g.cursor].Housing() {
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
	if !g.arcFocus || g.arcStair != 0 {
		return ""
	}
	s := &g.games.Arcology
	switch s.Rooms[g.cursor] {
	case a.Well:
		if s.WellDepth < s.Table() {
			return "Redrill"
		}
	case a.Center, a.Board:
		return "Trade policy"

	}
	return ""
}
func (g *Game) arcUse() {
	if !g.arcFocus || g.arcStair != 0 {
		return
	}
	s := &g.games.Arcology
	switch s.Rooms[g.cursor] {
	case a.Center, a.Board:
		g.arcInspect.month = ""
		g.arcAccounts(arcTrade)
	case a.Well:
		s.Redrill()
	case a.Hostel, a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed:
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
	if !g.arcFocus && g.arcStair == 0 {
		centered(dst, "Select a bay to build or inspect", float64(g.width)/2, y+24, p.muted)
		return
	}
	if g.arcStair != 0 {
		centered(dst, g.arcStairName(), float64(g.width)/2, y+15, p.ink)
		centered(dst, fmt.Sprintf("Basement to roof  /  %d stories", s.LobbyRow()-arcRoofRow(s)+1), float64(g.width)/2, y+36, p.muted)
		return
	}
	l := s.Last
	r := s.Rooms[g.cursor]
	title, detail := s.RoomName(g.cursor), ""
	switch r {
	case a.Empty:
		opts := s.Options(g.cursor)
		if len(opts) == 0 {
			detail = "No construction available here"
		} else {
			v := opts[g.arcChoice%len(opts)]
			name := v.Name()
			if s.BudgetVersion == 1 {
				switch v {

				case a.Tank:
					name = fmt.Sprintf("%d m3 rain tank", a.TankUnits)
				case a.Well:
					name = fmt.Sprintf("%dm well + pump", s.Table()+3)
				case a.Biogas, a.LargeBiogas, a.Treatment:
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
	case a.Hostel, a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed:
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
					title = fmt.Sprintf("%s %s   $%d", s.ResidentName(r.ID), r.Job, r.Cash)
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

	case a.Kitchen, a.Franchise:
		detail = fmt.Sprintf("Served %d   Sales $%d   Owners $%d", l.Served, l.Sales, l.Dividends)
	case a.Chamber:
		detail = fmt.Sprintf("Import %d   Export %d   Duties $%d", l.Imported, l.Exported, l.Duties)
	case a.Biogas, a.LargeBiogas, a.Treatment, a.Recycler:
		detail = fmt.Sprintf("Treated %d   Recycling %d   Power %d", l.Treated, s.Recycling, l.Power)
	case a.Utility:
		cx := float64(g.width) / 2
		centered(dst, "Utility room  /  last day", cx, y+14, p.ink)
		centered(dst, fmt.Sprintf("Power  %d generated   %d used", l.Power, l.PowerUsed), cx, y+32, p.ink)
		centered(dst, fmt.Sprintf("Grid in/out %d/%d   Food in/out %d/%d", l.GridIn, l.GridOut, l.Imported, l.Exported), cx, y+52, p.a)
		return
	case a.Lift:
		detail = "Select a floor number to toggle service"
		count, wait := 0, 0
		for _, resident := range s.People {
			tr := resident.Travel
			if tr.Column() == g.cursor%a.Cols && tr.Level+s.LobbyRow() == g.cursor/a.Cols && tr.Wait > 0 {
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

// Empty bays are possible construction sites. Only fitted floors and their
// supporting stories contribute to the visible building height.
func arcRoofRow(s *a.Settlement) int {
	return s.RoofDeckRow() + 1
}
func arcStairTopRow(s *a.Settlement, col int) int {
	side := 0
	if col == s.StairEast {
		side = 1
	}
	return s.FoundingStairTop(side)
}

func arcTarget(s *a.Settlement, u, v float64) int {
	row := int(math.Floor((v - arcTop) * a.Rows / arcHeight))
	if row < 0 || row > s.Floors() {
		return -1
	}
	col := s.West + int(math.Floor((u-arcLeft)/arcBay))
	if col == s.StairWest-1 || col == s.StairEast+1 {
		anchor, target := s.StairWest, westStair
		if col == s.StairEast+1 {
			anchor, target = s.StairEast, eastStair
		}
		if row >= arcStairTopRow(s, anchor) && row <= s.BasementBottom(anchor) {
			return target
		}
		return -1
	}
	if col < s.StairWest {
		col++
	} else if col > s.StairEast {
		col--
	}
	if col < s.West-1 || col > s.East+1 {
		return -1
	}
	if col < 0 || col >= a.Cols {
		return -1
	}
	i := row*a.Cols + col
	// Include the roof slab itself in the garden bay hit area.
	if row > 0 && col >= s.West && col <= s.East && row == s.RoofDeckAt(col)+1 && v < arcTop+(float64(i/a.Cols)+.04)*arcHeight/a.Rows {
		return i - a.Cols
	}
	return i
}

// Garden fixtures use the same floor-relative coordinates as their planter.
func drawGardenPower(dst *ebiten.Image, x, y, w, h float64, upgrades uint8, tick int, wire bool, p palette) {
	if upgrades&1 != 0 {
		face := rgb(0x205ead)
		divider := color.Color(color.White)
		if wire {
			face = p.background
			divider = p.ink
		}
		left, top := x+.10*w, y+.09*h
		width, height := .43*w, .21*h
		rect(dst, left+.48*width, top+height, .035*w, .20*h, p.muted)
		var panel vector.Path
		panel.MoveTo(float32(left+.16*width), float32(top))
		panel.LineTo(float32(left+.93*width), float32(top))
		panel.LineTo(float32(left+width), float32(top+height))
		panel.LineTo(float32(left), float32(top+height))
		panel.Close()
		vector.FillPath(dst, &panel, nil, &vector.DrawPathOptions{ColorScale: colorScale(face), AntiAlias: true})
		vector.StrokePath(dst, &panel, &vector.StrokeOptions{Width: float32(max(1, w*.012))}, &vector.DrawPathOptions{ColorScale: colorScale(divider), AntiAlias: true})
		for i := 1; i <= 3; i++ {
			sx := left + width*float64(i)/4
			line(dst, sx, top, sx, top+height, max(1, w*.012), divider)
		}
	}
	if upgrades&2 != 0 {
		cx, cy := x+.75*w, y+.23*h
		radius := math.Min(.19*w, .19*h)
		line(dst, cx, cy, cx, y+.63*h, max(1, w*.035), p.muted)
		angle := 2 * math.Pi * float64(tick%240) / 240
		for i := 0; i < 3; i++ {
			blade := angle + float64(i)*2*math.Pi/3
			line(dst, cx, cy, cx+radius*math.Cos(blade), cy+radius*math.Sin(blade), max(1.25, radius*.20), p.ink)
		}
	}
}

func drawArcRoomArt(dst *ebiten.Image, r a.Room, x, floorY, rw, height float64, p palette, upgrades uint8, tick int, wire, shaft, preview, producing bool, present int, asleep bool) {
	// The lowest part of each illustration rests on the module floor.
	base := .82
	switch r {
	case a.Beds:
		base = .87
	case a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed:
		base = .69
	case a.Tank, a.Biogas, a.LargeBiogas, a.Treatment:
		base = .80
	case a.Well:
		base = .86
	case a.Recycler:
		base = .81
	case a.Kitchen:
		base = .82
	case a.Center:
		base = .84
	case a.Utility:
		base = .85
	case a.Franchise:
		base = .78
	}
	b := func(dx, dy, dw, dh float64, c color.Color) {
		inset, available := 0., 1.
		if r == a.Utility && shaft {
			inset, available = .70, .30
		}
		ah := height / base
		rect(dst, x+(inset+dx*available)*rw, floorY-(base-dy)*ah, dw*available*rw, dh*ah, c)
	}
	screen := func(dx, dy, dw, dh float64) {
		b(dx, dy, dw, dh, p.muted)
		phase := tick / 8 % 4
		step := float64(phase) / 4
		switch tick / 32 % 3 {
		case 0: // A boat crossing the water.
			b(dx, dy+.72*dh, dw, .28*dh, p.a)
			b(dx+step*.6*dw, dy+.60*dh, .27*dw, .12*dh, p.background)
			b(dx+(.11+step*.6)*dw, dy+.23*dh, .06*dw, .37*dh, p.ink)
		case 1: // Sunset over a skyline.
			b(dx+.65*dw, dy+step*.5*dh, .19*dw, .20*dh, p.b)
			for n := 0; n < 4; n++ {
				hh := .18 + .11*float64((n*2)%3)
				b(dx+float64(n)*dw/4, dy+(1-hh)*dh, .21*dw, hh*dh, p.background)
			}
		case 2: // A car crosses the screen.
			b(dx, dy+.68*dh, dw, .32*dh, p.background)
			b(dx+step*.65*dw, dy+.48*dh, .35*dw, .18*dh, p.b)
			b(dx+(.09+step*.65)*dw, dy+.35*dh, .17*dw, .13*dh, p.ink)
		}
	}
	switch r {
	case a.Spirulina:
		leaf, deep, foam, steel := rgb(0x5eb43a), rgb(0x205e3d), rgb(0xb9e467), rgb(0x708482)
		if wire {
			leaf, deep, foam, steel = p.muted, p.background, p.ink, p.edge
		}
		b(.06, .06, .58, .73, steel)
		b(.08, .10, .54, .64, deep)
		b(.10, .17, .50, .55, leaf)
		for band := 0; band < 3; band++ {
			for n := 0; n < 13; n++ {
				dx := float64(n) / 12
				dy := .25 + .164*float64(band) + .035*math.Sin(dx*2*math.Pi+float64(tick)*2*math.Pi/90+float64(band))
				b(.10+dx*.46, dy, .045, .016, foam)
			}
		}
		b(.09, .015, .52, .045, steel)
		b(.61, .16, .27, .035, steel)
		b(.85, .16, .035, .07, steel)
		b(.69, .26, .025, .55, steel)
		b(.94, .26, .025, .55, steel)
		for n := 0; n < 4; n++ {
			top := .32 + float64(n)*.14
			b(.68, top, .30, .018, steel)
		}
		if preview || producing {
			phase := float64(tick%a.DayTicks) / a.DayTicks
			if phase < .5 {
				trays := min(4, int(phase*16)+1)
				for n := 0; n < trays; n++ {
					top := .32 + float64(n)*.14
					shade := leaf
					if phase > .30 {
						shade = foam
					}
					b(.71, top-.023, .22, .022, shade)
				}
				if phase < .25 {
					b(.855, .22, .018, .08+.14*float64(trays-1), leaf)
				}
			} else if phase < .64 {
				b(.71+(phase-.5)*1.2, .75, .12, .05, foam)
			}
		}
	case a.Mycoculture, a.Hydroponics, a.Aquaculture, a.ChemicalFactory:
		for n := 0; n < 4; n++ {
			dx := .03 + .24*float64(n)
			switch r {
			case a.Mycoculture:
				for k := 0; k < 2; k++ {
					y := .38 + float64(k)*.36
					b(dx, y, .21, .04, p.muted)
					for j := 0; j < 3; j++ {
						u := dx + .025 + float64(j)*.062
						b(u, y-.08, .018, .08, p.ink)
						b(u-.018, y-.106, .055, .035, p.b)
					}
				}
			case a.Hydroponics:
				b(dx, .1, .20, .035, p.ink)
				b(dx, .68, .21, .08, p.muted)
				for j := 0; j < 4; j++ {
					u := dx + .02 + float64(j)*.045
					b(u, .48, .01, .20, p.a)
					b(u-.014, .50, .045, .06, p.a)
				}
			case a.Aquaculture:
				b(dx, .28, .22, .48, p.muted)
				b(dx+.01, .32, .20, .40, p.a)
				u := dx + .06 + .04*math.Sin(float64(tick)/40+float64(n))
				b(u, .5, .065, .05, p.background)
				b(u-.018, .49, .018, .07, p.background)
			case a.ChemicalFactory:
				b(dx, .24, .18, .50, p.edge)
				b(dx+.025, .19, .13, .06, p.muted)
				b(dx+.06, .09, .027, .12, p.muted)
				b(dx+.06, .08, .23, .026, p.muted)
				b(dx+.03, .36, .018, .27, p.b)
			}
		}
	case a.Hostel:
		for j := 0; j < 5; j++ {
			left := .035 + .19*float64(j)
			b(left, .17, .012, .65, p.muted)
			b(left+.15, .17, .012, .65, p.muted)
			for k := 0; k < 2; k++ {
				level := .35 + .34*float64(k)
				b(left, level, .16, .048, p.muted)
				b(left+.014, level-.06, .13, .06, p.b)
				b(left+.016, level-.08, .033, .045, p.ink)
				if asleep && present > j*2+k {
					b(left+.052, level-.092, .084, .07, p.a)
				}
			}
			for k := 0; k < 3; k++ {
				b(left+.141, .42+.098*float64(k), .024, .024, p.ink)
			}
		}
	case a.CommunityAILab:
		wood, plaster, glow, leaf := rgb(0x815339), rgb(0xbb8863), rgb(0xffdb90), rgb(0x619b66)
		if wire {
			wood, plaster, glow, leaf = p.edge, p.background, p.ink, p.muted
		}
		b(.01, .01, .98, .81, plaster)
		b(.03, .03, .94, .07, wood)
		// Shared worktable beneath three pendant lamps.
		for n := 0; n < 3; n++ {
			dx := .24 + .23*float64(n)
			b(dx, .09, .009, .13, wood)
			b(dx-.043, .20, .096, .047, wood)
			b(dx-.032, .247, .075, .033, glow)
			b(dx-.046, .45, .10, .12, wood)
			b(dx-.039, .465, .086, .083, glow)
			b(dx, .57, .015, .055, wood)
		}
		b(.16, .615, .69, .057, wood)
		b(.19, .665, .022, .155, wood)
		b(.81, .665, .022, .155, wood)
		for _, dx := range []float64{.08, .91} {
			b(dx-.032, .67, .066, .15, wood)
			b(dx-.006, .28, .012, .40, leaf)
			for n := 0; n < 3; n++ {
				dy := .32 + .115*float64(n)
				b(dx-.042, dy, .039, .066, leaf)
				b(dx+.005, dy-.047, .033, .071, leaf)
			}
		}
	case a.Datacenter:
		wall, steel, vent, signal := rgb(0x101620), rgb(0x354452), rgb(0x19232d), rgb(0xee684d)
		if wire {
			wall, steel, vent, signal = p.background, p.muted, p.edge, p.ink
		}
		b(.01, .01, .98, .81, wall)
		b(.04, .08, .92, .043, steel)
		for n := 0; n < 6; n++ {
			dx := .04 + .155*float64(n)
			b(dx+.05, .12, .018, .12, steel)
			b(dx, .22, .135, .59, steel)
			for shelf := 0; shelf < 4; shelf++ {
				dy := .248 + .132*float64(shelf)
				b(dx+.009, dy, .116, .105, vent)
				b(dx+.019, dy+.034, .061, .015, steel)
				if (tick/48+n+shelf)%4 != 0 {
					b(dx+.098, dy+.028, .014, .034, signal)
				}
			}
		}
	case a.Beds:
		if upgrades != 0 {
			artHeight := height / base
			drawGardenPower(dst, x, floorY-base*artHeight, rw, artHeight, upgrades, tick, wire, p)
		}
		for j := 0; j < 4; j++ {
			k := .10 + float64(j)*.22
			b(k, .46, .035, .32, p.a)
			b(k-.055, .53, .13, .07, p.a)
			b(k+.025, .39, .065, .11, p.a)
		}
		b(.05, .76, .90, .11, p.b)
	case a.Biogas, a.LargeBiogas:
		body, cap := rgb(0x854b32), rgb(0xb6784c)
		if wire {
			body, cap = p.muted, p.ink
		}
		// Inlet elbow enters the side, and a gas pipe rises from the dome.
		b(.03, .38, .07, .24, p.muted)
		b(.03, .55, .24, .07, p.muted)
		b(.49, .09, .06, .25, p.ink)
		b(.49, .08, .32, .065, p.ink)
		var dome vector.Path
		roofY := func(v float64) float32 { return float32(floorY - height + v*height/base) }
		dome.MoveTo(float32(x+.22*rw), roofY(.46))
		dome.CubicTo(float32(x+.22*rw), roofY(.17), float32(x+.81*rw), roofY(.17), float32(x+.81*rw), roofY(.46))
		dome.Close()
		vector.FillPath(dst, &dome, nil, &vector.DrawPathOptions{ColorScale: colorScale(cap), AntiAlias: true})
		b(.22, .45, .59, .31, body)
		b(.20, .44, .63, .055, cap)
		b(.17, .75, .69, .05, p.muted)
	case a.Tank, a.Treatment:
		b(.18, .25, .60, .52, p.muted)
		b(.24, .34, .48, .33, p.panel)
		liquid := p.a
		if r == a.Tank && !wire {
			liquid = rgb(0x389ce5)
		}
		b(.24, .52, .48, .15, liquid)
		b(.12, .73, .72, .07, p.b)
	case a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed:
		// A studio's bed is in the living area; larger homes have separate bedrooms.
		beds := max(1, int(r)-int(a.OneBed)+1)
		width := .94 / float64(beds+1)
		for n := 0; n <= beds; n++ {
			left := .03 + float64(n)*width
			if r != a.Apartment || n == beds {
				b(left, .19, width*.91, .42, p.muted)
				b(left+.03*width, .21, width*.79, .40, p.background)
				b(left+.79*width, .23, width*.10, .38, p.b)
			}
			if n == beds {
				b(left+.16*width, .28, .40*width, .10, p.muted)
				b(left+.13*width, .45, .52*width, .12, p.b)
				b(left+.10*width, .42, .58*width, .045, p.ink)
			} else {
				b(left+.09*width, .42, .62*width, .12, p.a)
				b(left+.10*width, .37, .19*width, .07, p.ink)
				b(left+.09*width, .54, .62*width, .035, p.muted)
			}
		}
		unit := 1. / float64(r.Width())
		b(.46-.12*unit, .005, .24*unit, .17, p.background)
		if preview || present > 0 && !asleep {
			screen(.46-.10*unit, .022, .20*unit, .115)
		}
		for n := 0; n < present; n++ {
			bed := n % beds
			k := float64(n / beds)
			left := .03 + float64(bed)*width
			if asleep {
				b(left+(.12+.13*k)*width, .36, .10*width, .065, p.b)
				b(left+(.19+.13*k)*width, .395, .16*width, .048, p.muted)
			} else {
				px := .10 + .15*float64(n%6)
				b(px, .48, .045*unit, .07, p.b)
				b(px, .55, .055*unit, .12, p.a)
			}
		}
		b(.50-.18*unit, .57, .31*unit, .035, p.b)
		b(.50-.15*unit, .605, .025*unit, .085, p.muted)
		b(.50+.09*unit, .605, .025*unit, .085, p.muted)
		b(.50+.16*unit, .53, .025*unit, .115, p.a)
		b(.50+.105*unit, .615, .08*unit, .027, p.a)
		b(.50+.16*unit, .64, .025*unit, .05, p.muted)
	case a.Library:
		for shelf := 0; shelf < 2; shelf++ {
			y := .24 + .22*float64(shelf)
			b(.05, y+.15, .52, .045, p.b)
			for n := 0; n < 8; n++ {
				h := .11 + .025*float64(n%3)
				ink := p.a
				if n%2 == 0 {
					ink = p.muted
				}
				b(.06+.06*float64(n), y+.15-h, .045, h, ink)
			}
		}
		b(.6, .59, .33, .05, p.b)
		b(.64, .64, .03, .18, p.muted)
		b(.86, .64, .03, .18, p.muted)
		for n := 0; n < min(4, present); n++ {
			xx := .61 + .075*float64(n)
			b(xx, .42, .037, .08, p.b)
			b(xx, .50, .053, .085, p.a)
			b(xx+.024, .55, .048, .027, p.ink)
		}
	case a.ArtistStudio:
		for j := 0; j < 2; j++ {
			xx := .12 + .42*float64(j)
			b(xx, .23, .30, .37, p.ink)
			b(xx+.05, .30, .095, .14, p.a)
			b(xx+.13, .40, .12, .09, p.b)
			b(xx+.13, .60, .035, .22, p.muted)
		}
	case a.Office:
		for j := 0; j < 3; j++ {
			xx := .04 + .32*float64(j)
			b(xx, .55, .27, .05, p.b)
			b(xx+.03, .60, .025, .22, p.muted)
			b(xx+.21, .60, .025, .22, p.muted)
			b(xx+.07, .31, .14, .17, p.muted)
			b(xx+.085, .33, .11, .12, p.a)
			b(xx+.13, .48, .025, .07, p.ink)
		}
	case a.Pub:
		b(.03, .43, .44, .055, p.b)
		b(.06, .49, .39, .33, p.muted)
		for j := 0; j < 4; j++ {
			px := .08 + .1*float64(j)
			b(px, .54, .065, .045, p.a)
			b(px+.027, .585, .012, .225, p.ink)
		}
		b(.84, .25, .12, .57, p.b)
		b(.855, .28, .09, .28, p.background)
		for j := 0; j < 3; j++ {
			b(.865, .32+.06*float64(j), .07, .026, p.a)
		}
		for n := 0; n < min(present, 16); n++ {
			px := .09 + .1*float64(n%4)
			py := .43
			if n%2 == 1 {
				px = .53 + .075*float64(n%4)
				py = .68 + .035*math.Sin(float64(tick)/8+float64(n))
			}
			px += float64(n/4) * .009
			b(px, py-.16, .024, .08, p.b)
			b(px, py-.08, .029, .13, p.a)
			if n%2 == 0 {
				b(px+.02, py-.04, .035, .025, p.ink)
				b(px+.047, py-.10, .015, .065, p.b)
			} else {
				b(px-.019, py-.08, .025, .035, p.ink)
				b(px+.023, py-.12, .025, .04, p.ink)
			}
		}
	case a.Theater:
		b(.03, .08, .20, .52, p.background)
		screen(.045, .10, .17, .48)
		for j := 0; j < 4; j++ {
			px := .34 + .155*float64(j)
			py := .68 - .115*float64(j)
			b(px, py+.12, .16, .82-py-.12, p.muted)
			b(px+.02, py, .10, .075, p.b)
			b(px+.10, py-.14, .026, .19, p.b)
			for k := 0; k < min(4, (present+3-j)/4); k++ {
				u := px + .028 + .012*float64(k)
				b(u, py-.19, .023, .075, p.ink)
				b(u, py-.115, .032, .115, p.a)
			}
		}
	case a.Well:
		b(.20, .18, .58, .17, p.b)
		b(.42, .32, .11, .54, p.muted)
		b(.32, .72, .31, .08, p.a)
	case a.Recycler:
		b(.08, .10, .84, .65, p.panel)
		// Three chasing arrows share a circular path, even in short blueprint thumbnails.
		cx, cy := x+.5*rw, floorY-height*.50
		radius := math.Min(.39*rw, .39*height)
		ink := rgb(0x439fed)
		if wire {
			ink = p.ink
		}
		for j := 0; j < 3; j++ {
			start := (-.5 + float64(j)*2/3) * math.Pi
			var arrow vector.Path
			point := func(angle, r float64) (float32, float32) {
				return float32(cx + r*radius*math.Cos(angle)), float32(cy + r*radius*math.Sin(angle))
			}
			arrow.MoveTo(point(start, .85))
			for k := 1; k <= 5; k++ {
				arrow.LineTo(point(start+.27*float64(k), .85))
			}
			arrow.LineTo(point(start+1.35, 1.07))
			arrow.LineTo(point(start+1.97, .66))
			arrow.LineTo(point(start+1.35, .28))
			for k := 5; k >= 0; k-- {
				arrow.LineTo(point(start+.27*float64(k), .52))
			}
			arrow.Close()
			vector.FillPath(dst, &arrow, nil, &vector.DrawPathOptions{ColorScale: colorScale(ink), AntiAlias: true})
		}
		b(.07, .75, .86, .06, p.muted)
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
	case a.Utility:
		// Switchgear, status lamps and a pair of utility pipes.
		b(.31, .18, .60, .57, p.muted)
		for j := 0; j < 3; j++ {
			k := .35 + .18*float64(j)
			b(k, .25, .13, .36, p.panel)
			b(k+.025, .30, .08, .07, p.a)
			b(k+.04, .47, .04, .08, p.ink)
		}
		b(.39, .75, .055, .10, p.b)
		b(.78, .75, .055, .10, p.b)
	case a.Lobby, a.LobbySeating:
		// A curtained window and two lounge chairs flank a low table.
		b(.14, .04, .72, .40, p.muted)
		b(.18, .08, .64, .32, p.panel)
		b(.48, .08, .035, .32, p.muted)
		b(.18, .24, .64, .025, p.muted)
		for _, cx := range []float64{.13, .75} {
			b(cx, .04, .12, .18, p.b)
			b(cx+.025, .22, .07, .19, p.b)
		}
		for _, cx := range []float64{.12, .66} {
			b(cx, .52, .20, .17, p.a)
			b(cx-.02, .66, .24, .085, p.muted)
			b(cx, .745, .035, .075, p.muted)
			b(cx+.16, .745, .035, .075, p.muted)
		}
		b(.40, .64, .20, .055, p.b)
		b(.485, .695, .035, .125, p.muted)
		if r == a.LobbySeating {
			b(.33, .755, .30, .065, p.a)
		}
	case a.Stairwell:
		for n := 0; n < 10; n++ {
			b(.06+.088*float64(n), .86-.079*float64(n), .094, .055, p.muted)
		}
	case a.Cafe:
		b(.09, .12, .42, .28, p.muted)
		b(.13, .17, .34, .18, p.panel)
		b(.06, .53, .52, .29, p.b)
		b(.04, .49, .56, .06, p.ink)
		b(.13, .31, .18, .17, p.muted)
		b(.18, .41, .06, .06, p.ink)
		b(.69, .55, .25, .05, p.b)
		b(.80, .59, .035, .23, p.muted)
		for n := 0; n < min(present, 2); n++ {
			b(.65+.25*float64(n), .46, .07, .08, p.ink)
			b(.64+.25*float64(n), .55, .09, .16, p.a)
		}
	case a.FreightShaft:
		if preview {
			b(.26, 0, .04, .82, color.White)
			b(.70, 0, .04, .82, color.White)
			cy := .26 + .21*math.Sin(float64(tick)*math.Pi/120)
			b(.30, cy, .4, .35, color.White)
			for j := 0; j < 3; j++ {
				b(.34, cy+.07+.08*float64(j), .32, .025, p.panel)
			}
		}
	case a.Lift:
		if preview {
			b(.26, 0, .04, .82, p.muted)
			b(.70, 0, .04, .82, p.muted)
			cy := .26 + .21*math.Sin(float64(tick)*math.Pi/120)
			b(.30, cy, .4, .35, p.b)
			b(.34, cy+.04, .32, .23, p.panel)
		}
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

func (g *Game) arcScene(dst *ebiten.Image, s *a.Settlement, x, y, w, h float64, p palette, active bool) {
	viewX, viewY, viewW, viewH := x, y, w, h
	if active {
		bounds := image.Rect(int(x), int(y), int(x+w), int(y+h)).Intersect(dst.Bounds())
		if bounds.Empty() {
			return
		}
		dst = dst.SubImage(bounds).(*ebiten.Image)
	}
	sky := s.Sky()
	wire := g.Theme == menu.Wireframe
	drawArcSky(dst, s, viewX, viewY, viewW, viewH, p, wire, sky)
	_, skyY, fw, skyH := arcGridFrame(viewX, viewY, viewW, viewH)
	var dx, dy float64
	if active && g.arcCamera.scale != 0 {
		dx = (g.arcCamera.left + (g.arcCamera.scale-1)/2) * fw
		dy = (g.arcCamera.top + (g.arcCamera.scale-1)/2) * skyH
	}
	drawArcHills(dst, viewX, viewW, skyY, skyH, viewY+viewH, dx, dy, sky, p, wire, s.Rate())
	ground := arcTop + arcHeight*float64(s.LobbyRow()+1)/a.Rows
	if active {
		x, y, w, h = g.arcCamera.frame(x, y, w, h)
	} else {
		x, y, w, h = arcGridFrame(x, y, w, h)
	}
	x, y, w, h = settlementFrame(s, x, y, w, h)

	westLeft := arcBayLeft(s, s.StairWest) - arcBay
	eastLeft := arcBayLeft(s, s.StairEast) + arcBay
	mirror := westLeft + eastLeft + arcBay
	box := func(u, v, bw, bh float64, c color.Color) { rect(dst, x+u*w, y+v*h, bw*w, bh*h, c) }
	dot := func(u, v, r float64, c color.Color) {
		vector.FillCircle(dst, float32(x+u*w), float32(y+v*h), float32(r*math.Min(w, h)), c, false)
	}
	groundY := y + ground*h
	if groundY < viewY+viewH {
		rect(dst, viewX, groundY, viewW, viewY+viewH-groundY, p.background)
	}
	rect(dst, viewX, groundY-1, viewW, 2, p.muted)
	cw, ch := arcBay, arcHeight/a.Rows
	// The basement is one continuous concrete shell even before any fit-outs.
	concrete := color.RGBA{116, 119, 119, 255}
	box(arcBayLeft(s, s.West), ground, arcBayLeft(s, s.East)-arcBayLeft(s, s.West)+cw, ch, concrete)
	box(arcBayLeft(s, s.West)+.006, ground+.006, arcBayLeft(s, s.East)-arcBayLeft(s, s.West)+cw-.012, ch-.013, color.RGBA{76, 79, 79, 255})

	for col := s.West; col <= s.East; col++ {
		if depth := s.BasementDepth[col]; depth > 0 {
			box(arcBayLeft(s, col), ground+ch, cw, float64(depth)*ch, color.RGBA{76, 79, 79, 255})
		}
	}
	// Rooftop planters and tanks sit above the weatherproof slab.
	westLanding, eastLanding := arcStairTopRow(s, s.StairWest), arcStairTopRow(s, s.StairEast)
	for col := s.West; col <= s.East; col++ {
		roofY := arcTop + float64(s.RoofDeckAt(col)+1)*ch
		box(arcBayLeft(s, col), roofY, cw, ground-roofY, p.panel)
	}
	wall := max(1.25, min(3., cw*w*.045))
	slab := max(1.5, min(4., ch*h*.055))
	showLabels := active && g.arcCamera.showLabels()
	hovered := -1
	if active && !g.touch && !g.arcMenu && !g.Settings {
		mx, my := g.local(ebiten.CursorPosition())
		hovered = arcTarget(s, (float64(mx)-x)/w, (float64(my)-y)/h)
	}
	if active && !g.touch && !g.arcMenu && !g.arcBuild.open && !g.arcBuild.placing && !g.Settings {
		mx, my := g.local(ebiten.CursorPosition())
		arrow, _, _ := g.raiseArrow(float64(mx), float64(my), x, y, w, h)
		if !arrow.Empty() {
			defer func() {
				ax, ay := float64(arrow.Min.X), float64(arrow.Min.Y)
				z := float64(arrow.Dx())
				rect(dst, ax, ay, z, z, p.edge)
				line(dst, ax+.5*z, ay+.8*z, ax+.5*z, ay+.22*z, 2, p.ink)
				line(dst, ax+.24*z, ay+.48*z, ax+.5*z, ay+.22*z, 2, p.ink)
				line(dst, ax+.5*z, ay+.22*z, ax+.76*z, ay+.48*z, 2, p.ink)
			}()
		}
	}
	occupants := map[int]int{}
	for n := range s.People {
		resident := &s.People[n]
		loc := arcLocation(s, resident)
		if loc >= 0 && loc < len(s.Rooms) {
			occupants[loc]++
		}
	}
	// Garage doors sit behind the freight lane. Lobby walls and all occupants draw in front.
	garageCol := a.FirstCol
	for c := s.West; c <= s.East; c++ {
		if s.IsGarage(s.LobbyRow()*a.Cols + c) {
			u := arcBayLeft(s, c)
			box(u, ground-ch, cw, ch, p.edge)
			box(u+.07*cw, ground-.82*ch, .86*cw, .82*ch, p.panel)
			for n := 0; n < 4; n++ {
				box(u+.07*cw, ground-(.81-.055*float64(n))*ch, .86*cw, .025*ch, p.muted)
			}
			garageCol = c
		}
	}
	t := float64(s.DayTick) / a.DayTicks
	dock := arcBayLeft(s, garageCol) + cw*.5
	truck := func(u float64) {
		box(u-.30*cw, ground-.31*ch, .44*cw, .22*ch, p.muted)
		box(u+.14*cw, ground-.24*ch, .16*cw, .15*ch, p.b)
		box(u+.19*cw, ground-.22*ch, .08*cw, .06*ch, p.panel)
		for _, dx := range []float64{-.21, .21} {
			dot(u+dx*cw, ground-.085*ch, .006, p.ink)
		}
	}
	if s.Last.Imported > 0 {
		left := arcBayLeft(s, s.West) - 2*cw
		truck(left + (dock-left)*t)
	}
	if s.Last.Exported > 0 {
		right := arcBayLeft(s, s.East) + 3*cw
		truck(dock + (right-dock)*t)
	}
	firstRow := min(s.Floors()+1, max(0, int(math.Floor(((viewY-y)/h-arcTop)/ch))-1))
	lastRow := max(firstRow, min(s.Floors()+1, int(math.Ceil(((viewY+viewH-y)/h-arcTop)/ch))+2))
	for i := firstRow * a.Cols; i < lastRow*a.Cols; i++ {
		r := s.Rooms[i]
		col := i % a.Cols
		if col < s.West-1 || col > s.East+1 {
			continue
		}
		u, v := arcBayLeft(s, col), arcTop+float64(i/a.Cols)*ch
		if s.RoomAnchor(i) != i {
			continue
		}
		span := 1
		for span < r.Width() && s.RoomAnchor(i+span) == i {
			span++
		}
		roomWidth := cw * float64(span)
		v -= float64(r.Height()-1) * ch
		rw, rh := roomWidth*w, float64(r.Height())*ch*h
		labelHeight := 0.
		floorY := y + v*h + rh - slab
		drawLabel := func() float64 {
			names := []string{s.RoomName(i)}
			if r == a.Center && roomWidth*w < 120 {
				names = []string{"Community", "center"}
			}
			if r == a.Beds && s.GardenPower[i] == 3 {
				names = []string{"Solarpunk", "roof garden"}
			}
			if (r == a.Kitchen || r == a.Chamber) && float64(len(r.Name())*7+8) > roomWidth*w {
				if r == a.Kitchen {
					names = []string{"Community", "Cafeteria"}
				} else {
					names = []string{"Chamber of", "Commerce"}
				}
			}
			if r == a.Utility && roomWidth*w < 96 {
				names = []string{"Utility", "room"}
			}

			return arcModuleLabel(dst, names, x+(u+roomWidth/2)*w, y+v*h+slab+1, rw, rh, p)
		}
		if r == a.Stairwell {
			continue
		} // The complete shaft is drawn across floors below.
		if s.IsGarage(i) {
			if showLabels {
				drawLabel()
			}
			continue
		}
		if r == a.Lobby || r == a.LobbySeating {
			box(u, v, cw, ch, p.panel)
		}
		if r == a.Empty {
			if i/a.Cols < s.LobbyRow() && i/a.Cols >= s.LobbyRow()-s.AccessFloors[col] {
				wood := color.Color(color.RGBA{95, 66, 50, 255})
				grain := color.Color(color.RGBA{132, 95, 68, 255})
				if g.Theme == menu.Wireframe {
					wood = p.background
					grain = p.edge
				}
				box(u, v, cw, ch, wood)
				for k := 1; k < 5; k++ {
					box(u+float64(k)*cw/5, v, 1/w, ch, grain)
				}
			}
			if active && (hovered == i || (g.arcStair == 0 && g.arcFocus && g.cursor == i)) {
				left, top := x+u*w+1, y+v*h+1
				right, bottom := x+(u+roomWidth)*w-2, y+(v+ch)*h-2
				for dx := left; dx <= right; dx += 4 {
					rect(dst, dx, top, 1, 1, p.muted)
					rect(dst, dx, bottom, 1, 1, p.muted)
				}
				for dy := top; dy <= bottom; dy += 4 {
					rect(dst, left, dy, 1, 1, p.muted)
					rect(dst, right, dy, 1, 1, p.muted)
				}
			}
		} else {
			if r != a.Lobby && r != a.LobbySeating && r != a.Beds && r != a.Tank {
				wallColor := p.edge
				if r.Housing() && (occupants[i] == 0 || s.Sleeping()) {
					wallColor = skyMix(p.edge, p.background, .75)
				}
				g.gameBox(dst, x+u*w, y+v*h, roomWidth*w-1, rh-1, wallColor)
			}
			if showLabels && !s.BuiltStop(col, i/a.Cols) && r != a.Lift && r != a.FreightShaft && (r != a.Lobby || col == (s.West+s.East)/2) {
				labelHeight = drawLabel()
			}
			rect(dst, x+u*w, floorY, rw, slab, p.muted)
			roomPalette := p
			if r.Housing() && (occupants[i] == 0 || s.Sleeping()) {
				roomPalette.a = skyMix(p.a, p.background, .74)
				roomPalette.b = skyMix(p.b, p.background, .53)
				roomPalette.muted = skyMix(p.muted, p.background, .55)
			}
			drawArcRoomArt(dst, r, x+u*w, floorY, rw, max(1., rh-slab*2-labelHeight-2), roomPalette, s.GardenPower[i], s.DayTick, g.Theme == menu.Wireframe, s.StreetLift, false, s.Production[i].Output > 0, occupants[i], s.Sleeping())
			if s.Fault(i) != "" {
				if active && rw >= 14 && rh >= 16 {
					label(dst, "!", int(x+(u+roomWidth)*w)-10, int(y+v*h)+13, p.ink)
				}
				vector.StrokeRect(dst, float32(x+u*w+2), float32(y+v*h+2), float32(rw-4), float32(rh-4), 2, rgb(0xe95a53), false)
			}

		}
		if active && g.arcStair == 0 && r != a.Empty && i == g.cursor {
			vector.StrokeRect(dst, float32(x+u*w+1), float32(y+v*h+1), float32(roomWidth*w-2), float32(rh-2), 2, p.a, false)
		}
	}
	for col := s.West; col <= s.East; col++ {
		u := arcBayLeft(s, col)
		top := s.RoofDeckAt(col) + 1
		rect(dst, x+u*w, y+(arcTop+float64(top)*ch)*h-slab, cw*w, slab, p.ink)
		for row := max(top, firstRow); row < min(lastRow, s.BasementBottom(col)+1); row++ {
			v := arcTop + float64(row)*ch
			i := row*a.Cols + col
			if anchor := s.RoomAnchor(i); s.Rooms[anchor].Height() > 1 && row < anchor/a.Cols {
				continue
			}
			rect(dst, x+u*w, y+(v+ch)*h-slab, cw*w, slab, p.muted)
			if col == s.West || row <= s.RoofDeckAt(col-1) || (row != s.LobbyRow() && s.RoomAnchor(i) == i && (s.Rooms[i] != a.Empty || s.Rooms[i-1] != a.Empty)) {
				rect(dst, x+u*w, y+v*h, wall, ch*h, p.muted)
			}
			if col == s.East || row <= s.RoofDeckAt(col+1) {
				rect(dst, x+(u+cw)*w-wall, y+v*h, wall, ch*h, p.muted)
			}
		}
	}
	rect(dst, x+arcBayLeft(s, s.West)*w, y+ground*h-slab, (arcBayLeft(s, s.East)-arcBayLeft(s, s.West)+cw)*w, slab, p.muted)
	drawCar := func(col int) {
		left := arcBayLeft(s, col)
		head := s.MachineryRow(col)
		if head < s.LobbyRow() {
			v := arcTop + float64(head)*ch
			box(left, v, cw, ch, p.edge)
			box(left+.06*cw, v+.07*ch, .88*cw, .83*ch, p.panel)
			freight := s.FreightOnly(col)
			front := s.CarCount(col, freight) - 1
			angle := float64(s.CarPositionAt(col, freight, front)) * 2 * math.Pi / (3 * a.FloorTicks)
			cx, cy := x+(left+.5*cw)*w, y+(v+.52*ch)*h
			radius := min(cw*w, ch*h) * .36
			box(left+.84*cw, v+.52*ch, .025*cw, .48*ch, p.muted)
			vector.FillCircle(dst, float32(cx), float32(cy), float32(radius), p.muted, false)
			vector.FillCircle(dst, float32(cx), float32(cy), float32(.83*radius), p.panel, false)
			for spoke := 0; spoke < 5; spoke++ {
				theta := angle + float64(spoke)*2*math.Pi/5
				line(dst, cx, cy, cx+math.Cos(theta)*radius*.86, cy+math.Sin(theta)*radius*.86, max(1., radius*.13), p.muted)
			}
			vector.FillCircle(dst, float32(cx), float32(cy), float32(radius*.19), p.b, false)
			if showLabels {
				arcModuleLabel(dst, []string{"Hoist"}, x+(left+.5*cw)*w, y+(v+.04*ch)*h, cw*w, ch*h*.35, p)
			}
		}
		for row := firstRow; row < lastRow; row++ {
			if !s.BuiltStop(col, row) {
				continue
			}
			top := arcTop + float64(row)*ch
			box(left, top, cw, ch, p.panel)
			if s.ShaftStop(col, row) {
				arcModuleLabel(dst, []string{arcFloorName(row - s.UpperRows)}, x+(left+.25*cw)*w, y+(top+.25*ch)*h, cw*w*.46, ch*h*.64, p)
			}
			rail := color.Color(p.muted)
			if s.FreightOnly(col) {
				rail = color.White
				box(left, top, cw, .025*ch, rail)
			}
			box(left+.30*cw, top, .02*cw, ch, rail)
			box(left+.68*cw, top, .02*cw, ch, rail)
		}
		freight := s.FreightOnly(col)
		u, wid := left+.32*cw, .36*cw
		for n := 0; n < s.CarCount(col, freight); n++ {
			pos := float64(s.CarPositionAt(col, freight, n)) / a.FloorTicks
			car := arcTop + (float64(s.LobbyRow())+pos+.45)*ch - slab/h
			if freight {
				box(u, car, wid, .55*ch, color.White)
				for j := 0; j < 3; j++ {
					box(u+.12*wid, car+(.13+.10*float64(j))*ch, .76*wid, .04*ch, p.panel)
				}
			} else {
				box(u, car, wid, .55*ch, p.b)
				box(u+.12*wid, car+.08*ch, .76*wid, .35*ch, p.muted)
				box(u+.48*wid, car+.08*ch, .05*wid, .35*ch, p.panel)
			}
		}
	}
	if s.StreetLift {
		drawCar(a.FirstCol)
	}
	for col := range s.Cars {
		drawCar(col)
	}

	person := func(u, v float64) { dot(u, v-.026, .008, p.b); box(u-.007, v-.020, .014, .020, p.ink) }

	point := func(i int) (float64, float64) {
		return arcBayLeft(s, i%a.Cols) + cw/2, arcTop + (float64(i/a.Cols)+1)*ch
	}
	lerp := func(from, to, f float64) float64 { return from + (to-from)*min(1., max(0., f)) }
	// Alternate the direction of successive flights so adjacent landings meet.
	stairX := func(row int, progress float64) float64 {
		// Tall modules use switchbacks. A shallow floor uses a single flight.
		flights := 1
		if ch*h > 1.25*arcStairWidth*w {
			flights = 3
		}
		k := progress * float64(flights)
		leg := min(flights-1, int(k))
		run := k - float64(leg)
		if (row+leg)%2 != 0 {
			run = 1 - run
		}
		return westLeft + (.12+.76*run)*arcStairWidth
	}
	// Each module has its own walls. Its roof landing meets the top of the cap.
	stairY := func(landing, row int, progress float64) float64 {
		v := arcTop + (float64(row)+1+progress)*ch
		if row == landing {
			v -= (1 - progress) * slab / h
		}
		return v
	}

	drawStair := func(left float64, landing, bottomRow int, right, selected bool, name string) {
		bottom := arcTop + float64(bottomRow+1)*ch
		stairTop := arcTop + float64(landing)*ch
		box(left, stairTop, arcStairWidth, bottom-stairTop, p.panel)
		for row := max(landing, firstRow); row <= min(bottomRow, lastRow-1); row++ {
			v := stairY(landing, row, 0)
			ink := p.muted
			if row == landing {
				v += slab / h
				ink = p.ink
			}
			rect(dst, x+left*w, y+v*h-slab, arcStairWidth*w, slab, ink)
		}
		outer := left
		if right {
			outer += arcStairWidth - wall/w
		}
		rect(dst, x+outer*w, y+stairTop*h, wall, (bottom-stairTop)*h, p.muted)
		// The top story encloses the landing, with a door opening onto the roof.
		inner := left + arcStairWidth - wall/w
		if right {
			inner = left
		}
		rect(dst, x+left*w, y+stairTop*h, arcStairWidth*w, slab, p.ink)
		roofDoorH := min(.68*ch*h, arcStairWidth*w*1.5)
		landingY := y + stairY(landing, landing, 0)*h
		rect(dst, x+inner*w, y+stairTop*h, wall, landingY-(y+stairTop*h), p.muted)
		doorW := arcStairWidth * w * .43
		doorX := x + (left+arcStairWidth/2)*w - doorW/2
		rect(dst, doorX, landingY-roofDoorH, doorW, roofDoorH, p.muted)
		rect(dst, doorX+wall, landingY-roofDoorH+wall, doorW-2*wall, roofDoorH-wall, p.edge)
		rect(dst, doorX+doorW*.63, landingY-roofDoorH*.45, wall, wall, p.ink)

		if showLabels {
			names := []string{"Stairwell"}
			if name != "" {
				names = []string{name, "stairwell"}
			}
			arcModuleLabel(dst, names, x+(left+arcStairWidth/2)*w, y+stairTop*h+slab+1, arcStairWidth*w, ch*h, p)
		}
		if active && selected {
			vector.StrokeRect(dst, float32(x+left*w+1), float32(y+stairTop*h+1), float32(arcStairWidth*w-2), float32((bottom-stairTop)*h-2), 2, p.a, false)
		}
		for row := max(firstRow, landing); row < min(lastRow, bottomRow); row++ {
			side := func(u float64) float64 {
				offset := u - westLeft
				if right {
					return left + arcStairWidth - offset
				}
				return left + offset
			}
			for step := 0; step < 12; step++ {
				k := float64(step) / 12
				u0, u1 := side(stairX(row, k)), side(stairX(row, float64(step+1)/12))
				v := stairY(landing, row, k)
				line(dst, x+u0*w, y+v*h, x+u1*w, y+v*h, 1.5, p.muted)
				line(dst, x+u1*w, y+v*h, x+u1*w, y+stairY(landing, row, k+1./12)*h, 1, p.muted)
				if step%4 == 0 {
					end := side(stairX(row, float64(step+4)/12))
					line(dst, x+u0*w, y+(v-.055*ch)*h, x+end*w, y+(stairY(landing, row, k+1./3)-.055*ch)*h, 1, p.muted)
				}
			}
		}
	}
	drawStair(westLeft, westLanding, s.BasementBottom(s.StairWest), false, g.arcStair == westStair, "West")
	drawStair(eastLeft, eastLanding, s.BasementBottom(s.StairEast), true, g.arcStair == eastStair, "East")
	for col := s.West; col <= s.East; col++ {
		top, bottom, ok := s.StairSpan(col)
		if !ok {
			continue
		}
		selected := g.arcFocus && g.arcStair == 0 && g.cursor%a.Cols == col && g.cursor/a.Cols >= top && g.cursor/a.Cols <= bottom
		drawStair(arcBayLeft(s, col), top, bottom, false, selected, "")
	}
	var queue []a.Passenger

	for _, resident := range s.People {
		tr := resident.Travel
		d := resident.Delivery
		col := tr.Column()
		if d.Stage >= a.ToShaft {
			col = d.Column()
		}
		shaft := arcBayLeft(s, col) + cw/2
		car := arcTop + (float64(s.LobbyRow())+float64(s.CarPositionAt(col, false, tr.Car))/a.FloorTicks+1-.55)*ch - slab/h
		routeTop := min(tr.Level+s.LobbyRow(), tr.Destination)
		if d.Amount > 0 {
			routeTop = min(d.Garden/a.Cols, d.Outlet/a.Cols, routeTop)
		}
		east := arcEastStairs(s, &resident, routeTop)
		landing := westLanding
		if east {
			landing = eastLanding
		}
		if tr.StairBay > 0 {
			if top, _, ok := s.StairSpan(tr.StairBay - 1); ok {
				landing = top
			}
		}
		travelX := func(row int, f float64) float64 {
			u := stairX(row, f)
			if tr.StairBay > 0 {
				return arcBayLeft(s, tr.StairBay-1) + u - westLeft
			}
			if east {
				return mirror - u
			}
			return u
		}
		if d.Amount > 0 && d.Stage == a.ToGarden && d.Walk > 0 {
			bx, by := point(d.Garden)
			from := travelX(d.Garden/a.Cols, 0)
			if s.ShaftStop(col, d.Garden/a.Cols) {
				from = shaft
			}
			person(lerp(from, bx, float64(d.Walk)/a.WalkTicks), by-.005)
			continue
		}
		if d.Amount > 0 && d.Stage >= a.ToShaft {
			bx, by := point(d.Garden)
			kx, ky := point(d.Outlet)
			transport := shaft

			if !d.Elevator {
				transport = travelX(d.Garden/a.Cols, 0)
			}
			u, v := transport, by
			switch d.Stage {
			case a.ToShaft:
				u = lerp(bx, transport, float64(d.Walk)/a.WalkTicks)
			case a.InTransit:
				if tr.StairTick > 0 {
					row := tr.Level + s.LobbyRow()
					f := float64(tr.StairTick-1) / a.StairFloorTicks
					if tr.Destination < row {
						row--
						f = 1 - f
					}
					u, v = travelX(row, f), stairY(landing, row, f)
				} else if d.Freight && d.Walk > 0 {
					v = arcTop + (float64(s.LobbyRow()+1)+float64(s.CarPositionAt(col, true, d.Car))/a.FloorTicks)*ch
				} else if tr.Riding {
					v = car + .50*ch
				} else {
					v = arcTop + float64(tr.Level+s.LobbyRow()+1)*ch
				}
			case a.ToOutlet:
				if !d.Elevator {
					transport = travelX(d.Outlet/a.Cols, 0)
				}
				u, v = lerp(transport, kx, float64(d.Walk)/a.WalkTicks), ky
			}
			person(u, v-.005)
			box(u+.009, v-.024, .019, .019, p.a)
			continue
		}
		switch {
		case tr.StairTick > 0:
			row := tr.Level + s.LobbyRow()
			progress := float64(tr.StairTick-1) / a.StairFloorTicks
			if tr.Destination < row {
				row--
				progress = 1 - progress
			}
			stair := travelX(row, progress)

			person(stair, stairY(landing, row, progress))
		case tr.Wait > 0:
			queue = append(queue, tr)
		case tr.Riding:
			person(shaft, car+.41*ch)
		case tr.EntryTicks > 0:
			entry := travelX(s.LobbyRow(), 0)

			if c := s.PassengerShaft(s.LobbyRow(), resident.Home/a.Cols, s.West); c >= 0 {
				entry = arcBayLeft(s, c) + cw/2
			}
			u := lerp(.015, entry, 1-float64(tr.EntryTicks)/a.EntryWalk)
			person(u, ground-.012)
		default:
			if loc := arcLocation(s, &resident); loc >= 0 && loc < len(s.Rooms) && !s.Rooms[loc].Housing() && s.Rooms[loc].LeisureReward() == 0 {
				px, py := point(loc)
				person(px+float64(resident.ID%5-2)*.12*cw, py-.006)
			}
		}
	}
	slices.SortStableFunc(queue, func(l, r a.Passenger) int { return r.Wait - l.Wait })
	counts := map[[3]int]int{}
	for _, tr := range queue {
		row, col := tr.Level+s.LobbyRow(), tr.Column()
		side := 0
		if tr.Approach > 0 {
			side = 1
		}
		slot := counts[[3]int{col, row, side}]
		counts[[3]int{col, row, side}]++
		if slot >= 8 {
			continue
		}
		// Form short ranks inside the approach-side landing, including at end bays.
		offset := .26 - .066*float64(slot%4)
		if side == 1 {
			offset = 1 - offset
		}
		u := arcBayLeft(s, col) + offset*cw
		v := arcTop + (float64(row)+1-.26*float64(slot/4))*ch - slab/h
		age := min(1., float64(tr.Wait-1)/240)
		shade := color.RGBA{R: uint8(235 * age), A: 255}
		if g.Theme == menu.Wireframe {
			shade.G = shade.R
			shade.B = shade.R
		}
		// Pale silhouettes keep freshly queued passengers visible on dark landings.
		box(u-.028*cw, v-.18*ch, .056*cw, .18*ch, p.ink)
		box(u-.020*cw, v-.16*ch, .04*cw, .15*ch, shade)
		dot(u, v-.21*ch, .0032, p.ink)
		dot(u, v-.21*ch, .0024, shade)
	}
	if showLabels {
		for key, n := range counts {
			if n > 8 {
				col, row, side := key[0], key[1], key[2]
				u := arcBayLeft(s, col) + (.02+.50*float64(side))*cw
				arcModuleLabel(dst, []string{fmt.Sprintf("+%d", n-8)}, x+(u+.22*cw)*w, y+(arcTop+(float64(row)+.15)*ch)*h, .42*cw*w, .35*ch*h, p)
			}
		}
	}
	if s.Last.Departures > 0 {
		person(.25+.73*t, ground-.012)
	}
	if active {
		g.drawArcHUD(dst, s, p)
		hint := "Select a bay"
		if !s.Has(a.Apartment) && !s.Has(a.OneBed) && !s.Has(a.TwoBed) && !s.Has(a.ThreeBed) && !s.Has(a.Hostel) {
			hint = "Build an apartment beside floor two"
		} else if s.Day == 0 && (s.Coop || s.Has(a.Franchise)) {
			hint = "Awaiting first arrival"
		} else if s.Day == 0 {
			hint = "Open a franchise to serve meals"
		} else if s.Last.Harvest > 0 {
			hint = fmt.Sprintf("Harvest  +%d meals", s.Last.Harvest)
		} else if s.Last.Departures > 0 {
			hint = s.Departure
		}
		centered(dst, hint, viewX+viewW/2, viewY+.96*viewH, p.ink)
	}
}
