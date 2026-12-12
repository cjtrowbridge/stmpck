// The island runs once per seed on a small elevation grid. Distances are grid
// cells and heights are relative units, with sea level at zero.
package robinson

import (
	"container/heap"
	"image"
	"math"
	"math/rand/v2"
	"sort"
)

const IslandSize = 193
const center = IslandSize / 2

type islandCell struct {
	trailAge                     uint8
	cone, bed, cut               float32
	lava, river, old, pond, lake bool
	sand                         bool
	basin, mainland, crag        bool
	climate                      float32
	growth                       uint16
}

func ix(p image.Point) int { return p.Y*IslandSize + p.X }
func polar(a, r float64) image.Point {
	return image.Pt(center+int(math.Round(r*math.Cos(a))), center+int(math.Round(r*math.Sin(a))))
}
func noise(seed uint32, x, y float64) float64 {
	i, j := int(math.Floor(x)), int(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	u = u * u * (3 - 2*u)
	v = v * v * (3 - 2*v)
	h := func(i, j int) float64 {
		return float64(shoreHash(seed^uint32(i)*1597334677^uint32(j)*3812015801))/4294967295 - .5
	}
	a, b := h(i, j)*(1-u)+h(i+1, j)*u, h(i, j+1)*(1-u)+h(i+1, j+1)*u
	return a*(1-v) + b*v
}
func (s *Island) bed(p image.Point) float64 { return float64(s.cells[ix(p)].bed) }
func distance(a, b image.Point) float64     { return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)) }
func appendPoint(line []image.Point, p image.Point) []image.Point {
	if len(line) > 0 {
		a := line[len(line)-1]
		n := max(abs(a.X-p.X), abs(a.Y-p.Y))
		for j := 1; j < n; j++ {
			line = append(line, image.Pt(a.X+int(math.Round(float64((p.X-a.X)*j)/float64(n))), a.Y+int(math.Round(float64((p.Y-a.Y)*j)/float64(n)))))
		}
		if n == 0 {
			return line
		}
	}
	return append(line, p)
}
func GenerateIsland(seed uint32) *Island {
	s := &Island{Seed: seed, Places: make([]IslandPlace, PirateBase+1), cells: make([]islandCell, IslandSize*IslandSize)}
	rng := rand.New(rand.NewPCG(uint64(seed), 73463))
	phase := rng.Float64() * 2 * math.Pi
	ridgePhase := float64(shoreHash(seed^512)) / 4294967295 * 2 * math.Pi
	// Separate vents on the northern rim feed opposite sides of the inlet.
	landing := image.Pt(center+int(6*math.Sin(phase)), 24+int(5*math.Sin(ridgePhase)))
	s.Places[0] = IslandPlace{"Shipwreck Beach", landing}
	for y := 0; y < IslandSize; y++ {
		v := float64(y - landing.Y)
		progress := min(1., max(0., v/float64(center-28-landing.Y)))
		middle := float64(landing.X) + progress*float64(center-landing.X)
		west := middle - 10 - progress*(3+2.6*math.Sin(v/6+phase))
		east := middle + 10 + progress*(2+3*math.Sin(v/7+ridgePhase))
		for x := 0; x < IslandSize; x++ {
			dx, dy := float64(x-center), float64(y-center)
			a, r := math.Atan2(dy, dx), math.Hypot(dx, dy)
			n := noise(seed, dx/22, dy/22)
			fine := noise(seed+1, dx/7, dy/7)
			radius := 72 + 8*math.Sin(2*a+ridgePhase) + 7*math.Sin(3*a+phase) + 4*math.Cos(5*a-phase) + 9*n
			rim := 28 + 4*math.Sin(2*a+ridgePhase) + 3*math.Sin(3*a-phase) + 2*n
			cone := (72+(radius-72)*min(1., r/52)-r)*.55 + 4*n + 1.6*fine
			flanks := min(1., r/30) * min(1., max(0., (radius-r)/17))
			relief := flanks * (4*math.Sin(6*a+r*.048+phase) + 7*n + 2*fine)
			bed := cone + relief - 35*math.Pow(max(0., 1-math.Pow(r/rim, 2.6)), 1.3)
			// Each flow builds its own ridge and a short rocky point in the surf.
			bank := min(math.Abs(float64(x)-west), math.Abs(float64(x)-east))
			width := 3.6 - 1.3*progress + fine*1.5
			lava := dy < 0 && v >= -10 && r >= rim-2 && bank < width
			if lava {
				bed += 2 + 3*(1-bank/width)
			}
			u := math.Abs(float64(x - landing.X))
			shore := -2 - .035*u*u + fine
			sand := u < 8 && v >= shore && v < 6+2*fine && !lava
			if u < 25 && v < 17 {
				blend := min(1., (25-u)/10, (17-v)/9, (v+20)/10)
				blend = max(0., blend)
				blend = blend * blend * (3 - 2*blend)
				elevation := (v - shore) * .56
				if u > 8 {
					elevation = (v + 4 + 4*n + .14*(u-8)) * .56
				}
				if lava {
					tip := -9 + bank*bank*.48 + fine
					if float64(x) > middle {
						tip += 1.7
					}
					elevation = min(8., (v-tip)*1.35)
				}
				bed += blend * (elevation - bed)
				if v < -10 {
					bed = min(bed, (v+9)*.55)
				}
			}
			// The solidified ridge remains above sea level across low saddles.
			if lava && v >= 0 {
				bed = max(bed, 1.5+2*(1-bank/width))
			}
			s.cells[y*IslandSize+x] = islandCell{cone: float32(cone), bed: float32(bed), lava: lava, sand: sand, basin: r < rim, climate: float32(.5 + .24*math.Sin(a+ridgePhase)*min(1., r/40) + .47*n + .16*fine)}
		}
	}
	s.Outlets = 3
	switch rng.IntN(6) {
	case 0:
		s.Outlets = 2
	case 1:
		s.Outlets = 4
	}
	var beds [][]image.Point
	var saddles []float64
	var channels [][]image.Point
	base := -math.Pi / 2
	for branch := 0; branch < s.Outlets; branch++ {
		angle := base + 2*math.Pi*float64(branch)/float64(s.Outlets)
		if branch > 0 {
			angle += (rng.Float64() - .5) * .45
		}
		// The lowest pass through this rim sector spills first. Keep the
		// northern spill between the lava ridges so the landing stays rocky.
		best, pass := math.Inf(1), angle
		for j := -12; j <= 12; j++ {
			a := angle + float64(j)*.019
			crest := -100.
			for r := 19.; r <= 38; r++ {
				crest = max(crest, s.bed(polar(a, r)))
			}
			if crest < best {
				best, pass = crest, a
			}
		}
		saddles = append(saddles, best)
		old, wet := s.drainage(pass, rng)
		if branch == 0 {
			wet = s.beachOutlet()
		}
		beds = append(beds, old)
		for _, p := range old {
			s.cells[ix(p)].old = true
		}
		channels = append(channels, wet)
		s.courses = append(s.courses, [2][]image.Point{old, wet})
		if rng.IntN(4) != 0 {
			s.fillPond(wet[len(wet)*(4+rng.IntN(3))/10], rng)
		}
	}
	s.fullLake = saddles[0]
	for _, z := range saddles {
		s.fullLake = max(s.fullLake, z)
	}
	s.floodLake()
	s.rainAndSpill(saddles)
	for _, wet := range channels {
		head := s.lowLake - .45
		for j, p := range wet {
			c := &s.cells[ix(p)]
			if !c.basin || s.bed(p) >= head {
				head = min(head-.025, s.bed(p)-.55)
			}
			c.cut = float32(max(0., s.bed(p)-head))
			c.river = true
			if j > 0 && c.cut > 1.2 {
				for _, d := range fourNeighbors {
					bank := &s.cells[ix(p.Add(d))]
					bank.cut = max(bank.cut, min(2., c.cut*.23))
				}
			}
		}
	}
	s.markMainland()
	s.spreadBarrens()
	s.colonize()
	s.makeTrails(beds, rng)
	s.addLandmarks(rng)
	return s
}

// Route each outward runoff step by downhill potential and lateral momentum.
// A migrating bend is constrained by local banks; the former course survives.
func (s *Island) drainage(a float64, rng *rand.Rand) (old, wet []image.Point) {
	phase := rng.Float64() * 6.28
	start := a
	momentum := 0.
	for r := 19.; r < 94; r += .85 {
		best, next := math.Inf(1), a
		current := polar(a, r)
		for k := -3; k <= 3; k++ {
			side := float64(k) * .5
			candidate := a + side/r
			p := polar(candidate, r+.85)
			target := .9*math.Sin(r*.19+phase) + .55*math.Sin(r*.33-phase)
			score := s.bed(p) + .45*math.Pow(side-.55*momentum-target, 2) + .18*math.Pow(math.Remainder(candidate-start, 2*math.Pi)*r/6, 2)
			if score < best {
				best, next = score, candidate
			}
		}
		momentum = (next - a) * r
		a = next
		old = appendPoint(old, current)
		bend := (2.7*math.Sin(r*.16+phase) + 1.2*math.Cos(r*.28-phase)) * min(1., (r-19)/6)
		// Cut toward the lower of adjacent banks as the active channel migrates.
		p := polar(a+bend/r, r)
		if q := polar(a+(bend+.9)/r, r); s.bed(q) < s.bed(p) {
			p = q
		}
		wet = appendPoint(wet, p)
		if r > 40 && s.bed(current) <= 0 && s.bed(p) <= 0 {
			break
		}
	}
	return
}

var fourNeighbors = [...]image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}}

func (s *Island) fillPond(p image.Point, rng *rand.Rand) {
	// Follow a short arc of the local contour. On sloping ground the
	// channel bends outward around higher ground and inward through hollows.
	dx, dy := float64(p.X-center), float64(p.Y-center)
	radius := math.Hypot(dx, dy)
	length := 7 + 4*rng.Float64()
	level := s.bed(p)
	if level <= 0 || s.cells[ix(p)].lava {
		return
	}
	s.ponds = append(s.ponds, p)
	for y := -12; y <= 12; y++ {
		for x := -12; x <= 12; x++ {
			q := p.Add(image.Pt(x, y))
			if !q.In(image.Rect(1, 1, IslandSize-1, IslandSize-1)) {
				continue
			}
			c := &s.cells[ix(q)]
			if c.bed <= 0 || c.lava || c.sand {
				continue
			}
			u, v := dx+float64(x), dy+float64(y)
			along := radius * math.Atan2(dx*v-dy*u, dx*u+dy*v) / length
			if math.Abs(along) >= 1 {
				continue
			}
			radial := math.Hypot(u, v) - radius
			offset := max(-1.8, min(1.8, (s.bed(q)-level+.55*radial)*.52))
			width := (2.25 + .85*noise(s.Seed, u/3, v/3)) * math.Sqrt(1-along*along)
			depth := width - math.Abs(radial-offset)
			if depth > 0 {
				c.bed = max(.1, c.bed-float32(depth))
				c.pond = true
			}
		}
	}
}
func (s *Island) floodLake() {
	queue := []image.Point{{X: center, Y: center}}
	s.cells[ix(queue[0])].lake = true
	for head := 0; head < len(queue); head++ {
		for _, d := range fourNeighbors {
			p := queue[head].Add(d)
			// The outer slopes drain away from the crater.
			if distance(p, image.Pt(center, center)) > 38 {
				continue
			}
			c := &s.cells[ix(p)]
			if !c.basin || c.lake || float64(c.bed) > s.fullLake {
				continue
			}
			c.lake = true
			queue = append(queue, p)
		}
	}
}

// A coastal seed front advances one neighboring cell per growth step. The
// flooded basin is colonized only after the spill exposes its banks.
func (s *Island) colonize() {
	queue := make([]image.Point, 0, len(s.cells)/2)
	for y := 1; y < IslandSize-1; y++ {
		for x := 1; x < IslandSize-1; x++ {
			p := image.Pt(x, y)
			c := &s.cells[ix(p)]
			if c.bed <= 0 || c.lava || c.lake {
				continue
			}
			for _, d := range fourNeighbors {
				if s.bed(p.Add(d)) <= 0 {
					c.growth = 1
					queue = append(queue, p)
					break
				}
			}
		}
	}
	for head := 0; head < len(queue); head++ {
		q := queue[head]
		for _, d := range fourNeighbors {
			p := q.Add(d)
			if !p.In(image.Rect(1, 1, IslandSize-1, IslandSize-1)) {
				continue
			}
			c := &s.cells[ix(p)]
			if c.bed <= 0 || c.lava || c.growth != 0 || c.lake && float64(c.bed) <= s.lowLake {
				continue
			}
			c.growth = s.cells[ix(q)].growth + 1
			if c.lake {
				c.growth = max(110, c.growth)
			}
			queue = append(queue, p)
		}
	}
}

// Integrate rain and discharge against the basin's measured storage curve.
// Overflow scales with head above each sill. Water erodes a notch fastest at
// first, then a diminishing discharge leaves a lower, persistent crater lake.
func (s *Island) rainAndSpill(sills []float64) {
	var floor []float64
	for _, c := range s.cells {
		if c.lake {
			floor = append(floor, float64(c.bed))
		}
	}
	sort.Float64s(floor)
	var capacity float64
	for _, z := range floor {
		capacity += s.fullLake - z
	}
	prefix := make([]float64, len(floor)+1)
	for i, z := range floor {
		prefix[i+1] = prefix[i] + z
	}
	level := func(volume float64) float64 {
		n := sort.Search(len(floor), func(i int) bool { return float64(i)*floor[i]-prefix[i] > volume })
		n = max(1, n)
		return (volume + prefix[n]) / float64(n)
	}
	volume := 0.
	for i := 4 * FormationFrames; i <= FinalIslandFrame; i++ {
		for range 8 {
			h := level(volume)
			if i < 5*FormationFrames {
				volume += capacity / (8 * FormationFrames)
				continue
			}
			volume += capacity * .00065
			for k, sill := range sills {
				flow := math.Pow(max(0., h+.3-sill), 1.5)
				volume = max(0., volume-flow*6.5)
				sills[k] = max(s.fullLake-8, sill-.07*flow)
			}
		}
		s.lakeLevel[i] = level(volume)
	}
	s.lowLake = s.lakeLevel[FinalIslandFrame]
}

// Coastal shoals and islets in the crater lake cannot host land routes.
// Mark the connected flank before placing any stop on an old channel.
func (s *Island) markMainland() {
	q := []image.Point{polar(0, 45)}
	s.cells[ix(q[0])].mainland = true
	for head := 0; head < len(q); head++ {
		for y := -1; y <= 1; y++ {
			for x := -1; x <= 1; x++ {
				p := q[head].Add(image.Pt(x, y))
				if !p.In(image.Rect(1, 1, IslandSize-1, IslandSize-1)) {
					continue
				}
				c := &s.cells[ix(p)]
				if c.mainland || c.bed <= 0 || c.lake && float64(c.bed) <= s.lowLake {
					continue
				}
				c.mainland = true
				q = append(q, p)
			}
		}
	}
}

// A separate seed bit keeps the side stable as other generation steps evolve.
func (s *Island) barrensSide() int {
	if shoreHash(s.Seed^0x4f1a)&4 == 0 {
		return -1
	}
	return 1
}

// Spread from the selected ridge only. Favour low ground and allow the
// flow to fan out as it descends, keeping the rim vent narrow.
func (s *Island) spreadBarrens() {
	landing := s.Places[0].Point
	side := s.barrensSide()
	land, covered := 0, 0
	seen := make([]bool, len(s.cells))
	var front frontier
	for i, c := range s.cells {
		if !c.mainland {
			continue
		}
		land++
		p := image.Pt(i%IslandSize, i/IslandSize)
		if c.lava && side*(p.X-center) > 0 {
			covered++
			seen[i] = true
			front = append(front, trailStep{p, 0})
		}
	}
	for len(front) > 0 && covered < land*18/100 {
		p := heap.Pop(&front).(trailStep).p
		c := &s.cells[ix(p)]
		if !c.lava {
			c.lava = true
			covered++
		}
		for _, d := range fourNeighbors {
			q := p.Add(d)
			if !q.In(image.Rect(1, 1, IslandSize-1, IslandSize-1)) || side*(q.X-center) <= 6 || side*(q.X-landing.X) <= 6 {
				continue
			}
			i := ix(q)
			cell := s.cells[i]
			if seen[i] || !cell.mainland || cell.basin || cell.pond || cell.sand || cell.lava {
				continue
			}
			seen[i] = true
			dx, dy := float64(side*(q.X-center)), float64(center-q.Y)
			distance := math.Hypot(dx, dy)
			score := math.Atan2(dx, dy) + .018*float64(cell.bed) + .12*noise(s.Seed, dx/8, dy/8) + max(0., 42-distance)*.12
			heap.Push(&front, trailStep{q, score})
		}
	}
}

// StreamX is the centerline in beach tile coordinates, from surf to forest.
func StreamX(seed uint32, row float64) float64 {
	phase := float64(shoreHash(seed^381)%628) / 100
	return 10.5 + 1.7*math.Sin(row*.34+phase) + .65*math.Sin(row*.72-phase)
}

// Keep the mandatory spill in the valley between the two vents and
// project its last reach onto the same side of the playable beach.
func (s *Island) beachOutlet() []image.Point {
	landing := s.Places[0].Point
	var line []image.Point
	for y := center - 19; y > 0; y-- {
		v := float64(y - landing.Y)
		t := min(1., max(0., v/float64(center-28-landing.Y)))
		middle := float64(landing.X) + t*float64(center-landing.X)
		bend := 2.9*math.Sin(v*.29+float64(s.Seed%17)) + .8*math.Sin(v*.72)
		mouth := (StreamX(s.Seed, (v+2)*3) - BeachWidth*.5) * .28
		bend += (mouth - bend) * min(1., max(0., (15-v)/8))
		p := image.Pt(int(math.Round(middle+bend)), y)
		line = appendPoint(line, p)
		if v < 0 && s.bed(p) <= 0 {
			break
		}
	}
	return line
}
