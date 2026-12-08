package cottage

import "testing"

func TestFollyButtressesClearOpenings(t *testing.T) {
	m := homes[0]
	for _, o := range m.openings {
		start, end := -m.left, m.corner
		if o.face == 1 {
			start, end = m.corner, m.right
		}
		left := start + (end-start)*(o.center-o.width/2)/100
		right := start + (end-start)*(o.center+o.width/2)/100
		if o.shape == "conservatory" {
			left -= 6
		}
		for _, pier := range follyPiers {
			if pier.x-pierLeft <= right && pier.x+pierRight >= left {
				t.Errorf("pier at %d overlaps %s at %d..%d", pier.x, o.shape, left, right)
			}
		}
	}
}

func TestWinterTurfKeepsCrownClear(t *testing.T) {
	for x := -21; x <= 21; x++ {
		for y := 35; y < 88; y++ {
			if winterTurf(x, y) != sodColor(x, y) {
				t.Fatalf("snow above the heated room at %d,%d", x, y)
			}
		}
	}
	for _, p := range [][2]int{{-38, 62}, {44, 73}} {
		if winterTurf(p[0], p[1]) != snow {
			t.Fatal("missing shoulder drift", p)
		}
	}
}
