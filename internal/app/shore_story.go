package app

import (
	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/robinson"
	"ebe-boilerplate/robinson/view"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"image"
)

func (g *Game) shoreStoryOpen() bool {
	return g.Selected == play.RobinsonID && !g.setup && !g.Settings && !g.restartConfirm && !g.paused && g.games.Robinson.StoryPage > 0
}
func (g *Game) shoreStoryLayout() (image.Rectangle, []string) {
	w := min(500, g.width-16)
	lines := shoreRecipeLines(robinson.OpeningStory[g.games.Robinson.StoryPage-1], w-32)
	h := len(lines)*17 + 74
	x, y := (g.width-w)/2, max(2, (g.height-h)/2)
	return image.Rect(x, y, x+w, y+h), lines
}
func storyButton(panel image.Rectangle) image.Rectangle {
	return image.Rect(panel.Min.X+10, panel.Max.Y-51, panel.Max.X-10, panel.Max.Y-7)
}
func (g *Game) drawShoreStory(dst *ebiten.Image, p palette) {
	c := &g.games.Robinson
	dst.Fill(p.background)
	// Keep the wreck and tree line behind the text without advancing the world.
	cell := max(float64(g.width)/robinson.BeachWidth, float64(g.height)/robinson.BeachRows)
	cols := min(robinson.BeachWidth, int(float64(g.width)/cell)+1)
	view.DrawWindow(dst, c, 0, 0, cell*float64(cols), (robinson.BeachWidth-cols)/2, 0, cols, robinson.BeachRows, g.shoreStyle(), -1, false, p.panel, p.edge, p.b, p.ink)
	panel, lines := g.shoreStoryLayout()
	rect(dst, float64(panel.Min.X), float64(panel.Min.Y), float64(panel.Dx()), float64(panel.Dy()), p.edge)
	rect(dst, float64(panel.Min.X+2), float64(panel.Min.Y+2), float64(panel.Dx()-4), float64(panel.Dy()-4), p.panel)
	for i, s := range lines {
		label(dst, s, panel.Min.X+16, panel.Min.Y+22+i*17, p.ink)
	}
	b := storyButton(panel)
	rect(dst, float64(b.Min.X), float64(b.Min.Y), float64(b.Dx()), float64(b.Dy()), p.edge)
	title := "Continue"
	if c.StoryPage == len(robinson.OpeningStory) {
		title = "Begin"
	}
	centered(dst, title, float64(b.Min.X+b.Max.X)/2, float64(b.Min.Y+b.Max.Y)/2, p.a)
	rect(dst, 4, 4, 56, 36, p.panel)
	centered(dst, "Back", 32, 22, p.ink)
}
func (g *Game) shoreStoryInput() {
	next := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
	back := inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	for _, id := range ebiten.AppendGamepadIDs(nil) {
		if ebiten.IsStandardGamepadLayoutAvailable(id) {
			next = next || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightBottom)
			back = back || inpututil.IsStandardGamepadButtonJustPressed(id, ebiten.StandardGamepadButtonRightRight)
		}
	}
	x, y := ebiten.CursorPosition()
	hit := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	if touches := inpututil.AppendJustPressedTouchIDs(nil); len(touches) > 0 {
		x, y = ebiten.TouchPosition(touches[0])
		hit = true
	}
	if hit {
		x, y = g.local(x, y)
		panel, _ := g.shoreStoryLayout()
		next = next || image.Pt(x, y).In(storyButton(panel))
		back = back || image.Pt(x, y).In(image.Rect(4, 4, 60, 40))
	}
	if back {
		g.Back()
		return
	}
	if next {
		c := &g.games.Robinson
		c.StoryPage++
		if c.StoryPage > len(robinson.OpeningStory) {
			c.StoryPage = 0
		}
		g.pressed = false
		g.gesture = ""
		g.saveGames()
	}
}
