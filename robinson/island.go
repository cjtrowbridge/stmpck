package robinson

import (
	"image"
	"math"
)

const IslandStops = 12 // Original stop IDs are stable for existing saves.
const PirateBase = IslandStops
const MaxIslandStops = 40

func (c *Camp) IslandSeed() uint32 {
	if c.IslandSeedOverride != nil {
		return *c.IslandSeedOverride
	}
	return c.Wrack.Seed
}

type IslandPlace struct {
	Name string
	image.Point
}
type IslandTrail struct {
	From, To int
	Points   []image.Point
	Game     bool
}
type Island struct {
	Seed               uint32
	Places             []IslandPlace
	ponds, crossings   []image.Point
	Trails             []IslandTrail
	Outlets, GameLinks int
	cells              []islandCell
	courses            [][2][]image.Point
	lakeLevel          [FinalIslandFrame + 1]float64
	fullLake, lowLake  float64
}

func (s *Island) Trail(from, to int) (IslandTrail, bool) {
	for _, e := range s.Trails {
		if e.From == from && e.To == to || e.From == to && e.To == from {
			return e, true
		}
	}
	return IslandTrail{}, false
}
func (s *Island) Route(from, to int) []int {
	if from == to || from < 0 || to < 0 || from >= len(s.Places) || to >= len(s.Places) {
		return nil
	}
	prev := make([]int, len(s.Places))
	for i := range prev {
		prev[i] = -1
	}
	prev[from] = from
	queue := []int{from}
	for head := 0; head < len(queue); head++ {
		for _, e := range s.Trails {
			n := -1
			switch queue[head] {
			case e.From:
				n = e.To
			case e.To:
				n = e.From
			}
			if n < 0 || prev[n] >= 0 {
				continue
			}
			prev[n] = queue[head]
			if n == to {
				var path []int
				for n != from {
					path = append(path, n)
					n = prev[n]
				}
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}
				return path
			}
			queue = append(queue, n)
		}
	}
	return nil
}
func (s *Island) TrailPosition(from, to int, fraction float64) (float64, float64) {
	e, ok := s.Trail(from, to)
	if !ok {
		p := s.Places[from]
		return float64(p.X), float64(p.Y)
	}
	if from != e.From {
		fraction = 1 - fraction
	}
	t := min(1., max(0., fraction)) * float64(len(e.Points)-1)
	i := int(t)
	a, b := e.Points[i], e.Points[min(i+1, len(e.Points)-1)]
	return float64(a.X) + float64(b.X-a.X)*(t-math.Floor(t)), float64(a.Y) + float64(b.Y-a.Y)*(t-math.Floor(t))
}

// LavaBarrens keeps the original save ID even though it is now the second stop.
const LavaBarrens = 10

// ShoreChart keeps the simulated creek beds and game trails in the relief.
// Only the beach-to-Barrens trail is open for travel.
func (s *Island) ShoreChart() {
	side := s.barrensSide()
	var sum image.Point
	count := 0
	for i, c := range s.cells {
		if c.mainland && c.lava && side*(i%IslandSize-center) > 0 {
			sum = sum.Add(image.Pt(i%IslandSize, i/IslandSize))
			count++
		}
	}
	// Use the nearest dry basalt to the area centroid, even on concave flows.
	best := math.Inf(1)
	var at image.Point
	for i, c := range s.cells {
		if !c.mainland || !c.lava || c.pond || c.river || side*(i%IslandSize-center) <= 0 {
			continue
		}
		p := image.Pt(i%IslandSize, i/IslandSize)
		if d := distance(p.Mul(count), sum); d < best {
			at, best = p, d
		}
	}
	s.Places[LavaBarrens] = IslandPlace{"Lava Barrens", at}
	s.Places[PirateBase].Name = "Pirate Base"
	path := s.overland(s.Places[0].Point, at, float64(s.Seed%628)/100)
	s.Trails = []IslandTrail{{0, LavaBarrens, path, false}}
}
