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
		view.DrawWindow(dst, c, g.shoreMapLeft(x)+dx, g.shoreMapTop(y)+dy, cell*float64(cols), left, first, cols, rows, style, cursor, g.Autoplay(), p.panel, p.edge, p.b, p.ink)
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
		countdown = fmt.Sprintf("%d crabs crossing", n)
		if n == 1 {
			countdown = "1 crab crossing"
		}
	}
	if c.Hearts == 0 {
		if c.Beach() {
			countdown = fmt.Sprintf("Respawn in %ds", (c.RespawnFrames+59)/60)
		} else {
			countdown = "Waves stopped"
		}
	}
	label(dst, countdown, 16, int(y)-13, p.ink)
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
	msg := c.Last
	if c.Hearts == 0 || c.Complete {
		msg = g.statusText()
	}
	if c.Hearts > 0 && c.Wave.Opening == robinson.AwaitPlant && g.shoreTool.blueprint == 0 {
		msg = "Craft a fruit bed and plant it for food"
		if c.Quantity(robinson.BedItem) > 0 {
			msg = "Place your fruit bed to grow food"
		}
		if c.Seed == 0 && c.Quantity(robinson.BedItem) == 0 {
			msg = "Take seeds from the wreck to grow food"
			if c.Wrack.BrokeAt != 0 {
				msg = "Take seeds from the crate to grow food"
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
	originX = max(0., min(float64(c.Cols())-w/cell, px-float64(cols/2)-.5+g.shorePanX))
	originY = max(0., min(float64(c.Rows())-h/cell, py-math.Ceil(h/cell)/2+g.shorePanY))
	return
}
func (g *Game) shoreWindow() (left, first, cols, rows int, cell float64) {
	x, y, cell := g.shoreFrame()
	_, _, w, h := g.gameRect()
	left, first = int(x), int(y)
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
	stock robinson.Inventory
	text  [robinson.ItemCount]string
	width int
}

var shoreResourceIcons = [robinson.ItemCount]string{
	robinson.Timber: "1fab5", robinson.Seeds: "1f33e", robinson.Bait: "1fab1", robinson.Fruit: "1f34e",
	robinson.CrabMeat: "1f980", robinson.Meals: "1f372", robinson.Compost: "1f342",
}

func (g *Game) drawShoreResources(dst *ebiten.Image, stock robinson.Inventory, x, y, w float64, p palette) {
	hud := &g.shoreResources
	if hud.text[0] == "" || hud.stock != stock {
		hud.stock = stock
		hud.width = 0
		for _, i := range shoreItemOrder {
			hud.text[i] = compactNumber(float64(stock.Quantity(i)))
			hud.width = max(hud.width, labelWidth(hud.text[i]))
		}
	}
	const icon = 19
	const row = 26
	for j, item := range shoreItemOrder {
		box := g.resourceCell(j, x, y, w)
		xx, yy := float64(box.Min.X), float64(box.Min.Y)
		rect(dst, xx, yy, float64(box.Dx()), row-1, p.panel)
		g.shoreResourceIcon(dst, item, xx+icon/2.+3, yy+row/2., icon)
		label(dst, hud.text[item], int(xx)+icon+6, int(yy)+17, p.ink)
	}
}

func (g *Game) shoreResourceIcon(dst *ebiten.Image, item robinson.Item, x, y, size float64) {
	if item == robinson.StoneOre {
		view.Entity(dst, "boulder-split", x-size/2, y-size/2, size, size, g.shoreStyle())
		return
	}
	emoji(dst, shoreResourceIcons[item], x, y, size)
}

var shoreItemGuide = [robinson.ItemCount][3]string{
	robinson.StoneOre: {"Stone gathered from beach boulders.", "Collect a boulder within reach for one ore.", "Carry or store up to 100 per stack. Clearing the boulder opens that tile to people and crabs."},
	robinson.Timber:   {"Building wood.", "Gather driftwood or forest timber, cut mature trees, or reclaim wooden structures.", "Build fences, gates and food stores."},
	robinson.Seeds:    {"Fruit crop seeds.", "Take seeds from the wreck or salvage crate. Gather seeds left in beds after the first raid.", "Sow a fruit bed or replant an empty bed."},
	robinson.Bait:     {"Bait for a box trap.", "Take bait from the wreck or salvage crate. Lifting an armed trap returns its bait.", "Set a bait box or reload a spent one to catch a crab or rat."},
	robinson.Fruit:    {"Fresh fruit from a crop bed.", "Harvest a ripe bed. Fertilize before harvest for a larger crop.", "Eat fruit to heal one heart, or plant it to grow timber."},
	robinson.CrabMeat: {"Meat from a trapped crab.", "Collect the catch from a bait box.", "Cook a meal or start a compost pile."},
	robinson.Meals:    {"Cooked crab.", "Select the castaway and cook crab meat.", "Eat a meal to recover up to two hearts."},
	robinson.Compost:  {"Fertilizer for crops and saplings.", "Start a pile with crab meat, then collect the mature compost.", "Fertilize a fruit bed or plant a fed sapling with fruit."},
}

func (g *Game) shoreResourceAt(x, y int) robinson.Item {
	bx, by, w, _ := g.gameRect()
	for j, item := range shoreItemOrder {
		if image.Pt(x, y).In(g.resourceCell(j, bx, by, w)) {
			return item
		}
	}
	return robinson.ItemCount
}

var shoreItemOrder = [...]robinson.Item{robinson.Timber, robinson.Seeds, robinson.Bait, robinson.Fruit, robinson.CrabMeat, robinson.Meals, robinson.Compost, robinson.StoneOre}

func (g *Game) resourceCell(j int, x, y, w float64) image.Rectangle {
	cell := 19 + g.shoreResources.width + 12
	cols := max(1, min(int(robinson.ItemCount), int(w-12)/cell))
	left, top := int(x)+5+j%cols*cell, int(y)+5+j/cols*26
	return image.Rect(left, top, left+cell, top+26)
}

type shoreFeedback struct {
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
