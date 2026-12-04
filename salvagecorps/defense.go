package salvagecorps

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

type Orders struct {
	Kill   [3]bool
	Except []Site
}

const smearTicks = 3 * 60 * 60

type Splash struct {
	Settled bool
	At      Point
	Angle   float64
	Ticks   int
}
type Defense struct {
	Removed  []Site
	Splashes []Splash
	Ships    []Armory
}
type Armory struct {
	Site                      Site
	Orders                    Orders
	Recent                    [3][]Site
	Energy, Projectile, Solar bool
	Magazine                  int
	Reserve                   float64
	Drives                    []Point
}

func (y *Yard) shipIndex(s Site) int {
	for i := range y.Fleet.Ships {
		if y.Fleet.Ships[i].Site == s {
			return i
		}
	}
	return -1
}
func (y *Yard) ShipDefense(s Site) Armory {
	if i := y.shipIndex(s); i >= 0 {
		return y.Fleet.Ships[i]
	}
	return Armory{Site: s}
}
func (y *Yard) arm(s Site) *Armory {
	if i := y.shipIndex(s); i >= 0 {
		return &y.Fleet.Ships[i]
	}
	y.Fleet.Ships = append(y.Fleet.Ships, Armory{Site: s})
	return &y.Fleet.Ships[len(y.Fleet.Ships)-1]
}
func (y *Yard) Bank(s Site) float64 {
	if same(y.Home, s) {
		return y.Power
	}
	return y.ShipDefense(s).Reserve
}
func (y *Yard) SaveOrders(s Site, orders Orders) { y.arm(s).Orders = orders }
func (y *Yard) Observe(s Site) {
	arm := y.arm(s)
	for _, m := range y.Mounts(s) {
		y.contacts(s, m, func(o Object) {
			if y.clearShot(s, m, o.Point) {
				arm.recent(o.Site)
			}
		})
	}
}

var ContactKinds = [3]int{Dog, Person, YardDrone}
var ContactLabels = [3]string{"Dogs", "People", "Drones"}

func contactClass(s Site) int { return slices.Index(ContactKinds[:], s.Slot) }
func siteOrder(a, b Site) int {
	if n := cmp.Compare(a.X, b.X); n != 0 {
		return n
	}
	if n := cmp.Compare(a.Y, b.Y); n != 0 {
		return n
	}
	return cmp.Compare(a.Slot, b.Slot)
}
func (y *Yard) dead(s Site) bool {
	_, ok := slices.BinarySearchFunc(y.Fleet.Removed, s, siteOrder)
	return ok
}
func (y *Yard) ContactName(s Site) string { return y.EntityName(s.Object(y.Seed)) }
func (arm *Armory) recent(s Site) {
	i := contactClass(s)
	v := arm.Recent[i]
	if n := slices.Index(v, s); n >= 0 {
		v = slices.Delete(v, n, n+1)
	}
	if len(v) == 6 {
		v = v[1:]
	}
	arm.Recent[i] = append(v, s)
}

type Mount struct {
	Point
	Energy bool
}

func (y *Yard) Mounts(s Site) []Mount {
	energy, projectile := s.Slot == Battleship, s.Slot == Corvette || s.Slot == Battleship
	arm := y.ShipDefense(s)
	energy = energy || arm.Energy
	projectile = projectile || arm.Projectile
	var mounts []Mount
	if energy || projectile {
		d := decks[s.Slot]
		for side, enabled := range []bool{projectile, energy} {
			if enabled {
				mounts = append(mounts, Mount{s.World(d.broadsides[side]), side == 1})
			}
		}
	}
	return mounts
}
func (y *Yard) HasMount(s Site, energy bool) bool {
	for _, m := range y.Mounts(s) {
		if m.Energy == energy {
			return true
		}
	}
	return false
}
func (y *Yard) contacts(s Site, m Mount, visit func(Object)) {
	y.nearDogs(m.Point, 10, visit)
	for j := s.Y - 1; j <= s.Y+1; j++ {
		for i := s.X - 1; i <= s.X+1; i++ {
			for _, kind := range []int{Person, YardDrone} {
				site := Site{i, j, kind}
				if y.dead(site) {
					continue
				}
				o := site.Object(y.Seed)
				o.Point = y.groundPoint(o.Point)
				visit(o)
			}
		}
	}
}

// Each outboard mount covers its outward half of the yard.
func (y *Yard) clearShot(s Site, m Mount, target Point) bool {
	length := dist(m.Point, target)
	if length > 10 || m.Energy && target.X < m.X || !m.Energy && target.X > m.X {
		return false
	}
	steps := int(math.Ceil(length * 5))
	pile := y.landmark(Site{s.X, s.Y, Pile}).Point
	var ramp Point
	if s.Slot == Donor {
		ramp = y.landmark(Site{s.X, s.Y, Ramp}).Point
	}
	for i := 1; i < steps; i++ {
		f := float64(i) / float64(steps)
		p := Point{m.X + (target.X-m.X)*f, m.Y + (target.Y-m.Y)*f}
		if tile(p) == tile(m.Point) {
			continue
		}
		if _, solid := y.hullAt(p); solid {
			return false
		}
		if (tile(pile) == tile(p) || s.Slot == Donor && tile(ramp) == tile(p)) && tile(target) != tile(p) {
			return false
		}
	}
	return true
}
func (y *Yard) defenseTick() {
	for i := len(y.Fleet.Splashes) - 1; i >= 0; i-- {
		y.Fleet.Splashes[i].Ticks--
		if y.Fleet.Splashes[i].Ticks == 0 {
			if y.Fleet.Splashes[i].Settled {
				y.Fleet.Splashes = slices.Delete(y.Fleet.Splashes, i, i+1)
			} else {
				y.Fleet.Splashes[i].Settled = true
				y.Fleet.Splashes[i].Ticks = smearTicks
			}
		}
	}
	if y.SystemClock%5 != 0 {
		return
	}
	for i := range y.Fleet.Ships {
		arm := &y.Fleet.Ships[i]
		s := arm.Site
		bank := &arm.Reserve
		if same(y.Home, s) {
			bank = &y.Power
		} else if y.SystemClock%60 == 0 {
			if arm.Solar || s.Slot == Survey {
				*bank = min(100, *bank+.75)
			}
			for _, o := range decks[s.Slot].fixtures {
				if o.Kind == "Electrical generator" {
					o.Site = s
					*bank = min(100, *bank+y.generatorRate(o))
				}
			}
		}
		if dist(y.Player, s.Origin()) > 60 {
			continue
		}
		if *bank >= 1 && arm.Orders.Kill != [3]bool{} {
			y.fireMounts(s, arm, bank)
		}
	}
}
func (y *Yard) fireMounts(s Site, arm *Armory, bank *float64) {
	mounts := y.Mounts(s)
	for _, m := range mounts {
		if *bank < 1 || !m.Energy && arm.Magazine == 0 {
			continue
		}
		var best Object
		distance := math.Inf(1)
		y.contacts(s, m, func(o Object) {
			d := dist(m.Point, o.Point)
			if d > 10 || !y.clearShot(s, m, o.Point) {
				return
			}
			arm.recent(o.Site)
			if arm.Orders.Kill[contactClass(o.Site)] && !slices.Contains(arm.Orders.Except, o.Site) && d < distance {
				best = o
				distance = d
			}
		})
		if math.IsInf(distance, 1) {
			continue
		}
		*bank--
		if !m.Energy {
			arm.Magazine--
		}
		i, _ := slices.BinarySearchFunc(y.Fleet.Removed, best.Site, siteOrder)
		y.Fleet.Removed = slices.Insert(y.Fleet.Removed, i, best.Site)
		if best.Slot == Dog {
			y.Dogs = slices.DeleteFunc(y.Dogs, func(e Encounter) bool { return e.Site == best.Site })
			y.Fleet.Splashes = append(y.Fleet.Splashes, Splash{At: best.Point, Angle: math.Atan2(best.Point.Y-m.Y, best.Point.X-m.X), Ticks: 150})
		}
	}
}

type Clinic struct {
	Site Site
	Used int
}

func (y *Yard) doses(s Site) int {
	for _, c := range y.Clinics {
		if c.Site == s {
			return 3 - c.Used
		}
	}
	return 3
}
func (y *Yard) useDose(s Site) {
	for i := range y.Clinics {
		if y.Clinics[i].Site == s {
			y.Clinics[i].Used++
			return
		}
	}
	y.Clinics = append(y.Clinics, Clinic{s, 1})
}
func (y *Yard) localPanel(o Object) bool {
	for i, p := range o.Slots() {
		if (p.Name == "Control panel" || p.Name == "Display panel") && y.PartHealth(o, i) < 50 {
			return false
		}
	}
	return true
}
func (y *Yard) HasTactical(o Object) bool {
	switch o.Kind {
	case "Energy PDC", "Projectile PDC":
		return true
	case "CNC mill", "Control network", "Perimeter defense station", "Bridge navigation console":
		return y.Interior != nil && y.localPanel(o) && len(y.Mounts(o.Site)) > 0
	}
	return false
}

func (y *Yard) Diagnostic(o Object) string {
	if !y.localPanel(o) {
		return "Display panel offline"
	}
	if o.Kind == medical {
		if !y.partWorks(o, "Diagnostic scanner") {
			return "Scanner offline"
		}
		injury := "injuries"
		if y.Wounds == 1 {
			injury = "injury"
		}
		return fmt.Sprintf("Diagnosis: %d %s   Doses: %d", y.Wounds, injury, y.doses(o.Site))
	}
	if o.Kind == "CNC mill" {
		return fmt.Sprintf("Projectile magazine: %d / 24", y.ShipDefense(o.Site).Magazine)
	}
	return ""
}

func (y *Yard) partWorks(o Object, name string) bool {
	for i, p := range o.Slots() {
		if p.Name == name {
			return y.PartHealth(o, i) >= 50
		}
	}
	return false
}
func (y *Yard) Solar(s Site) bool { return s.Slot == Survey || y.ShipDefense(s).Solar }
func (y *Yard) generatorRate(o Object) float64 {
	if o.Kind != "Electrical generator" {
		return y.Output(o)
	}
	for _, e := range decks[o.Slot].fixtures {
		if e.Kind == engine && e.Point.X == o.Point.X && e.Point.Y == o.Point.Y+3 {
			e.Site = o.Site
			if y.Output(e) > 0 {
				return y.Efficiency(o) * y.Output(e)
			}
		}
	}
	return 0
}
func (y *Yard) validExterior() bool {
	if y.Roof != nil && (!y.Roof.Boardable() || y.Interior != nil || y.Roof.RoofTile(y.Player) == "") {
		return false
	}
	for i, s := range y.Fleet.Removed {
		if contactClass(s) < 0 || i > 0 && siteOrder(y.Fleet.Removed[i-1], s) >= 0 {
			return false
		}
	}
	for _, arm := range y.Fleet.Ships {
		if !arm.Site.Boardable() || arm.Magazine < 0 || arm.Magazine > 24 || !(arm.Reserve >= 0 && arm.Reserve <= 100) {
			return false
		}
		for _, s := range arm.Orders.Except {
			if contactClass(s) < 0 {
				return false
			}
		}
		for i, list := range arm.Recent {
			if len(list) > 6 {
				return false
			}
			for _, s := range list {
				if s.Slot != ContactKinds[i] {
					return false
				}
			}
		}
	}
	for _, c := range y.Clinics {
		if !c.Site.Boardable() || c.Used < 0 || c.Used > 3 {
			return false
		}
	}
	for _, sp := range y.Fleet.Splashes {
		limit := 150
		if sp.Settled {
			limit = smearTicks
		}
		if sp.Ticks < 1 || sp.Ticks > limit || math.IsNaN(sp.Angle) || math.IsInf(sp.Angle, 0) || !(math.Abs(sp.At.X) <= 1e14 && math.Abs(sp.At.Y) <= 1e14) {
			return false
		}
	}
	return true
}
