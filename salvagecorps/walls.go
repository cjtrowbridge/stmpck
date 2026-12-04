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
func (y *Yard) Window() (world Point, out Point, ok bool) {
	if y.Interior == nil {
		return
	}
	d := decks[y.Interior.Slot]
	p := tile(y.Cabin)
	for _, v := range [...]image.Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
		glass := p
		if d.accents[glass] != '^' {
			glass = p.Add(v)
			if !d.solid[glass] || d.accents[glass] != '^' {
				continue
			}
		}
		if d.floor[glass.Add(v)] == "" {
			return y.Interior.World(point(glass)), point(v), true
		}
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
