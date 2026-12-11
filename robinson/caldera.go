// The island runs once per seed on a small elevation grid. Distances are grid
// cells and heights are relative units, with sea level at zero.
package robinson

import (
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
	for y := 0; y < IslandSize; y++ {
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
			// A sinuous lava tongue builds up the original landing and levees.
			axis := -math.Pi/2 + .18*math.Sin(r/14+phase)
			across := math.Abs(math.Remainder(a-axis, 2*math.Pi)) * r
			width := 3 + r*.079 + 1.6*n
			lava := r > rim-3 && across < width
			if lava {
				bed += min(1., max(0., (width-across)*.8)) * (2 + 3*math.Exp(-math.Pow((across-width*.78)/2, 2)))
			}
			s.cells[y*IslandSize+x] = islandCell{cone: float32(cone), bed: float32(bed), lava: lava, basin: r < rim, climate: float32(.5 + .24*math.Sin(a+ridgePhase)*min(1., r/40) + .47*n + .16*fine)}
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
		// northern spill beside the lava tongue so the landing stays rocky.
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
	s.colonize()
	s.markMainland()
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
	s.ponds = append(s.ponds, p)
	radius := 2.5 + 2*rng.Float64()
	spill := math.Inf(1)
	for i := 0; i < 32; i++ {
		a := float64(i) * math.Pi / 16
		q := p.Add(image.Pt(int(math.Round(radius*math.Cos(a))), int(math.Round(radius*math.Sin(a)))))
		spill = min(spill, s.bed(q))
	}
	for y := -5; y <= 5; y++ {
		for x := -5; x <= 5; x++ {
			q := p.Add(image.Pt(x, y))
			d := math.Hypot(float64(x), float64(y)) / radius
			if d >= 1 {
				continue
			}
			c := &s.cells[ix(q)]
			c.bed -= float32(4 * (1 - d*d))
			c.pond = s.bed(q) < spill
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
