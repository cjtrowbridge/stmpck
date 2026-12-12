package app

import (
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
)

type islandAtlas struct {
	viewport        image.Point
	labels          [robinson.PirateBase + 1]image.Rectangle
	terrain         *robinson.Island
	pixels          *image.RGBA
	texture, tracks *ebiten.Image
	frame, style    int
}

func (g *Game) prepareAtlas() {
	a := &g.atlas
	seed := g.games.Robinson.IslandSeed()
	if a.terrain == nil || a.terrain.Seed != seed {
		if a.tracks != nil {
			a.tracks.Deallocate()
		}
		if a.texture != nil {
			a.texture.Deallocate()
		}
		*a = islandAtlas{terrain: robinson.GenerateIsland(seed), pixels: image.NewRGBA(image.Rect(0, 0, robinson.IslandSize, robinson.IslandSize)), frame: -1}
		a.terrain.ShoreChart()
		if g.games.Robinson.IslandAt != 0 && g.games.Robinson.IslandAt != robinson.LavaBarrens {
			g.games.Robinson.IslandAt = 0
			g.island.focus = 0
		}
	}
}
func (g *Game) drawRelief(dst *ebiten.Image, x, y, size float64, frame int) {
	a := &g.atlas
	style := g.shoreStyle()
	side := robinson.IslandSize
	if frame >= robinson.FinalIslandFrame-1 {
		side = max(side, min(1536, int(size)))
	}
	if a.texture == nil || a.texture.Bounds().Dx() != side {
		if a.texture != nil {
			a.texture.Deallocate()
		}
		a.texture = ebiten.NewImage(side, side)
		a.frame = -1
	}
	if a.frame != frame || a.style != style {
		a.terrain.PaintFormation(a.pixels, frame, style)
		pixels := a.pixels
		if side > robinson.IslandSize {
			pixels = image.NewRGBA(image.Rect(0, 0, side, side))
			a.terrain.PaintChart(pixels, a.pixels, style)
		}
		a.texture.WritePixels(pixels.Pix)
		a.frame, a.style = frame, style
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(size/float64(side), size/float64(side))
	op.GeoM.Translate(x, y)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(a.texture, &op)
}

const chapterTicks = 144

func (g *Game) seedButton() image.Rectangle {
	title := robinson.FormationTitles[g.games.Robinson.FormationPage-1]
	top := max(48, 16+18*len(shoreRecipeLines(title, max(1, g.width-28))))
	return image.Rect((g.width-200)/2, top+1, (g.width+200)/2, top+33)
}
func (g *Game) drawFormation(dst *ebiten.Image, p palette) {
	page := int(g.games.Robinson.FormationPage) - 1
	title := robinson.FormationTitles[page]
	lines := shoreRecipeLines(title, max(1, g.width-28))
	header := max(48, 16+18*len(lines))
	if g.games.Robinson.ChoosingSeed {
		header += 36
		islandControl(dst, g.seedButton(), fmt.Sprintf("Seed %d  ▾", g.games.Robinson.IslandSeed()), p)
	}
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
		if g.games.Robinson.ChoosingSeed {
			name = "Keep island"
		}
	}
	islandControl(dst, image.Rect(g.width-104, g.height-48, g.width-8, g.height-8), name, p)
}
func (g *Game) finishFormation() {
	g.games.Robinson.ChoosingSeed = false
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
		next = next || image.Pt(x, y).In(image.Rect(g.width-104, g.height-48, g.width-8, g.height-8))
	}
	c := &g.games.Robinson
	if c.ChoosingSeed && (inpututil.IsKeyJustPressed(ebiten.KeyI) || hit && image.Pt(x, y).In(g.seedButton())) {
		g.island.seedInfo = true
		return
	}
	if skip && c.ChoosingSeed {
		c.FormationPage = uint8(len(robinson.FormationTitles))
		g.island.filmTick = chapterTicks - 1
		g.saveGames()
		return
	}
	if skip {
		g.finishFormation()
		return
	}
	if c.ChoosingSeed && int(c.FormationPage) == len(robinson.FormationTitles) && !next {
		g.island.filmTick = min(chapterTicks-1, g.island.filmTick+1)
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
