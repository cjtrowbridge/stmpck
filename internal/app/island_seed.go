package app

import (
	"ebe-boilerplate/robinson"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
	"math/rand/v2"
	"strconv"
	"strings"
)

func (g *Game) seedPanelButton(row int) image.Rectangle {
	w := min(270, g.width-16)
	top := g.height/2 - 64
	if !g.games.Robinson.ChoosingSeed {
		top += 33
		switch row {
		case 1, 2:
			return image.Rectangle{}
		case 3:
			row = 1
		}
	}
	return image.Rect((g.width-w)/2, top+row*33, (g.width+w)/2, top+row*33+30)
}
func (g *Game) drawSeedPanel(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	b := g.seedPanelButton(0)
	y := float64(b.Min.Y)
	bottom := g.seedPanelButton(3).Max.Y + 28
	rect(dst, float64(b.Min.X-5), y-56, float64(b.Dx()+10), float64(bottom)-y+56, p.panel)
	centered(dst, "Island seed", float64(g.width)/2, y-39, p.ink)
	centered(dst, fmt.Sprint(c.IslandSeed()), float64(g.width)/2, y-15, p.ink)
	for i, name := range []string{"Copy seed", "Paste seed", "Generate new island", "Done"} {
		if (i == 1 || i == 2) && !c.ChoosingSeed {
			continue
		}
		islandControl(dst, g.seedPanelButton(i), name, p)
	}
	centered(dst, g.island.seedNote, float64(g.width)/2, float64(bottom-14), p.ink)
}
func (g *Game) seedInput() {
	ui, c := &g.island, &g.games.Robinson
	act := -1
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		act = 3
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		act = 0
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyV) {
		act = 1
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		act = 2
	}
	x, y := ebiten.CursorPosition()
	hit := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if ids := inpututil.AppendJustPressedTouchIDs(nil); len(ids) > 0 {
		x, y = ebiten.TouchPosition(ids[0])
		hit = true
	}
	if hit {
		x, y = g.local(x, y)
		for i := 0; i < 4; i++ {
			if image.Pt(x, y).In(g.seedPanelButton(i)) {
				act = i
			}
		}
	}
	switch act {
	case 0:
		if g.copySeed(fmt.Sprint(c.IslandSeed())) {
			ui.seedNote = "Copied"
		} else {
			ui.seedNote = "Use the displayed seed"
		}
	case 1, 2:
		if !c.ChoosingSeed {
			return
		}
		var seed uint32
		if act == 1 {
			s := strings.TrimSpace(g.pasteSeed())
			n, err := strconv.ParseUint(s, 10, 32)
			if err != nil {
				ui.seedNote = "Use a number from 0 to 4294967295"
				return
			}
			seed = uint32(n)
		} else {
			seed = rand.Uint32()
			if seed == c.IslandSeed() {
				seed++
			}
		}
		c.IslandSeedOverride = &seed
		c.FormationPage = uint8(len(robinson.FormationTitles))
		c.IslandAt = 0
		g.island = islandNavigation{filmTick: chapterTicks - 1}
		g.saveGames()
	case 3:
		ui.seedInfo = false
		ui.seedNote = ""
	}
}
