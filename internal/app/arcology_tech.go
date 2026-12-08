package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"math"
)

type techBranch struct {
	name  string
	rooms []a.Room
}

var sharedTech = []techBranch{
	{"Founding", []a.Room{a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed, a.Lobby, a.LobbySeating, a.Utility, a.Stairwell, a.Beds, a.SolarGarden, a.Tank, a.Well}},
	{"15 residents", []a.Room{a.Cafe, a.Library, a.Pub}},
	{"20 residents", []a.Room{a.Theater}},
	{"50 residents: expand up and down, build elevators", []a.Room{a.Lift, a.FreightShaft}},
	{"75 residents", []a.Room{a.ArtistStudio, a.Office}},
}

func charterBranches(coop bool) []techBranch {
	root := techBranch{"Ownership: investor-led partnership", []a.Room{a.Board, a.Chamber, a.Franchise}}
	sewage := a.Treatment
	if coop {
		root = techBranch{"Ownership: resident co-op", []a.Room{a.Center, a.Kitchen, a.Hostel}}
		sewage = a.Biogas
	}
	branches := []techBranch{root, sharedTech[0], {"First rooftop harvest", []a.Room{a.Recycler}}, {"Harvest + tank or well", []a.Room{sewage}}}
	branches = append(branches, sharedTech[1:]...)
	facility := a.Datacenter
	if coop {
		facility = a.CommunityAILab
	}
	branches = append(branches, techBranch{"100 residents", []a.Room{facility}})
	if coop {
		branches = append(branches, techBranch{"100 residents + biogas prerequisites", []a.Room{a.LargeBiogas}})
	}
	late := []a.Room{a.Mycoculture, a.ChemicalFactory, a.Hydroponics, a.Aquaculture, a.Spirulina}
	if !coop {
		late = append(late, a.Hostel)
	}
	branches = append(branches, techBranch{"200 residents", late})
	branches = append(branches, techBranch{"First regional delivery: prepare wafers, masks and packaging", []a.Room{a.WaferShop, a.MaskShop, a.PackagingShop}})
	for t, g := range a.Grades {
		label := g + " mask, wafer, pump, cable and frame"
		if t > 0 {
			label = "8 tested " + a.Grades[t-1] + " lots + " + g + " fit-out"
		}
		branches = append(branches, techBranch{label, []a.Room{a.Fab1000 + a.Room(t)}})
	}
	for _, section := range a.Sections[1:] {
		rooms := []a.Room{}
		for _, r := range section.Rooms {
			if r != a.ChemicalFactory {
				rooms = append(rooms, r)
			}
		}
		branches = append(branches, techBranch{section.Name, rooms})
	}
	return branches
}

var ownershipTrees = [2][]techBranch{charterBranches(false), charterBranches(true)}

func techTree(t a.TechnologyState) []techBranch {
	if t.Coop {
		return ownershipTrees[1]
	}
	return ownershipTrees[0]
}

func techCount(t a.TechnologyState) (int, int) {
	have, total := 0, 0
	for _, b := range techTree(t) {
		for _, r := range b.rooms {
			total++
			if t.Unlocked(r) {
				have++
			}
		}
	}
	return have, total
}

type techMap struct {
	open       bool
	x, y, zoom float64
	chart      *ebiten.Image
	state      a.TechnologyState
	theme      int
}

func (t *techMap) scale(x, y, f float64) {
	old := t.zoom
	t.zoom = max(.45, min(2.5, old*f))
	t.x = x - (x-t.x)*t.zoom/old
	t.y = y - (y-t.y)*t.zoom/old
}

const techWidth = 616

func (g *Game) openTech() {
	g.tech = techMap{open: true, zoom: 1, x: 8, y: 54}
}
func (g *Game) closeTech() {
	if g.tech.chart != nil {
		g.tech.chart.Deallocate()
	}
	g.tech = techMap{}
	g.pressed = false
	g.pinch = pinchGesture{}
}
func (g *Game) drawTech(dst *ebiten.Image, p palette) {
	t := &g.tech
	state := g.games.Arcology.Technology()
	if t.chart == nil || state != t.state || t.theme != int(g.Theme) {
		if t.chart == nil {
			t.chart = ebiten.NewImage(techWidth, techChartHeight(state))
		}
		t.state, t.theme = state, int(g.Theme)
		g.paintTech(t.chart, state, p)
	}
	dst.Fill(p.background)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(t.zoom, t.zoom)
	op.GeoM.Translate(t.x, t.y)
	dst.DrawImage(t.chart, op)
	rect(dst, 0, 0, float64(g.width), 46, p.panel)
	have, total := techCount(state)
	label(dst, fmt.Sprintf("Tech tree  %d/%d", have, total), 8, 18, p.ink)
	label(dst, "Drag to pan / pinch to zoom", 8, 37, p.muted)
	for i, name := range []string{"-", "+", "Close"} {
		x := float64(g.width - 128 + i*40)
		rect(dst, x, 3, 38, 38, p.edge)
		centered(dst, name, x+19, 23, p.ink)
	}
}
func techChartHeight(t a.TechnologyState) int {
	h := 0
	for _, b := range techTree(t) {
		h += 50 + 66*((len(b.rooms)+1)/2)
	}
	return h + 200
}
func (g *Game) paintTech(dst *ebiten.Image, t a.TechnologyState, p palette) {
	dst.Fill(p.background)
	y := 10
	for idx, b := range techTree(t) {
		if idx == 0 {
			line(dst, 5, 24, 9, 24, 2, p.a)
		} else {
			line(dst, 5, 24, 5, float64(y+14), 2, p.a)
			line(dst, 5, float64(y+14), 13, float64(y+14), 2, p.a)
		}
		rect(dst, 8, float64(y), 593, 28, p.edge)
		label(dst, b.name, 16, y+18, p.ink)
		y += 34
		for j, r := range b.rooms {
			row := y + (j/2)*66
			x := 32 + (j%2)*286
			line(dst, 18, float64(y-6), 18, float64(row+31), 1, p.muted)
			line(dst, float64(x-14), float64(row+31), float64(x), float64(row+31), 1, p.muted)
			if j%2 == 1 {
				line(dst, float64(x-18), float64(row-4), float64(x-18), float64(row+31), 1, p.muted)
				line(dst, 18, float64(row-4), float64(x-18), float64(row-4), 1, p.muted)
			}
			line(dst, float64(x-6), float64(row+27), float64(x), float64(row+31), 1, p.muted)
			line(dst, float64(x-6), float64(row+35), float64(x), float64(row+31), 1, p.muted)
			rect(dst, float64(x), float64(row), 268, 59, p.panel)
			g.drawBlueprintArt(dst, r, float64(x+4), float64(row+48), 43, 36, p)
			ink, status := p.a, "Available"
			if !t.Unlocked(r) {
				ink, status = p.muted, "Locked"
				if r >= a.CopperMine {
					status = "No local deposit"
				} else if r >= a.WaferShop && r <= a.Fab7 {
					status = "Regional freight"
					if t.Linked && r > a.Fab1000 {
						status = fmt.Sprintf("%d/8 prior lots", t.Qualified[r-a.Fab1000-1])
					}
				}
			}
			label(dst, r.Name(), x+54, row+13, p.ink)
			for i, l := range charterLines(arcFlow(r), 204) {
				label(dst, l, x+54, row+27+i*12, p.muted)
			}
			label(dst, status, x+54, row+55, ink)
		}
		y += 66*((len(b.rooms)+1)/2) + 16
	}
	label(dst, "Planned branches", 16, y+18, p.ink)
	for i, l := range []string{"Aquaculture -> aquaponics", "Hydroponics or aquaponics -> humidity capture"} {
		label(dst, l, 24, y+42+i*22, p.muted)
	}
}

// Handle the modal before world input so gestures cannot place buildings or pan the city.
func (g *Game) techInput() {
	t := &g.tech
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.closeTech()
		return
	}
	g.mapZoomInput()
	if g.pinch.pinching {
		return
	}
	for _, k := range []struct {
		key    ebiten.Key
		dx, dy float64
	}{{ebiten.KeyArrowRight, -8, 0}, {ebiten.KeyArrowLeft, 8, 0}, {ebiten.KeyArrowDown, 0, -8}, {ebiten.KeyArrowUp, 0, 8}} {
		if ebiten.IsKeyPressed(k.key) {
			t.x += k.dx
			t.y += k.dy
		}
	}
	ids := ebiten.AppendTouchIDs(nil)
	x, y := g.local(ebiten.CursorPosition())
	held := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	start := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if len(ids) == 1 {
		x, y = g.local(ebiten.TouchPosition(ids[0]))
		held = true
		start = inpututil.TouchPressDuration(ids[0]) == 1
	}
	if start {
		if g.retrySaveAt(float64(x), float64(y)) {
			return
		}
		if y < 46 && x >= g.width-128 {
			switch (x - g.width + 128) / 40 {
			case 0:
				t.scale(float64(g.width)/2, float64(g.height)/2, 1/1.2)
			case 1:
				t.scale(float64(g.width)/2, float64(g.height)/2, 1.2)
			default:
				g.closeTech()
				return
			}
		} else {
			g.pressed = true
			g.lx, g.ly = float64(x), float64(y)
		}
	}
	if g.pressed && held {
		t.x += float64(x) - g.lx
		t.y += float64(y) - g.ly
		g.lx, g.ly = float64(x), float64(y)
	}
	if !held {
		g.pressed = false
	}
	t.x = math.Max(min(8., float64(g.width)-techWidth*t.zoom-8), math.Min(t.x, 8))
	t.y = math.Max(min(54., float64(g.height)-float64(techChartHeight(t.state))*t.zoom-8), math.Min(t.y, 54))
}
