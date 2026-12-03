package app

import (
	"testing"

	"ebe-boilerplate/internal/play"
	"ebe-boilerplate/robinson"
)

func TestShoreBoardUsesSquareTilesAndSelectsLastCell(t *testing.T) {
	for _, size := range [][2]int{{393, 812}, {801, 341}} {
		g := &Game{width: size[0], height: size[1]}
		g.Selected = play.RobinsonID
		g.games.Robinson = robinson.New()
		x, y, w, h := g.gameRect()
		if w/8 != h/12 || y < 128 || y+h > float64(g.height)-100 {
			t.Fatalf("board geometry in %v: %f %f", size, w, h)
		}
		g.expansionTap(x+w-w/16, y+h-h/24)
		if g.cursor != 95 {
			t.Fatalf("forest corner selected %d in %v", g.cursor, size)
		}
	}
}
