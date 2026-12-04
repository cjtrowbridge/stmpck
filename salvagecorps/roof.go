package salvagecorps

import (
	"image"
	"math"
)

const sectorSize = 32

var hullClasses = [...]int{Shuttle, Stealth, Donor, Survey, Hauler, Tugship, Corvette, Battleship}

func point(p image.Point) Point { return Point{float64(p.X), float64(p.Y)} }
func plus(a, b Point) Point     { return Point{a.X + b.X, a.Y + b.Y} }
func minus(a, b Point) Point    { return Point{a.X - b.X, a.Y - b.Y} }
func (s Site) Origin() Point {
	p := Point{float64(s.X)*sectorSize + 7, float64(s.Y)*sectorSize - 2}
	if s.X == 1 && s.Y == 0 {
		p.X -= 9
	}
	if s.X == 0 && s.Y == 1 {
		p.Y -= 6
	}
	return p
}
func (s Site) World(p Point) Point         { return plus(s.Origin(), p) }
func (s Site) RoofTile(p Point) string     { return decks[s.Slot].floor[tile(minus(p, s.Origin()))] }
func (s Site) RoofBounds() image.Rectangle { return decks[s.Slot].bounds.Add(tile(s.Origin())) }
func (s Site) Ladder() Point               { return s.World(decks[s.Slot].ladder) }
func (s Site) outsideAt(h Point) Point {
	for _, v := range steps {
		q := plus(h, point(v))
		if decks[s.Slot].floor[tile(q)] != "" {
			return s.World(minus(h, point(v)))
		}
	}
	return s.World(h)
}

var steps = [4]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

func sector(p Point) (int, int) {
	return int(math.Floor((p.X - 7 + 16.5) / sectorSize)), int(math.Floor((p.Y + 2 + 16.5) / sectorSize))
}
func (y *Yard) hullAt(p Point) (Site, bool) {
	x, z := sector(p)
	// The two early wrecks sit closer to the starter than a regular sector.
	for _, s := range [...]Site{{1, 0, Stealth}, {0, 1, Donor}} {
		if (s.X != x || s.Y != z) && tile(p).In(s.RoofBounds()) && y.hullPresent(s) && s.RoofTile(p) != "" {
			return s, true
		}
	}
	for _, slot := range hullClasses {
		s := Site{x, z, slot}
		if y.hullPresent(s) && s.RoofTile(p) != "" {
			return s, true
		}
	}
	return Site{}, false
}

// Scrap and the liner ramp sometimes abut the hull. The shared tile geometry
// decides whether there is a climb; a nearby object alone is insufficient.
func (y *Yard) access(s Site) (Point, bool) {
	for _, k := range []int{Ramp, Pile} {
		if k == Ramp && s.Slot != Donor {
			continue
		}
		o := y.landmark(Site{s.X, s.Y, k})
		for _, v := range steps {
			q := plus(o.Point, point(v))
			if s.RoofTile(q) != "" {
				return q, true
			}
		}
	}
	return Point{}, false
}
func (y *Yard) landmark(s Site) Object {
	o := s.Object(y.Seed)
	if s.Slot != Pile && s.Slot != Ramp {
		return o
	}
	for _, k := range hullClasses {
		h := Site{s.X, s.Y, k}
		if !y.hullPresent(h) {
			continue
		}
		if s.Slot == Ramp && k != Donor {
			continue
		}
		// Find the outermost roof plate along the service room's row.
		at := point(roomPlans[k].hatches[0])
		row := tile(at).Y
		if s.Slot == Pile {
			row++
			if row >= decks[k].bounds.Max.Y {
				row -= 2
			}
		}
		x := decks[k].bounds.Min.X
		for x < decks[k].bounds.Max.X && decks[k].floor[image.Pt(x, row)] == "" {
			x++
		}
		o.Point = h.World(Point{float64(x - 1), float64(row)})
		if s.Slot == Pile {

			if Ground(y.Seed, s.X, s.Y)%2 == 0 {
				o.Point.X -= 2
			}
		}
		return o
	}
	return o
}
func (y *Yard) roofMove(p Point) bool {
	if y.Roof != nil {
		return y.Roof.RoofTile(p) != ""
	}
	_, solid := y.hullAt(p)
	return !solid
}

func (y *Yard) groundPoint(p Point) Point {
	if s, ok := y.hullAt(p); ok {
		for s.RoofTile(p) != "" {
			p.X--
		}
		p.X -= 1
	}
	return p
}
func (y *Yard) nearDogs(at Point, r float64, visit func(Object)) {
	// Active dogs may have left their den's search region.
	for _, e := range y.Dogs {
		if dist(at, e.At) <= r && !y.dead(e.Site) {
			visit(Object{Site: e.Site, Point: e.At, Kind: "dog"})
		}
	}
	x, z := int(math.Round(at.X/12)), int(math.Round(at.Y/10))
	reach := int(math.Ceil((r + 18) / 10))
	for j := z - reach; j <= z+reach; j++ {
		for i := x - reach; i <= x+reach; i++ {
			s := Site{i, j, Dog}
			if y.dead(s) || y.encounter(s) != nil {
				continue
			}
			p := y.patrol(s)
			if dist(p, at) <= r {
				visit(Object{Site: s, Point: p, Kind: "dog"})
			}
		}
	}
}
func (y *Yard) dogStep(a, b Point) bool {
	s, on := y.hullAt(a)
	t, to := y.hullAt(b)
	if on == to {
		return !on || s == t
	}
	if to {
		s = t
	}
	// The transition must pass directly between a pile/ramp and an adjoining roof tile.
	for _, k := range []int{Pile, Ramp} {
		if k == Ramp && s.Slot != Donor {
			continue
		}
		o := y.landmark(Site{s.X, s.Y, k})
		outside, inside := tile(a), tile(b)
		if on {
			outside, inside = inside, outside
		}
		if outside == tile(o.Point) && absInt(inside.X-outside.X)+absInt(inside.Y-outside.Y) == 1 {
			return true
		}
	}
	return false
}
func absInt(i int) int {
	if i < 0 {
		return -i
	}
	return i
}
func (y *Yard) dogWalk(e *Encounter, dest Point, speed float64) {
	next := toward(e.At, dest, speed)
	// Keep following the detour until clear of the corner which caused it.
	if len(e.route) == 0 && y.dogStep(e.At, next) {
		e.At = next
		return
	}
	if len(e.route) == 0 {
		if y.DogClock%12 != 0 {
			return
		}
		from, on := y.hullAt(e.At)
		to, onto := y.hullAt(dest)
		if on != onto {
			if onto {
				from = to
			}
			if _, ok := y.access(from); !ok {
				return
			}
		}
		start, end := tile(e.At), tile(dest)
		if start == end {
			return
		}
		queue := []image.Point{start}
		parent := map[image.Point]image.Point{start: start}
		for i := 0; i < len(queue) && i < 1200; i++ {
			a := queue[i]
			if a == end {
				break
			}
			for _, v := range steps {
				b := a.Add(v)
				if _, seen := parent[b]; seen || absInt(b.X-start.X) > 22 || absInt(b.Y-start.Y) > 22 {
					continue
				}
				if y.dogStep(point(a), point(b)) {
					queue = append(queue, b)
					parent[b] = a
				}
			}
		}
		if _, ok := parent[end]; !ok {
			return
		}
		for q := end; q != start; q = parent[q] {
			e.route = append(e.route, q)
		}
	}
	target := point(e.route[len(e.route)-1])
	q := toward(e.At, target, speed)
	if !y.dogStep(e.At, q) {
		e.route = nil
		return
	}
	e.At = q
	if q == target {
		e.route = e.route[:len(e.route)-1]
		if len(e.route) > 0 && dist(dest, point(e.route[0])) > 2 {
			e.route = nil
		}
	}
}
func (o Object) Hull() bool { return o.Site.Boardable() && o.Kind == kinds[o.Slot] }
func (y *Yard) RoofArt(p Point) string {
	s, ok := y.hullAt(p)
	if !ok {
		return ""
	}
	if p == s.Ladder() {
		return s.ladderArt("roof-ladder")
	}
	room := s.RoofTile(p)
	switch room {
	case "Doorway", "Airlock":
		return "threshold"
	}
	if y.Solar(s) && tile(p).Y%3 == 0 {
		return "solar-roof"
	}
	if decks[s.Slot].accents[tile(minus(p, s.Origin()))] == '^' {
		return "glazing"
	}
	if tile(p).Y%4 == 0 {
		return "roof-rib"
	}
	return "roof-plate"
}
