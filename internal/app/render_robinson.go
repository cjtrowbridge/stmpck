package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"math"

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
		view.DrawWindow(dst, c, x, g.shoreMapTop(y), cell*float64(cols), left, first, cols, rows, style, cursor, g.Autoplay(), p.panel, p.edge, p.b, p.ink)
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
	}
	if c.Hearts == 0 {
		countdown = "Waves stopped"
	}
	label(dst, countdown, 16, int(y)-13, p.ink)
	view.Hearts(dst, float32(g.width-16), float32(y-22), c.Hearts, p.b)
	g.drawShoreResources(dst, c.Inventory, x, y, w, p)
	msg := c.Last
	if c.Hearts == 0 || c.Complete {
		msg = g.statusText()
	}
	if c.Wave.Opening == robinson.AwaitPlant && g.shoreTool.blueprint == 0 {
		msg = "Plant fruit seeds for food"
		if c.Seed == 0 {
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
	if msg != "" {
		width := min(labelWidth(msg), max(0, int(w)-70))
		rect(dst, x+5, y+h-25, float64(width+10), 20, p.panel)
		cardLine(dst, msg, int(x)+10, int(y+h)-11, width, p.ink)
	}
	if !g.paused && !g.restartConfirm {
		g.shoreOverlay(dst, p)
	}
}

// Fit whole square tiles to the available space, following the castaway at each scale.
func (g *Game) shoreWindow() (left, first, cols, rows int, cell float64) {
	c := &g.games.Robinson
	_, _, w, h := g.gameRect()
	scale := g.shoreScale
	if scale == 0 {
		scale = 1
	}
	base := max(17., min(w, h)/15)
	size := max(1., base*scale, h/float64(c.Rows()))
	cols = max(1, min(c.Cols(), int(w/size)))
	cell = max(w/float64(cols), h/float64(c.Rows()))
	rows = max(1, min(c.Rows(), int(math.Ceil(h/cell))))
	left = max(0, min(c.Cols()-cols, c.Player%c.Cols()-cols/2))
	first = max(0, min(c.Rows()-rows, c.Player/c.Cols()-rows/2))
	return
}

// At the inland edge, clip the top row so the whole forest line stays on screen.
func (g *Game) shoreMapTop(top float64) float64 {
	_, first, _, rows, cell := g.shoreWindow()
	if first+rows == g.games.Robinson.Rows() {
		return float64(g.height) - float64(rows)*cell
	}
	return top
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
		for i := robinson.Item(0); i < robinson.ItemCount; i++ {
			hud.text[i] = compactNumber(float64(stock.Quantity(i)))
			hud.width = max(hud.width, labelWidth(hud.text[i]))
		}
	}
	const icon = 19
	const row = 26
	cell := icon + hud.width + 12
	cols := max(1, min(int(robinson.ItemCount), int(w-12)/cell))
	order := [...]robinson.Item{robinson.Timber, robinson.Seeds, robinson.Bait, robinson.Fruit, robinson.CrabMeat, robinson.Meals, robinson.Compost}
	for j, item := range order {
		xx, yy := x+5+float64((j%cols)*cell), y+5+float64(j/cols*row)
		rect(dst, xx, yy, float64(cell), row-1, p.panel)
		emoji(dst, shoreResourceIcons[item], xx+icon/2.+3, yy+row/2., icon)
		label(dst, hud.text[item], int(xx)+icon+6, int(yy)+17, p.ink)
	}
}
