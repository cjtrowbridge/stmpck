package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"image"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

type arcEntry struct {
	label  string
	build  a.Room
	choice int
}

func (g *Game) arcStairName() string {
	if g.arcStair == westStair {
		return "West stairwell"
	}
	return "East stairwell"
}

func (g *Game) tapArcCell(i int, now time.Time) {
	g.arcStair = 0
	if i == westStair || i == eastStair {
		g.arcStair = i
		s := &g.games.Arcology
		col := s.StairWest
		if i == eastStair {
			col = s.StairEast
		}
		g.cursor = g.cursor/a.Cols*a.Cols + col
	} else {
		i = g.games.Arcology.RoomAnchor(i)
	}
	g.arcFocus = i >= 0
	if i < 0 {
		g.arcTapTime = time.Time{}
		return
	}
	if !g.arcTapTime.IsZero() && i == g.arcLastCell && now.Sub(g.arcTapTime) <= 450*time.Millisecond {
		g.openArcMenu()
		return
	}
	if i != g.cursor {
		g.arcChoice = 0
	}
	if g.arcStair == 0 {
		g.cursor = i
	}
	g.arcLastCell = i
	g.arcTapTime = now
	s := &g.games.Arcology
	if g.arcStair != 0 || s.MachineryAt(g.cursor%a.Cols, g.cursor/a.Cols) || s.Rooms[g.cursor] != a.Empty {
		g.openArcMenu()
		g.arcInspect.opened = now
	}
}
func (g *Game) openArcSpeedMenu() {
	g.arcInspect.title = ""
	g.arcMenu, g.arcSpeedMenu, g.arcReplacing = true, true, false
	g.arcItems = g.arcItems[:0]
	for i, rate := range a.Speeds {
		label := fmt.Sprintf("%dx", rate)
		if rate == 1 {
			label += "  (default)"
		}
		if rate == g.games.Arcology.Rate() {
			g.arcMenuRow = i
			label += "  (current)"
		}
		g.arcItems = append(g.arcItems, arcEntry{label: label, choice: rate})
	}
	g.arcItems = append(g.arcItems, arcEntry{label: "Cancel"})
}
func (g *Game) openArcMenu() {
	g.arcInspect.title = ""
	g.arcFocus = true
	g.arcSpeedMenu = false
	g.arcReplacing = false
	g.arcMenu = true
	g.arcTapTime = time.Time{}
	if g.arcStair != 0 || g.games.Arcology.MachineryAt(g.cursor%a.Cols, g.cursor/a.Cols) || g.games.Arcology.Rooms[g.cursor] != a.Empty {
		g.inspectArc(0)
		return
	}
	g.arcItems = g.arcModuleActions(g.arcItems[:0])
	g.arcItems = append(g.arcItems, arcEntry{label: "Close", choice: -1})
	g.arcMenuRow = 0
}

func (g *Game) arcModuleActions(items []arcEntry) []arcEntry {
	s := &g.games.Arcology
	add := func(label string, build a.Room, choice int) { items = append(items, arcEntry{label, build, choice}) }
	if g.arcStair == 0 {
		r := s.Rooms[g.cursor]
		if r.Manufacturing() || r == a.Center || r == a.Board || r == a.CommunityAILab || r == a.Datacenter || r.Housing() && s.Goods("frame") > 0 {
			add("Manufacturing and freight", a.Empty, arcManufacture)
		}
	}
	if r, _ := g.extensionChoice(g.cursor, g.arcStair, false); r != a.Empty {
		add("Extend up one floor   "+arcDollars(s.Quote(r)), a.Empty, arcExtend)
	}
	if r, _ := g.extensionChoice(g.cursor, g.arcStair, true); r != a.Empty {
		add("Extend down one floor   "+arcDollars(s.Quote(r)), a.Empty, arcExtendDown)
	}
	if g.arcStair == 0 && (s.BuiltStop(g.cursor%a.Cols, g.cursor/a.Cols) || s.MachineryAt(g.cursor%a.Cols, g.cursor/a.Cols)) {
		add("Remove entire shaft", a.Empty, arcRemoveShaft)
	}
	if g.arcStair == 0 && s.MachineryAt(g.cursor%a.Cols, g.cursor/a.Cols) {
		return items
	}
	if g.arcStair == 0 {
		col, row := g.cursor%a.Cols, g.cursor/a.Cols
		if s.BuiltStop(col, row) {
			toggle := "Enable"
			if s.ShaftStop(col, row) {
				toggle = "Disable"
			}
			add(fmt.Sprintf("%s floor %s", toggle, arcFloorName(row-s.UpperRows)), a.Empty, arcStop)
			for _, freight := range []bool{false, true} {
				n := s.CarCount(col, freight)
				if n > 0 && n < a.MaxCars {
					name, action := "passenger", arcAddPassenger
					if freight {
						name, action = "freight", arcAddFreight
					}
					add(fmt.Sprintf("Add %s car   %s", name, arcDollars(a.ExtraCarCost)), a.Empty, action)
				}
			}
		}
		if s.Rooms[g.cursor] == a.Lobby || s.Rooms[g.cursor] == a.LobbySeating {
			style := "Garage"
			if s.IsGarage(g.cursor) {
				style = "Lobby"
			}
			add("Show as "+style+"  (free)", a.Empty, arcGarage)
		}
		switch s.Rooms[g.cursor] {
		case a.Lift, a.Lobby, a.LobbySeating:
			for _, r := range s.Options(g.cursor) {
				add("Install "+r.Name()+"   "+arcDollars(s.Quote(r)), r, 0)
			}
		case a.Empty:
			for _, r := range s.Options(g.cursor) {
				add(r.Name()+"   "+arcDollars(s.Quote(r)), r, 0)
			}
			if len(items) == 0 {
				add("No construction available here", a.Empty, 0)
			}
		case a.Center, a.Board:
			add("Trade policy", a.Empty, arcTrade)
			add("Budget", a.Empty, arcBudget)
		case a.Hostel:
			price := "Use $300 monthly rate"
			if s.MonthlyHostels[g.cursor] {
				price = "Use $10 nightly rate"
			}
			add(price, a.Empty, arcHostelRate)
		case a.Well:
			setting := "Off"
			if s.AutoRedrill {
				setting = "On"
			}
			add("Auto-redrill: "+setting, a.Empty, arcAutoDrill)
			if s.WellDepth < s.Table() {
				add("Redrill   "+arcDollars(s.DrillCost()), a.Empty, arcRedrill)
			}

		}
		if s.Rooms[g.cursor] == a.Beds {
			for _, r := range s.Options(g.cursor) {
				if r == a.SolarGarden {
					add(r.Name()+"   "+arcDollars(s.Quote(r)), r, 0)
				}
			}
		}
		if s.Rooms[g.cursor] != a.Empty {
			add("Residents", a.Empty, arcRoster)
			if s.Rooms[g.cursor] != a.Lift && s.Rooms[g.cursor] != a.Stairwell && s.Rooms[g.cursor] != a.FreightShaft {
				add("Replace", a.Empty, -2)
			}
			if s.Rooms[g.cursor] == a.Lobby || s.Rooms[g.cursor] == a.LobbySeating {
				add("New Game", a.Empty, -4)
			}
		}
	} else {
		add("Residents", a.Empty, arcRoster)
		if g.stairExtension() >= 0 {
			add("Extend building", a.Empty, -2)
		}
	}
	return items
}
func (g *Game) stairExtension() int {
	s := &g.games.Arcology
	col := s.StairWest - 1
	if g.arcStair == eastStair {
		col = s.StairEast + 1
	}
	if col < 0 || col >= a.Cols || col >= s.West && col <= s.East {
		return -1
	}
	return g.cursor/a.Cols*a.Cols + col
}
func (g *Game) chooseArcEntry(n int) {
	if n < 0 || n >= len(g.arcItems) {
		return
	}
	item := g.arcItems[n]
	s := &g.games.Arcology
	if item.choice == arcRemoveShaft {
		g.inspectArc(arcRemoveShaft)
		return
	}
	if item.choice == arcConfirmRemoval && g.arcInspect.resident == arcRemoveShaft {
		if s.RemoveShaft(g.cursor % a.Cols) {
			g.arcMenu = false
			g.arcInspect = arcInspection{}
			g.saveGames()
		}
		return
	}
	if g.chooseIndustrial(item.choice) {
		return
	}
	if g.arcInspect.title != "" && (g.arcInspect.resident != 0 || item.choice == arcInfoLine || item.choice == arcPrevPage || item.choice == arcNextPage) {
		switch item.choice {
		case arcInfoLine:
			return
		case arcPrevPage:
			g.arcInspect.page--
			g.showArcInspection()
		case arcNextPage:
			g.arcInspect.page++
			g.showArcInspection()
		case arcRoster:
			g.inspectArc(arcRoster)
		case arcModuleBack:
			g.openArcMenu()
		case arcWages, arcRents:
			g.inspectArc(item.choice)
		case arcChemicalPolicy:
			s.ExportChemicals = !s.ExportChemicals
			g.inspectArc(arcChemicals)
		case arcResetRate:
			if g.arcInspect.resident == arcWages {
				s.HourlyCents = 0
			} else {
				s.MonthlyRent = 0
				s.RentSet = false
			}
			g.inspectArc(g.arcInspect.resident)
		case arcMinusBig, arcMinusSmall, arcPlusSmall, arcPlusBig:
			step := map[int]int{arcMinusBig: -100, arcMinusSmall: -1, arcPlusSmall: 1, arcPlusBig: 100}[item.choice]
			if g.arcInspect.resident == arcWages {
				s.SetWage(s.WageRate() + step)
			} else {
				s.SetRent(s.RentRate() + step)
			}
			g.inspectArc(g.arcInspect.resident)
		case arcBudget:
			g.arcAccounts(arcBudget)
		case arcStore, arcExport:
			s.Export = item.choice == arcExport
			g.arcAccounts(g.arcInspect.resident)
		case arcEarlier, arcLater:
			months := s.AccountReports()
			n := len(months) - 1
			for j, m := range months {
				if m.Month == g.arcInspect.month {
					n = j
					break
				}
			}
			if item.choice == arcEarlier {
				n--
			} else {
				n++
			}
			if n >= 0 && n < len(months) {
				g.arcInspect.month = months[n].Month
				if n == len(months)-1 {
					g.arcInspect.month = ""
				}
				g.arcAccounts(g.arcInspect.resident)
			}
		case -1:
			g.arcMenu = false
		default:
			g.inspectArc(item.choice)
		}
		return
	}
	if item.choice == arcTrade || item.choice == arcBudget {
		g.arcInspect.month = ""
		g.arcAccounts(item.choice)
		return
	}
	switch item.choice {
	case arcStop:
		s.ToggleStop(g.cursor%a.Cols, g.cursor/a.Cols)
	case arcGarage:
		s.ToggleGarage(g.cursor)
	case arcAddPassenger, arcAddFreight:
		s.AddCar(g.cursor%a.Cols, item.choice == arcAddFreight)
	}
	if item.choice == arcStop || item.choice == arcGarage || item.choice == arcAddPassenger || item.choice == arcAddFreight {
		g.saveGames()
		g.openArcMenu()
		return
	}
	if item.choice == arcHostelRate && s.Rooms[g.cursor] == a.Hostel {
		if s.MonthlyHostels[g.cursor] {
			delete(s.MonthlyHostels, g.cursor)
		} else {
			if s.MonthlyHostels == nil {
				s.MonthlyHostels = map[int]bool{}
			}
			s.MonthlyHostels[g.cursor] = true
		}
		g.saveGames()
		g.openArcMenu()
		return
	}
	if item.choice == arcAutoDrill {
		s.AutoRedrill = !s.AutoRedrill
		g.saveGames()
		g.openArcMenu()
		return
	}
	if item.choice == arcExtend || item.choice == arcExtendDown {
		g.extendTransport(g.cursor, g.arcStair, item.choice == arcExtendDown)
		return
	}
	if item.choice == arcRedrill {
		if s.Redrill() {
			g.openArcMenu()
		}
		return
	}
	if item.choice == arcRoster {
		g.inspectArc(arcRoster)
		return
	}
	if g.arcSpeedMenu {
		if item.choice > 0 {
			s.Speed = item.choice
		}
		g.arcMenu, g.arcSpeedMenu = false, false
		return
	}
	if item.choice == -4 {
		g.arcMenu = false
		g.prepareNewGame()
		return
	}
	if item.choice == -2 {
		g.arcInspect.title = ""
		g.arcReplacing = true
		g.arcItems = g.arcItems[:0]
		opts := s.Replacements(g.cursor)
		if g.arcStair != 0 {
			opts = s.Options(g.stairExtension())
		}
		for _, r := range opts {
			g.arcItems = append(g.arcItems, arcEntry{r.Name() + "   " + arcDollars(s.Quote(r)), r, 0})
		}
		g.arcItems = append(g.arcItems, arcEntry{"Back", a.Empty, -3})
		g.arcMenuRow = 0
		return
	}
	if item.choice == -3 {
		g.openArcMenu()
		return
	}
	if item.build != a.Empty || (g.arcReplacing && item.choice == 0) {
		if g.arcReplacing {
			if g.arcStair != 0 {
				i := g.stairExtension()
				if !s.Build(i, item.build) {
					return
				}
				g.cursor = i
				g.arcStair = 0
			} else if !s.Replace(g.cursor, item.build) {
				return
			}
		} else if !s.Build(g.cursor, item.build) {
			return
		}
		g.arcChoice = 0
	} else if item.choice >= 0 {
		if s.Rooms[g.cursor] == a.Beds {
			g.arcChoice = item.choice
		} else if s.Rooms[g.cursor] != a.Empty {
			g.arcUse()
		}
	}
	g.arcMenu = false
}
func (g *Game) arcMenuLayout() (image.Rectangle, int) {
	w := min(380, g.width-16)
	limit := 44
	if g.arcInspect.title != "" && (isFlowReport(g.arcInspect.resident) || g.arcInspect.resident == arcBudget || g.arcInspect.resident == arcTrade) {
		w = min(520, g.width-16)
		limit = 28
	}
	row := min(limit, (g.height-58)/len(g.arcItems))
	h := 40 + len(g.arcItems)*row
	x, y := (g.width-w)/2, (g.height-h)/2
	return image.Rect(x, y, x+w, y+h), row
}
func (g *Game) arcMenuTap(x, y float64) {
	if !g.arcInspect.opened.IsZero() {
		q := &g.arcInspect
		double := time.Since(q.opened) <= 450*time.Millisecond && x >= q.tapX-5 && x <= q.tapX+5 && y >= q.tapY-5 && y <= q.tapY+5
		q.opened = time.Time{}
		if double {
			return
		}
	}
	r, row := g.arcMenuLayout()
	if !image.Pt(int(x), int(y)).In(r) {
		g.arcMenu = false
		return
	}
	if int(y) >= r.Min.Y+40 {
		g.chooseArcEntry((int(y) - r.Min.Y - 40) / row)
	}
}
func (g *Game) drawArcMenu(dst *ebiten.Image, p palette) {
	r, row := g.arcMenuLayout()
	x, y, w := float64(r.Min.X), float64(r.Min.Y), float64(r.Dx())
	rect(dst, x-2, y-2, w+4, float64(r.Dy()+4), p.muted)
	rect(dst, x, y, w, float64(r.Dy()), p.background)
	s := &g.games.Arcology
	name := s.RoomName(g.cursor)
	if g.arcStair != 0 {
		name = g.arcStairName()
	}
	title := name
	if g.arcSpeedMenu {
		title = "Choose game speed"
	}
	if g.arcInspect.title != "" {
		title = g.arcInspect.title
	}
	funds := s.Cash
	if g.arcReplacing {
		title = "Replace   /   Credit " + arcMoney(s.Refund(g.cursor), s.RefundCents(g.cursor))
		if g.arcStair != 0 {
			title = "Replace / move stairs outward"
		} else {
			funds += s.Refund(g.cursor) + (s.RefundCents(g.cursor)+s.CreditCents)/100
		}
	}
	centered(dst, title, x+w/2, y+20, p.ink)
	for n, item := range g.arcItems {
		top := y + 40 + float64(n*row)
		bg := p.panel
		if n == g.arcMenuRow {
			bg = p.edge
		}
		if (isFlowReport(g.arcInspect.resident) || g.arcInspect.resident == arcTrade || g.arcInspect.resident == arcBudget) && g.arcInspect.title != "" && item.choice == arcInfoLine {
			name, value, has := strings.Cut(item.label, "\t")
			indent := 18
			ink := p.muted
			if !has || strings.HasPrefix(name, "Total") || strings.Contains(name, "balance") || name == "All recorded trade" {
				indent = 8
				ink = p.ink
			}
			base := int(top) + row/2 + 4
			label(dst, name, int(x)+indent, base, ink)
			if has {
				label(dst, value, int(x+w)-8-7*len(value), base, ink)
			}
			continue
		}
		if g.arcInspect.title != "" && item.choice == arcInfoLine {
			centered(dst, item.label, x+w/2, top+float64(row)/2, p.muted)
			continue
		}
		rect(dst, x+4, top+1, w-8, float64(row-2), bg)
		if item.build != a.Empty {
			ink := p.ink
			if funds < s.Quote(item.build) {
				ink = p.muted
			}
			height := float64(row - 7)
			width := min(height*float64(item.build.Width()), 58., max(1., w-20-float64(len(item.label)*7)))
			g.drawBlueprintArt(dst, item.build, x+7, top+float64(row)-4, width, height, p)
			label(dst, item.label, int(x+width+12), int(top)+row/2+4, ink)
			continue
		}
		centered(dst, item.label, x+w/2, top+float64(row)/2, p.ink)
	}
}
