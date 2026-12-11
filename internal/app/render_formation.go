package app

import (
	"ebe-boilerplate/robinson"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
)

type islandAtlas struct {
	terrain      *robinson.Island
	pixels       *image.RGBA
	texture      *ebiten.Image
	frame, style int
}

func (g *Game) prepareAtlas() {
	a := &g.atlas
	seed := g.games.Robinson.Wrack.Seed
	if a.terrain == nil || a.terrain.Seed != seed {
		*a = islandAtlas{terrain: robinson.GenerateIsland(seed), pixels: image.NewRGBA(image.Rect(0, 0, robinson.IslandSize, robinson.IslandSize)), texture: ebiten.NewImage(robinson.IslandSize, robinson.IslandSize), frame: -1}
	}
}
func (g *Game) drawRelief(dst *ebiten.Image, x, y, size float64, frame int) {
	a := &g.atlas
	style := g.shoreStyle()
	if a.frame != frame || a.style != style {
		a.terrain.PaintFormation(a.pixels, frame, style)
		a.texture.WritePixels(a.pixels.Pix)
		a.frame, a.style = frame, style
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(size/robinson.IslandSize, size/robinson.IslandSize)
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(a.texture, &op)
}

const chapterTicks = 144

func (g *Game) drawFormation(dst *ebiten.Image, p palette) {
	page := int(g.games.Robinson.FormationPage) - 1
	title := robinson.FormationTitles[page]
	lines := shoreRecipeLines(title, max(1, g.width-28))
	header := max(48, 16+18*len(lines))
	size := float64(min(g.width, max(1, g.height-header-56)))
	x, y := (float64(g.width)-size)/2, float64(header)+(float64(g.height-header-56)-size)/2
	frame := page*robinson.FormationFrames + g.island.filmTick*robinson.FormationFrames/chapterTicks
	if !g.Autoplay() && page > 0 {
		frame = (page+1)*robinson.FormationFrames - 1
	}
	g.drawRelief(dst, x, y, size, frame)
	for j, s := range lines {
		centered(dst, s, float64(g.width)/2, float64(18+18*j), p.ink)
	}
	islandControl(dst, image.Rect(8, g.height-48, 82, g.height-8), "Skip", p)
	name := "Next"
	if page == len(robinson.FormationTitles)-1 {
		name = "Explore"
	}
	islandControl(dst, image.Rect(g.width-88, g.height-48, g.width-8, g.height-8), name, p)
}
func (g *Game) finishFormation() {
	g.games.Robinson.FormationPage = 0
	g.island = islandNavigation{focus: g.games.Robinson.IslandAt}
	g.saveGames()
}
func (g *Game) formationInput() {
	skip := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	next := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		next = next || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom)
		skip = skip || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightRight)
	}
	x, y := ebiten.CursorPosition()
	hit := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		x, y = ebiten.TouchPosition(ids[0])
		hit = true
	}
	if hit {
		x, y = g.local(x, y)
		skip = skip || image.Pt(x, y).In(image.Rect(8, g.height-48, 82, g.height-8))
		next = next || image.Pt(x, y).In(image.Rect(g.width-88, g.height-48, g.width-8, g.height-8))
	}
	if skip {
		g.finishFormation()
		return
	}
	if g.Autoplay() {
		g.island.filmTick++
	}
	if next || g.island.filmTick >= chapterTicks {
		if int(g.games.Robinson.FormationPage) == len(robinson.FormationTitles) {
			g.finishFormation()
			return
		}
		g.games.Robinson.FormationPage++
		g.island.filmTick = 0
		g.saveGames()
	}
}
