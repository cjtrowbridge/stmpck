package salvagecorps

import (
	"image"
	"math"
)

func (o Object) cells() image.Rectangle {
	w, h := o.Footprint()
	x := int(math.Round(o.Point.X - (w-1)/2))
	z := int(math.Round(o.Point.Y - (h-1)/2))
	return image.Rect(x, z, x+int(w), z+int(h))
}

// A face is a wall only when there is no floor on its far side. Doorways
// and projecting airlocks remain open on both sides.
func (d *deck) wallFit(r image.Rectangle) bool {
	for _, v := range steps {
		if r.Dx() > r.Dy() && v.X != 0 || r.Dy() > r.Dx() && v.Y != 0 {
			continue
		}
		edge := r
		switch {
		case v.X > 0:
			edge.Min.X = r.Max.X - 1
		case v.X < 0:
			edge.Max.X = r.Min.X + 1
		case v.Y > 0:
			edge.Min.Y = r.Max.Y - 1
		default:
			edge.Max.Y = r.Min.Y + 1
		}
		wall := true
		for z := edge.Min.Y; z < edge.Max.Y; z++ {
			for x := edge.Min.X; x < edge.Max.X; x++ {
				if d.floor[image.Pt(x, z).Add(v)] != "" {
					wall = false
				}
			}
		}
		if wall {
			return true
		}
	}
	return false
}
func (d *deck) alignFittings() {
	occupied := map[image.Point]bool{}
	for _, o := range d.fixtures {
		r := o.cells()
		for z := r.Min.Y; z < r.Max.Y; z++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				occupied[image.Pt(x, z)] = true
			}
		}
	}
	reserved := map[image.Point]bool{}
	for p, room := range d.floor {
		if room == "Airlock" || room == "Doorway" {
			for _, v := range steps {
				reserved[p.Add(v)] = true
			}
		}
		if d.accents[p] == '^' {
			reserved[p] = true
		}
	}
	for i, o := range d.fixtures {
		f := equipment[o.Kind]
		helm := o.Kind == "Bridge navigation console"
		if f.w == f.h || o.Kind == engine || !helm && d.wallFit(o.cells()) {
			continue
		}
		old := o.cells()
		room := d.floor[tile(o.Point)]
		target := o.Point
		if helm {
			for _, r := range d.rooms {
				if r.Name == room {
					target = Point{float64(r.Bounds.Min.X+r.Bounds.Max.X-1) / 2, float64(r.Bounds.Min.Y+r.Bounds.Max.Y-1) / 2}
					break
				}
			}
		}
		best := math.Inf(1)
		chosen := o
		for z := d.bounds.Min.Y; z < d.bounds.Max.Y; z++ {
			for x := d.bounds.Min.X; x < d.bounds.Max.X; x++ {
				if d.floor[image.Pt(x, z)] != room {
					continue
				}
				for rot := 0; rot < 2; rot++ {
					w, h := f.w, f.h
					if rot == 1 {
						if helm || o.Kind == "Ship AI core" {
							continue
						}
						w, h = h, w
					}
					r := image.Rect(x, z, x+w, z+h)
					center := Point{float64(x) + float64(w-1)/2, float64(z) + float64(h-1)/2}
					score := dist(target, center) + float64(rot)*.01
					if score >= best || !helm && !d.wallFit(r) {
						continue
					}
					valid := true
					for yy := z; yy < z+h; yy++ {
						for xx := x; xx < x+w; xx++ {
							p := image.Pt(xx, yy)
							if d.floor[p] != room || reserved[p] || occupied[p] && !p.In(old) {
								valid = false
							}
						}
					}
					if valid && (f.passable || d.connectedRoom(room, old, r)) {
						best = score
						chosen.Point = center
						chosen.Turn = rot
						chosen.Offset = minus(center, o.Point)
					}
				}
			}
		}
		if chosen == o {
			continue
		}
		for z := old.Min.Y; z < old.Max.Y; z++ {
			for x := old.Min.X; x < old.Max.X; x++ {
				p := image.Pt(x, z)
				delete(occupied, p)
				if !f.passable {
					delete(d.solid, p)
				}
			}
		}
		r := chosen.cells()
		for z := r.Min.Y; z < r.Max.Y; z++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				p := image.Pt(x, z)
				occupied[p] = true
				if !f.passable {
					d.solid[p] = true
				}
			}
		}
		d.fixtures[i] = chosen
	}
}
func (s Site) LadderDirection() Point { return point(decks[s.Slot].ladderDir) }

var windowNormals = [...]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// Adjacent rooms share a single-tile doorway gap. A pane must face past it into the yard.
func (d *deck) exteriorFace(p, v image.Point) bool {
	return d.floor[p.Add(v)] == "" && d.floor[p.Add(v).Add(v)] == ""
}

func (d *deck) placeWindows() {
	d.windows = map[image.Point]int{}
	d.views = map[image.Point]image.Point{}
	for _, room := range d.rooms {
		for turn, v := range windowNormals {
			best := math.Inf(1)
			var pane, approach image.Point
			for y := room.Bounds.Min.Y; y < room.Bounds.Max.Y; y++ {
				for x := room.Bounds.Min.X; x < room.Bounds.Max.X; x++ {
					p := image.Pt(x, y)
					if d.floor[p] != room.Name || !d.exteriorFace(p, v) || point(p) == d.entry || point(p) == d.ladder {
						continue
					}
					if _, used := d.windows[p]; used {
						continue
					}
					score := math.Abs(float64(2*x-room.Bounds.Min.X-room.Bounds.Max.X+1)*float64(v.Y)) + math.Abs(float64(2*y-room.Bounds.Min.Y-room.Bounds.Max.Y+1)*float64(v.X))
					// A wall-mounted machine may occupy the sill. Look over it from
					// the nearest free tile on its inboard side.
					stand := p
					standCost := math.MaxInt
					for depth := 0; depth <= 2; depth++ {
						for _, side := range []int{0, -1, 1} {
							q := p.Sub(v.Mul(depth)).Add(image.Pt(-v.Y, v.X).Mul(side))
							cost := depth*depth + side*side
							if _, used := d.views[q]; used || cost >= standCost || d.floor[q] != room.Name || d.solid[q] || point(q) == d.entry || point(q) == d.ladder {
								continue
							}
							stand = q
							standCost = cost
						}
					}
					if standCost == math.MaxInt {
						continue
					}
					score += float64(standCost) * 100
					if turn == 0 && d.accents[p] == '^' && stand == p {
						d.windows[p] = turn
						d.views[p] = p
						best = -1
						continue
					}
					if score < best {
						pane = p
						approach = stand
						best = score
					}
				}
			}
			if best >= 0 && !math.IsInf(best, 1) {
				d.windows[pane] = turn
				d.views[approach] = pane
			}
		}
	}
}

func (y *Yard) DeckWindows(visit func(x, z, turn int)) {
	for p, turn := range decks[y.Interior.Slot].windows {
		visit(p.X, p.Y, turn)
	}
}

func (y *Yard) Window() (world Point, out Point, ok bool) {
	if y.Interior == nil {
		return
	}
	d := decks[y.Interior.Slot]
	p := tile(y.Cabin)
	if glass, ok := d.views[p]; ok {
		return y.Interior.World(point(glass)), point(windowNormals[d.windows[glass]]), true
	}
	return
}

// Check the changed room only. Every doorway and hatch approach is reserved.
func (d *deck) connectedRoom(room string, old, next image.Rectangle) bool {
	var queue []image.Point
	count := 0
	for p, n := range d.floor {
		if n == room && !p.In(next) && (!d.solid[p] || p.In(old)) {
			count++
			if len(queue) == 0 {
				queue = append(queue, p)
			}
		}
	}
	if count == 0 {
		return false
	}
	seen := map[image.Point]bool{queue[0]: true}
	for i := 0; i < len(queue); i++ {
		for _, v := range steps {
			q := queue[i].Add(v)
			if !seen[q] && d.floor[q] == room && !q.In(next) && (!d.solid[q] || q.In(old)) {
				seen[q] = true
				queue = append(queue, q)
			}
		}
	}
	return len(queue) == count
}

// Choose an exposed room plate at the widest part of each side, near midships.
// Airlocks project from the hull and need a clear approach.
func (d *deck) placeBroadsides() {
	for side, dx := range []int{-1, 1} {
		best := -math.MaxFloat64
		for p, name := range d.floor {
			outside := p.Add(image.Pt(dx, 0))
			if name == "Airlock" || name == "Doorway" || !d.exteriorFace(p, image.Pt(dx, 0)) {
				continue
			}
			if side == 0 {
				if _, glass := d.windows[p]; glass || d.solid[p] || point(p) == d.entry || p == tile(d.ladder).Sub(d.ladderDir) {
					continue
				}
				occupied := false
				for _, o := range d.fixtures {
					if p.In(o.cells()) {
						occupied = true
						break
					}
				}
				if occupied {
					continue
				}
			}
			center := float64(d.bounds.Min.Y+d.bounds.Max.Y-1) / 2
			score := float64(dx*p.X)*100 - math.Abs(float64(p.Y)-center) - float64(p.Y)*.001
			if score > best {
				best = score
				d.broadsides[side] = point(outside)
			}
		}
	}
}
