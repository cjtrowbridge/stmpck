package robinson

import (
	"image"
	"image/color"
	"math"
)

var FormationTitles = [...]string{"Long ago, an island formed...", "A mountain rose from the sea.", "The volcano erupted.", "Its summit collapsed into a caldera.", "Rain filled the basin. Green spread inland.", "The lake overtopped its rim.", "Moving creeks left their old beds dry.", "Forest reclaimed the lake banks. Game found the crossings."}

const FormationFrames = 8 // distinct terrain samples per chapter
const FinalIslandFrame = len(FormationTitles) * FormationFrames

type pigment struct{ r, g, b float64 }

func mix(a, b pigment, t float64) pigment {
	t = min(1, max(0, t))
	return pigment{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// PaintFormation is shared by the cutscene, navigable atlas and PNG export.
// Only one low-resolution image is needed; redraw when the sample changes.
func (s *Island) PaintFormation(im *image.RGBA, frame, style int) {
	t := float64(frame) / FormationFrames
	rise := min(1., max(0., (t-.45)/1.45))
	collapse := min(1., max(0., t-3))
	flood := min(1., max(0., t-4))
	erode := min(1., max(0., t-5))
	level := s.lakeLevel[frame]
	green := max(0., min(100., (t-4)*100))
	if t >= 7 {
		green = 110 + 90*(t-7)
	}
	for y := 0; y < IslandSize; y++ {
		for x := 0; x < IslandSize; x++ {
			i := y*IslandSize + x
			c := s.cells[i]
			z := float64(c.cone)*(1-collapse) + float64(c.bed)*collapse - 60*(1-rise) - float64(c.cut)*erode
			hash := shoreHash(s.Seed + uint32(i)*3571)
			grain := float64(hash%17) - 8
			n := float64(c.cone - c.bed)
			water := z <= 0 || c.lake && flood > 0 && z < level
			var col pigment
			switch {
			case c.lava && t >= 2 && t < 3 && c.bed > 0 && math.Hypot(float64(x-center), float64(y-center)) < 24+82*(t-2):
				col = mix(pigment{223, 65, 20}, pigment{255, 202, 75}, float64(hash%15)/15)
			case water:
				depth := -z
				if z > 0 {
					depth = level - z
				}
				col = mix(pigment{95, 169, 164}, pigment{27, 77, 101}, depth/8)
				if depth < 1.2 {
					col = mix(col, pigment{176, 208, 175}, .45)
				}
				if int(depth*1.8)%9 == 0 {
					col = mix(col, pigment{117, 175, 168}, .12)
				}
			case c.lava && t >= 3:
				col = mix(pigment{42, 44, 53}, pigment{104, 103, 110}, float64(hash%16)/18)
			case c.sand && t >= 3 && !(c.river && t >= 7):
				col = pigment{246, 215, 153}
			case c.trailAge > 0 && frame >= 7*FormationFrames+int(c.trailAge):
				col = pigment{189, 164, 113}
			case c.river && t >= 7 && math.Hypot(float64(x-center), float64(y-center)) < 22+72*erode:
				col = pigment{74, 151, 158}
			case c.pond && erode > .5:
				col = pigment{78, 150, 147}
			case c.crag && t >= 3:
				quartz := noise(s.Seed+15, float64(x)/3, float64(y)/4)
				col = mix(pigment{87, 84, 91}, pigment{167, 157, 141}, .5+quartz)

			case c.old && t >= 6:
				col = pigment{185, 158, 107}
			default:
				col = mix(pigment{188, 168, 126}, pigment{129, 123, 104}, z/30)
				if c.growth > 0 && float64(c.growth) <= green {
					forest := mix(pigment{147, 150, 86}, pigment{37, 106, 78}, (float64(c.climate)-.16)*1.6)
					forest = mix(forest, pigment{70, 102, 71}, max(0., (z-12)/27))
					if z > 19 {
						forest = mix(forest, pigment{162, 163, 117}, (z-19)/10)
					}
					if c.climate > .38 && z < 24 {
						crown := shoreHash(s.Seed + uint32((x+int(hash%2))/3)*5279 + uint32(y/3)*8191)
						shadow := float64(crown%23) - 11
						forest = pigment{forest.r + shadow, forest.g + shadow, forest.b + shadow*.6}
					}
					col = mix(col, forest, min(1., (green-float64(c.growth)+1)/5))
				}
				if z < 1.4 {
					col = mix(col, pigment{220, 204, 155}, .68)
				}
			}
			light := 1.
			if !water && x > 0 && y > 0 {
				slope := float64(s.cells[i-1].bed-c.bed) + float64(s.cells[i-IslandSize].bed-c.bed)
				if collapse < 1 {
					slope = slope*collapse + float64(s.cells[i-1].cone+s.cells[i-IslandSize].cone-2*c.cone)*(1-collapse)
				}
				light = min(1.4, max(.52, 1+slope*.26))
			}
			if t >= 2 && t < 3 && n > 10 && math.Hypot(float64(x-center), float64(y-center)) < 16*math.Sin((t-2)*math.Pi) {
				col = mix(col, pigment{253, 164, 67}, .85)
			}
			ink := func(v float64) uint8 { return uint8(min(255., max(0., v*light+grain*.66))) }
			r, g, b := ink(col.r), ink(col.g), ink(col.b)
			if style == 0 {
				l := (int(r) + 2*int(g) + int(b)) / 4
				if int(math.Floor(z))%3 == 0 && !water {
					l = min(230, l+56)
				}
				r, g, b = uint8(l), uint8(l), uint8(l)
			}
			if style == 2 {
				g = uint8(min(255, int(g)+8))
			}
			im.SetRGBA(x, y, color.RGBA{r, g, b, 255})
		}
	}

	// Bank migration is deliberately slower than the initial breach. Keep the
	// first outlet visible as the wetted course shifts to its incised bed.
	if t >= 5 && t < 7 {
		for _, pair := range s.courses {
			old, wet := pair[0], pair[1]
			fraction := min(1., max(0., t-6))
			last := old[0]
			for j := 0; j < len(old) && float64(j)/float64(len(old)) <= erode; j++ {
				a, b := old[j], wet[j*(len(wet)-1)/(len(old)-1)]
				p := image.Pt(a.X+int(math.Round(float64(b.X-a.X)*fraction)), a.Y+int(math.Round(float64(b.Y-a.Y)*fraction)))
				for _, q := range appendPoint([]image.Point{last}, p) {
					c := s.cells[ix(q)]
					if c.bed > 0 && !(c.lake && float64(c.bed) < level) {
						ink := color.RGBA{81, 160, 168, 255}
						if style == 0 {
							ink = color.RGBA{174, 174, 174, 255}
						}
						im.SetRGBA(q.X, q.Y, ink)
					}
				}
				last = p
			}
		}
	}
}
