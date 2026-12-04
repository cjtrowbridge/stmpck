package salvagecorps

import (
	"image"
	"math"
	"slices"
)

// Two CPU sockets, three memory sockets, and a permanently installed cooling pump.
var coreSlots = []Part{installedParts["Ship AI core"][0], installedParts["Ship AI core"][0], installedParts["Ship AI core"][1], installedParts["Ship AI core"][1], installedParts["Ship AI core"][1], installedParts["Ship AI core"][2]}

func (o Object) Slots() []Part {
	if o.Kind == "Ship AI core" {
		return coreSlots
	}
	return o.Parts()
}
func (y *Yard) installed(o Object, i int) bool {
	if o.Kind != "Ship AI core" {
		return true
	}
	switch i {
	case 1:
		return same(y.Home, o.Site) && y.ExtraCPU > 0
	case 3, 4:
		return same(y.Home, o.Site) && y.ExtraRAM >= i-2
	}
	return true
}

// Empty expansion sockets have no health and do not reduce the average.
func (y *Yard) PartHealth(o Object, i int) int {
	if !y.installed(o, i) {
		return -1
	}
	pos := tile(minus(o.Point, o.Offset))
	if o.Kind == "Service drone" {
		pos = image.Point{}
	}
	h := noise(Ground(y.Seed, o.Site.X, o.Site.Y) ^ Ground(uint64(o.Slot), pos.X, pos.Y))
	part := o.Slots()[i]
	if (part.Name == "Display panel" || (part.Name == "Control panel" && o.Kind != "pump")) && o.Slot != Shuttle && h%9 == 0 {
		return 24
	}
	if o.Kind == medical && part.Name == "Treatment tool" && o.Slot != Shuttle && h%11 == 0 {
		return 38
	}
	switch o.MachineName() {
	case engine:
		if int(h%uint64(len(o.Parts()))) == i {
			if slices.Contains(y.ShipDefense(o.Site).Drives, o.Point) {
				return 93
			}
			return 25
		}
	case "Water recycler":
		if part.Name == "Water filter" {
			if o.Kind == "Water recycler" && o.Slot == Donor {
				if same(y.SalvagedAt, o.Site) {
					return 0
				}
			} else if same(y.Home, o.Site) && y.Repaired {
				return 100
			} else {
				return 22
			}
		}
		if part.Name == "Water pump motor" && o.Slot == Stealth && !(same(y.Home, o.Site) && y.Pump) {
			return 31
		}
	case "Cloaking device":
		if part.Name == "Cloak emitter" {
			if same(y.Home, o.Site) && y.Rig == "cloak" {
				return 0
			}
			return 45
		}
	}
	return 65 + int(noise(h^uint64(i+1))%36)
}

// RepairAdvice describes failed installed parts. The torn water filter has a
// replacement route even when some of its material remains intact.
func (part Part) RepairAdvice(hp int) string {
	if hp < 0 || hp >= 50 {
		return ""
	}
	if hp == 0 || part.Name == "Water filter" {
		return "needs to be replaced"
	}
	return "needs maintenance"
}
func (y *Yard) RepairAdvice(o Object) string {
	advice := ""
	for i, p := range o.Slots() {
		if s := p.RepairAdvice(y.PartHealth(o, i)); s != "" {
			advice = s
			if s == "needs to be replaced" {
				break
			}
		}
	}
	return advice
}
func (y *Yard) Efficiency(o Object) float64 {
	total, count := 0, 0
	for i := range o.Slots() {
		if hp := y.PartHealth(o, i); hp >= 0 {
			total += hp
			count++
		}
	}
	if count == 0 {
		return 1
	}
	return float64(total) / float64(100*count)
}

// A failed filter or pump motor interrupts water production; an unusable drive
// cannot deliver thrust. The remaining installed parts still contribute to condition.
func (y *Yard) Output(o Object) float64 {
	if o.Kind == "Electrical generator" {
		return y.generatorRate(o)
	}
	for i, p := range o.Slots() {
		if y.PartHealth(o, i) < 50 && (o.Kind == engine || p.Name == "Water filter" || p.Name == "Water pump motor" || p.Name == "Cloak emitter") {
			return 0
		}
	}
	return y.Efficiency(o)
}
func (y *Yard) CoreLimits(o Object) (drones, complexity int) {
	for i, p := range o.Slots() {
		if y.PartHealth(o, i) >= 50 {
			switch p.Name {
			case "CPU":
				drones++
			case "AI RAM":
				complexity += 8
			}
		}
	}
	return drones, int(math.Round(float64(complexity) * y.Output(o)))
}

type droneRoute struct {
	path     []image.Point
	outbound int
}

func buildRoute(d deck, slot, variant int) droneRoute {
	var dock image.Point
	for _, o := range d.fixtures {
		if o.Kind == "Charging dock" {
			dock = tile(o.Point)
			break
		}
	}
	dirs := [4]image.Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	parent := map[image.Point]image.Point{dock: dock}
	queue := []image.Point{dock}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for _, v := range dirs {
			q := p.Add(v)
			_, seen := parent[q]
			if !seen && d.floor[q] != "" && d.floor[q] != "Airlock" && !d.solid[q] {
				parent[q] = p
				queue = append(queue, q)
			}
		}
	}
	route := droneRoute{path: []image.Point{dock}}
	at, prev := dock, dock
	for i := 0; i < 24; i++ {
		start := int(noise(uint64(slot*64+variant*32+i)) % 4)
		next := prev
		for j := 0; j < 4; j++ {
			q := at.Add(dirs[(start+j)%4])
			if _, ok := parent[q]; ok && q != prev && q != dock {
				next = q
				break
			}
		}
		prev, at = at, next
		route.path = append(route.path, at)
	}
	route.outbound = len(route.path) - 1
	for at != dock {
		at = parent[at]
		route.path = append(route.path, at)
	}
	return route
}

const droneStep = 16

func (r droneRoute) state(clock int) (Point, int, string) {
	travel := (len(r.path) - 1) * droneStep
	remaining := 100 - r.outbound*3 - (len(r.path) - 1 - r.outbound)
	charge := (100 - remaining) * 3
	t := clock % (travel + charge)
	p := r.path[0]
	if t >= travel {
		return Point{float64(p.X), float64(p.Y)}, min(100, remaining+(t-travel)/3), "Charging"
	}
	i := t / droneStep
	a, b := r.path[i], r.path[i+1]
	f := float64(t%droneStep) / droneStep
	mode := "Exploring"
	power := 100 - 3*i
	if i >= r.outbound {
		mode = "Returning"
		power = 100 - 3*r.outbound - (i - r.outbound)
	}
	return Point{float64(a.X) + float64(b.X-a.X)*f, float64(a.Y) + float64(b.Y-a.Y)*f}, power, mode
}
func (y *Yard) DroneStatus(o Object) (int, string) {
	_, power, mode := decks[o.Slot].routes[o.Unit].state(y.SystemClock)
	return power, mode
}
