package app

import (
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
)

type shoreInventoryUI struct {
	tile           int
	open           robinson.Container
	bulk           bool
	side, slot     int
	page           [2]int
	message, title string
}

func (g *Game) openPack() {
	g.shoreTool = shoreTools{}
	g.shoreMenu = false
	g.pressed = false
	g.shoreBag = shoreInventoryUI{open: robinson.PersonalPack}
}
func ctrlDown() bool { return ebiten.IsKeyPressed(ebiten.KeyControl) }
func (g *Game) requestContainer(tile int, bulk bool) {
	c := &g.games.Robinson
	k := c.ContainerAt(tile)
	if k == 0 || c.Hearts == 0 {
		return
	}
	g.shoreMenu = false
	if !c.Accessible(tile) {
		return
	}
	c.Destination = 0
	c.LootOnArrival = false
	g.shoreBag = shoreInventoryUI{}
	if bulk {
		n := c.TakeAll(k)
		c.Last = fmt.Sprintf("Took %d items", n)
		return
	}
	c.Stock(k)
	g.shoreBag = shoreInventoryUI{open: k, side: 1, tile: tile}
	if c.Name(tile) == "Wooden chest" {
		g.shoreBag.title = "Wooden chest"
	}
}

type shoreGrid struct{ x, y, width, cell, rows, total int }

func (g *Game) inventoryGrid(side int) shoreGrid {
	total := 8
	if side == 1 {
		total = g.shoreBag.open.Slots() / 8
	}
	top, bottom := 48, g.height-62
	x, y, w, h := 8, top, g.width-16, bottom-top
	if g.shoreBag.open == robinson.PersonalPack {
		w = min(w, 8*60)
		x = (g.width - w) / 2
	} else if g.width >= 600 && g.width > g.height {
		w = (g.width - 24) / 2
		x += side * (w + 8)
	} else {
		usable := h - 8 - 68
		packH := 34 + min(8*48, max(1, usable*8/(8+g.shoreBag.open.Slots()/8)))
		if side == 0 {
			h = packH
		} else {
			y += packH + 8
			h -= packH + 8
		}
	}
	cell := max(1, min(48, w/8))
	rows := min(total, max(1, (h-34)/max(1, min(cell, 24))))
	cell = min(cell, max(1, (h-34)/rows))
	width := max(1, min(64, w/8))
	return shoreGrid{x + (w-width*8)/2, y + 34, width, cell, rows, total}
}
func (r shoreGrid) pages() int { return (r.total + r.rows - 1) / r.rows }
func (r shoreGrid) slotRect(n int) image.Rectangle {
	x, y := r.x+n%8*r.width, r.y+n/8*r.cell
	return image.Rect(x, y, x+r.width, y+r.cell)
}
func (g *Game) gridStock(side int) *robinson.Inventory {
	c := &g.games.Robinson
	if side == 1 {
		return c.Stock(g.shoreBag.open)
	}
	return &c.Inventory
}
func (g *Game) inventorySlot(side, slot int) (robinson.Item, int) {
	v := g.gridStock(side)
	if side == 0 {
		return v.PersonalSlot(slot)
	}
	return v.Slot(slot)
}
func (g *Game) drawInventory(dst *ebiten.Image, p palette) {
	dst.Fill(p.background)
	ui := &g.shoreBag
	label(dst, "Inventory", 12, 27, p.ink)
	centered(dst, "Close", float64(g.width-37), 24, p.ink)
	for side := 0; side < 2; side++ {
		if side == 1 && ui.open == robinson.PersonalPack {
			break
		}
		r := g.inventoryGrid(side)
		v := g.gridStock(side)
		page := min(ui.page[side], r.pages()-1)
		name := "Pack"
		if side == 1 {
			name = ui.open.Name()
			if ui.title != "" {
				name = ui.title
			}
		}
		label(dst, fmt.Sprintf("%s  %d/%d", name, v.Used(), r.total*8), r.x, r.y-12, p.ink)
		if r.pages() > 1 {
			label(dst, fmt.Sprintf("<  %d/%d  >", page+1, r.pages()), r.x+r.width*8-76, r.y-12, p.a)
		}
		for n := 0; n < r.rows*8; n++ {
			i := page*r.rows*8 + n
			if i >= r.total*8 {
				break
			}
			box := r.slotRect(n)
			x, y, w, h := float64(box.Min.X), float64(box.Min.Y), float64(box.Dx()), float64(box.Dy())
			bg := p.edge
			if ui.side == side && ui.slot == i {
				bg = p.a
			}
			rect(dst, x, y, w-1, h-1, bg)
			rect(dst, x+1, y+1, w-3, h-3, p.panel)
			item, count := g.inventorySlot(side, i)
			if count == 0 {
				continue
			}
			name := robinson.Items[item].Name
			ww := min(labelWidth(name), r.width-3)
			cardLine(dst, name, box.Min.X+(r.width-ww)/2, box.Min.Y+r.cell/2-1, ww, p.a)
			centered(dst, fmt.Sprint(count), x+w/2, y+h*.75, p.ink)
		}
	}
	if ui.open == robinson.PersonalPack {
		centered(dst, "Paused", float64(g.width)/2, float64(g.height-28), p.muted)
		return
	}
	hint := ui.message
	if hint == "" {
		hint = "Tap to move one. Ctrl-click for all."
	}
	hint = "Paused   " + hint
	centered(dst, hint, float64(g.width)/2, float64(g.height-52), p.ink)
	mode := "Move one"
	if ui.bulk {
		mode = "Move all of item"
	}
	right := "Take all"
	if ui.title == "Wooden chest" && g.gridStock(1).Used() == 0 {
		right = "Pick up chest"
	}
	for side, title := range []string{mode, right} {
		w := float64(g.width) / 2
		x := float64(side) * w
		rect(dst, x+4, float64(g.height-38), w-8, 34, p.panel)
		centered(dst, title, x+w/2, float64(g.height-21), p.ink)
	}
}
func (g *Game) transferSlot(side, slot int, bulk bool) {
	ui := &g.shoreBag
	ui.side, ui.slot = side, slot
	if ui.open == robinson.PersonalPack {
		return
	}
	i, count := g.inventorySlot(side, slot)
	if count == 0 {
		if side == 0 {
			n := g.games.Robinson.MoveAll(ui.open, false)
			ui.message = fmt.Sprintf("Stored %d items", n)
			if n > 0 {
				g.saveGames()
			}
		} else if bulk {
			g.takeContainer()
		}
		return
	}
	n := 1
	if bulk {
		n = 1 << 30
	}
	moved := g.games.Robinson.Move(ui.open, side == 1, i, n)
	ui.message = fmt.Sprintf("%s   %d moved", robinson.Items[i].Name, moved)
	if moved == 0 {
		ui.message = "Destination full"
	} else {
		g.saveGames()
	}
}
func (g *Game) takeContainer() {
	ui := &g.shoreBag
	if ui.title == "Wooden chest" && g.gridStock(1).Used() == 0 {
		if g.games.Robinson.Apply(ui.tile, "Lift chest") {
			g.Back()
			g.saveGames()
		} else {
			ui.message = "Pack full"
		}
		return
	}
	n := g.games.Robinson.TakeAll(ui.open)
	ui.message = fmt.Sprintf("Took %d items", n)
	if n > 0 {
		g.saveGames()
	}
}
func (g *Game) inventoryTap(x, y int, ctrl bool) {
	ui := &g.shoreBag
	if y < 44 && x >= g.width-80 {
		g.Back()
		return
	}
	if ui.open != robinson.PersonalPack && y >= g.height-40 {
		if x < g.width/2 {
			ui.bulk = !ui.bulk
		} else {
			g.takeContainer()
		}
		return
	}
	for side := 0; side < 2; side++ {
		if side == 1 && ui.open == robinson.PersonalPack {
			break
		}
		r := g.inventoryGrid(side)
		page := min(ui.page[side], r.pages()-1)
		if x < r.x || x >= r.x+8*r.width {
			continue
		}
		if y >= r.y-32 && y < r.y && x >= r.x+8*r.width-80 && r.pages() > 1 {
			step := 1
			if x < r.x+8*r.width-40 {
				step = -1
			}
			page = max(0, min(r.pages()-1, page+step))
			ui.page[side] = page
			ui.side = side
			ui.slot = page * r.rows * 8
			return
		}
		if y >= r.y && y < r.y+r.cell*r.rows {
			i := page*r.rows*8 + (y-r.y)/r.cell*8 + (x-r.x)/r.width
			if i < r.total*8 {
				g.transferSlot(side, i, ctrl || ui.bulk)
			}
			return
		}
	}
}
func (g *Game) inventoryInput() {
	ui := &g.shoreBag
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.Back()
		return
	}
	if ui.open != robinson.PersonalPack && inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		ui.side = 1 - ui.side
		ui.slot = 0
	}
	r := g.inventoryGrid(ui.side)
	for i, k := range []ebiten.Key{ebiten.KeyLeft, ebiten.KeyUp, ebiten.KeyRight, ebiten.KeyDown} {
		if inpututil.IsKeyJustPressed(k) {
			ui.slot = max(0, min(r.total*8-1, ui.slot+[4]int{-1, -8, 1, 8}[i]))
		}
	}
	ui.page[ui.side] = ui.slot / (8 * r.rows)
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		g.transferSlot(ui.side, ui.slot, ctrlDown() || ui.bulk)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := g.local(ebiten.CursorPosition())
		g.inventoryTap(x, y, ctrlDown())
		return
	}
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		x, y := g.local(ebiten.TouchPosition(ids[0]))
		g.inventoryTap(x, y, false)
	}
}
