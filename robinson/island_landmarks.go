package robinson

import (
	"image"
	"math"
	"math/rand/v2"
	"sort"
)

// Make an actual junction wherever a stop lands inside existing trails.
func (s *Island) stopAt(p image.Point, name string) int {
	id := -1
	for i, place := range s.Places {
		if place.Point == p {
			id = i
			break
		}
	}
	if id < 0 {
		id = len(s.Places)
		s.Places = append(s.Places, IslandPlace{name, p})
	}
	for i, e := range s.Trails {
		if e.From == id || e.To == id {
			continue
		}
		for j := 1; j < len(e.Points)-1; j++ {
			if e.Points[j] == p {
				s.Trails[i] = IslandTrail{e.From, id, e.Points[:j+1], e.Game}
				s.Trails = append(s.Trails, IslandTrail{id, e.To, e.Points[j:], e.Game})
				break
			}
		}
	}
	return id
}
func (s *Island) nearestTrail(p image.Point) image.Point {
	best := math.Inf(1)
	var at image.Point
	for _, e := range s.Trails {
		for _, q := range e.Points {
			if d := distance(p, q); d < best {
				best, at = d, q
			}
		}
	}
	return at
}

// One marker serves landmarks within about a finger-width on a small chart.
func (s *Island) nearbyStop(p image.Point) int {
	id := -1
	best := 6.
	for i, m := range s.Places {
		if d := distance(m.Point, p); d < best && i != PirateBase {
			id, best = i, d
		}
	}
	return id
}
func (s *Island) addLandmarks(rng *rand.Rand) {
	for _, p := range s.crossings {
		if s.nearbyStop(p) < 0 {
			s.stopAt(p, "Game crossroads")
		}
	}
	for _, p := range s.ponds {
		// Find the nearest dry bank to the center of this particular pond.
		best := math.Inf(1)
		var bank image.Point
		for y := -7; y <= 7; y++ {
			for x := -7; x <= 7; x++ {
				q := p.Add(image.Pt(x, y))
				if s.dry(q) && !s.cells[ix(q)].pond && distance(p, q) < best {
					best, bank = distance(p, q), q
				}
			}
		}
		if math.IsInf(best, 1) {
			continue
		}
		near := s.nearbyStop(bank)
		if near > 0 && !s.cells[ix(s.Places[near].Point)].pond {
			s.Places[near].Name = "Creek pond"
			continue
		}
		trail := s.nearestTrail(bank)
		if distance(trail, bank) < 6 && !s.cells[ix(trail)].pond {
			s.stopAt(trail, "Creek pond")
			continue
		}
		join := s.nearbyStop(trail)
		if join < 0 {
			join = s.stopAt(trail, "Creek crossing")
		}
		dest := s.stopAt(bank, "Creek pond")
		if join != dest {
			s.Trails = append(s.Trails, IslandTrail{join, dest, s.overland(s.Places[join].Point, bank, rng.Float64()*6), false})
		}
	}
	// Choose a dry, spare headland across the crater from the northern landing.
	target := polar(math.Pi/2+(rng.Float64()-.5)*.6, 56)
	best := math.Inf(1)
	var base image.Point
	for y := center + 30; y < IslandSize-1; y++ {
		for x := 1; x < IslandSize-1; x++ {
			p := image.Pt(x, y)
			c := s.cells[ix(p)]
			if !c.mainland || c.pond || c.river {
				continue
			}
			d := distance(p, target)
			if d >= best {
				continue
			}
			spare := true
			for _, m := range s.Places {
				if distance(p, m.Point) < 9 {
					spare = false
					break
				}
			}
			if spare {
				base, best = p, d
			}
		}
	}
	s.Places[PirateBase] = IslandPlace{"Pirate base", base}
	for y := -15; y <= 15; y++ {
		for x := -18; x <= 18; x++ {
			p := base.Add(image.Pt(x, y))
			if !p.In(image.Rect(0, 0, IslandSize, IslandSize)) {
				continue
			}
			c := &s.cells[ix(p)]
			radius := math.Hypot(float64(x)/16, float64(y)/12)
			edge := 1 + noise(s.Seed, float64(p.X)/6, float64(p.Y)/6)*.65
			if radius < edge && c.mainland && !c.pond && !c.river {
				c.crag = true
				// Exposed knuckles of rock with sharply cleft sides. Relief also
				// steers the individual approach trails through the lower gaps.
				fracture := math.Abs(noise(s.Seed+91, float64(p.X)/3.7, float64(p.Y)/5.2))
				c.bed += float32((edge - radius) * (2 + 17*fracture))
			}
		}
	}
	count := 2
	if rng.IntN(3) == 0 {
		count++
	}
	used := map[int]bool{}
	for i := 0; i < count; i++ {
		a := math.Pi + math.Pi*float64(i)/float64(count-1) + (rng.Float64()-.5)*.3
		gate := base.Add(image.Pt(int(8*math.Cos(a)), int(8*math.Sin(a))))
		if !s.dry(gate) {
			gate = base
		}
		candidates := make([]int, 0, len(s.Places))
		for id := 1; id < len(s.Places); id++ {
			if id != PirateBase && !used[id] {
				candidates = append(candidates, id)
			}
		}
		score := func(id int) float64 {
			p := s.Places[id].Point
			return distance(p, gate) + 9*(1-math.Cos(math.Atan2(float64(p.Y-base.Y), float64(p.X-base.X))-a))
		}
		sort.SliceStable(candidates, func(i, j int) bool { return score(candidates[i]) < score(candidates[j]) })
		id := candidates[0]
		used[id] = true
		line := s.overland(s.Places[id].Point, gate, rng.Float64()*6)
		end := s.overland(gate, base, rng.Float64()*6)
		s.Trails = append(s.Trails, IslandTrail{id, PirateBase, append(line, end[1:]...), false})
	}
}
