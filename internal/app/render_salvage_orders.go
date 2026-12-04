package app

import (
	sc "ebe-boilerplate/salvagecorps"
	art "ebe-boilerplate/salvagecorps/view"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"slices"
)

func (g *Game) startOrders(o sc.Object) {
	y := &g.games.Salvage
	y.Observe(o.Site)
	ui := &g.salvageUI
	ui.exceptions = -1
	ui.draft = y.ShipDefense(o.Site).Orders
	ui.draft.Except = slices.Clone(ui.draft.Except)
}
func (g *Game) equipmentStep() float64 {
	if g.salvageUI.tactical {
		return float64(min(40, max(22, g.height/16)))
	}
	return 44
}
func (g *Game) equipmentBottom(actions int) float64 {
	bottom := float64(g.height-8) - float64(actions)*g.equipmentStep()
	if g.salvageUI.tactical {
		bottom -= float64(4*g.orderRowHeight() + 24)
	}
	return bottom
}
func (g *Game) orderRowHeight() int { return min(36, max(20, g.height/17)) }
func (g *Game) exceptionContacts() []sc.Site {
	ui := &g.salvageUI
	list := slices.Clone(g.games.Salvage.ShipDefense(ui.target.Site).Recent[ui.exceptions])
	slices.Reverse(list)
	for _, s := range ui.draft.Except {
		if s.Slot == sc.ContactKinds[ui.exceptions] && !slices.Contains(list, s) {
			list = append(list, s)
		}
	}
	return list
}
func (g *Game) tacticalChoices() []string {
	ui := &g.salvageUI
	if ui.exceptions >= 0 {
		list := g.exceptionContacts()
		var a []string
		start := ui.page * 4
		for _, s := range list[start:min(len(list), start+4)] {
			v := "Targetable"
			if slices.Contains(ui.draft.Except, s) {
				v = "Protected"
			}
			a = append(a, fmt.Sprintf("%s  (%d,%d)  /  %s", g.games.Salvage.ContactName(s), s.X, s.Y, v))
		}
		if len(list) > 4 {
			a = append(a, "Next contacts")
		}
		return append(a, "Back to orders")
	}
	var a []string
	for i := range sc.ContactKinds {
		v := "Kill: off"
		if ui.draft.Kill[i] {
			v = "Kill: on"
		}
		a = append(a, v, "Exceptions")
	}
	return append(a, "Save orders")
}
func (g *Game) chooseOrder(i int) {
	ui := &g.salvageUI
	if ui.exceptions >= 0 {
		opts := g.tacticalChoices()
		switch opts[i] {
		case "Back to orders":
			ui.exceptions = -1
			ui.page = 0
			ui.choice = 0
		case "Next contacts":
			ui.page = (ui.page + 1) % ((len(g.exceptionContacts()) + 3) / 4)
			ui.choice = 0
		default:
			s := g.exceptionContacts()[ui.page*4+i]
			if j := slices.Index(ui.draft.Except, s); j >= 0 {
				ui.draft.Except = slices.Delete(ui.draft.Except, j, j+1)
				if ui.page*4 >= len(g.exceptionContacts()) {
					ui.page = 0
				}
				ui.choice = 0
			} else {
				ui.draft.Except = append(ui.draft.Except, s)
			}
		}
		return
	}
	if i == 6 {
		g.games.Salvage.SaveOrders(ui.target.Site, ui.draft)
		ui.open = false
		ui.tactical = false
		ui.message = "Defense orders saved"
		g.saveGames()
		return
	}
	if i%2 == 0 {
		ui.draft.Kill[i/2] = !ui.draft.Kill[i/2]
	} else {
		ui.exceptions = i / 2
		ui.choice = 0
		ui.page = 0
	}
}
func (g *Game) orderButton(i, top int) image.Rectangle {
	w := g.width
	h := min(44, max(22, (g.height-88)/7))
	if g.salvageUI.exceptions >= 0 {
		return image.Rect(12, 66+i*h, w-12, 66+(i+1)*h-3)
	}
	h = g.orderRowHeight()
	if i == 6 {
		return image.Rect(12, top+3*h, w-12, top+4*h-3)
	}
	x := w / 3
	if i%2 == 1 {
		x = 2 * w / 3
	}
	return image.Rect(x, top+i/2*h, x+w/3-5, top+(i/2+1)*h-3)

}
func (g *Game) drawOrders(dst *ebiten.Image, p palette, style, top int) {
	ui := &g.salvageUI
	y := &g.games.Salvage
	if ui.exceptions >= 0 {
		label(dst, "< Close", 10, 25, p.ink)
		centered(dst, sc.ContactLabels[ui.exceptions]+" / Exceptions", float64(g.width)/2, 24, p.ink)
		sub := "Recently seen and excluded contacts"
		if len(g.exceptionContacts()) == 0 {
			sub = "No contacts observed"
		}
		centered(dst, sub, float64(g.width)/2, 48, p.muted)
	} else {
		sub := fmt.Sprintf("Orders   Power %.0f   Rounds %d/24", y.Bank(ui.target.Site), y.ShipDefense(ui.target.Site).Magazine)
		centered(dst, sub, float64(g.width)/2, float64(top-12), p.ink)
	}
	for i, s := range g.tacticalChoices() {
		r := g.orderButton(i, top)
		if ui.exceptions < 0 && i < 6 && i%2 == 0 {
			label(dst, fmt.Sprintf("%s (%d)", sc.ContactLabels[i/2], len(y.ShipDefense(ui.target.Site).Recent[i/2])), 10, (r.Min.Y+r.Max.Y)/2+4, p.ink)
		}
		art.Draw(dst, "floor", float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), style)
		if ui.choice == i {
			art.Draw(dst, "bar", float64(r.Min.X), float64(r.Min.Y), 3, float64(r.Dy()), style)
		}
		centered(dst, s, float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+r.Max.Y)/2, p.ink)
	}
}
