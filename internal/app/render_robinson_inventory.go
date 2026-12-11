package app

import (
	"ebe-boilerplate/robinson"
	"ebe-boilerplate/robinson/view"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"image/color"
	"time"
)

type shoreInventoryUI struct {
	foodTap            time.Time
	foodSide, foodSlot int
	foodItem           robinson.Item
	tile               int
	open               robinson.Container
	bulk, packFocus    bool
	side, slot         int
	page               [2]int
	message, title     string
}

func (g *Game) openPack() {
	if g.games.Robinson.Beach() {
		g.openShoreBuild(-1)
		g.shoreBag.packFocus = true
		return
	}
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
		g.shoreFX.reachFrames = 105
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
	if c.IsFoodStore(k) {
		g.shoreBag.title = "Food store"
	} else if k == robinson.WreckChest || k > robinson.FoodStore {
		g.shoreBag.title = "Wooden chest"
	}
}

type shoreGrid struct{ x, y, width, cell, rows, total int }

func (g *Game) inventoryGrid(side int) shoreGrid {
	if g.shoreBag.open == robinson.PersonalPack && g.games.Robinson.Beach() {
		return g.inlinePack()
	}
	total := 8
	if side == 1 {
		total = g.games.Robinson.ContainerSlots(g.shoreBag.open) / 8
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
		packH := 34 + min(8*48, max(1, usable*8/(8+min(16, g.games.Robinson.ContainerSlots(g.shoreBag.open)/8))))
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
	if combined {
		g.shorePanelDraw(dst, p)
		g.drawItemGrid(dst, p, g.inlinePack(), 0)
		g.inventoryHearts(dst, p)
		return
	}
	label(dst, "Inventory", 12, 27, p.ink)
	g.inventoryHearts(dst, p)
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
func (g *Game) inventoryHearts(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	if c.Beach() && c.HealthUnits() < 2*c.MaxHearts() && g.width >= 320 {
		view.Hearts(dst, float32(g.width-77), 6, c.HealthUnits(), c.MaxHearts(), 0, p.b)
	}
}
func (g *Game) drawItemGrid(dst *ebiten.Image, p palette, r shoreGrid, side int) {
	ui := &g.shoreBag
	v := g.gridStock(side)
	page := min(ui.page[side], r.pages()-1)
	name := "Inventory"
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
		if ui.side == side && ui.slot == i && (ui.open != robinson.PersonalPack || !g.games.Robinson.Beach() || ui.packFocus) {
			bg = p.a
		}
		drawShoreSlot(dst, box, p, bg)
		item, count := g.inventorySlot(side, i)
		if count == 0 {
			continue
		}
		name := robinson.Items[item].Name
		size := r.iconSize()
		cy := y + h/2
		if r.cell >= 36 {
			cy = y + (h-13)/2
			cardLine(dst, name, box.Min.X+3, box.Max.Y-4, r.width-6, p.ink)
		}
		g.shoreItemIcon(dst, item, x+w*.31, cy, size, i%10)
		centered(dst, fmt.Sprint(count), x+w*.73, cy, p.a)
	}
}
func (g *Game) transferSlot(side, slot int, bulk bool) {
	ui := &g.shoreBag
	ui.side, ui.slot = side, slot
	if ui.open == robinson.PersonalPack {
		item, count := g.inventorySlot(0, slot)
		n, ok := robinson.RecipeFor(item)
		if g.games.Robinson.Beach() && ok && count > 0 {
			g.equipShoreItem(n)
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
		if side == 0 && g.games.Robinson.IsFoodStore(ui.open) && !i.Edible() {
			ui.message = "Food stores accept fruit and crab meat"
		} else {
			ui.message = "Destination full"
		}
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
			ui.message = "Inventory full"
		}
		return
	}
	n := g.games.Robinson.TakeAll(ui.open)
	ui.message = fmt.Sprintf("Took %d items", n)
	if n > 0 {
		g.saveGames()
	}
}

const foodDoubleTap = 350 * time.Millisecond

func (g *Game) finishFoodTap() {
	ui := &g.shoreBag
	if ui.foodTap.IsZero() {
		return
	}
	ui.foodTap = time.Time{}
	item, _ := g.inventorySlot(ui.foodSide, ui.foodSlot)
	if item == ui.foodItem && ui.open != robinson.PersonalPack {
		g.transferSlot(ui.foodSide, ui.foodSlot, ui.bulk)
	}
}
func (g *Game) clickInventorySlot(side, slot int, ctrl, bulk bool) {
	ui := &g.shoreBag
	item, count := g.inventorySlot(side, slot)
	if !ctrl && count > 0 && item.Edible() && g.games.Robinson.Beach() {
		if !ui.foodTap.IsZero() && time.Since(ui.foodTap) <= foodDoubleTap && ui.foodItem == item && ui.foodSide == side && ui.foodSlot == slot {
			ui.foodTap = time.Time{}
			if g.games.Robinson.Eat(g.gridStock(side), item) {
				ui.message = "Ate " + robinson.Items[item].Name
				g.saveGames()
			} else {
				ui.message = "Health full"
			}
			g.shoreTool.note = ui.message
			return
		}
		g.finishFoodTap()
		ui.foodTap = time.Now()
		ui.foodItem = item
		ui.foodSide = side
		ui.foodSlot = slot
		return
	}
	g.finishFoodTap()
	g.transferSlot(side, slot, ctrl || bulk)
}
func (g *Game) inventoryTap(x, y int, ctrl bool) {
	ui := &g.shoreBag
	if y < 44 && x >= g.width-80 {
		g.Back()
		return
	}
	if ui.open != robinson.PersonalPack && y >= g.height-40 {
		g.finishFoodTap()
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
				g.clickInventorySlot(side, i, ctrl, ui.bulk)
			}
			return
		}
	}
}
func (g *Game) inventoryInput() {
	ui := &g.shoreBag
	if !ui.foodTap.IsZero() && time.Since(ui.foodTap) > foodDoubleTap {
		g.finishFoodTap()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.Back()
		return
	}
	if ui.open == robinson.PersonalPack && g.games.Robinson.Beach() {
		if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
			if g.shoreTool.target > 0 {
				g.Back()
				return
			}
			x, y := g.local(ebiten.CursorPosition())
			r := g.inlinePack()
			pt := image.Pt(x, y)
			if pt.In(image.Rect(r.x, r.y, r.x+8*r.width, r.y+r.rows*r.cell)) {
				page := min(ui.page[0], r.pages()-1)
				g.transferSlot(0, page*r.rows*8+(y-r.y)/r.cell*8+(x-r.x)/r.width, false)
			} else {
				for _, card := range g.shoreCards() {
					if pt.In(card.box) && g.games.Robinson.Quantity(robinson.Blueprints[card.index].Product) > 0 {
						g.equipShoreItem(card.index)
						break
					}
				}
			}
			return
		}
		page := 1 + g.shoreTool.tab
		if ui.packFocus {
			page = 0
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
			r := g.inlinePack()
			if image.Pt(x, y).In(image.Rect(r.x, r.y-30, r.x+8*r.width, r.y+r.rows*r.cell)) {
				ui.packFocus = true
				g.inventoryTap(x, y, false)
				return
			}
			if y >= 34 && y < 63 && x < g.width-g.craftSidebar() {
				g.setPackTab(1 + min(1, 2*x/(g.width-g.craftSidebar())))
				return
			}
			ui.packFocus = false
		}
		if !ui.packFocus {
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
		g.finishFoodTap()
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
	g.shoreBag.packFocus = tab == 0
	if tab == 0 {
		return
	}
	g.shoreTool.tab = tab - 1
	g.shoreTool.selection = 0
	g.shoreTool.detailPage = 0
	g.shoreTool.shortSection = 0
	g.shoreTool.note = ""
}
func (g *Game) drawPackTabs(dst *ebiten.Image, p palette) {
	label(dst, "Inventory & crafting", 12, 24, p.ink)
	w := float64(g.width-g.craftSidebar()) / 2
	for j, name := range [...]string{"Fortifications", "Settlement"} {
		x := float64(j) * w
		bg := p.panel
		if j == g.shoreTool.tab {
			bg = p.edge
		}
		rect(dst, x+3, 34, w-6, 28, bg)
		centered(dst, name, x+w/2, 48, p.ink)
	}
}
func (g *Game) craftSidebar() int {
	if g.games.Robinson.Beach() && g.width > g.height {
		return g.width / 2
	}
	return 0
}

// Reserve separate space for each pane, even when the pack needs page controls.
func (g *Game) recipeBottom() int {
	if g.games.Robinson.Beach() && g.craftSidebar() == 0 {
		return g.height / 2
	}
	return g.height - 36
}
func (g *Game) inlinePack() shoreGrid {
	x, w, y := 8, g.width-16, g.recipeBottom()+32
	if side := g.craftSidebar(); side > 0 {
		x, w, y = g.width-side+4, side-10, 72
	}
	width := max(1, min(60, w/8))
	available := max(1, g.height-y-38)
	rows := max(1, min(8, available/24))
	cell := max(1, min(48, width, available/rows))
	return shoreGrid{x + (w-8*width)/2, y, width, cell, rows, 8}
}

func (g *Game) equipShoreItem(n int) {
	target := g.shoreTool.target
	item := robinson.Blueprints[n].Product
	g.shoreBag = shoreInventoryUI{}
	g.shoreTool = shoreTools{blueprint: n + 1}
	g.cursor = g.games.Robinson.Player
	g.games.Robinson.Last = fmt.Sprintf("%s ×%d · click or drag to place", robinson.Items[item].Name, g.games.Robinson.Quantity(item))
	if target > 0 {
		g.placeShore(target-1, n)
	}
}

func (r shoreGrid) iconSize() float64 { return float64(max(1, min(r.width/2, r.cell-5, 32))) }

func drawShoreSlot(dst *ebiten.Image, box image.Rectangle, p palette, edge color.Color) {
	x, y, w, h := float64(box.Min.X), float64(box.Min.Y), float64(box.Dx()), float64(box.Dy())
	rect(dst, x, y, w-1, h-1, edge)
	rect(dst, x+1, y+1, w-3, h-3, p.panel)
}
func (g *Game) craftColumns() int {
	return max(1, ((g.width-g.craftSidebar())/2-12)/g.inlinePack().width)
}
func (g *Game) craftGrid() shoreGrid {
	grid := g.inlinePack()
	grid.x = ((g.width-g.craftSidebar())/2 - g.craftColumns()*grid.width) / 2
	grid.y = 86
	return grid
}
func (g *Game) orderRecipeBox() image.Rectangle {
	w := g.width - g.craftSidebar()
	return image.Rect(w/2+7, 109, w-7, 139)
}
func (g *Game) drawRecipeDetails(dst *ebiten.Image, p palette, cards []shoreCard) {
	if len(cards) == 0 {
		return
	}
	card := cards[min(g.shoreTool.selection, len(cards)-1)]
	b := robinson.Blueprints[card.index]
	r := g.orderRecipeBox()
	w := r.Dx()
	x := r.Min.X
	bottom := g.recipeBottom()
	rect(dst, float64(x-7), 66, 1, float64(bottom-66), p.edge)
	bg := p.edge
	if !g.shoreAvailable(card.index) {
		bg = p.panel
	}
	rect(dst, float64(x), float64(r.Min.Y), float64(w), float64(r.Dy()), bg)
	centered(dst, "Craft", float64(x+w/2), float64(r.Min.Y+r.Dy()/2), p.ink)
	cardLine(dst, b.Name, x, 82, w, p.ink)
	cardLine(dst, b.Cost, x, 101, w, p.a)
	lines := shoreRecipeLines(b.Description, w)
	y := r.Max.Y + 16
	rows := max(1, (bottom-y)/14+1)
	if len(lines) > rows {
		rows = max(1, rows-2)
		pages := (len(lines) + rows - 1) / rows
		page := g.shoreTool.detailPage % pages
		lines = lines[page*rows : min(len(lines), (page+1)*rows)]
		islandControl(dst, g.recipePageBox(), fmt.Sprintf("%d/%d  ›", page+1, pages), p)
	}
	for i, line := range lines {
		cardLine(dst, line, x, y+i*14, w, p.ink)
	}
}
func (g *Game) recipePageBox() image.Rectangle {
	r := g.orderRecipeBox()
	return image.Rect(r.Min.X, g.recipeBottom()-22, r.Max.X, g.recipeBottom())
}
