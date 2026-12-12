package app

import (
	"image"
	"testing"

	"ebe-boilerplate/robinson"
)

func TestIslandLabelsOverOpenWater(t *testing.T) {
	for _, seed := range []uint32{1, 2} {
		g := &Game{}
		g.atlas.terrain = robinson.GenerateIsland(seed)
		g.atlas.terrain.ShoreChart()
		for _, dims := range [][2]int{{320, 480}, {390, 844}, {500, 734}, {640, 360}, {800, 600}, {768, 1024}, {1024, 768}, {1480, 994}, {1600, 900}} {
			g.width, g.height = dims[0], dims[1]
			x, y, size := g.islandChart()
			land := image.Rect(int(x), int(y), int(x+size), int(y+size))
			space := image.Rect(0, 36, g.width, g.height-60)
			var used []image.Rectangle
			for _, id := range []int{0, robinson.LavaBarrens, robinson.PirateBase} {
				label := g.chartLabel(id).Inset(-2)
				if label.Overlaps(land) || !label.In(space) {
					t.Fatalf("%v seed %d label %d at %v, map %v", dims, seed, id, label, land)
				}
				for _, r := range used {
					if r.Overlaps(label) {
						t.Fatalf("%v overlapping labels %v and %v", dims, r, label)
					}
				}
				used = append(used, label)
			}
		}
	}
}
