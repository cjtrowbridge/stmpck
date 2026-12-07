package app

import (
	"testing"

	"ebe-boilerplate/internal/play"
)

func TestBloomPickerReachability(t *testing.T) {
	for _, size := range [][2]int{{320, 640}, {480, 800}, {640, 360}} {
		g := &Game{width: size[0], height: size[1]}
		bx, by, bw, bh := g.bloomPickerRect()
		for i, pattern := range play.BloomPatterns {
			x, y, w, h := g.bloomChoiceRect(i)
			if x < bx || y < by || x+w > bx+bw+1e-6 || y+h > by+bh+1e-6 {
				t.Fatal(size, pattern.Name, "outside popup")
			}
			g.bloomChoice = 0
			for range i / g.bloomColumns() {
				g.moveBloomChoice(3)
			}
			for range i % g.bloomColumns() {
				g.moveBloomChoice(2)
			}
			if g.bloomChoice != i {
				t.Fatal(size, pattern.Name, "unreachable with directional controls")
			}
			g.bloomChoice, g.bloomPicker, g.bloomPlacing = 0, true, false
			g.bloomPickerTap(x+w/2, y+h/2)
			if g.bloomChoice != i || g.bloomPicker || !g.bloomPlacing {
				t.Fatal(size, pattern.Name, "tap failed to start placement")
			}
		}
	}
}
