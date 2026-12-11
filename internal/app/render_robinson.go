package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"image"
	"image/color"
	"math"
	"math/rand/v2"
	"strings"

	"ebe-boilerplate/robinson/view"
)

func (g *Game) drawShore(dst *ebiten.Image, c *robinson.Camp, x, y, w float64, p palette, active bool) {
	style := 1
	if g.Theme == menu.Wireframe {
		style = 0
	} else if g.Theme >= menu.Vivid {
		style = 2
	}
	cursor := -1
	if active {
		if g.shoreTool.keyboardTarget && g.cursor != c.Player && g.shoreTool.blueprint == 0 {
			cursor = g.cursor
		}
		left, first, cols, rows, cell := g.shoreWindow()
		dst = dst.SubImage(image.Rect(int(x), int(y), g.width, g.height)).(*ebiten.Image)
		dx, dy := 0., 0.
		f := g.shoreFX
		if f.injury && f.frames > 0 && g.Autoplay() {
			strength := float64(f.frames) / 24
			dx = 3 * strength * math.Sin(float64(f.frames)*.86)
			dy = 2 * strength * math.Sin(float64(f.frames)*.63)
		}
		view.DrawViewport(dst, c, g.shoreMapLeft(x)+dx, g.shoreMapTop(y)+dy, cell*float64(cols), left, first, cols, rows, style, cursor, g.Autoplay(), p.panel, p.edge, p.b, p.ink)
		if f.injury && f.frames > 0 && g.Autoplay() {
			rect(dst, x, y, float64(g.width)-x, float64(g.height)-y, color.NRGBA{205, 28, 33, uint8(f.frames * 3)})
		}
		return
	}
	if c.Beach() {
		view.DrawWindow(dst, c, x, y, w, robinson.BeachWidth/2-4, 1, 9, 9, style, cursor, g.Autoplay(), p.panel, p.edge, p.b, p.ink)
	} else {
		view.Draw(dst, c, x, y, w, style, cursor, p.panel, p.edge, p.b, p.ink)
	}
}
func (g *Game) shoreDetails(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	x, y, w, h := g.gameRect()
	countdown := fmt.Sprintf("Next wave in %d turns", max(0, c.WaveDue-c.Turn))
	if c.WaveDue-c.Turn == 1 {
		countdown = "Next wave in 1 turn"
	}
	if c.Beach() {
		countdown = fmt.Sprintf("Next wave in %ds", max(0, c.WaveDue-c.Turn))
	}
	if c.Turn >= c.WaveDue {
		countdown = "Next wave ready"
	}
	if c.Wave.Opening == robinson.AwaitPlant {
		countdown = "Shore camp"
	} else if n := c.Wave.Count(); n > 0 {
		countdown = fmt.Sprintf("%d robber crabs crossing. watch out!", n)
		if n == 1 {
			countdown = "1 robber crab crossing. watch out!"
		}
	}
	if c.Hearts == 0 {
		if c.Beach() {
			countdown = fmt.Sprintf("Respawn in %ds", (c.RespawnFrames+59)/60)
		} else {
			countdown = "Waves stopped"
		}
	}
	if first, second, ok := strings.Cut(countdown, " crossing."); ok && 32+labelWidth(countdown)+c.MaxHearts()*24 > g.width {
		label(dst, first, 16, int(y)-15, p.ink)
		label(dst, "crossing."+second, 16, int(y)-2, p.ink)
	} else {
		label(dst, countdown, 16, int(y)-13, p.ink)
	}
	lift := float32(0)
	ink := p.b
	if g.shoreFX.frames > 0 {
		ink = p.ink
		if g.Autoplay() {
			lift = float32(3 * math.Sin(float64(g.shoreFX.frames)*.55) * float64(g.shoreFX.frames) / 24)
		}
	}
	view.Hearts(dst, float32(g.width-16), float32(y-22), c.HealthUnits(), c.MaxHearts(), lift, ink)
	g.drawShoreResources(dst, c.Inventory, x, y, w, p)
	if c.Beach() {
		bottom := g.resourceCell(len(g.shoreResources.visible)-1, x, y, w).Max.Y
		food := c.StoredFood()
		lines := [...]string{"Plant seeds", "Build a food store", fmt.Sprintf("Grow and store 100 food  %d/%d", food, robinson.FoodGoal), "Journey into the forest"}
		done := [...]bool{c.Planted, c.BuiltFoodStore, c.ForestOpen, c.Journeyed}
		for i, line := range lines {
			mark := "[ ] "
			if done[i] {
				mark = "[x] "
			}
			text := mark + line
			rect(dst, x+5, float64(bottom+2+i*19), float64(labelWidth(text)+8), 18, p.panel)
			label(dst, text, int(x)+9, bottom+16+i*19, p.ink)
		}
	}
	msg := c.Last
	if c.Hearts == 0 || c.Journeyed || !c.Beach() && c.Complete {
		msg = g.statusText()
	}
	if !c.Journeyed && c.Hearts > 0 && c.Wave.Opening == robinson.AwaitPlant && g.shoreTool.blueprint == 0 {
		msg = "Build a compost bin and load wood to make compost"
		if c.Compost > 0 {
			msg = "Select compost in your pack and apply it to bare sand"
		}
		if c.Plot > 0 {
			msg = "Double-tap an empty compost bed to sow fruit"
		}
		if c.Seed == 0 {
			msg = "Take seeds and timber from the wreck"
			if c.Wrack.BrokeAt != 0 {
				msg = "Take seeds and timber from the crate"
			}
		}
	} else if c.Wave.SeedDrop > 0 && c.CropDue == 0 && c.Ripe == 0 {
		msg = "Collect seeds from the bed to replant"
	}
	if g.paused {
		msg = "Paused"
	}
	if c.Beach() && !g.paused && !g.restartConfirm {
		g.drawShoreAutoPause(dst, p)
	}
	if msg != "" {
		width := min(labelWidth(msg), max(0, int(w)-120))
		if g.touch {
			h -= 72
		}
		rect(dst, x+5, y+h-25, float64(width+10), 20, p.panel)
		cardLine(dst, msg, int(x)+10, int(y+h)-11, width, p.ink)
	}
	if !g.paused && !g.restartConfirm {
		g.shoreOverlay(dst, p)
		if g.shoreFX.reachFrames > 0 {
			const msg = "Move closer to interact"
			width := labelWidth(msg) + 16
			left, top := (g.width-width)/2, g.height-104
			rect(dst, float64(left), float64(top), float64(width), 24, p.panel)
			label(dst, msg, left+8, top+17, p.ink)
		}
		if g.shoreFX.danger && !g.shoreMenu && !g.shoreTool.build && g.shoreBag.open == 0 {
			g.drawRun(dst)
		}
	}
}

// Fit whole square tiles to the available space, following the castaway at each scale.
func (g *Game) shoreFrame() (originX, originY, cell float64) {
	c := &g.games.Robinson
	_, _, w, h := g.gameRect()
	scale := g.shoreScale
	if scale == 0 {
		scale = 1
	}
	size := max(1., max(17., min(w, h)/15)*scale, h/float64(c.Rows()))
	cols := max(1, min(c.Cols(), int(w/size)))
	cell = max(w/float64(cols), h/float64(c.Rows()))
	px, py := c.Position()
	if c.Beach() {
		return px - w/(2*cell), py - h/(2*cell), cell
	}
	originX = max(0., min(float64(c.Cols())-w/cell, px-float64(cols/2)-.5+g.shorePanX))
	originY = max(0., min(float64(c.Rows())-h/cell, py-math.Ceil(h/cell)/2+g.shorePanY))
	return
}
func (g *Game) shoreWindow() (left, first, cols, rows int, cell float64) {
	x, y, cell := g.shoreFrame()
	_, _, w, h := g.gameRect()
	left, first = int(math.Floor(x)), int(math.Floor(y))
	if g.games.Robinson.Beach() {
		return left, first, int(math.Ceil(x+w/cell)) - left, int(math.Ceil(y+h/cell)) - first, cell
	}
	return left, first, min(g.games.Robinson.Cols()-left, int(math.Ceil(x+w/cell))-left), min(g.games.Robinson.Rows()-first, int(math.Ceil(y+h/cell))-first), cell
}
func (g *Game) shoreMapLeft(left float64) float64 {
	x, _, c := g.shoreFrame()
	return left - (x-math.Floor(x))*c
}
func (g *Game) shoreMapTop(top float64) float64 {
	_, y, c := g.shoreFrame()
	return top - (y-math.Floor(y))*c
}
func (g *Game) panShore(dx, dy float64) {
	x, y, cell := g.shoreFrame()
	_, _, w, h := g.gameRect()
	c := &g.games.Robinson
	px, py := c.Position()
	cols := int(math.Round(w / cell))
	g.shorePanX = max(0., min(float64(c.Cols())-w/cell, x-dx/cell)) - (px - float64(cols/2) - .5)
	g.shorePanY = max(0., min(float64(c.Rows())-h/cell, y-dy/cell)) - (py - math.Ceil(h/cell)/2)
}
func (g *Game) zoomShore(factor float64) {
	if g.shoreScale == 0 {
		g.shoreScale = 1
	}
	g.shoreScale = max(.5, min(3., g.shoreScale*factor))
}
func (g *Game) shoreCycle() {
	g.shoreTool.keyboardTarget = true
	g.shoreTool.targetPointer = image.Pt(ebiten.CursorPosition())
	c := &g.games.Robinson
	targets := []int{c.Player}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			i := c.Player + dy*c.Cols() + dx
			if c.Beside(i) {
				targets = append(targets, i)
			}
		}
	}
	for j, i := range targets {
		if i == g.cursor {
			g.cursor = targets[(j+1)%len(targets)]
			return
		}
	}
	g.cursor = c.Player
}
func (g *Game) shoreUse() {
	if g.paused || g.restartConfirm {
		return
	}
	if g.shoreTool.blueprint > 0 {
		g.placeShore(g.cursor, g.shoreTool.blueprint-1)
		return
	}
	g.shoreInspect(g.cursor)
}

// Keep item positions stable when a stack is spent or replenished. Reformat only on a pack change.
type shoreResourceHUD struct {
	visible []robinson.Item
	stock   robinson.Inventory
	text    [robinson.ItemCount]string
	width   int
}

var shoreResourceIcons = [robinson.ItemCount]string{
	robinson.Timber: "1fab5", robinson.Seeds: "1fad8", robinson.Fruit: "1f34e",
	robinson.CrabMeat: "1f980", robinson.Compost: "1f4a9",
}

func (g *Game) shoreHUD(stock robinson.Inventory) *shoreResourceHUD {
	hud := &g.shoreResources
	if hud.text[0] == "" || hud.stock != stock {
		hud.stock = stock
		hud.width = 0
		hud.visible = hud.visible[:0]
		for _, i := range shoreItemOrder {
			if i >= robinson.IronOre && stock.Quantity(i) == 0 {
				continue
			}
			hud.visible = append(hud.visible, i)
			hud.text[i] = compactNumber(float64(stock.Quantity(i)))
			hud.width = max(hud.width, labelWidth(hud.text[i]))
		}
	}
	return hud
}
func (g *Game) drawShoreResources(dst *ebiten.Image, stock robinson.Inventory, x, y, w float64, p palette) {
	hud := g.shoreHUD(stock)
	const icon = 19
	const row = 26
	for j, item := range hud.visible {
		box := g.resourceCell(j, x, y, w)
		xx, yy := float64(box.Min.X), float64(box.Min.Y)
		rect(dst, xx, yy, float64(box.Dx()), row-1, p.panel)
		g.shoreResourceIcon(dst, item, xx+icon/2.+3, yy+row/2., icon, p)
		label(dst, hud.text[item], int(xx)+icon+6, int(yy)+17, p.ink)
	}
}

func (g *Game) shoreResourceIcon(dst *ebiten.Image, item robinson.Item, x, y, size float64, p palette) {
	if item >= robinson.IronOre && item <= robinson.Coal {
		symbol := [...]string{"Fe", "Cu", "Sn", "Au", "Ag", "C"}[item-robinson.IronOre]
		centered(dst, symbol, x, y, p.ink)
		return
	}
	if item == robinson.StoneOre {
		view.Entity(dst, "boulder-split", x-size/2, y-size/2, size, size, g.shoreStyle())
		return
	}
	if icon := shoreResourceIcons[item]; icon != "" {
		emoji(dst, icon, x, y, size)
		return
	}
	art := "bed"
	if n, ok := robinson.RecipeFor(item); ok {
		art = robinson.Blueprints[n].Art
	} else if item == robinson.PirateRemains {
		art = "skull"
	}
	view.Entity(dst, art, x-size/2, y-size/2, size, size, g.shoreStyle())
}

var shoreItemGuide = [robinson.ItemCount][3]string{
	robinson.StoneOre: {"Stone gathered from beach boulders.", "Mine nearby boulders for 40–50 units each. About 90% of the material on this beach is stone.", "Carry or store up to 100 per stack. Clearing the boulder opens that tile to people and crabs."},
	robinson.Timber:   {"Building wood.", "Gather driftwood or forest timber, cut mature trees, or reclaim wooden structures.", "Build fences, gates and food stores."},
	robinson.Seeds:    {"Fruit crop seeds.", "Take seeds from the wreck or salvage crate. Gather seeds left after the first raid or forage wild plants between waves.", "Double-tap an empty compost bed to sow fruit."},
	robinson.Fruit:    {"Fresh fruit from a crop bed.", "A full harvest gives ten fruit and one seed, with a 10% chance of a second seed.", "Eat fruit to heal one heart, grow timber, or store it toward the 100-food goal."},
	robinson.CrabMeat: {"Meat from a trapped crab.", "Collect a sprung snare to recover the crab and one timber.", "Eat crab to heal up to two hearts, compost it, or store it toward the 100-food goal."},
	robinson.Compost:  {"Fertilizer for crops and saplings.", "Load a wooden compost bin with timber, crab meat or pirate remains. Collect the mature compost.", "Select compost from your pack and apply it to bare ground to create a compost bed."},
}

func (g *Game) shoreResourceAt(x, y int) robinson.Item {
	bx, by, w, _ := g.gameRect()
	for j, item := range g.shoreHUD(g.games.Robinson.Inventory).visible {
		if image.Pt(x, y).In(g.resourceCell(j, bx, by, w)) {
			return item
		}
	}
	return robinson.ItemCount
}

var shoreItemOrder = [...]robinson.Item{robinson.Timber, robinson.Seeds, robinson.Fruit, robinson.CrabMeat, robinson.Compost, robinson.StoneOre, robinson.IronOre, robinson.CopperOre, robinson.TinOre, robinson.GoldOre, robinson.SilverOre, robinson.Coal}

func (g *Game) resourceCell(j int, x, y, w float64) image.Rectangle {
	cell := 19 + g.shoreResources.width + 12
	cols := max(1, min(int(robinson.ItemCount), int(w-12)/cell))
	left, top := int(x)+5+j%cols*cell, int(y)+5+j/cols*26
	return image.Rect(left, top, left+cell, top+26)
}

type shorePickup struct {
	text   string
	frames int
}

type shoreFeedback struct {
	reachFrames                 int
	pack                        robinson.Inventory
	havePack                    bool
	pickups                     [robinson.ItemCount]shorePickup
	initialized, injury, danger bool
	previous, frames, corner    int
}

func (f *shoreFeedback) update(c *robinson.Camp) {
	if f.frames > 0 {
		f.frames--
	}
	units := c.HealthUnits()
	if units != f.previous {
		f.injury = units < f.previous
		f.frames = 24
		f.previous = units
	}
	if c.Hearts == 0 {
		f.danger = false
		return
	}
	if c.Frame%6 == 0 {
		danger := c.InEnemyPath()
		if danger && !f.danger {
			f.corner = rand.IntN(4)
		}
		f.danger = danger
	}
}
func (g *Game) drawRun(dst *ebiten.Image) {
	x, y, w, h := g.gameRect()
	scale := max(2., min(5., min(w, h)/85))
	width := float64(labelWidth("RUN!")) * scale
	left, top := x+12, y+42
	if g.shoreFX.corner&1 != 0 {
		left = x + w - width - 12
	}
	if g.shoreFX.corner&2 != 0 {
		top = y + h - 90 - 13*scale
	}
	for i, ink := range []color.Color{color.RGBA{45, 19, 20, 255}, color.RGBA{255, 53, 56, 255}} {
		var op ebiten.DrawImageOptions
		op.GeoM.Scale(scale, scale)
		offset := float64(1-i) * 2
		op.GeoM.Translate(left+offset, top+13*scale+offset)
		op.ColorScale.ScaleWithColor(ink)
		text.DrawWithOptions(dst, "RUN!", labelFace("RUN!"), &op)
	}
}

func shoreResourceGuide(item robinson.Item) [3]string {
	if item >= robinson.IronOre && item <= robinson.Coal {
		return [3]string{robinson.Items[item].Name + " from a beach boulder.", "Mine within reach. Each unit has a 1 in 60 chance of being this material.", "Carry or store up to 100 per stack."}
	}
	return shoreItemGuide[item]
}

// Use the actual pack change so bulk transfers, gathered stacks and partial
// pickups all report exactly what fit. Opening a save establishes the baseline.
func (f *shoreFeedback) trackPickups(pack robinson.Inventory) {
	changed := f.havePack && pack != f.pack
	for item := robinson.Item(0); item < robinson.ItemCount; item++ {
		row := &f.pickups[item]
		if row.frames > 0 {
			row.frames--
		}
		if !changed {
			continue
		}
		total := pack.Quantity(item)
		gain := total - f.pack.Quantity(item)
		if gain > 0 {
			row.text = fmt.Sprintf("+%d (%d)", gain, total)
			row.frames = 105
		} else if gain < 0 {
			row.frames = 0
		}
	}
	f.pack, f.havePack = pack, true
}

func (g *Game) drawShorePickups(dst *ebiten.Image, p palette) {
	// Wrap bulk withdrawals to fit short landscape screens.
	x, y, widest := g.width-6, g.height-62, 0
	for item, row := range g.shoreFX.pickups {
		if row.frames == 0 {
			continue
		}
		width := labelWidth(row.text) + 32
		if y < 24 {
			x -= widest + 4
			y, widest = g.height-62, 0
		}
		rect(dst, float64(x-width), float64(y-22), float64(width), 23, p.panel)
		g.shoreResourceIcon(dst, robinson.Item(item), float64(x-width+12), float64(y-11), 18, p)
		label(dst, row.text, x-width+25, y-6, p.ink)
		y -= 25
		widest = max(widest, width)
	}
}
