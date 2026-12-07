package app

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"ebe-boilerplate/arcology"
	"ebe-boilerplate/internal/menu"
	"ebe-boilerplate/internal/play"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"
)

var charters = [...]struct{ title, owners, opening, action string }{
	{"Investor-led partnership", "Public funds and private investors finance the city. Larger shareholders have more say on the board.", "Start with a boardroom and chamber of commerce. Open a franchise to sell meals to residents.", "Found the partnership"},
	{"Resident-owned co-op", "Residents own the city together. Each member has one vote on community decisions.", "Start with a community center and cafeteria. The co-op pays for food so members eat free.", "Found the co-op"},
}

const charterIntro = "Build a vertical city where newcomers can live and work. Your rival will use the other charter."

func (g *Game) choosingCharter() bool {
	return g.Selected == play.ArcologyID && g.setup && !g.resumeMenu
}
func charterLines(s string, w int) []string {
	var lines []string
	for _, word := range strings.Fields(s) {
		i := len(lines) - 1
		if i < 0 || 7*(len(lines[i])+1+len(word)) > w {
			lines = append(lines, word)
		} else {
			lines[i] += " " + word
		}
	}
	return lines
}

type charterLayout struct {
	body, action, up, down image.Rectangle
	cards                  [2]image.Rectangle
	intro                  []string
	owners, opening        [2][]string
	scrollMax              int
}

func (g *Game) charterLayout() charterLayout {
	var l charterLayout
	width := min(730, g.width-24)
	x := (g.width - width) / 2
	l.body = image.Rect(x, menu.Header+4, x+width, max(menu.Header+5, g.height-60))
	l.intro = charterLines(charterIntro, width-8)
	top := l.body.Min.Y + 37 + len(l.intro)*16 + 13
	wide := width >= 620
	cw := width
	if wide {
		cw = (width - 12) / 2
	}
	height := 0
	for i, c := range charters {
		l.owners[i] = charterLines(c.owners, cw-28)
		l.opening[i] = charterLines(c.opening, cw-28)
		height = max(height, 83+16*(len(l.owners[i])+len(l.opening[i])))
	}
	for i := range charters {
		cx, cy := x, top
		if wide {
			cx += i * (cw + 12)
		} else {
			cy += i * (height + 10)
		}
		l.cards[i] = image.Rect(cx, cy, cx+cw, cy+height)
	}
	end := l.cards[1].Max.Y
	l.scrollMax = max(0, end-l.body.Max.Y+4)
	ay := min(end+12, l.body.Max.Y+4)
	l.action = image.Rect(x, ay, x+width, ay+44)
	if l.scrollMax > 0 {
		l.action.Min.X += 100
		l.up = image.Rect(x, ay, x+44, ay+44)
		l.down = image.Rect(x+50, ay, x+94, ay+44)
	}
	return l
}
func (g *Game) scrollCharter(delta int) {
	g.charterScroll = max(0, min(g.charterLayout().scrollMax, g.charterScroll+delta))
}
func (g *Game) showCharter(i int) {
	l := g.charterLayout()
	r := l.cards[i]
	if r.Max.Y > l.body.Max.Y+g.charterScroll {
		g.charterScroll = min(l.scrollMax, r.Max.Y-l.body.Max.Y+4)
	}
	if r.Min.Y < l.body.Min.Y+g.charterScroll {
		g.charterScroll = max(0, r.Min.Y-l.body.Min.Y)
	}
}
func (g *Game) charterTap(x, y int) {
	l := g.charterLayout()
	pt := image.Pt(x, y)
	switch {
	case pt.In(l.up):
		g.scrollCharter(-l.body.Dy() / 2)
	case pt.In(l.down):
		g.scrollCharter(l.body.Dy() / 2)
	case pt.In(l.action):
		g.startGame()
	case pt.In(l.body):
		pt.Y += min(l.scrollMax, g.charterScroll)
		for i, r := range l.cards {
			if pt.In(r) {
				g.option = i
				return
			}
		}
	}
}
func charterHeading(dst *ebiten.Image, s string, x, y int, scale float64, c color.Color) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(c)
	text.DrawWithOptions(dst, s, basicfont.Face7x13, op)
}
func (g *Game) drawCharters(dst *ebiten.Image, p palette) {
	l := g.charterLayout()
	scroll := min(g.charterScroll, l.scrollMax)
	body := dst.SubImage(l.body).(*ebiten.Image)
	x, y := l.body.Min.X, l.body.Min.Y-scroll
	charterHeading(body, "Who owns your arcology?", x+3, y+22, 1.5, p.ink)
	for i, s := range l.intro {
		label(body, s, x+4, y+42+i*16, p.muted)
	}
	for i, c := range charters {
		r := l.cards[i].Sub(image.Pt(0, scroll))
		x, y, w := r.Min.X, r.Min.Y, r.Dx()
		rect(body, float64(x), float64(y), float64(w), float64(r.Dy()), p.panel)
		edge := p.edge
		if i == g.option {
			edge = p.a
		}
		vector.StrokeRect(body, float32(x+1), float32(y+1), float32(w-2), float32(r.Dy()-2), 2, edge, false)
		vector.StrokeCircle(body, float32(x+19), float32(y+20), 6, 1.5, p.ink, true)
		if i == g.option {
			dot(body, float64(x+19), float64(y+20), 3.5, p.a)
		}
		charterHeading(body, c.title, x+33, y+25, 1.18, p.ink)
		label(body, fmt.Sprintf("%s construction funds", arcDollars(arcology.New(i == 1).Capital)), x+14, y+46, p.a)
		baseline := y + 68
		for _, s := range l.owners[i] {
			label(body, s, x+14, baseline, p.ink)
			baseline += 16
		}
		baseline += 9
		for _, s := range l.opening[i] {
			label(body, s, x+14, baseline, p.muted)
			baseline += 16
		}
	}
	for _, r := range []image.Rectangle{l.up, l.down} {
		if r.Empty() {
			continue
		}
		rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), 44, p.panel)
		mid := r.Min.Add(image.Pt(22, 22))
		d := 1
		if r == l.up {
			d = -1
		}
		line(dst, float64(mid.X-7), float64(mid.Y-3*d), float64(mid.X), float64(mid.Y+4*d), 2, p.ink)
		line(dst, float64(mid.X), float64(mid.Y+4*d), float64(mid.X+7), float64(mid.Y-3*d), 2, p.ink)
	}
	r := l.action
	rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), 44, p.a)
	centered(dst, charters[g.option].action, float64(r.Min.X+r.Max.X)/2, float64(r.Min.Y+22), p.background)
}
