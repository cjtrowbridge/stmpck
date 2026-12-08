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

	"strings"
)

var arcTabs = [...]struct {
	name  string
	rooms []a.Room
}{
	{"Homes", []a.Room{a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed, a.Lobby, a.LobbySeating}},
	{"Food", []a.Room{a.Beds, a.SolarGarden, a.Kitchen, a.Franchise, a.Cafe, a.Mycoculture, a.Hydroponics, a.Aquaculture, a.Spirulina}},
	{"Infrastructure", []a.Room{a.Tank, a.Well, a.Recycler, a.Biogas, a.LargeBiogas, a.Treatment, a.CommunityAILab, a.Datacenter, a.Utility, a.Stairwell, a.Lift, a.FreightShaft}},
	{"Civic", []a.Room{a.Center, a.Board, a.Chamber, a.Pub, a.Theater, a.Library, a.ArtistStudio, a.Office}},
	{"Hotel", []a.Room{a.Hostel}},
	{"Factories", nil},
}

type arcBuilder struct {
	open, placing    bool
	tab, row, scroll int
	selected         a.Room
	message          string
	sites            []bool
	visible          [len(arcTabs)][]a.Room
	allowed          [a.RoomCount]bool
}

func (g *Game) openBuilder() {
	g.arcBuild = arcBuilder{open: true, tab: max(0, min(g.games.ArcBuildTab, len(arcTabs)-1)), scroll: max(0, min(g.games.ArcFactoryScroll, int(a.RoomCount+8)*86))}
	g.refreshBlueprints()
	g.focusVisibleBlueprint()
}

// Keyboard browsing starts on the first visible card after returning to the list.
func (g *Game) focusVisibleBlueprint() {
	b := &g.arcBuild
	b.row = 0
	if b.tab == factoryTab {
		for i, r := range b.visible[b.tab] {
			if r < a.RoomCount && g.blueprintRect(i).Max.Y > 87 {
				b.row = i
				break
			}
		}
	}
}

func (g *Game) setBuildTab(tab int) {
	b := &g.arcBuild
	b.tab = tab
	g.games.ArcBuildTab = tab
	b.message = ""
	b.selected = a.Empty
	g.scrollFactories(0)
	g.focusVisibleBlueprint()
}
func (g *Game) refreshBlueprints() {
	b := &g.arcBuild
	b.allowed = [a.RoomCount]bool{}
	s := &g.games.Arcology
	b.sites = make([]bool, len(s.Rooms))
	for i := range s.Rooms {
		for _, r := range s.Options(i) {
			b.allowed[r] = true
			if r == b.selected {
				b.sites[i] = true
			}
		}
		if s.Rooms[i] == a.Lobby || s.Rooms[i] == a.LobbySeating {
			other := a.LobbySeating
			if s.Rooms[i] == other {
				other = a.Lobby
			}
			b.allowed[other] = true
			if b.selected == other {
				b.sites[i] = true
			}
		}
	}
	for i, t := range arcTabs {
		rooms := b.visible[i][:0]
		for _, r := range t.rooms {
			if b.allowed[r] {
				rooms = append(rooms, r)
			}
		}
		b.visible[i] = rooms
	}
	g.factoryCatalog()
	b.row = min(b.row, max(0, len(b.visible[b.tab])-1))

}
func (g *Game) blueprintRect(n int) image.Rectangle {
	step := max(1, min(46, (g.height-130)/max(1, len(g.arcBuild.visible[g.arcBuild.tab]))))
	w := min(550, g.width-16)
	x := (g.width - w) / 2
	if g.arcBuild.tab == factoryTab {
		top := 87 - g.arcBuild.scroll
		for i, r := range g.arcBuild.visible[factoryTab] {
			height := 86
			if r >= a.RoomCount {
				height = 30
			}
			if i == n {
				return image.Rect(x, top, x+w, top+height)
			}
			top += height
		}
	}
	return image.Rect(x, 87+n*step, x+w, 87+(n+1)*step)
}
func (g *Game) scrollFactories(delta int) {
	b := &g.arcBuild
	if b.tab != factoryTab || len(b.visible[factoryTab]) == 0 {
		return
	}
	bottom := g.blueprintRect(len(b.visible[factoryTab])-1).Max.Y + b.scroll
	b.scroll = max(0, min(b.scroll+delta, max(0, bottom-(g.height-45))))
	g.games.ArcFactoryScroll = b.scroll
}
func (g *Game) revealFactoryRow() {
	b := &g.arcBuild
	if b.tab != factoryTab {
		return
	}
	box := g.blueprintRect(b.row)
	if box.Min.Y < 87 {
		g.scrollFactories(box.Min.Y - 87)
	} else if box.Max.Y > g.height-45 {
		g.scrollFactories(box.Max.Y - (g.height - 45))
	}
}
func (g *Game) blueprintAt(x, y float64) (int, bool) {
	if g.arcBuild.tab == factoryTab && (y < 87 || y >= float64(g.height-45)) {
		return 0, false
	}
	for i := range g.arcBuild.visible[g.arcBuild.tab] {
		if image.Pt(int(x), int(y)).In(g.blueprintRect(i)) {
			return i, true
		}
	}
	return 0, false
}
func (g *Game) selectBlueprint(n int) bool {
	b := &g.arcBuild
	if n < 0 || n >= len(b.visible[b.tab]) {
		return false
	}
	r := b.visible[b.tab][n]
	if r >= a.RoomCount {
		return false
	}
	if !b.allowed[r] || g.games.Arcology.Cash < g.games.Arcology.Quote(r) {
		return false
	}
	b.row = n
	b.selected = r
	g.refreshBlueprints()
	return true
}
func (g *Game) builderTap(x, y float64) {
	b := &g.arcBuild
	if b.placing {
		if y >= float64(g.height-62) {
			g.arcBuild = arcBuilder{}
			return
		}
		g.dropBlueprint(g.buildTarget(x, y))
		return
	}
	if y < 38 && x >= float64(g.width-70) {
		g.arcBuild = arcBuilder{}
		return
	}
	if y >= 40 && y < 80 {
		g.setBuildTab(max(0, min(len(arcTabs)-1, int(x)*len(arcTabs)/g.width)))
		return
	}
	if n, ok := g.blueprintAt(x, y); ok {
		if g.factoryRowAction(n) {
			return
		}
		if g.selectBlueprint(n) {
			b.open = false
			b.placing = true
		}
	}
}
func (g *Game) buildTarget(x, y float64) int {
	bx, by, w, h := g.gameRect()
	if x < bx || x >= bx+w || y < by || y >= by+h {
		return -1
	}
	gx, gy, gw, gh := g.arcCamera.frame(bx, by, w, h)
	s := &g.games.Arcology
	gx, gy, gw, gh = settlementFrame(s, gx, gy, gw, gh)
	i := arcTarget(s, (x-gx)/gw, (y-gy)/gh)
	if i == westStair || i == eastStair {
		col := s.StairWest - 1
		if i == eastStair {
			col = s.StairEast + 1
		}
		if col >= s.West && col <= s.East {
			return -1
		}
		row := int(((y-gy)/gh - arcTop) * a.Rows / arcHeight)
		if col >= 0 && col < a.Cols && row >= 0 && row < s.Floors() {
			return row*a.Cols + col
		}
		return -1
	}
	return s.RoomAnchor(i)
}
func (g *Game) dropBlueprint(i int) {
	b := &g.arcBuild
	s := &g.games.Arcology
	if i >= 0 && i < len(s.Rooms) && (s.Build(i, b.selected) || ((s.Rooms[i] == a.Lobby || s.Rooms[i] == a.LobbySeating) && s.Replace(i, b.selected))) {
		g.cursor = i
		g.arcFocus = true
		g.arcStair = 0
		g.arcChoice = 0
		g.arcBuild = arcBuilder{}
		g.saveGames()
		return
	}
	b.open = true
	b.placing = false
	b.message = "Choose a valid bay with sufficient funds."
	g.refreshBlueprints()
}
func (g *Game) drawBuilder(dst *ebiten.Image, p palette) {
	b := &g.arcBuild
	s := &g.games.Arcology
	if b.placing {
		label(dst, "Place "+b.selected.Name()+"  /  Esc cancels", 12, g.height-66, p.ink)
		x, y, w, h := g.gameRect()
		gx, gy, gw, gh := g.arcCamera.frame(x, y, w, h)
		gx, gy, gw, gh = settlementFrame(s, gx, gy, gw, gh)
		for i := range b.sites {
			if !b.sites[i] {
				continue
			}
			u, v := gx+gw*arcBayLeft(s, i%a.Cols), gy+gh*(arcTop+float64(i/a.Cols)*arcHeight/a.Rows)
			if v >= y && v+gh*arcHeight/a.Rows <= y+h {
				stroke := float32(1)
				ink := p.a
				if g.pressed && g.buildTarget(g.lx, g.ly) == i || !g.pressed && g.cursor == i {
					stroke = 3
					ink = p.ink
				}
				vector.StrokeRect(dst, float32(u+1), float32(v+1-float64(b.selected.Height()-1)*gh*arcHeight/a.Rows), float32(gw*arcBay*float64(b.selected.Width())-2), float32(float64(b.selected.Height())*gh*arcHeight/a.Rows-2), stroke, ink, false)
			}
		}
		return
	}
	if !b.open {
		return
	}
	dst.Fill(p.background)
	label(dst, "Build", 12, 24, p.ink)
	centered(dst, arcDollars(s.Cash), float64(g.width)/2, 20, p.a)
	label(dst, "Close", g.width-54, 24, p.ink)
	for i, t := range arcTabs {
		w := float64(g.width) / float64(len(arcTabs))
		bg := p.panel
		if i == b.tab {
			bg = p.edge
		}
		rect(dst, float64(i)*w+1, 40, w-2, 40, bg)
		if float64(len(t.name)*7+4) > w {
			arcModuleLabel(dst, []string{t.name}, (float64(i)+.5)*w, 55, w, 40, p)
		} else {
			centered(dst, t.name, (float64(i)+.5)*w, 60, p.ink)
		}
	}
	screen := dst
	if b.tab == factoryTab && g.height > 132 {
		dst = dst.SubImage(image.Rect(0, 87, g.width, g.height-45)).(*ebiten.Image)
	}
	for i, r := range b.visible[b.tab] {
		box := g.blueprintRect(i)
		if !box.Overlaps(dst.Bounds()) {
			continue
		}
		if r >= a.RoomCount {
			ink := p.muted
			if i == b.row {
				ink = p.a
			}
			rect(dst, float64(box.Min.X), float64(box.Min.Y+1), float64(box.Dx()), float64(box.Dy()-2), p.edge)
			label(dst, a.Sections[r-a.RoomCount].Name, box.Min.X+10, (box.Min.Y+box.Max.Y)/2+4, ink)
			continue
		}
		ink, bg := p.ink, p.panel
		if i == b.row {
			bg = p.edge
		}
		price := arcDollars(s.Quote(r))
		if b.tab == factoryTab {
			price = "$" + compactNumber(float64(s.Quote(r)))
		}
		if !b.allowed[r] || s.Cash < s.Quote(r) {
			ink = p.muted
			bg = p.background
		}
		rect(dst, float64(box.Min.X), float64(box.Min.Y+1), float64(box.Dx()), float64(box.Dy()-2), bg)
		y := box.Min.Y + box.Dy()/2 + 4
		height := float64(box.Dy() - 7)
		available := max(1, box.Dx()-len(price)*7-len(r.Name())*7-28)
		width := min(float64(available), height*float64(r.Width()), 68.)
		g.drawBlueprintArt(dst, r, float64(box.Min.X+4), float64(box.Max.Y-4), width, height, p)
		if b.tab == factoryTab {
			left := box.Min.X + int(width) + 9
			top := box.Min.Y + 17
			cardLine(dst, r.Name(), left, top, box.Max.X-left-len(price)*7-15, ink)
			label(dst, price, box.Max.X-10-7*len(price), top, ink)
			capacity := max(1, (box.Max.X-left-7)/7)
			text := ""
			for _, word := range strings.Fields(factoryDescription(r)) {
				if text != "" && len(text)+len(word)+1 > capacity {
					top += 14
					label(dst, text, left, top, ink)
					text = ""
				}
				if text != "" {
					text += " "
				}
				text += word
			}
			label(dst, text, left, top+14, ink)
			reason := s.LockReason(r)
			if reason == "" && !b.allowed[r] {
				reason = "No eligible bay"
			}
			if reason != "" {
				cardLine(dst, reason, left, box.Max.Y-5, box.Max.X-left-7, p.muted)
			}
			continue
		}
		if flow := arcFlow(r); flow != "" {
			y -= 6
			label(dst, flow, box.Min.X+int(width)+9, y+14, ink)
		}
		label(dst, r.Name(), box.Min.X+int(width)+9, y, ink)
		label(dst, price, box.Max.X-10-7*len(price), y, ink)
	}
	dst = screen
	if b.tab == factoryTab && len(b.visible[factoryTab]) > 0 {
		view := g.height - 45 - 87
		content := g.blueprintRect(len(b.visible[factoryTab])-1).Max.Y + b.scroll - 87
		if content > view && view > 0 {
			x := float64(g.blueprintRect(0).Max.X + 2)
			rect(dst, x, 87, 3, float64(view), p.panel)
			rect(dst, x, 87+float64(b.scroll*view)/float64(content), 3, float64(view*view)/float64(content), p.muted)
		}
	}
	if len(b.visible[b.tab]) == 0 {
		centered(dst, "No available sites", float64(g.width)/2, 110, p.muted)
	}
	msg := b.message
	if msg == "" {
		msg = "Select a module, then choose a bay."
	}
	centered(dst, msg, float64(g.width)/2, float64(g.height-20), p.muted)
}

func (g *Game) drawBlueprintArt(dst *ebiten.Image, r a.Room, x, floor, width, height float64, p palette) {
	if r.Height() > 1 {
		width = min(width, height*float64(r.Width())/float64(r.Height()))
		height = min(height, width*float64(r.Height())/float64(r.Width()))
	}
	art := r
	power := uint8(0)
	if r == a.SolarGarden {
		art = a.Beds
		power = 3
	}
	people := 0
	if r.LeisureReward() > 0 {
		people = 4
	}
	drawArcRoomArt(dst, art, x, floor, width, height, p, power, int(g.tick), g.Theme == menu.Wireframe, false, true, true, false, people, false)
}

func cardLine(dst *ebiten.Image, str string, x, y, width int, ink color.Color) {
	scale := min(1., float64(max(1, width))/float64(max(1, len(str)*7)))
	op := &ebiten.DrawImageOptions{}
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(ink)
	text.DrawWithOptions(dst, str, basicfont.Face7x13, op)
}
func arcFlow(r a.Room) string {
	if r.Manufacturing() {
		return factoryDescription(r)
	}
	if r.Industry() {
		return r.Recipe().Description
	}
	if r == a.Hostel {
		return "40 beds; $10/night or $300/month each"
	}
	if r.Housing() {
		return fmt.Sprintf("Up to %d residents; earns rent", r.Places())
	}
	switch r {
	case a.Library:
		return "Free entry, low leisure reward"
	case a.ArtistStudio, a.Office:
		return fmt.Sprintf("%d jobs at double pay; pays rent", r.TenantJobs())
	case a.Pub, a.Theater:
		return fmt.Sprintf("$%d entry, medium leisure reward", r.EntryFee())
	case a.Beds:
		return "Growers produce meals"
	case a.SolarGarden:
		return "Growers, sun & wind: meals + power"
	case a.Kitchen:
		return "Food + wages to free meals"
	case a.Franchise:
		return "Food + wages to paid meals"
	case a.Lobby, a.LobbySeating:
		return "Power for public access"
	case a.Center:
		return "Power for community services"
	case a.Chamber, a.Board:
		return "Power for commerce and governance"
	case a.Stairwell:
		return "Connects this landing to the lobby"
	case a.Lift:
		return "Passenger car from lobby to landing"
	case a.Cafe:
		return "$3 visit, low leisure reward"
	case a.FreightShaft:
		return "Dedicated cars for goods deliveries"
	case a.Tank:
		return "Rain to stored water"
	case a.Well:
		return "Pumps up to 24 m3 of water per day"
	case a.Recycler:
		return "Power + garbage to recycling"
	case a.CommunityAILab:
		return "Free AI: +50% local production"
	case a.Datacenter:
		return "+50% output; provider takes 90% of gain"
	case a.LargeBiogas:
		return "Sewage + water: up to 1,440 power/day"
	case a.Biogas:
		return "Water + sewage: recycling & power"
	case a.Treatment:
		return "Water + power remove sewage"
	case a.Utility:
		return "Imports deficits; exports spare power"
	}
	return ""
}
