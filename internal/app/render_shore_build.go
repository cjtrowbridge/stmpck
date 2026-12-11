package app

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"

	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/robinson"
	"ebe-boilerplate/robinson/view"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type shoreTools struct {
	resource                          int // Item plus one while the guide is open.
	gathering                         bool
	gatherKind                        string
	gatherTile                        int
	detailPage                        int
	shortSection                      int
	targetPointer                     image.Point
	keyboardTarget                    bool
	note                              string
	build                             bool
	tab, target, blueprint, selection int // Target and blueprint are stored plus one; zero means none.
	paintTile                         int // Previous tile plus one during a held stroke.
	tapTile                           int
	tapped                            time.Time
}

func (g *Game) shoreTile(x, y float64) int {
	bx, by, w, h := g.gameRect()
	if x < bx || y < by || x >= bx+w || y >= by+h {
		return -1
	}
	l, t, _, _, cell := g.shoreWindow()
	bx = g.shoreMapLeft(bx)
	col, row := l+int((x-bx)/cell), t+int((y-g.shoreMapTop(by))/cell)
	c := &g.games.Robinson
	if col < 0 || row < 0 || col >= c.Cols() || row >= c.Rows() {
		return -1
	}
	return row*c.Cols() + col
}
func (g *Game) hammerBox() image.Rectangle {
	x, y, w, h := g.gameRect()
	r, b := int(x+w)-4, int(y+h)-4
	width := 48
	if g.games.Robinson.Beach() {
		width = 82
	}
	return image.Rect(r-width, b-48, r, b)
}
func (g *Game) packBox() image.Rectangle { return g.hammerBox().Sub(image.Pt(52, 0)) }
func (g *Game) shoreButtonAt(x, y int) bool {
	p := image.Pt(x, y)
	return g.games.Robinson.Beach() && (p.In(g.shoreAutoPauseBox()) || p.In(g.islandButton())) || p.In(g.hammerBox()) || !g.games.Robinson.Beach() && p.In(g.packBox())
}
func (g *Game) shoreStick() image.Rectangle { return image.Rect(6, g.height-70, 70, g.height-6) }
func (g *Game) openShoreBuild(tile int) {
	g.shoreMenu = false
	g.shoreTool = shoreTools{build: true, target: tile + 1}
	if g.games.Robinson.Beach() {
		g.shoreBag = shoreInventoryUI{open: robinson.PersonalPack}
	}
	g.pressed = false
}
func (g *Game) shoreStyle() int {
	if g.Theme == menu.Wireframe {
		return 0
	}
	if g.Theme >= menu.Vivid {
		return 2
	}
	return 1
}

// One short dotted strip supplies every horizontal and vertical line of the reach grid.
var shoreDots = sync.OnceValue(func() *ebiten.Image {
	pixels := image.NewRGBA(image.Rect(0, 0, 256, 1))
	for x := 2; x < 256; x += 5 {
		pixels.SetRGBA(x, 0, color.RGBA{55, 55, 55, 108})
		pixels.SetRGBA(x+1, 0, color.RGBA{55, 55, 55, 108})
	}
	return ebiten.NewImageFromImage(pixels)
})

func shoreDottedLine(dst *ebiten.Image, x, y, length float64, vertical bool) {
	n := max(1, min(256, int(math.Round(length))))
	strip := shoreDots().SubImage(image.Rect(0, 0, n, 1)).(*ebiten.Image)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(length/float64(n), 1)
	if vertical {
		op.GeoM.Rotate(math.Pi / 2)
	}
	op.GeoM.Translate(math.Round(x), math.Round(y))
	dst.DrawImage(strip, &op)
}
func (g *Game) shoreOverlay(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	bx, by, w, h := g.gameRect()
	l, t, _, _, sz := g.shoreWindow()
	board := dst.SubImage(image.Rect(int(bx), int(by), int(bx+w), int(by+h))).(*ebiten.Image)
	col, row := c.Player%c.Cols(), c.Player/c.Cols()
	x, y := max(0, col-1), max(0, row-1)
	green := rgb(0x468552)
	if g.Theme == menu.Wireframe {
		green = p.ink
	}
	mapTop := g.shoreMapTop(by)
	bx = g.shoreMapLeft(bx)
	left, top := bx+float64(x-l)*sz, mapTop+float64(y-t)*sz
	cols, rows := min(c.Cols(), col+2)-x, min(c.Rows(), row+2)-y
	width, height := float64(cols)*sz, float64(rows)*sz
	for j := 0; j <= rows; j++ {
		shoreDottedLine(board, left, top+float64(j)*sz, width, false)
	}
	for j := 0; j <= cols; j++ {
		shoreDottedLine(board, left+float64(j)*sz, top, height, true)
	}
	mx, my := g.local(ebiten.CursorPosition())
	holdingCollect := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) && g.shoreTile(float64(mx), float64(my)) >= 0 && !g.shoreButtonAt(mx, my)
	if g.shoreTool.blueprint > 0 || holdingCollect {
		vector.StrokeRect(board, float32(left+1), float32(top+1), float32(width-2), float32(height-2), 2, green, false)
	}
	if n := g.shoreTool.blueprint; n > 0 {
		b := robinson.Blueprints[n-1]
		i := g.shoreTile(float64(mx), float64(my))
		if g.touch && g.shoreTool.paintTile > 0 {
			i = g.shoreTool.paintTile - 1
		} else if g.touch || g.shoreTool.keyboardTarget {
			i = g.cursor
		}
		if i >= 0 {
			xx, yy := bx+float64(i%c.Cols()-l)*sz, mapTop+float64(i/c.Cols()-t)*sz
			color := rgb(0xa94439)
			if c.CanBuild(i, b) {
				color = green
			}
			vector.StrokeRect(board, float32(xx+2), float32(yy+2), float32(sz-4), float32(sz-4), 2, color, false)
			view.Entity(board, b.Art, xx, yy, sz, sz, g.shoreStyle())
		}
	}
	if g.touch && c.Beach() {
		r := g.shoreStick()
		rect(dst, float64(r.Min.X), float64(r.Min.Y), 64, 64, p.panel)
		centered(dst, "↑", 38, float64(r.Min.Y+12), p.ink)
		centered(dst, "←   →", 38, float64(r.Min.Y+32), p.ink)
		centered(dst, "↓", 38, float64(r.Min.Y+52), p.ink)
	}
	if c.Beach() {
		mapBox := g.islandButton()
		islandControl(dst, mapBox, "Map", p)
		r := g.hammerBox()
		rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), 48, p.edge)
		rect(dst, float64(r.Min.X+2), float64(r.Min.Y+2), float64(r.Dx()-4), 44, p.panel)
		for j, id := range [...]string{"1f392", "1f528"} {
			emoji(dst, id, float64(r.Min.X+24+34*j), float64(r.Min.Y+24), 31)
		}
		return
	}
	for j, r := range [...]image.Rectangle{g.packBox(), g.hammerBox()} {
		rect(dst, float64(r.Min.X), float64(r.Min.Y), 48, 48, p.edge)
		rect(dst, float64(r.Min.X+2), float64(r.Min.Y+2), 44, 44, p.panel)
		emoji(dst, [...]string{"1f392", "1f528"}[j], float64(r.Min.X+24), float64(r.Min.Y+24), 31)
	}
}
func (g *Game) shoreInspect(i int) {
	if i < 0 {
		return
	}
	c := &g.games.Robinson
	// The wreck drawing extends above its occupied hull.
	if c.Beach() && c.Wrack.BrokeAt == 0 && i/c.Cols() == 2 && i%c.Cols() >= c.Cols()/2-1 && i%c.Cols() <= c.Cols()/2+1 {
		i += c.Cols()
	}
	g.cursor = i
	if c.RecoverPack(i) {
		g.saveGames()
		return
	}
	if c.ContainerAt(i) != robinson.NoContainer {
		g.requestContainer(i, false)
		return
	}
	switch c.Name(i) {
	case "Ground", "Ocean":
		return
	}
	if i != c.Player && !c.Beside(i) {
		g.shoreFX.reachFrames = 105
		return
	}
	g.shoreMenu = true
	g.shoreChoice = 0
	g.pressed = false
}
func (g *Game) shoreTap(i int, now time.Time, ctrl bool) {
	g.shoreTool.keyboardTarget = false
	if i < 0 {
		return
	}
	c := &g.games.Robinson
	ui := &g.shoreTool
	if ui.blueprint > 0 {
		g.placeShore(i, ui.blueprint-1)
		return
	}
	if ctrl && c.ContainerAt(i) != robinson.NoContainer {
		ui.tapped = time.Time{}
		g.requestContainer(i, true)
		return
	}
	if c.Beside(i) {
		if !ui.tapped.IsZero() && now.Sub(ui.tapped) <= 350*time.Millisecond && ui.tapTile == i {
			ui.tapped = time.Time{}
			terrain := c.Terrain(i)
			switch terrain {
			case "bed", "seed-bed", "crop", "fruit":
				if c.Apply(i, "Sow seeds") {
					g.saveGames()
				}
				return
			}
			if terrain == "open" || terrain == "gate" {
				action := "Open gate"
				if c.Terrain(i) == "open" {
					action = "Close gate"
				}
				if c.Apply(i, action) {
					g.saveGames()
				}
				return
			}
			g.openShoreBuild(i)
			return
		}
		ui.tapped = now
		ui.tapTile = i
		g.cursor = i
		return
	}
	ui.tapped = time.Time{}
	g.shoreInspect(i)
}
func (g *Game) placeShore(i, n int) bool {
	c := &g.games.Robinson
	b := robinson.Blueprints[n]
	if !c.CanBuild(i, b) || !c.Apply(i, b.Action) {
		c.Last = "Choose free ground within the green outline"
		return false
	}
	remaining := c.Quantity(b.Product)
	if c.Beach() && remaining > 0 {
		c.Last = fmt.Sprintf("%s ×%d", b.Name, remaining)
	} else {
		g.shoreTool = shoreTools{}
		c.Last = b.Name + " placed"
	}
	g.cursor = i
	g.saveGames()
	return true
}
func (g *Game) shoreAvailable(n int) bool {
	c := &g.games.Robinson
	b := robinson.Blueprints[n]
	if c.Beach() {
		return c.CraftIssue(b.Product) == ""
	}
	if g.shoreTool.target > 0 {
		return c.CanBuild(g.shoreTool.target-1, b)
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if c.CanBuild(c.Player+dy*c.Cols()+dx, b) {
				return true
			}
		}
	}
	return false
}

type shoreCard struct {
	index   int
	box     image.Rectangle
	heading bool
}

func (g *Game) shortShoreRecipes() bool {
	if g.games.Robinson.Beach() {
		return g.recipeBottom() < 86+2*g.inlinePack().cell+26
	}
	return g.recipeBottom() < 385
}
func (g *Game) shoreCards() []shoreCard {
	var cards []shoreCard
	area := g.width - g.craftSidebar()
	w := min(760, area-16)
	left := (area - w) / 2
	top := 86
	ch := min(148, max(42, (g.recipeBottom()-top-26)/2))
	short := g.shortShoreRecipes()
	if short {
		ch = max(48, g.recipeBottom()-top)
	}
	section := -1
	var last string
	for i, b := range robinson.Blueprints {
		if b.Tab != g.shoreTool.tab {
			continue
		}
		first := b.Section != last
		if first {
			section++
			if section > 0 && !short {
				top += ch + 26
			}
			last = b.Section
		}
		if short && section != g.shoreTool.shortSection {
			continue
		}
		count := 0
		col := 0
		for j, a := range robinson.Blueprints {
			if a.Section == b.Section {
				count++
				if j < i {
					col++
				}
			}
		}
		box := image.Rect(left+col*w/count+2, top, left+(col+1)*w/count-2, top+ch)
		if g.games.Robinson.Beach() {
			grid := g.craftGrid()
			row := section
			if short {
				row = 0
			}
			box = grid.slotRect(col).Add(image.Pt(0, row*(grid.cell+26)))
		}
		cards = append(cards, shoreCard{i, box, first})
	}
	return cards
}

var shoreDescriptions = map[string]string{
	"Forest":          "Gather one timber here as often as you like.",
	"Beach boulder":   "Mine for stone and trace minerals, or leave as shelter.",
	"Fence":           "Lashed timber rails block a crossing.",
	"Gate":            "Open the gate to let traffic through.",
	"Wild food plant": "Forage for a fruit and a seed to sow in a compost bed.",
	"Compost bed":     "Sow seeds here after each harvest.",
	"Timber tree":     "Harvest the mature tree for timber.",
	"Driftwood":       "The tide left this wood on the sand.",
	"Snare":           "Catches one passing robber crab.",
	"Broken snare":    "Another robber crab ate the catch. Collect the timber.",
	"Sprung snare":    "Collect the catch and one timber together.",
	"Compost bin":     "Load scraps, then collect mature compost.",
	"Forest path":     "Walk here to finish the shore level.",
	"Food store":      "Stores 512 stacks of fruit or crab meat. Protect it from robber crabs.",
	"Wreck":           "The hull holds the ship’s supplies.",
	"Supply crate":    "Salvaged supplies are stored here.",
	"Castaway":        "Eat fruit or a crab to heal.",
	"Robber crab":     "Steals fruit or crab meat from crops, containers or your inventory and carries it into the forest.",
	"Rat":             "Follows the scent of food and compost.",
}

func (g *Game) shoreEntityActions() []string {
	if g.shoreTool.resource > 0 {
		return nil
	}
	c := &g.games.Robinson
	if g.cursor != c.Player && !c.Beside(g.cursor) {
		return nil
	}
	actions := c.Interactions(g.cursor)
	result := actions[:0]
	for _, action := range actions {
		build := false
		for _, b := range robinson.Blueprints {
			if b.Action == action {
				build = true
				break
			}
		}
		if !build {
			result = append(result, action)
		}
	}
	return result
}
func shoreRecipeLines(description string, width int) []string {
	var lines []string
	for _, word := range strings.Fields(description) {
		if len(lines) == 0 || labelWidth(lines[len(lines)-1]+" "+word) > width {
			lines = append(lines, word)
		} else {
			lines[len(lines)-1] += " " + word
		}
	}
	return lines
}
func (g *Game) shorePanelDraw(dst *ebiten.Image, p palette) {
	dst.Fill(p.background)
	mid := float64(g.width) / 2
	if g.shoreTool.build {
		if g.games.Robinson.Beach() {
			g.drawPackTabs(dst, p)
		} else {
			label(dst, "Build", 12, 24, p.ink)
			for i, title := range []string{"Fortifications", "Settlement"} {
				x := float64(i) * mid
				bg := p.panel
				if i == g.shoreTool.tab {
					bg = p.edge
				}
				rect(dst, x+4, 34, mid-8, 28, bg)
				centered(dst, title, x+mid/2, 48, p.ink)
			}
		}
		cards := g.shoreCards()
		if g.games.Robinson.Beach() {
			g.drawRecipeDetails(dst, p, cards)
		}
		for j, k := range cards {
			b := robinson.Blueprints[k.index]
			r := k.box
			x, y, w, h := float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy())
			if k.heading {
				if g.games.Robinson.Beach() {
					cardLine(dst, b.Section, r.Min.X, r.Min.Y-6, (g.width-g.craftSidebar())/2-r.Min.X-3, p.ink)
				} else {
					label(dst, b.Section, r.Min.X, r.Min.Y-6, p.ink)
				}
			}
			edge := p.edge
			if j == g.shoreTool.selection {
				edge = p.a
			}
			if g.games.Robinson.Beach() {
				if k.heading {
					grid := g.craftGrid()
					for col := 0; col < g.craftColumns(); col++ {
						box := grid.slotRect(col)
						box = box.Add(image.Pt(0, r.Min.Y-grid.y))
						drawShoreSlot(dst, box, p, p.edge)
					}
				}
				drawShoreSlot(dst, r, p, edge)
				g.shoreItemIcon(dst, b.Product, x+w/2, y+h/2, g.inlinePack().iconSize(), 0)
				continue
			}
			rect(dst, x, y, w, h, edge)
			rect(dst, x+1, y+1, w-2, h-2, p.panel)
			lines := shoreRecipeLines(b.Description, int(w)-12)
			textHeight := float64(32 + 13*len(lines))
			sz := max(0., min(w-6, h-textHeight))
			ty := y + h - textHeight + 8
			view.Entity(dst, b.Art, x+(w-sz)/2, y+2, sz, sz, g.shoreStyle())
			ink := p.ink
			if !g.shoreAvailable(k.index) {
				ink = p.muted
			}
			centered(dst, b.Name, x+w/2, ty, ink)
			centered(dst, b.Cost, x+w/2, ty+14, p.a)
			for n, s := range lines {
				centered(dst, s, x+w/2, ty+30+13*float64(n), p.ink)
			}
		}
		hint := g.shoreTool.note
		if hint == "" && g.games.Robinson.Beach() {
			hint = "Shift-click: 5   Ctrl-click: all"
		}
		if hint == "" {
			if g.shoreTool.target > 0 {
				hint = "Choose what to build on this tile"
			} else {
				hint = "Choose a plan, then a neighboring tile"
			}
		}
		if g.shortShoreRecipes() {
			next := []string{"Traps & snares", "Barriers"}
			if g.shoreTool.tab == 1 {
				next = []string{"Planting", "Storage & processing"}
			}
			centered(dst, next[g.shoreTool.shortSection]+"  >", float64(g.width-88), float64(g.height-16), p.a)
			if g.shoreTool.note != "" {
				cardLine(dst, hint, 6, g.height-13, max(1, g.width-186), p.muted)
			}
		} else {
			centered(dst, hint, mid, float64(g.height-13), p.muted)
		}
	} else {
		c := &g.games.Robinson
		bx, by, bw, _ := g.gameRect()
		g.drawShore(dst, c, bx, by, bw, p, true)
		panel := g.entityPanel()
		left, top := panel.Min.X, panel.Min.Y
		rect(dst, float64(left), float64(top), float64(panel.Dx()), float64(panel.Dy()), p.edge)
		rect(dst, float64(left+2), float64(top+2), float64(panel.Dx()-4), float64(panel.Dy()-4), p.background)
		if g.shoreTool.resource > 0 {
			item := robinson.Item(g.shoreTool.resource - 1)
			g.shoreResourceIcon(dst, item, float64(left+25), float64(top+20), 21, p)
			label(dst, robinson.Items[item].Name, left+43, top+24, p.ink)
			y := top + 44
			for j, paragraph := range shoreResourceGuide(item) {
				if j > 0 {
					label(dst, []string{"", "How to get it", "Uses"}[j], left+14, y, p.a)
					y += 16
				}
				for _, line := range shoreRecipeLines(paragraph, panel.Dx()-28) {
					label(dst, line, left+14, y, p.ink)
					y += 15
				}
				y += 8
			}
			centered(dst, "Close", float64(panel.Max.X-34), float64(top+18), p.a)
			return
		}
		name := c.Name(g.cursor)
		label(dst, name, left+14, top+24, p.ink)
		description := shoreDescriptions[name]
		if name == "Compost bin" {
			switch c.Terrain(g.cursor) {
			case "compost-working":
				description = "Scraps are breaking down."
			case "compost-ready":
				description = "Compost is ready to collect."
			}
		}
		centered(dst, description, mid, float64(top+54), p.ink)
		actions := g.shoreEntityActions()
		if len(actions) == 0 {
			centered(dst, "No action available", mid, float64(top+89), p.muted)
		}
		for j, a := range actions {
			r := g.entityButton(j)
			ink := p.ink
			if j == g.shoreChoice {
				ink = p.a
			}
			rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()), p.panel)
			centered(dst, a, mid, float64(r.Min.Y+r.Dy()/2), ink)
		}
		centered(dst, "Close", float64(panel.Max.X-34), float64(top+18), p.a)
		return
	}
	centered(dst, "Close", float64(g.width-34), 18, p.a)
}
func (g *Game) entityPanel() image.Rectangle {
	w := min(g.width-16, 400)
	h := min(g.height-12, 80+max(1, len(g.shoreEntityActions()))*44)
	if g.shoreTool.resource > 0 {
		h = 76
		for _, p := range shoreResourceGuide(robinson.Item(g.shoreTool.resource - 1)) {
			h += 8 + 15*len(shoreRecipeLines(p, w-28))
		}
		h = min(h, g.height-8)
	}
	x, y := (g.width-w)/2, (g.height-h)/2
	return image.Rect(x, y, x+w, y+h)
}
func (g *Game) entityButton(j int) image.Rectangle {
	panel := g.entityPanel()
	h := (panel.Dy() - 78) / max(1, len(g.shoreEntityActions()))
	y := panel.Min.Y + 70 + j*h
	return image.Rect(panel.Min.X+10, y, panel.Max.X-10, y+h-3)
}
func (g *Game) chooseShoreCard(n int) {
	c := &g.games.Robinson
	b := robinson.Blueprints[n]
	if c.Beach() {
		limit := 1
		if ctrlDown() {
			limit = 1 << 30
		} else if ebiten.IsKeyPressed(ebiten.KeyShift) {
			limit = 5
		}
		if count := c.QueueBuild(b.Product, limit); count > 0 {
			g.shoreTool.note = fmt.Sprintf("Queued %d × %s. Close inventory to build.", count, b.Name)
			g.saveGames()
		} else {
			g.shoreTool.note = c.CraftIssue(b.Product)
		}
		return
	}

	if !g.shoreAvailable(n) {
		hint := "Needs " + b.Cost + " and free ground"
		switch {
		case g.shoreTool.target > 0 && !c.FreeBuildingSite(g.shoreTool.target-1):
			hint = "This tile is occupied"
		case (b.Art == "tree" || b.Art == "sprout") && !c.Harvested:
			hint = "Harvest fruit first"
		case b.Art == "tree" && !c.Nursery:
			hint = "Grow a fed sapling to unlock the nursery"
		}
		g.shoreTool.note = hint
		return
	}
	if target := g.shoreTool.target; target > 0 {
		g.placeShore(target-1, n)
		return
	}
	g.shoreTool = shoreTools{blueprint: n + 1}
	g.cursor = g.games.Robinson.Player
	g.games.Robinson.Last = "Place " + robinson.Blueprints[n].Name + " inside the green outline"
}
func (g *Game) entityAction(j int) {
	a := g.shoreEntityActions()
	if j < 0 || j >= len(a) {
		return
	}
	if g.games.Robinson.Apply(g.cursor, a[j]) {
		g.saveGames()
		g.shoreMenu = false
	}
}
func (g *Game) shorePanelInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.Back()
		return
	}
	if g.shoreTool.resource > 0 {
		step := 0
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) {
			step = -1
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) {
			step = 1
		}
		if step != 0 {
			for j, item := range shoreItemOrder {
				if int(item)+1 == g.shoreTool.resource {
					g.shoreTool.resource = int(shoreItemOrder[(j+step+len(shoreItemOrder))%len(shoreItemOrder)]) + 1
					break
				}
			}
		}
	}
	build := g.shoreTool.build
	if build && !g.games.Robinson.Beach() && (inpututil.IsKeyJustPressed(ebiten.KeyTab) || inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft) || inpututil.IsKeyJustPressed(ebiten.KeyArrowRight)) {
		g.shoreTool.shortSection = 0
		g.shoreTool.tab = 1 - g.shoreTool.tab
		g.shoreTool.selection = 0
		g.shoreTool.note = ""
	}
	if build && g.shortShoreRecipes() && (inpututil.IsKeyJustPressed(ebiten.KeyPageDown) || inpututil.IsKeyJustPressed(ebiten.KeyPageUp)) {
		g.shoreTool.shortSection = 1 - g.shoreTool.shortSection
		g.shoreTool.selection = 0
		g.shoreTool.note = ""
	}
	n := len(g.shoreEntityActions())
	sel := &g.shoreChoice
	if build {
		n = len(g.shoreCards())
		sel = &g.shoreTool.selection
	}
	if n > 0 {
		previous := *sel
		*sel = min(*sel, n-1)
		if build && g.games.Robinson.Beach() && (inpututil.IsKeyJustPressed(ebiten.KeyRight) || inpututil.IsKeyJustPressed(ebiten.KeyLeft)) {
			delta := 1
			if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
				delta = -1
			}
			*sel = (*sel + n + delta) % n
			g.shoreTool.note = ""
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowDown) || inpututil.IsKeyJustPressed(ebiten.KeyN) {
			*sel = (*sel + 1) % n
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyArrowUp) {
			*sel = (*sel + n - 1) % n
		}
		if build && previous != *sel {
			g.shoreTool.detailPage = 0
			g.shoreTool.note = ""
		}
		if build && g.games.Robinson.Beach() && inpututil.IsKeyJustPressed(ebiten.KeyD) {
			g.shoreTool.detailPage++
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) {
			if build {
				g.chooseShoreCard(g.shoreCards()[*sel].index)
			} else {
				g.entityAction(*sel)
			}
			return
		}
	}
	mx, my := ebiten.CursorPosition()
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		mx, my = ebiten.TouchPosition(ids[0])
	} else if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	x, y := g.local(mx, my)
	pt := image.Pt(x, y)
	if !build {
		panel := g.entityPanel()
		if !pt.In(panel) || (y < panel.Min.Y+32 && x >= panel.Max.X-68) {
			g.Back()
			return
		}
	}
	if build && y < 32 && x >= g.width-68 {
		g.Back()
		return
	}
	if build {
		if g.shortShoreRecipes() && y >= g.height-36 && x >= g.width-176 {
			g.shoreTool.shortSection = 1 - g.shoreTool.shortSection
			g.shoreTool.selection = 0
			g.shoreTool.note = ""
			return
		}
		if !g.games.Robinson.Beach() && y >= 34 && y <= 62 {
			g.shoreTool.shortSection = 0
			g.shoreTool.tab = min(1, max(0, x*2/g.width))
			g.shoreTool.selection = 0
			g.shoreTool.note = ""
			return
		}
		if g.games.Robinson.Beach() && pt.In(g.recipePageBox()) {
			g.shoreTool.detailPage++
			return
		}
		if g.games.Robinson.Beach() && pt.In(g.orderRecipeBox()) {
			cards := g.shoreCards()
			g.chooseShoreCard(cards[min(g.shoreTool.selection, len(cards)-1)].index)
			return
		}
		for j, k := range g.shoreCards() {
			if pt.In(k.box) {
				g.shoreTool.selection = j
				g.shoreTool.detailPage = 0
				g.shoreTool.note = ""
				if !g.games.Robinson.Beach() || ctrlDown() || ebiten.IsKeyPressed(ebiten.KeyShift) {
					g.chooseShoreCard(k.index)
				}
				return
			}
		}
	} else {
		for j := range g.shoreEntityActions() {
			if pt.In(g.entityButton(j)) {
				g.entityAction(j)
				return
			}
		}
	}
}

// A stroke follows map tiles even while the camera tracks the walking castaway.
// Sample skipped tiles on a fast drag, and debit only successful placements.
func (g *Game) paintShore(x, y int) {
	ui := &g.shoreTool
	if ui.blueprint == 0 {
		return
	}
	tile := g.shoreTile(float64(x), float64(y))
	if tile < 0 || g.shoreButtonAt(x, y) || g.shoreResourceAt(x, y) != robinson.ItemCount || g.touch && image.Pt(x, y).In(g.shoreStick()) {
		ui.paintTile = 0
		return
	}
	from := tile
	if ui.paintTile > 0 {
		from = ui.paintTile - 1
	}
	ui.paintTile = tile + 1
	width := g.games.Robinson.Cols()
	dx, dy := tile%width-from%width, tile/width-from/width
	steps := max(1, int(math.Abs(float64(dx))), int(math.Abs(float64(dy))))
	for j := 1; j <= steps && ui.blueprint > 0; j++ {
		at := from + int(math.Round(float64(dx*j)/float64(steps))) + width*int(math.Round(float64(dy*j)/float64(steps)))
		if g.games.Robinson.CanBuild(at, robinson.Blueprints[ui.blueprint-1]) {
			g.placeShore(at, ui.blueprint-1)
		}
	}
}

// A second finger can steer with the walking pad while the first paints, or vice versa.
func (g *Game) shorePaintTouches() (stick, mapPoint image.Point, ok bool) {
	if g.shoreTool.blueprint == 0 || !g.touch || !g.pressed || (g.gesture != "shore-stick" && g.gesture != "shore-paint") {
		return
	}
	ids := ebiten.AppendTouchIDs(nil)
	if len(ids) != 2 {
		return
	}
	a := image.Pt(g.local(ebiten.TouchPosition(ids[0])))
	b := image.Pt(g.local(ebiten.TouchPosition(ids[1])))
	if a.In(g.shoreStick()) == b.In(g.shoreStick()) {
		return
	}
	if a.In(g.shoreStick()) {
		return a, b, true
	}
	return b, a, true
}

func (g *Game) pickShoreBuilding(x, y int) {
	if g.shoreTool.blueprint > 0 {
		g.shoreTool = shoreTools{}
		g.pressed = false
		g.gesture = ""
		g.games.Robinson.Last = "Build selection cleared"
		return
	}
	if g.shoreButtonAt(x, y) || g.shoreResourceAt(x, y) != robinson.ItemCount || g.touch && image.Pt(x, y).In(g.shoreStick()) {
		return
	}
	tile := g.shoreTile(float64(x), float64(y))
	if n, ok := g.games.Robinson.PickBuilding(tile); ok {
		g.equipShoreItem(n)
	}
}
