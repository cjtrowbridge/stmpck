package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"image"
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
		// Inward keyboard navigation returns to the room beside the lobby entrance.
		g.cursor = a.Street * a.Cols
		if i == eastStair {
			g.cursor = g.games.Arcology.RoomAnchor(g.cursor + a.Cols - 1)
		}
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
}
func (g *Game) openArcMenu() {
	s := &g.games.Arcology
	g.arcItems = g.arcItems[:0]
	add := func(label string, build a.Room, choice int) {
		g.arcItems = append(g.arcItems, arcEntry{label, build, choice})
	}
	if g.arcStair == 0 {
		switch s.Rooms[g.cursor] {
		case a.Utility:
			if len(s.Options(g.cursor)) > 0 {
				add("Install lift   "+arcDollars(s.Quote(a.Lift)), a.Lift, 0)
			}
		case a.Empty:
			for _, r := range s.Options(g.cursor) {
				add(r.Name()+"   "+arcDollars(s.Quote(r)), r, 0)
			}
			if len(g.arcItems) == 0 {
				add("No construction available here", a.Empty, 0)
			}
		case a.Center, a.Board:
			if s.Export {
				add("Store surplus", a.Empty, 0)
			} else {
				add("Export surplus", a.Empty, 0)
			}
		case a.Well:
			if s.WellDepth < s.Table() {
				add("Redrill   "+arcDollars(s.DrillCost()), a.Empty, 0)
			}
		case a.Apartment:
			add("Next resident", a.Empty, 0)
		case a.Beds:
			if s.Harvested {
				for n, v := range []string{"Inspect harvest", "Recycling designs", "Farm designs"} {
					add(v, a.Empty, n)
				}
			}
		}
		if s.Rooms[g.cursor] == a.Beds || s.Rooms[g.cursor] == a.Tank {
			for _, r := range s.Options(g.cursor) {
				add(r.Name()+"   "+arcDollars(s.Quote(r)), r, 0)
			}
		}
		if s.Rooms[g.cursor] != a.Empty {
			add("Inspect "+s.Rooms[g.cursor].Name(), a.Empty, -1)
		}
	}
	add("Close", a.Empty, -1)
	g.arcMenu = true
	g.arcMenuRow = 0
	g.arcTapTime = time.Time{}
}
func (g *Game) chooseArcEntry(n int) {
	if n < 0 || n >= len(g.arcItems) {
		return
	}
	item := g.arcItems[n]
	s := &g.games.Arcology
	if item.build != a.Empty {
		if !s.Build(g.cursor, item.build) {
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
	row := min(44, (g.height-58)/len(g.arcItems))
	h := 40 + len(g.arcItems)*row
	x, y := (g.width-w)/2, (g.height-h)/2
	return image.Rect(x, y, x+w, y+h), row
}
func (g *Game) arcMenuTap(x, y float64) {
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
	name := s.Rooms[g.cursor].Name()
	if g.arcStair != 0 {
		name = g.arcStairName()
	}
	centered(dst, fmt.Sprintf("%s  /  Cell actions", name), x+w/2, y+20, p.ink)
	for n, item := range g.arcItems {
		top := y + 40 + float64(n*row)
		bg := p.panel
		if n == g.arcMenuRow {
			bg = p.edge
		}
		rect(dst, x+4, top+1, w-8, float64(row-2), bg)
		title := item.label
		if item.build != a.Empty && s.Cash < s.Quote(item.build) {
			title += "  (low cash)"
		}
		centered(dst, title, x+w/2, top+float64(row)/2, p.ink)
	}
}
