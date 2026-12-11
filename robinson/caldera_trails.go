package robinson

import (
	"container/heap"
	"image"
	"math"
	"math/rand/v2"
)

func (s *Island) dry(p image.Point) bool {
	c := s.cells[ix(p)]
	return c.mainland
}
func (s *Island) makeTrails(beds [][]image.Point, rng *rand.Rand) {
	// Reserve two stops for the distributaries which enclosed the lava delta.
	var stations [][]int
	next := 0
	names := [...]string{"Lava Barrens", "Cinder Brook", "Crater Rim", "Rainwood", "Heron Marsh", "The Narrows", "Cloud Forest", "Fern Hollow", "Copper Bluffs", "Palm Strand", "West Levee", "East Levee"}
	for b, course := range beds {
		first, last := 0, len(course)-1
		for first < last && !s.dry(course[first]) {
			first++
		}
		for last > first && !s.dry(course[last]) {
			last--
		}
		for i := first + 1; i <= last; i++ {
			if !s.dry(course[i]) {
				last = i - 1
				break
			}
		}
		n := 10 / len(beds)
		if b < 10%len(beds) {
			n++
		}
		var ids []int
		prev := last
		for j := 0; j < n; j++ {
			at := last - (last-first)*j/(n-1)
			p := course[at]
			if next == 0 {
				// Place camp on the lava delta itself, one dry tile in from tidewater.
				best := math.Inf(1)
				for y := 1; y < center; y++ {
					for x := 1; x < IslandSize-1; x++ {
						q := image.Pt(x, y)
						c := s.cells[ix(q)]
						if c.mainland && c.lava && c.bed < 2.5 {
							score := distance(q, p)
							if score < best {
								best = score
								s.Places[0] = IslandPlace{names[0], q}
							}
						}
					}
				}
				if best == math.Inf(1) {
					s.Places[0] = IslandPlace{names[0], p}
				}
			} else {
				s.Places[next] = IslandPlace{names[next], p}
			}
			if j > 0 {
				line := []image.Point{s.Places[next-1].Point}
				if next == 1 {
					line = s.overland(line[0], course[prev], rng.Float64()*6)
				}
				for i := prev; i >= at; i-- {
					line = appendPoint(line, course[i])
				}
				s.Trails = append(s.Trails, IslandTrail{next - 1, next, line, false})
			}
			prev = at
			ids = append(ids, next)
			next++
		}
		beds[b] = course[first : last+1]
		stations = append(stations, ids)
	}
	// Two abandoned banks split at the lava landing and rejoin its old creek.
	start, end := s.Places[0].Point, s.Places[1].Point
	for n, sign := range []int{-1, 1} {
		p := image.Pt((start.X+end.X)/2+sign*6, (start.Y+end.Y)/2)
		for !s.dry(p) {
			p.Y++
			if p.Y >= center {
				p = end
				break
			}
		}
		id := 10 + n
		s.Places[id] = IslandPlace{names[id], p}
		for _, pair := range [][2]int{{0, id}, {id, 1}} {
			line := s.overland(s.Places[pair[0]].Point, s.Places[pair[1]].Point, rng.Float64()*6)
			for _, q := range line {
				s.cells[ix(q)].old = true
			}
			s.Trails = append(s.Trails, IslandTrail{pair[0], pair[1], line, false})
		}
	}
	// Search the actual beds for the narrowest gap. Animals walk along a bed
	// to the crossing and back onto the other; a second crossing needs space.
	pairs := len(beds)
	if pairs == 2 {
		pairs = 1
	}
	for b := 0; b < pairs; b++ {
		z := (b + 1) % len(beds)
		lastA, lastB := -100, -100
		count := 1
		if rng.IntN(4) == 0 {
			count++
		}
		for range count {
			best := math.Inf(1)
			ai, bi := -1, -1
			for i, p := range beds[b] {
				if abs(i-lastA) < len(beds[b])/3 {
					continue
				}
				for j, q := range beds[z] {
					if abs(j-lastB) < len(beds[z])/3 {
						continue
					}
					d := distance(p, q)
					if d < best {
						ai, bi, best = i, j, d
					}
				}
			}
			if ai < 0 {
				break
			}
			a, legA := s.bedApproach(beds[b], stations[b], ai)
			dest, legB := s.bedApproach(beds[z], stations[z], bi)
			if _, exists := s.Trail(a, dest); exists {
				break
			}
			cross := s.overland(beds[b][ai], beds[z][bi], rng.Float64()*6)
			for j, p := range cross {
				s.cells[ix(p)].trailAge = uint8(1 + 6*j/len(cross))
			}
			line := append(legA, cross...)
			for j := len(legB) - 1; j >= 0; j-- {
				line = appendPoint(line, legB[j])
			}
			s.Trails = append(s.Trails, IslandTrail{a, dest, line, true})
			s.GameLinks++
			s.crossings = append(s.crossings, beds[b][ai], beds[z][bi])
			lastA, lastB = ai, bi
		}
	}
}

type trailStep struct {
	p    image.Point
	cost float64
}
type frontier []trailStep

func (f frontier) Len() int           { return len(f) }
func (f frontier) Less(i, j int) bool { return f[i].cost < f[j].cost }
func (f frontier) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }
func (f *frontier) Push(v any)        { *f = append(*f, v.(trailStep)) }
func (f *frontier) Pop() any          { a := *f; n := len(a) - 1; t := a[n]; *f = a[:n]; return t }

// Game seeks a low-cost crossing, paying for steep grades and open water.
// A gently wandering scent corridor breaks straight, grid-aligned ties.
func (s *Island) overland(a, b image.Point, phase float64) []image.Point {
	if a == b {
		return []image.Point{a}
	}
	cost := make([]float32, len(s.cells))
	prev := make([]int, len(s.cells))
	h := frontier{{a, 0}}
	cost[ix(a)] = 1
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	length := math.Hypot(dx, dy)
	for len(h) > 0 {
		q := heap.Pop(&h).(trailStep).p
		if q == b {
			break
		}
		for y := -1; y <= 1; y++ {
			for x := -1; x <= 1; x++ {
				if x == 0 && y == 0 {
					continue
				}
				p := q.Add(image.Pt(x, y))
				if !p.In(image.Rect(1, 1, IslandSize-1, IslandSize-1)) || !s.dry(p) && p != b {
					continue
				}
				along := (float64(p.X-a.X)*dx + float64(p.Y-a.Y)*dy) / length
				side := (float64(p.Y-a.Y)*dx - float64(p.X-a.X)*dy) / length
				bias := 4 * math.Sin(along*.15+phase) * math.Sin(math.Pi*along/length)
				v := cost[ix(q)] + float32(math.Hypot(float64(x), float64(y))*(1+.45*math.Abs(s.bed(q)-s.bed(p))+.08*math.Abs(side-bias)))
				if s.cells[ix(p)].pond {
					v += 10
				}
				if cost[ix(p)] != 0 && cost[ix(p)] <= v {
					continue
				}
				cost[ix(p)] = v
				prev[ix(p)] = ix(q)
				heap.Push(&h, trailStep{p, float64(v) + distance(p, b)})
			}
		}
	}
	path := []image.Point{b}
	for i := ix(b); i != ix(a); {
		i = prev[i]
		if i == 0 {
			panic("disconnected island trail")
		}
		path = append(path, image.Pt(i%IslandSize, i/IslandSize))
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

func (s *Island) bedApproach(bed []image.Point, stops []int, at int) (int, []image.Point) {
	best := math.Inf(1)
	stop, from := stops[len(stops)-1], 0
	for _, i := range stops {
		if i == 0 {
			continue
		}
		d := distance(s.Places[i].Point, bed[at])
		if d < best {
			best, stop = d, i
			for j, p := range bed {
				if p == s.Places[i].Point {
					from = j
					break
				}
			}
		}
	}
	line := []image.Point{bed[from]}
	for from != at {
		if from < at {
			from++
		} else {
			from--
		}
		line = appendPoint(line, bed[from])
	}
	return stop, line
}
