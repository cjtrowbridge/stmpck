package app

import (
	"image"
	"math"
	"testing"

	"ebe-boilerplate/robinson"
)

func TestIslandLabelsOverOpenWater(t *testing.T) {
	for _, seed := range []uint32{1, 2, 3, 4, 136, 0xffffffff} {
		g := &Game{}
		g.atlas.terrain = robinson.GenerateIsland(seed)
		g.atlas.terrain.ShoreChart()
		for _, dims := range [][2]int{{320, 480}, {680, 364}, {568, 320}, {375, 375}, {390, 844}, {500, 734}, {640, 360}, {800, 600}, {768, 1024}, {1024, 768}, {1480, 994}, {1600, 900}} {
			g.width, g.height = dims[0], dims[1]
			x, y, size := g.islandChart()
			scale := size / robinson.IslandSize
			space := image.Rect(0, 36, g.width, g.height-60)
			var used []image.Rectangle
			for _, id := range []int{0, robinson.LavaBarrens, robinson.PirateBase} {
				label := g.chartLabel(id).Inset(-2)
				gap := math.Inf(1)
				for col := 0; col < robinson.IslandSize; col++ {
					north, south := g.atlas.terrain.Coast(col, col, false)
					if south < 0 {
						continue
					}
					px := x + float64(col)*scale
					dx := max(0., float64(label.Min.X)-px, px-float64(label.Max.X))
					dy := max(0., y+float64(north)*scale-float64(label.Max.Y), float64(label.Min.Y)-y-float64(south)*scale)
					gap = min(gap, math.Hypot(dx, dy))
				}
				if gap < 5 || gap > 30 || !label.In(space) {
					t.Errorf("%v seed %d label %d at %v, shore gap %.1f", dims, seed, id, label, gap)
				}
				for _, r := range used {
					if r.Overlaps(label) {
						t.Errorf("%v overlapping labels %v and %v", dims, r, label)
					}
				}
				used = append(used, label)
			}
		}
	}
}

// Sample the displayed relief before drawing the names. The full plate and
// five pixels around its outline must clear the land and pale surf.
func TestIslandLabelPixels(t *testing.T) {
	for _, seed := range []uint32{1, 2} {
		g := &Game{}
		s := robinson.GenerateIsland(seed)
		s.ShoreChart()
		g.atlas.terrain = s
		relief := image.NewRGBA(image.Rect(0, 0, robinson.IslandSize, robinson.IslandSize))
		s.PaintFormation(relief, robinson.FinalIslandFrame, 1)
		for _, dims := range [][2]int{{320, 480}, {500, 734}, {680, 364}, {1480, 994}} {
			g.width, g.height = dims[0], dims[1]
			x, y, size := g.islandChart()
			chart := relief
			if int(size) > robinson.IslandSize {
				chart = image.NewRGBA(image.Rect(0, 0, int(size), int(size)))
				s.PaintChart(chart, relief, 1)
			}
			for _, id := range []int{0, robinson.LavaBarrens, robinson.PirateBase} {
				r := g.chartLabel(id).Inset(-7)
				for v := r.Min.Y; v < r.Max.Y; v++ {
					for u := r.Min.X; u < r.Max.X; u++ {
						k := float64(chart.Rect.Dx()) / size
						p := image.Pt(int(math.Floor((float64(u)-x)*k)), int(math.Floor((float64(v)-y)*k)))
						if !p.In(chart.Rect) {
							continue
						}
						c := chart.RGBAAt(p.X, p.Y)
						if int(c.B)-int(c.R) < 30 || int(c.G) > int(c.B)+5 {
							t.Fatalf("%v seed %d label %d has non-ocean pixel %v at %v", dims, seed, id, c, p)
						}
					}
				}
			}
		}
	}
}
