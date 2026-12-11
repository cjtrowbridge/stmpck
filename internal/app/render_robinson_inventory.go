package app

import (
	"ebe-boilerplate/robinson"
	"ebe-boilerplate/robinson/view"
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
		if g.games.Robinson.Beach() {
			y += 32
			h -= 32
		}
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
	combined := ui.open == robinson.PersonalPack && g.games.Robinson.Beach()
	if combined && g.shoreTool.build {
		g.shorePanelDraw(dst, p)
		if r, ok := g.inlinePack(); ok {
			g.drawItemGrid(dst, p, r, 0)
		}
		return
	}
	if combined {
		g.drawPackTabs(dst, p, 0)
	} else {
		label(dst, "Inventory", 12, 27, p.ink)
	}
	centered(dst, "Close", float64(g.width-37), 24, p.ink)
	for side := 0; side < 2; side++ {
		if side == 1 && ui.open == robinson.PersonalPack {
			break
		}
		r := g.inventoryGrid(side)
		g.drawItemGrid(dst, p, r, side)
	}
	if ui.open == robinson.PersonalPack {
		hint := "Paused"
		if combined {
			hint = "Select a crafted item to place it"
		}
		centered(dst, hint, float64(g.width)/2, float64(g.height-28), p.muted)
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
func (g *Game) drawItemGrid(dst *ebiten.Image, p palette, r shoreGrid, side int) {
	ui := &g.shoreBag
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
		if n, ok := robinson.RecipeFor(item); ok && r.cell >= 36 {
			size := float64(min(r.cell-17, r.width/2))
			view.Entity(dst, robinson.Blueprints[n].Art, x+2, y, size, size, g.shoreStyle())
			centered(dst, fmt.Sprint(count), x+w*.76, y+size*.55, p.a)
			cardLine(dst, name, int(x)+3, int(y+h)-5, int(w)-6, p.ink)
			continue
		}
		ww := min(labelWidth(name), r.width-3)
		cardLine(dst, name, box.Min.X+(r.width-ww)/2, box.Min.Y+r.cell/2-1, ww, p.a)
		centered(dst, fmt.Sprint(count), x+w/2, y+h*.75, p.ink)
	}
}
func (g *Game) transferSlot(side, slot int, bulk bool) {
	ui := &g.shoreBag
	ui.side, ui.slot = side, slot
	if ui.open == robinson.PersonalPack {
		item, count := g.inventorySlot(0, slot)
		n, ok := robinson.RecipeFor(item)
		if g.games.Robinson.Beach() && ok && count > 0 {
			target := g.shoreTool.target
			g.shoreBag = shoreInventoryUI{}
			g.shoreTool = shoreTools{blueprint: n + 1}
			g.cursor = g.games.Robinson.Player
			g.games.Robinson.Last = fmt.Sprintf("%s ×%d · click or drag to place", robinson.Items[item].Name, g.games.Robinson.Quantity(item))
			if target > 0 {
				g.placeShore(target-1, n)
			}
		}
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
	if ui.open == robinson.PersonalPack && g.games.Robinson.Beach() {
		page := 0
		if g.shoreTool.build {
			page = 1 + g.shoreTool.tab
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			g.setPackTab((page + 1) % 3)
			return
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyB) {
			g.setPackTab(1)
			return
		}
		x, y := ebiten.CursorPosition()
		hit := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
		if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
			x, y = ebiten.TouchPosition(ids[0])
			hit = true
		}
		if hit {
			x, y = g.local(x, y)
			if g.shoreTool.build {
				if r, ok := g.inlinePack(); ok && image.Pt(x, y).In(image.Rect(r.x, r.y, r.x+8*r.width, r.y+8*r.cell)) {
					g.transferSlot(0, (y-r.y)/r.cell*8+(x-r.x)/r.width, false)
					return
				}
			}
			if y >= 34 && y < 63 {
				g.setPackTab(min(2, max(0, x*3/g.width)))
				return
			}
		}
		if g.shoreTool.build {
			g.shorePanelInput()
			return
		}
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

func (g *Game) setPackTab(tab int) {
	g.shoreTool.build = tab != 0
	g.shoreTool.tab = max(0, tab-1)
	g.shoreTool.selection = 0
	g.shoreTool.shortSection = 0
	g.shoreTool.note = ""
}
func (g *Game) drawPackTabs(dst *ebiten.Image, p palette, tab int) {
	label(dst, "Inventory & crafting", 12, 24, p.ink)
	w := float64(g.width) / 3
	for j, name := range [...]string{"Pack", "Fortifications", "Settlement"} {
		x := float64(j) * w
		bg := p.panel
		if j == tab {
			bg = p.edge
		}
		rect(dst, x+3, 34, w-6, 28, bg)
		centered(dst, name, x+w/2, 48, p.ink)
	}
}

func (g *Game) craftSidebar() int {
	if g.games.Robinson.Beach() && g.width >= 736 && g.height >= 320 {
		return g.width / 3
	}
	return 0
}

// Short screens retain the full-size Pack tab. Taller screens fit the pack
// below the cards, and wide windows fit it beside them.
func (g *Game) inlinePack() (shoreGrid, bool) {
	x, w, y := 8, g.width-16, 96
	if side := g.craftSidebar(); side > 0 {
		x, w = g.width-side+4, side-12
	} else {
		if g.height < 640 {
			return shoreGrid{}, false
		}
		cards := g.shoreCards()
		y = cards[len(cards)-1].box.Max.Y + 38
	}
	width := min(60, w/8)
	cell := min(48, width, (g.height-y-32)/8)
	if cell < 24 {
		return shoreGrid{}, false
	}
	return shoreGrid{x + (w-8*width)/2, y, width, cell, 8, 8}, true
}
