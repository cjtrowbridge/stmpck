package robinson

import (
	"image"
	"testing"
)

func TestTwoIndependentFlows(t *testing.T) {
	// Include the low saddle that previously interrupted a ridge.
	sides := map[int]bool{}
	for _, seed := range []uint32{0, 1, 2, 3, 4, 2109036177, 0xffffffff} {
		s := GenerateIsland(seed)
		side := s.barrensSide()
		sides[side] = true
		if side*(s.Places[10].X-s.Places[0].X) <= 0 || s.Places[10].Name != "Lava Barrens" {
			t.Fatal(seed, "wrong barrens stop")
		}
		outlet := s.courses[0][1]
		for _, p := range outlet {
			if s.cells[ix(p)].lava {
				t.Fatal(seed, "creek crosses basalt", p)
			}
		}
		if outlet[len(outlet)-1].X >= s.Places[0].X {
			t.Fatal(seed, "creek on wrong side")
		}
		seen := make([]bool, len(s.cells))
		sources, largest, land := 0, 0, 0
		for j, c := range s.cells {
			if c.mainland {
				land++
			}
			if !c.lava || seen[j] || c.bed <= 0 {
				continue
			}
			q := []image.Point{image.Pt(j%IslandSize, j/IslandSize)}
			seen[j] = true
			coast, rim := false, false
			for k := 0; k < len(q); k++ {
				p := q[k]
				coast = coast || p.Y < s.Places[0].Y
				rim = rim || s.cells[ix(p)].basin
				for _, d := range fourNeighbors {
					n := ix(p.Add(d))
					if n < 0 || n >= len(seen) {
						continue
					}
					if !seen[n] && s.cells[n].lava && s.cells[n].bed > 0 {
						seen[n] = true
						q = append(q, p.Add(d))
					}
				}
			}
			if rim && coast {
				sources++
				largest = max(largest, len(q))
			}
		}
		if largest*6 < land || largest*5 > land {
			t.Fatalf("seed %d covers %d of %d", seed, largest, land)
		}
		if sources != 2 {
			t.Fatalf("seed %d has %d separate rim-to-coast flows", s.Seed, sources)
		}
	}
	if len(sides) != 2 {
		t.Fatal("expected both sides")
	}
}
