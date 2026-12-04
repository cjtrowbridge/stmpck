package app

import (
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	sc "ebe-boilerplate/salvagecorps"
	art "ebe-boilerplate/salvagecorps/view"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
)

type salvagePanel struct {
	zoom         float64
	pinching     bool
	pinchIDs     [2]ebiten.TouchID
	pinchSpan    float64
	tactical     bool
	exceptions   int
	draft        sc.Orders
	inventory    bool
	page         int
	walking      bool
	open         bool
	target       sc.Object
	choice       int
	message      string
	injectionEnd float64
}

func (g *Game) salvagePanelOpen() bool {
	return g.Selected == play.SalvageID && !g.setup && !g.Settings && g.salvageUI.open
}
func (g *Game) salvageWalking() bool {
	return g.Selected == play.SalvageID && !g.setup && !g.Settings && !g.paused && !g.restartConfirm && !g.salvageUI.open
}
func (g *Game) salvageFooterButton(i int) image.Rectangle {
	right := g.width - 8
	if (g.paused || g.restartConfirm) && i == 0 {
		right -= 98
	}
	return image.Rect(right-92, g.height-40, right, g.height-5)
}
func (g *Game) salvageRect() (float64, float64, float64, float64) {
	if g.wideSalvage {
		return 4, 64, float64(g.width - 8), float64(g.height - 110)
	}
	return 4, menu.Header, float64(g.width - 8), math.Max(55, float64(g.height-menu.Header-120))
}
func styleFor(theme int) int {
	if theme == menu.Wireframe {
		return 0
	}
	if theme >= menu.Vivid {
		return 2
	}
	return 1
}
func yardScale(y *sc.Yard, w, h float64) float64 {
	if y.Interior != nil {
		return math.Min(w/13, h/9)
	}
	return math.Min(w/18, h/12)
}

// Use the same projection for deck drawing, window views and picking.
func (g *Game) salvageCamera(y *sc.Yard, w, h float64, active bool) (sc.Point, float64) {
	pos := y.Position()
	scale := yardScale(y, w, h)
	if !active {
		return pos, scale * 1.35
	}
	if !g.wideSalvage {
		return pos, scale * g.salvageZoom()
	}
	if y.Interior == nil {
		return pos, math.Max(28, w/44) * g.salvageZoom()
	}
	b := y.DeckBounds()
	scale = math.Max(26, math.Min(54, math.Min(w/float64(b.Dx()+3), h/float64(b.Dy()+3))))
	scale *= g.salvageZoom()
	axis := func(at float64, lo, hi int, span float64) float64 {
		center := float64(lo+hi-1) / 2
		half := span / (2 * scale)
		if float64(hi-lo+2) <= 2*half {
			return center
		}
		// The middle half of the view allows walking without camera motion.
		follow := math.Min(at+half*.5, math.Max(at-half*.5, center))
		return math.Max(float64(lo)-1.5+half, math.Min(float64(hi)+.5-half, follow))
	}
	return sc.Point{X: axis(pos.X, b.Min.X, b.Max.X, w), Y: axis(pos.Y, b.Min.Y, b.Max.Y, h)}, scale
}
func (g *Game) salvageZoom() float64 {
	if g.salvageUI.zoom == 0 {
		return 1
	}
	return g.salvageUI.zoom
}
func (g *Game) scaleZoom(factor float64) {
	g.salvageUI.zoom = math.Max(.65, math.Min(2.5, g.salvageZoom()*factor))
}
func (g *Game) salvageZoomInput() bool {
	ui := &g.salvageUI
	if g.Selected != play.SalvageID || g.setup || g.Settings || ui.open || g.restartConfirm {
		ui.pinching = false
		return false
	}
	bx, by, w, h := g.salvageRect()
	inMap := func(x, y int) bool {
		return float64(x) >= bx && float64(x) < bx+w && float64(y) >= by && float64(y) < by+h
	}
	if inMap(g.local(ebiten.CursorPosition())) {
		if _, wheel := ebiten.Wheel(); wheel != 0 {
			g.scaleZoom(math.Pow(1.2, math.Max(-1, math.Min(1, wheel))))
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadAdd) {
		g.scaleZoom(1.2)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadSubtract) {
		g.scaleZoom(1 / 1.2)
	}
	ids := ebiten.AppendTouchIDs(nil)
	if ui.pinching && len(ids) < 2 {
		if len(ids) == 0 {
			ui.pinching = false
		}
		return true
	}
	if len(ids) < 2 {
		return false
	}
	a, b := ids[0], ids[1]
	x1, y1 := g.local(ebiten.TouchPosition(a))
	x2, y2 := g.local(ebiten.TouchPosition(b))
	if !ui.pinching && (!inMap(x1, y1) || !inMap(x2, y2)) {
		return false
	}
	span := math.Hypot(float64(x2-x1), float64(y2-y1))
	pair := [2]ebiten.TouchID{min(a, b), max(a, b)}
	if ui.pinching && pair == ui.pinchIDs && ui.pinchSpan >= 4 && span >= 4 {
		g.scaleZoom(span / ui.pinchSpan)
	}
	ui.pinchIDs = pair
	ui.pinchSpan = span
	ui.pinching = true
	g.pressed = false
	return true
}

func (g *Game) salvageScene(dst *ebiten.Image, yard *sc.Yard, x, y, w, h float64, active bool, p palette) {
	camera, scale := g.salvageCamera(yard, w, h, active)
	g.salvageLayer(dst, yard, x, y, w, h, active, p, false, camera, scale)
}
func (g *Game) salvageLayer(dst *ebiten.Image, yard *sc.Yard, x, y, w, h float64, active bool, p palette, throughGlass bool, pos sc.Point, scale float64) {
	bounds := image.Rect(int(x), int(y), int(x+w), int(y+h)).Intersect(dst.Bounds())
	if bounds.Empty() {
		return
	}
	dst = dst.SubImage(bounds).(*ebiten.Image)
	style := styleFor(g.Theme)
	cx, cy := x+w/2, y+h/2
	draw := func(id string, px, py, sw, sh float64) {
		art.Draw(dst, id, cx+(px-pos.X-sw/2)*scale, cy+(py-pos.Y-sh/2)*scale, sw*scale, sh*scale, style)
	}
	if yard.Interior == nil {
		art.Draw(dst, "floor", x, y, w, h, style)
	} else {
		dst.Fill(color.Black)
	}
	for j := int(math.Floor(pos.Y - h/scale/2)); j <= int(math.Ceil(pos.Y+h/scale/2)); j++ {
		for i := int(math.Floor(pos.X - w/scale/2)); i <= int(math.Ceil(pos.X+w/scale/2)); i++ {
			if yard.Interior != nil {
				if tile := yard.DeckTile(i, j); tile != "" {
					symbol := "deckplate"
					switch yard.DeckAccent(i, j) {

					case '|':
						symbol = "rail"
					case ':':
						symbol = "passage"
					}
					if tile == "Doorway" {
						symbol = "threshold"
					}
					draw(symbol, float64(i), float64(j), 1, 1)
				}
			} else {
				if roof := yard.RoofArt(sc.Point{X: float64(i), Y: float64(j)}); roof != "" {
					draw(roof, float64(i), float64(j), 1, 1)
					continue
				}
				bits := sc.Ground(yard.Seed, i, j)
				px := float64(i) + float64(bits&15)/28
				py := float64(j) + float64(bits>>4&15)/30
				switch bits >> 9 & 15 {
				case 0, 1:
					draw("pipes", px, py, 1.25, .75)
				case 2, 3, 4:
					draw("offcuts", px, py, 1.1, .8)
				case 5:
					draw("seam", px, py, 1.5, 1)
				case 6, 7, 8, 9:
					draw("gravel", px, py, .55, .45)
				}
			}
		}
	}
	if active && yard.Interior != nil {
		for _, r := range yard.DeckRooms() {
			right := cx + (float64(r.Bounds.Max.X)-.5-pos.X)*scale
			top := cy + (float64(r.Bounds.Min.Y)-.5-pos.Y)*scale
			tx := int(math.Max(x, cx+(float64(r.Bounds.Min.X)-.5-pos.X)*scale)) + 2
			ty := int(top) - 3
			if right > x && cx+(float64(r.Bounds.Min.X)-.5-pos.X)*scale < x+w && top > y && top < y+h+14 {
				label(dst, r.Name, tx+1, ty+1, color.Black)
				label(dst, r.Name, tx, ty, p.ink)
			}
		}
	}
	var nearby sc.Object
	if active && yard.Interior != nil {
		nearby, _ = g.nearestSalvage(yard.Position(), 2.15)
	}
	// A full-size wreck can bring a hatch, scrap pile and several actors together.
	// Reserve the player's label and show the nearest unobstructed names first.
	type caption struct {
		name, state, advice string
		x, y, distance      float64
	}
	var captions []caption
	groundEffectsDrawn := false
	yard.VisibleObjects(math.Hypot(w, h)/(2*scale), func(o sc.Object) {
		if yard.Interior == nil && !groundEffectsDrawn && o.Kind != "pond" {
			groundEffectsDrawn = true
			for _, mark := range yard.Fleet.Splashes {
				if mark.Settled {
					draw("smear", mark.At.X+.38*math.Cos(mark.Angle), mark.At.Y+.38*math.Sin(mark.Angle), 1.35, .9)
				}
			}
		}
		sx, sy := cx+(o.Point.X-pos.X)*scale, cy+(o.Point.Y-pos.Y)*scale
		if yard.Interior == nil && o.Hull() {
			for _, at := range o.Site.Outlets() {
				p := o.World(at)
				draw("drive-cone", p.X, p.Y, 2, 1)
			}

		}
		if sx < x-3*scale || sx > x+w+3*scale || sy < y-3*scale || sy > y+h+3*scale {
			return
		}
		size := 1.25
		if yard.Interior == nil && o.Hull() {
			size = .85
		}
		if o.Kind == "dog" {
			size = .72
		}
		if o.Kind == "pond" {
			size = 2.35
		}
		if o.Kind == "scrap" && yard.SortedAt(o.Site) {
			size = .65
		}
		sw, sh := size, size
		symbol := o.Kind
		if o.Kind == "Energy PDC" || o.Kind == "Projectile PDC" {
			turn, id := 3, "projectile-pdc"
			if o.Kind == "Energy PDC" {
				turn, id = 1, "energy-pdc"
			}
			art.DrawTurn(dst, id, sx-.75*scale, sy-.38*scale, 1.5*scale, .76*scale, style, turn)
			return
		}
		if o.Hull() {
			symbol = "entrymark"
		}
		if o.Kind == "Roof ladder" {
			symbol = o.DeckArt()
		}
		if o.Kind == "person" {
			symbol = "player"
		}
		if o.Kind == "yard-drone" {
			symbol = "drone"
		}
		if yard.Interior != nil {
			sw, sh = o.Footprint()
			symbol = o.DeckArt()
		}
		if symbol == "pond" && yard.Filtered(o.Site) {
			symbol = "clear"
		}
		if o.Kind == "pond" {
			draw("crater", o.Point.X, o.Point.Y, size*1.25, size*1.16)
		}
		if yard.Interior == nil && o.Kind != "dog" && o.Kind != "pond" && o.Kind != "Roof ladder" {
			draw("silt", o.Point.X, o.Point.Y+.14, size*1.28, size*.86)
		}
		if yard.Interior != nil {
			drawMachine(dst, yard, o, sx-sw*scale/2, sy-sh*scale/2, sw*scale, sh*scale, style)
		} else if o.Kind == "dog" {
			pose, face, coat := yard.DogAppearance(o.Site)
			art.DrawDog(dst, pose, face, coat, sx-sw*scale/2, sy-sh*scale/2, sw*scale, style)
		} else {
			draw(symbol, o.Point.X, o.Point.Y, sw, sh)
		}
		if o.Kind == "scrap" && yard.Feeder && yard.ScrapSite != nil && *yard.ScrapSite == o.Site {
			draw("ramp", o.Point.X+.3, o.Point.Y+.15, .9, .9)
			draw("bin", o.Point.X+.74, o.Point.Y-.12, .48, .48)
			if yard.FeedTicks > 0 {
				t := float64(60-yard.FeedTicks) / 60
				draw("pump", o.Point.X+.65*t, o.Point.Y+.3-.45*t, .3, .3)
			}
		}
		if o.Kind == "dog" && yard.DogMode(o.Site) == "chasing" {
			draw("alert", o.Point.X, o.Point.Y-.48, .36, .36)
		}
		if o.Kind == "donor" || o.Kind == "pump" {
			draw("mark", o.Point.X+.25, o.Point.Y-.05, .35, .35)
		}
		if o.Kind == "pond" && yard.Filtered(o.Site) {
			draw("hose", o.Point.X-.5, o.Point.Y, .65, .65)
			if yard.Shoot {
				draw("reed", o.Point.X+.25, o.Point.Y-.2, .7, .7)
			}
		}
		if active && scale >= 23 && (yard.Interior == nil || o == nearby && (!g.wideSalvage || yard.RepairAdvice(o) != "")) {
			labelY := sy + sh*scale*.41 + 5
			name, state := yard.EntityName(o), ""
			if yard.Interior == nil && objectName(o, yard) != name {
				state = objectName(o, yard)
			}
			advice := ""
			if yard.Interior != nil {
				advice = yard.RepairAdvice(o)
				if advice != "" {
					state = fmt.Sprintf("%.0f%%", 100*yard.Efficiency(o))
				}
			}
			captions = append(captions, caption{name, state, advice, sx, labelY, math.Hypot(sx-cx, sy-cy)})

		}
	})
	if yard.Interior != nil {
		yard.DeckWindows(func(x, z, turn int) {
			art.DrawTurn(dst, "glazing", cx+(float64(x)-pos.X-.5)*scale, cy+(float64(z)-pos.Y-.5)*scale, scale, scale, style, turn)
		})
	}
	if yard.Interior == nil {
		for _, sp := range yard.Fleet.Splashes {
			if sp.Settled {
				continue
			}
			age := float64(150-sp.Ticks) / 150
			for i := 0; i < 13; i++ {
				a := sp.Angle + float64((i*7)%13-6)*.1
				r := (.1 + float64((i*5)%13)/8) * math.Min(1, age*6+.1)
				size := (.15 + float64(i%3)*.1) * math.Min(1, float64(sp.Ticks)/45)
				draw("splat", sp.At.X+r*math.Cos(a), sp.At.Y+r*math.Sin(a), size, size)
			}
		}
	}
	id := "player"
	if yard.Tug && yard.Interior == nil {
		id = "tug"
	}
	if !throughGlass {
		player := yard.Position()
		draw(id, player.X, player.Y, .68, .68)
	}
	if active && scale >= 23 {
		name := yard.EntityName(sc.Object{Kind: id})
		player := yard.Position()
		playerX := cx + (player.X-pos.X)*scale
		playerCenterY := cy + (player.Y-pos.Y)*scale
		playerY := playerCenterY - .40*scale - 5
		if !throughGlass {
			centered(dst, name, playerX, playerY, p.ink)
		}
		taken := []image.Rectangle{image.Rect(int(playerX)-len(name)*4, int(playerY)-9, int(playerX)+len(name)*4, int(playerCenterY+.35*scale))}
		slices.SortStableFunc(captions, func(a, b caption) int {
			if a.distance < b.distance {
				return -1
			}
			if a.distance > b.distance {
				return 1
			}
			return 0
		})
		for _, c := range captions {
			half := 4 * max(len(c.name), len(c.state), len(c.advice))
			bottom := int(c.y) + 5
			if c.advice != "" {
				bottom += 14
			}
			if c.state != "" {
				bottom += 14
			}
			rect := image.Rect(int(c.x)-half, int(c.y)-9, int(c.x)+half, bottom)
			if !rect.In(bounds) || slices.ContainsFunc(taken, func(r image.Rectangle) bool { return rect.Overlaps(r) }) {
				continue
			}
			centered(dst, c.name, c.x, c.y, p.ink)
			if c.advice != "" {
				centered(dst, c.advice, c.x, c.y+14, repairInk)
				c.y += 14
			}
			if c.state != "" {
				centered(dst, c.state, c.x, c.y+14, p.muted)
			}
			taken = append(taken, rect)
		}
	}
	if world, dir, ok := yard.Window(); ok {
		// The glass clips the existing yard renderer to the outward side of this wall.
		clip := bounds
		edge := yard.Interior.World(pos)
		xx := int(cx + (world.X-edge.X+.5*dir.X)*scale)
		yy := int(cy + (world.Y-edge.Y+.5*dir.Y)*scale)
		switch {
		case dir.X > 0:
			clip.Min.X = xx
		case dir.X < 0:
			clip.Max.X = xx
		case dir.Y > 0:
			clip.Min.Y = yy
		case dir.Y < 0:
			clip.Max.Y = yy
		}
		clip = clip.Intersect(bounds)
		if !clip.Empty() {
			outside := *yard
			outside.LastBerth = outside.Interior
			outside.Interior = nil
			outside.Player = yard.Interior.World(yard.Cabin)
			g.salvageLayer(dst.SubImage(clip).(*ebiten.Image), &outside, x, y, w, h, active, p, true, edge, scale)
		}
	}
	if active && yard.Interior != nil {
		drawDeckOverview(dst, yard, x+4, y+4, w, h, p, style)
	}
}

// Boarding schematic uses the floor plan itself, including the marked entrance.
func drawDeckOverview(dst *ebiten.Image, y *sc.Yard, left, top, w, h float64, p palette, style int) {
	b := y.DeckBounds()
	scale := math.Min(4, math.Min(w*.29/float64(b.Dx()), h*.22/float64(b.Dy())))
	width, height := float64(b.Dx())*scale, float64(b.Dy())*scale
	panelWidth := math.Max(width+12, 106)
	art.Draw(dst, "chartback", left, top, panelWidth, height+35, style)
	center := left + panelWidth/2
	centered(dst, "Bow", center, top+9, p.ink)
	mapLeft := center - width/2
	for j := b.Min.Y; j < b.Max.Y; j++ {
		for i := b.Min.X; i < b.Max.X; {
			t := y.DeckTile(i, j)
			if t == "" {
				i++
				continue
			}
			end := i + 1
			for end < b.Max.X && y.DeckTile(end, j) == t {
				end++
			}
			art.Draw(dst, "deckplate", mapLeft+float64(i-b.Min.X)*scale, top+19+float64(j-b.Min.Y)*scale, float64(end-i)*scale, scale, style)
			i = end
		}
	}
	at := y.BoardingHatch()
	art.Draw(dst, "entrymark", mapLeft+(at.X-float64(b.Min.X)-.75)*scale, top+19+(at.Y-float64(b.Min.Y)-.75)*scale, 2.5*scale, 2.5*scale, style)
	ladder := y.Interior.Ladder()
	origin := y.Interior.Origin()
	art.Draw(dst, "ladder", mapLeft+(ladder.X-origin.X-float64(b.Min.X)-.5)*scale, top+19+(ladder.Y-origin.Y-float64(b.Min.Y)-.5)*scale, 2*scale, 2*scale, style)
	pos := y.Position()
	art.Draw(dst, "youmark", mapLeft+(pos.X-float64(b.Min.X)-.65)*scale, top+19+(pos.Y-float64(b.Min.Y)-.65)*scale, 2.3*scale, 2.3*scale, style)
	for i, key := range [...]struct{ art, name string }{{"youmark", "You"}, {"entrymark", "Exit"}, {"ladder", "Roof"}} {
		x := left + 3 + float64(i)*34
		art.Draw(dst, key.art, x, top+height+21, 7, 9, style)
		label(dst, key.name, int(x+8), int(top+height+30), p.ink)
	}
}
func objectName(o sc.Object, y *sc.Yard) string {
	if o.Kind == "Roof ladder" || o.Kind == "Energy PDC" || o.Kind == "Projectile PDC" {
		return o.Kind
	}
	if y.Interior == nil {
		if o.Kind == "pond" && y.Filtered(o.Site) {
			return "Clear inlet"
		}
		if o.Kind == "dog" {
			pose, _, _ := y.DogAppearance(o.Site)
			switch pose {
			case "bark":
				return "Barking"
			case "attack":
				return "Lunging!"
			case "belly":
				return "Belly up"
			case "sitting":
				return "Sitting"
			}
			switch y.DogMode(o.Site) {
			case "drinking":
				return "Drinking"
			case "thirsty":
				return "Going to water"
			case "chasing":
				return "Charging!"
			case "returning":
				return "Backing off"
			case "eating":
				return "Eating"
			case "tame":
				return "Tame dog"
			}
		}

		return o.Site.Name()
	}
	return o.MachineName()
}
func (g *Game) nearestSalvage(p sc.Point, limit float64) (best sc.Object, ok bool) {
	g.games.Salvage.Objects(func(o sc.Object) {
		y := &g.games.Salvage
		if y.Roof != nil && o.Kind != "Energy PDC" && o.Kind != "Projectile PDC" && o.Kind != "Roof ladder" && (o.Kind != "dog" || y.Roof.RoofTile(o.Point) == "") {
			return
		}
		d := math.Hypot(p.X-o.Point.X, p.Y-o.Point.Y)
		if y.Interior == nil && o.Hull() && o.RoofTile(p) != "" {
			d = 0
		}
		if g.games.Salvage.Interior != nil {
			if !g.games.Salvage.InReachableRoom(o) {
				return
			}
			d = o.Distance(p)
			limit = min(limit, 1.05)
		}
		if d <= limit {
			limit = d
			best = o
			ok = true
		}
	})
	return
}
func (g *Game) salvageTap(x, y float64) {
	bx, by, w, h := g.salvageRect()
	if y < by || y >= by+h {
		return
	}
	p, scale := g.salvageCamera(&g.games.Salvage, w, h, true)
	p.X += (x - bx - w/2) / scale
	p.Y += (y - by - h/2) / scale
	if o, ok := g.nearestSalvage(p, .95); ok {
		g.inspectSalvage(o)
	}
}
func (g *Game) inspectSalvage(o sc.Object) {
	y := &g.games.Salvage
	p := y.Position()
	if y.Interior != nil && (!y.InReachableRoom(o) || o.Distance(p) > 1.05) {
		g.salvageUI.message = "Move closer to " + objectName(o, y)
		return
	}
	if y.Interior == nil && !o.Hull() && math.Hypot(p.X-o.Point.X, p.Y-o.Point.Y) > 2.1 {
		g.salvageUI.message = "Move closer to " + y.EntityName(o)
		return
	}
	g.salvageUI.tactical = y.HasTactical(o)
	if g.salvageUI.tactical {
		g.startOrders(o)
	}
	g.salvageUI.open = true
	g.salvageUI.target = o
	g.salvageUI.injectionEnd = 0
	g.salvageUI.inventory = false
	g.salvageUI.page = 0
	g.salvageUI.choice = 0
	if y.Interior == nil && o.Hull() {
		g.salvageUI.choice = 1
	}
}
func (g *Game) salvageWalk(dx, dy float64) {
	if g.games.Salvage.Move(dx, dy) {
		g.salvageUI.walking = true
		g.snapshot()
		g.saveClock++
		if g.saveClock >= 90 {
			g.Flush()
			g.saveClock = 0
		}
	}
}
func (g *Game) salvageKeys(up, down, enter bool) bool {
	if g.salvagePanelOpen() {
		opts := g.salvageOptions()
		if up {
			g.salvageUI.choice = max(0, g.salvageUI.choice-1)
		}
		if down {
			g.salvageUI.choice = min(max(0, len(opts)-1), g.salvageUI.choice+1)
		}
		if enter {
			g.salvageChoose(g.salvageUI.choice)
		}
		return true
	}
	if !g.salvageWalking() {
		return false
	}
	left, right, heldUp, heldDown := heldDirection()
	left = left || ebiten.IsKeyPressed(ebiten.KeyA)
	right = right || ebiten.IsKeyPressed(ebiten.KeyD)
	heldUp = heldUp || ebiten.IsKeyPressed(ebiten.KeyW)
	heldDown = heldDown || ebiten.IsKeyPressed(ebiten.KeyS)
	var dx, dy float64
	if left {
		dx--
	}
	if right {
		dx++
	}
	if heldUp {
		dy--
	}
	if heldDown {
		dy++
	}
	if dx != 0 || dy != 0 {
		g.salvageWalk(dx, dy)
	} else if !g.pressed && g.salvageUI.walking {
		g.Flush()
		g.salvageUI.walking = false
		g.saveClock = 0
	}
	if enter {
		if o, ok := g.nearestSalvage(g.games.Salvage.Position(), 2.15); ok {
			g.inspectSalvage(o)
		}
		return true
	}
	return false
}
func (g *Game) salvageOptions() []string {
	y := &g.games.Salvage
	o := g.salvageUI.target
	if g.salvageUI.tactical && g.salvageUI.exceptions >= 0 {
		return g.tacticalChoices()
	}
	if y.Interior == nil && o.Hull() {
		if g.salvageUI.inventory {
			opts := []string{"Ship sheet"}
			if len(y.Inventory(o.Site)) > g.inventoryRows() {
				opts = append(opts, "Next page")
			}
			return opts
		}
		return []string{"Installed equipment", "Enter ship"}
	}
	actions := y.Actions(o)
	if y.Interior != nil && len(o.Slots()) > componentRows(g.equipmentBottom(len(actions)), g.width) {
		actions = append(actions, "Next components")
	}
	if g.salvageUI.tactical {
		return append(g.tacticalChoices(), actions...)
	}

	return actions
}
func (g *Game) salvageChoose(index int) {
	opts := g.salvageOptions()
	if len(opts) == 0 {
		g.salvageUI.open = false
		return
	}
	if index < 0 || index >= len(opts) {
		return
	}
	o := g.salvageUI.target
	y := &g.games.Salvage
	actionIndex := index
	if g.salvageUI.tactical {
		n := len(g.tacticalChoices())
		if index < n {
			g.chooseOrder(index)
			return
		}
		actionIndex -= n
	}
	switch opts[index] {
	case "Treat":
		y.Use(o, actionIndex)
		g.salvageUI.injectionEnd = g.tick + 36
		g.salvageUI.choice = 0
		g.saveGames()
		return
	case "Installed equipment":
		g.salvageUI.inventory = true
		g.salvageUI.page = 0
		g.salvageUI.choice = 0
		return
	case "Ship sheet":
		g.salvageUI.inventory = false
		g.salvageUI.page = 0
		g.salvageUI.choice = 1
		return
	case "Next components":
		rows := componentRows(g.equipmentBottom(len(opts)-(index-actionIndex)), g.width)
		g.salvageUI.page = (g.salvageUI.page + 1) % ((len(o.Slots()) + rows - 1) / rows)
		return
	case "Next page":
		g.salvageUI.page = (g.salvageUI.page + 1) % ((len(y.Inventory(o.Site)) + g.inventoryRows() - 1) / g.inventoryRows())
		return
	case "Enter ship":
		y.Enter(o.Site)
		g.salvageUI.message = ""
	default:
		g.salvageUI.message = y.Use(o, actionIndex)
		if g.salvageUI.tactical {
			g.salvageUI.choice = 0
			g.saveGames()
			return
		}
	}
	g.salvageUI.open = false
	g.saveGames()
}
func (g *Game) salvagePanelTap(x, y float64) {
	if y < 48 {
		g.salvageUI.open = false
		return
	}
	opts := g.salvageOptions()
	n := 0
	if g.salvageUI.tactical {
		n = len(g.tacticalChoices())
		top := int(g.equipmentBottom(len(opts)-n)) + 24
		for i := 0; i < n; i++ {
			if image.Pt(int(x), int(y)).In(g.orderButton(i, top)) {
				g.salvageChoose(i)
				return
			}
		}
	}
	step := g.equipmentStep()
	top := float64(g.height-8) - step*float64(len(opts)-n)
	if x >= 12 && x < float64(g.width-12) && y >= top && y < float64(g.height-8) {
		g.salvageChoose(n + int((y-top)/step))
	}

}
func (g *Game) drawSalvagePanel(dst *ebiten.Image, p palette) {
	y := &g.games.Salvage
	o := g.salvageUI.target
	w := float64(g.width)
	style := styleFor(g.Theme)
	if g.salvageUI.tactical && g.salvageUI.exceptions >= 0 {
		g.drawOrders(dst, p, style, 0)
		return
	}
	label(dst, "< Close", 16, 27, p.ink)
	name := y.EntityName(o)
	centered(dst, name, w/2, 19, p.ink)
	if g.salvageUI.inventory {
		centered(dst, "Installed equipment", w/2, 36, p.muted)
	} else if name != objectName(o, y) {
		centered(dst, objectName(o, y), w/2, 36, p.muted)
	}
	opts := g.salvageOptions()
	offset := 0
	if g.salvageUI.tactical {
		offset = len(g.tacticalChoices())
	}
	bottom := g.equipmentBottom(len(opts) - offset)
	if g.salvageUI.inventory {
		rows := y.Inventory(o.Site)
		n := g.inventoryRows()
		start := g.salvageUI.page * n
		for i, r := range rows[start:min(len(rows), start+n)] {
			yy := 68 + i*33
			label(dst, r.Name, 16, yy, p.ink)
			label(dst, r.Room, 24, yy+14, p.muted)
		}
		centered(dst, fmt.Sprintf("%d / %d", g.salvageUI.page+1, (len(rows)+n-1)/n), w/2, bottom-14, p.muted)
	} else if y.Interior == nil && o.Hull() {
		vals := [6]int{2, 2, 5, 0, 1, 1}
		switch o.Slot {
		case sc.Survey:
			vals = [6]int{2, 3, 4, 0, 2, 3}
		case sc.Hauler:
			vals = [6]int{5, 5, 2, 0, 1, 4}
		case sc.Tugship:
			vals = [6]int{3, 3, 3, 0, 1, 3}
		case sc.Corvette:
			vals = [6]int{3, 3, 4, 4, 2, 4}
		case sc.Battleship:
			vals = [6]int{5, 5, 1, 5, 1, 5}
		}
		if o.Slot == sc.Donor {
			vals = [6]int{4, 2, 2, 0, 1, 5}
		}
		if o.Slot == sc.Stealth {
			vals = [6]int{2, 3, 4, 1, 5, 4}
		}
		row := math.Min(32, (bottom-52)/10)
		start := bottom - 10*row
		if start > 90 {
			size := math.Min(w*.56, (start-45)*.85)
			b := o.RoofBounds()
			unit := size / float64(max(b.Dx(), b.Dy()))
			for zz := b.Min.Y; zz < b.Max.Y; zz++ {
				for xx := b.Min.X; xx < b.Max.X; xx++ {
					id := y.RoofArt(sc.Point{X: float64(xx), Y: float64(zz)})
					if id != "" {
						art.Draw(dst, id, w/2+(float64(xx-b.Min.X)-float64(b.Dx())/2)*unit, 40+(start-45-float64(b.Dy())*unit)/2+float64(zz-b.Min.Y)*unit, unit, unit, style)
					}
				}
			}
		}
		for i, s := range []string{"Cargo capacity", "Workshop space", "Mobility", "Armament", "Concealment", "Restoration work"} {
			yy := start + float64(i)*row
			label(dst, s, 16, int(yy+row*.63), p.ink)
			bw := math.Max(1, w-188)
			art.Draw(dst, "plate", 145, yy+row*.25, bw, row*.38, style)
			art.Draw(dst, "bar", 145, yy+row*.25, bw*float64(vals[i])/5, row*.38, style)
			label(dst, fmt.Sprint(vals[i], "/5"), g.width-36, int(yy+row*.63), p.ink)
		}
		own := y.Home != nil && *y.Home == o.Site
		systems := []string{"Airlock / operational", "Water recycler / torn filter", "Propulsion engine / broken"}
		if o.Slot == sc.Donor {
			systems[1] = "Water recycler / filter intact"
			if y.SalvagedAt != nil && *y.SalvagedAt == o.Site {
				systems[1] = "Water recycler / filter removed"
			}
		}
		if o.Slot == sc.Stealth {
			if !own || !y.Pump {
				systems[1] = "Water recycler / seized motor + torn filter"
			}
			cloak := "Cloak / stern live, dorsal broken"
			if own && y.Rig == "cloak" {
				cloak = "Cloak / stern on tug, dorsal broken"
			}
			systems = append(systems, cloak)
		}
		if own && y.Repaired {
			systems[1] = "Water recycler / operational"
		}
		for i, s := range systems {
			yy := start + float64(6+i)*row
			if strings.Contains(s, "broken") || strings.Contains(s, "torn") {
				art.Draw(dst, "broken", 14, yy, row*.8, row*.8, style)
			}
			label(dst, s, 40, int(yy+row*.65), p.ink)
		}
	} else if y.Interior != nil && len(o.Slots()) > 0 {
		g.drawMachineSheet(dst, y, o, bottom, p, style)
	} else {
		size := math.Min(128, math.Max(30, bottom*.34))
		symbol := o.Kind
		if o.Kind == "Energy PDC" {
			symbol = "energy-pdc"
		}
		if o.Kind == "Projectile PDC" {
			symbol = "projectile-pdc"
		}
		sw, sh := size, size
		if y.Interior != nil {
			symbol = o.DeckArt()
			fw, fh := o.Footprint()
			sw = size * fw / max(fw, fh)
			sh = size * fh / max(fw, fh)
		}
		if o.Kind == "Roof ladder" {
			symbol = o.DeckArt()
		}
		if o.Kind == "person" {
			symbol = "player"
		}
		if o.Kind == "yard-drone" {
			symbol = "drone"
		}
		if o.Kind == "dog" {
			pose, face, coat := y.DogAppearance(o.Site)
			art.DrawDog(dst, pose, face, coat, (w-sw)/2, 50, sw, style)
		} else {
			art.Draw(dst, symbol, (w-sw)/2, 50, sw, sh, style)
		}
		msg := y.Hint(o)
		if o.Kind == "Projectile magazine" {
			msg = fmt.Sprintf("Projectile rounds %d / 24", y.ShipDefense(o.Site).Magazine)
		}
		if len(opts) > 0 {
			msg = interactionHint(o.Kind)
		}
		if o.Kind == "dog" {
			msg = fmt.Sprintf("Trust %d/3    Food %d", y.TrustAt(o.Site), y.Rations)
		}
		centered(dst, msg, w/2, math.Min(bottom-18, 64+size), p.muted)
	}
	if g.salvageUI.tactical {
		g.drawOrders(dst, p, style, int(bottom)+24)
	}
	step := g.equipmentStep()
	for i, s := range opts[offset:] {
		yy := float64(g.height-8) - float64(len(opts)-offset-i)*step
		art.Draw(dst, "floor", 12, yy, w-24, step-4, style)
		if i+offset == g.salvageUI.choice {
			art.Draw(dst, "bar", 12, yy, 3, step-4, style)
		}
		centered(dst, s, w/2, yy+(step-4)/2, p.ink)
	}
}
func interactionHint(id string) string {
	switch id {
	case "cassette":
		return "Service mark matches your recycler."
	case "pump":
		return "Check the inspection glass."
	case "scrap":
		return "Drawers, housings and small motors."
	case "dog":
		return "Give the dog room to approach."
	case "bench":
		return "Ship workshop"
	case "hose":
		return "One spare outlet."
	default:
		return ""
	}
}
func (g *Game) salvageStatus(dst *ebiten.Image, p palette) {
	y := &g.games.Salvage
	mid := float64(g.width) / 2
	top := float64(g.height - 108)
	s := g.salvageUI.message
	if s == "" {
		switch {
		case y.Roof != nil:
			s = "Roof / " + y.EntityName(y.Roof.Object(y.Seed))
		case y.Interior != nil:
			s = y.EntityName(y.Interior.Object(y.Seed))
		case y.Repaired:
			s = "Water recycler operational"
		case y.Home != nil:
			s = "Return to " + y.EntityName(y.Home.Object(y.Seed)) + " to work"
		default:
			s = "Recon wreck east. Passenger wreck south."
		}
	}
	if g.paused {
		s = "Paused"
	}
	if g.restartConfirm {
		s = "Start a new yard?"
	}
	if y.Interior == nil && y.SafeTicks > 0 && !g.paused && !g.restartConfirm {
		s = "Dog bite! Move away"
		for _, dog := range y.Dogs {
			if dog.Mode == "eating" && math.Hypot(dog.At.X-y.Player.X, dog.At.Y-y.Player.Y) < 2.1 {
				s = "Dog eating. Time to move away."
				break
			}
		}
		if y.Wounds == 0 {
			s = "Back at shelter. Your cargo is safe."
		}
	}
	help := "Drag, WASD or arrows to walk"
	if o, ok := g.nearestSalvage(y.Position(), 2.15); ok {
		help = "Tap or Enter: " + objectName(o, y)
	}
	if g.wideSalvage {
		baseline := g.height - 18
		if y.Interior != nil && g.salvageUI.message == "" && !g.paused && !g.restartConfirm {
			s = y.RoomAt(y.Cabin) + " / " + y.Interior.Name()
		}
		if y.Interior == nil && !g.restartConfirm {
			s += fmt.Sprintf("   Food %d   Bites %d/3", y.Rations, y.Wounds)
		}
		label(dst, s, 12, baseline, p.ink)
		if !g.paused && !g.restartConfirm {
			avail := g.width - 116
			if y.Home != nil && y.Interior == nil {
				dest := y.Home.Object(y.Seed).Point
				dx, dy := dest.X-y.Player.X, dest.Y-y.Player.Y
				dir := [8]string{"E", "SE", "S", "SW", "W", "NW", "N", "NE"}[(int(math.Round(math.Atan2(dy, dx)*4/math.Pi))+8)%8]
				help = fmt.Sprintf("Home %s %.0f m   ", dir, math.Hypot(dx, dy)*4) + help
			}
			// Fit both prompts on shallow laptop windows.
			if avail-len(help)*7 < 20+len(s)*7 {
				label(dst, help, 12, baseline+13, p.muted)
			} else {
				label(dst, help, avail-len(help)*7, baseline, p.muted)
			}
		}
		return
	}
	centered(dst, s, mid, top, p.ink)
	centered(dst, help, mid, top+17, p.muted)
	if y.Interior != nil {
		centered(dst, y.RoomAt(y.Cabin)+" / "+y.Interior.Name(), mid, top+36, p.ink)
	}
	if y.Interior == nil {
		label(dst, fmt.Sprintf("Food %d   Bites %d/3", y.Rations, y.Wounds), 12, int(top+36), p.ink)
	}
	if y.Home != nil && y.Interior == nil {
		dest := y.Home.Object(y.Seed).Point
		dx, dy := dest.X-y.Player.X, dest.Y-y.Player.Y
		dir := [8]string{"E", "SE", "S", "SW", "W", "NW", "N", "NE"}[(int(math.Round(math.Atan2(dy, dx)*4/math.Pi))+8)%8]
		centered(dst, fmt.Sprintf("Home %s  %.0f m", dir, math.Hypot(dx, dy)*4), mid, top+34, p.muted)
	}
}

func (g *Game) inventoryRows() int { return max(1, (g.height-175)/33) }

func drawMachine(dst *ebiten.Image, y *sc.Yard, o sc.Object, x, top, w, h float64, style int) {
	parts := o.Slots()
	modular := o.Kind == "Propulsion engine" || o.Kind == "Ship AI core"
	if !modular {
		art.DrawTurn(dst, o.DeckArt(), x, top, w, h, style, o.Turn)
	}
	if len(parts) == 0 {
		return
	}
	cols := min(len(parts), max(1, int(math.Ceil(math.Sqrt(float64(len(parts))*w/h)))))
	rows := (len(parts) + cols - 1) / cols
	for i, part := range parts {
		cw, ch := w/float64(cols), h/float64(rows)
		size := math.Min(cw, ch) * .70
		px := x + (float64(i%cols)+.5)*cw - size/2
		py := top + (float64(i/cols)+.5)*ch - size/2
		if modular {
			size = w / 2
			px = x + float64(i%2)*size
			py = top + float64(i/2)*size
			bed := "engine-bed"
			if o.Kind == "Ship AI core" {
				bed = "core-bed"
			}
			art.Draw(dst, bed, px, py, size, size, style)
		}
		hp := y.PartHealth(o, i)
		symbol := part.Art
		if hp <= 0 {
			symbol = "part-empty"
		}
		art.Draw(dst, symbol, px, py, size, size, style)
		if hp >= 0 && hp < 50 {
			art.Draw(dst, "failed-cell", px, py, size, size, style)
		}
	}
	if o.Kind == "Propulsion engine" {
		art.Draw(dst, "drive-cone", x, top+h-w/2, w, w/2, style)
	}
}

var repairInk = color.RGBA{255, 116, 112, 255}

func componentRows(bottom float64, width int) int {
	overhead := 160.
	if width >= 560 {
		overhead = 82
	}
	return max(1, int((bottom-overhead)/componentRowHeight(width)))
}
func componentRowHeight(width int) float64 {
	if width < 390 || width >= 560 && width < 690 {
		return 32
	}
	return 18
}
func (g *Game) drawMachineSheet(dst *ebiten.Image, y *sc.Yard, o sc.Object, bottom float64, p palette, style int) {
	w := float64(g.width)
	parts := o.Slots()
	// Put the diagram beside the list in landscape and above it on a phone.
	beside := w >= 560
	n := componentRows(bottom, g.width)
	start := min(g.salvageUI.page, (len(parts)-1)/n) * n
	end := min(len(parts), start+n)
	visible := parts[start:end]
	left := 18.
	row := componentRowHeight(g.width)
	info := fmt.Sprintf("Condition %.0f%%   Output %.0f%%", 100*y.Efficiency(o), 100*y.Output(o))
	infoY := 42.
	if advice := y.RepairAdvice(o); advice != "" {
		centered(dst, advice, w/2, 36, repairInk)
		infoY = 50
	}
	centered(dst, info, w/2, infoY, p.muted)
	detail := y.Diagnostic(o)
	if o.Kind == "Ship AI core" {
		d, c := y.CoreLimits(o)
		detail = fmt.Sprintf("Drone capacity %d   Automation budget %d", d, c)
	}
	if o.Kind == "Service drone" {
		power, mode := y.DroneStatus(o)
		detail = fmt.Sprintf("%s   Battery %d%%", mode, power)
	}
	if y.Owned() && o.Kind == "pump" {
		detail = fmt.Sprintf("Clean water %.0f/100", y.CleanWater)
	}
	if y.Owned() && o.Kind == "Electrical generator" {
		detail = fmt.Sprintf("Stored power %.0f/100", y.Power)
	}
	top := infoY + 12
	if detail != "" {
		centered(dst, detail, w/2, top+2, p.muted)
		top += 18
	}
	size := math.Min(170, math.Max(20, bottom-top-row*float64(len(visible))-8))
	cx := w / 2
	if beside {
		size = math.Min(w*.33, bottom-top-4)
		left = w * .42
		cx = w * .21
	}
	fw, fh := o.Footprint()
	sw, sh := size*fw/max(fw, fh), size*fh/max(fw, fh)
	if o.Kind == "Autodoc" {
		sh = size
		sw = size
		art.Draw(dst, "autodoc-front", cx-sw/2, top, sw, sh, style)
		reach := 0.
		if remaining := g.salvageUI.injectionEnd - g.tick; g.Autoplay() && remaining > 0 && remaining <= 36 {
			reach = math.Sin(math.Pi * remaining / 36)
		}
		armSize := size * (.67 + .16*reach)
		art.Draw(dst, "autodoc-injector", cx-armSize/2, top+size*.21+size*.08*reach, armSize, armSize, style)
	} else {
		drawMachine(dst, y, o, cx-sw/2, top, sw, sh, style)
	}
	if !beside {
		top += sh + 6
	}
	for i, part := range visible {
		yy := top + float64(i)*row
		hp := y.PartHealth(o, start+i)
		state := fmt.Sprintf("%d%%", hp)
		if hp < 0 {
			state = "Empty"
		}
		icon := 14.
		art.Draw(dst, part.Art, left, yy, icon, icon, style)
		if hp >= 0 && hp < 50 {
			art.Draw(dst, "failed-cell", left, yy, icon, icon, style)
		}
		label(dst, part.Name, int(left+18), int(yy+11), p.ink)
		valueX := g.width - 12 - len(state)*7
		if advice := part.RepairAdvice(hp); advice != "" {
			if row == 32 {
				yy += 14
				label(dst, advice, int(left+18), int(yy+11), repairInk)
			} else {
				label(dst, advice, valueX-9-len(advice)*7, int(yy+11), repairInk)
			}
		}
		label(dst, state, valueX, int(yy+11), p.muted)
	}
}
