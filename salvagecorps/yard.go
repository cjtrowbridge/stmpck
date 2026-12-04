// Package salvagecorps owns the yard and its offline progress.
package salvagecorps

import (
	"fmt"
	"math"
)

type Point struct{ X, Y float64 }
type Site struct {
	X, Y int
	Slot int
}
type Object struct {
	Turn   int
	Offset Point
	Site
	Point
	Kind string
	Unit int
}

const (
	Shuttle = iota
	Stealth
	Pile
	Pond
	Donor
	Dog
	Ramp
	Survey
	Hauler
	Tugship
	Corvette
	Battleship
	Person
	YardDrone
)

var names = [...]string{"Light shuttle", "Stealth recon", "Galley scrap", "Polluted inlet", "Passenger wreck", "Yard dog", "Collapsed ramp", "Survey cutter", "Cargo hauler", "Salvage tug", "Patrol corvette", "Small battleship", "Salvager", "Yard drone"}
var kinds = [...]string{"shuttle", "stealth", "scrap", "pond", "donor", "dog", "ramp", "survey", "hauler", "towship", "corvette", "battleship", "person", "yard-drone"}
var offsets = [...]Point{{-2, -1}, {1.6, -1.5}, {-2.5, 1.5}, {1.3, 1.2}, {4.3, 1.8}, {3.2, .15}, {3.3, 3.7}}

func (s Site) Name() string { return names[s.Slot] }
func (s Site) Ship() bool {
	return s.Slot == Shuttle || s.Slot == Stealth || (s.Slot >= Survey && s.Slot <= Battleship)
}
func (s Site) Boardable() bool { return s.Ship() || s.Slot == Donor }
func noise(v uint64) uint64 {
	v ^= v >> 30
	v *= 0xbf58476d1ce4e5b9
	v ^= v >> 27
	v *= 0x94d049bb133111eb
	return v ^ (v >> 31)
}
func (s Site) Object(seed uint64) Object {
	h := noise(seed ^ noise(uint64(s.X)+91) ^ noise(uint64(s.Y)+307))
	slot := s.Slot
	if s.X != 0 || s.Y != 0 {
		slot = (slot*int(1+h%6) + int((h>>8)%7)) % 7
	}
	p := offsets[slot%len(offsets)]
	if h&1 != 0 {
		p.X = -p.X
	}
	if h&2 != 0 {
		p.Y = -p.Y
	}
	jitter := noise(h + uint64(s.Slot))
	p.X += float64(s.X)*12 + float64(int(jitter&15)-7)/35
	p.Y += float64(s.Y)*10 + float64(int((jitter>>4)&15)-7)/35
	if s.Slot != Dog {
		p.X += float64(s.X) * (sectorSize - 12)
		p.Y += float64(s.Y) * (sectorSize - 10)
	}
	if s.Boardable() {
		p = s.outsideAt(point(roomPlans[s.Slot].hatches[0]))
	}
	return Object{Site: s, Point: p, Kind: kinds[s.Slot]}
}

// Ground varies the scatter of inert salvage without storing explored terrain.
func Ground(seed uint64, x, y int) uint64 {
	return noise(seed ^ noise(uint64(x)+173) ^ noise(uint64(y)+933))
}

type Yard struct {
	LadderArrival                        bool
	Roof                                 *Site
	Fleet                                Defense
	Clinics                              []Clinic
	SystemClock, ExtraCPU, ExtraRAM      int
	Power, CleanWater                    float64
	DeckVersion                          int
	Dogs                                 []Encounter
	Bonds                                []DogBond
	DogClock, SafeTicks, Wounds, Rations int
	LastBerth                            *Site
	Seed                                 uint64
	Player                               Point
	Home, Interior                       *Site
	// Cabin coordinates are local to the boarded ship.
	Cabin                                 Point
	ScrapSite                             *Site
	Sorted                                int
	FeedTicks                             int
	SalvagedAt                            *Site
	Feeder, Tug, Pump, Cassette, Repaired bool
	Rig                                   string
	RampAt, QuietAt, FilterAt, FriendAt   *Site
	Hose                                  string
	Bearing, Shoot                        bool
	Trust                                 int
}

func New(seed uint64) Yard                 { return Yard{DeckVersion: 6, Seed: seed, Rations: 3} }
func (y *Yard) Objects(visit func(Object)) { y.VisibleObjects(22, visit) }
func (y *Yard) VisibleObjects(radius float64, visit func(Object)) {
	if y.Interior != nil {
		ship := *y.Interior
		if y.HasMount(ship, false) {
			visit(ship.magazineObject())
		}
		for _, o := range decks[ship.Slot].fixtures {
			o.Site = ship
			if o.Kind == "Service drone" {
				core := decks[ship.Slot].core
				core.Site = ship
				count, _ := y.CoreLimits(core)
				for i := 0; i < count; i++ {
					o.Unit = i
					o.Point, _, _ = decks[ship.Slot].routes[i].state(y.SystemClock)
					visit(o)
				}
				continue
			}
			visit(o)
		}
		return
	}
	rx, ry := sector(y.Player)
	span := max(1, int(math.Ceil(radius/sectorSize)))
	// Draw the water first, including where a hull overlaps a neighboring sector.
	for j := ry - span; j <= ry+span; j++ {
		for i := rx - span; i <= rx+span; i++ {
			y.ponds(i, j, visit)
		}
	}
	for j := ry - span; j <= ry+span; j++ {
		for i := rx - span; i <= rx+span; i++ {
			for k := range kinds {
				if k == Pond || k == Dog {
					continue
				}
				site := Site{i, j, k}
				if site.Boardable() && !y.hullPresent(site) || k == Ramp && !y.hullPresent(Site{i, j, Donor}) {
					continue
				}
				o := y.landmark(site)
				if k == Person || k == YardDrone {
					if y.dead(site) {
						continue
					}
					o.Point = y.groundPoint(o.Point)
				}

				visit(o)
				if site.Boardable() {
					for _, m := range y.Mounts(site) {
						name := "Projectile PDC"
						if m.Energy {
							name = "Energy PDC"
						}
						visit(Object{Site: site, Point: m.Point, Kind: name})
					}
				}
			}
		}
	}
	y.nearDogs(y.Player, radius, func(o Object) { visit(o) })
	if y.Roof != nil {
		visit(Object{Site: *y.Roof, Point: y.Roof.Ladder(), Kind: "Roof ladder"})

	}

}

// Each drive ends in its own water-filled impact hollow.
func (y *Yard) ponds(x, z int, visit func(Object)) {
	for _, slot := range hullClasses {
		s := Site{x, z, slot}
		if !y.hullPresent(s) {
			continue
		}
		for i, at := range decks[slot].outlets {
			p := s.World(at)
			p.Y++
			visit(Object{Site: Site{x, z, Pond}, Unit: i, Kind: "pond", Point: p})
		}
		return
	}
}
func (s Site) Outlets() []Point { return decks[s.Slot].outlets }

func (y *Yard) Position() Point {
	if y.Interior != nil {
		return y.Cabin
	}
	return y.Player
}
func (y *Yard) Move(dx, dy float64) bool {
	l := math.Hypot(dx, dy)
	if l == 0 {
		return false
	}
	p := &y.Player
	if y.Interior != nil {
		p = &y.Cabin
	}
	old := *p
	next := Point{p.X + dx/l*.045, p.Y + dy/l*.045}
	if y.Interior == nil {
		if y.roofMove(Point{next.X, p.Y}) {
			p.X = next.X
		}
		if y.roofMove(Point{p.X, next.Y}) {
			p.Y = next.Y
		}
	} else {
		if y.canStand(Point{next.X, p.Y}) {
			p.X = next.X
		}
		if y.canStand(Point{p.X, next.Y}) {
			p.Y = next.Y
		}
		// All boardable wrecks in the yard are landed.
		if tile(old) != tile(*p) && y.RoomAt(*p) == "Airlock" {
			y.Leave()
			return true
		}
	}
	ship := y.Interior
	if ship == nil {
		ship = y.Roof
	}
	if ship != nil {
		localOld, localNext := old, *p
		if y.Roof != nil {
			localOld = minus(old, ship.Origin())
			localNext = minus(*p, ship.Origin())
		}
		d := decks[ship.Slot]
		at := tile(d.ladder)
		if tile(localNext) != at {
			y.LadderArrival = false
		}
		along := dx*float64(d.ladderDir.X) + dy*float64(d.ladderDir.Y)
		if !y.LadderArrival && tile(localNext) == at && along > 0 && (tile(localOld) == at.Sub(d.ladderDir) || tile(localOld) == at) {
			o := Object{Site: *ship, Kind: "Roof ladder"}
			y.Use(o, 0)
			return true
		}
	}
	return old != *p
}
func (y *Yard) Enter(s Site) {
	if s.Boardable() {
		y.Roof = nil
		y.LadderArrival = false
		y.Interior = &s
		y.Cabin = decks[s.Slot].entry
		y.Player = s.Object(y.Seed).Point
	}
}
func (y *Yard) Leave() {
	if y.Interior == nil {
		return
	}
	s := *y.Interior
	y.LastBerth = &s
	y.Player = s.Object(y.Seed).Point
	if y.RoomAt(y.Cabin) == "Airlock" {
		y.Player = s.outsideAt(point(tile(y.Cabin)))
	}
	y.Interior = nil
}
func same(a *Site, b Site) bool      { return a != nil && *a == b }
func (y *Yard) Owned() bool          { return y.Interior != nil && same(y.Home, *y.Interior) }
func (y *Yard) HasPump() bool        { return y.Home != nil && (y.Home.Slot != Stealth || y.Pump) }
func (y *Yard) Filtered(s Site) bool { return same(y.FilterAt, s) }
func (y *Yard) SortedAt(s Site) bool { return same(y.ScrapSite, s) && y.Sorted == 3 }

// Exterior motion pauses aboard ship. Batch processing works in either location.
func (y *Yard) Tick() bool {
	y.SystemClock = (y.SystemClock + 1) % 1000000000
	if y.Home != nil && y.SystemClock%60 == 0 {
		if y.Solar(*y.Home) {
			y.Power = min(100, y.Power+.75)
		}
		for _, o := range decks[y.Home.Slot].fixtures {
			o.Site = *y.Home
			switch o.Kind {
			case "Electrical generator":
				y.Power = min(100, y.Power+y.generatorRate(o))
			case "pump":
				y.CleanWater = min(100, y.CleanWater+y.Output(o))
			}
		}
	}
	oldWounds := y.Wounds
	if _, _, view := y.Window(); y.Interior == nil || view {
		y.dogTick()
	}
	y.defenseTick()
	if y.FeedTicks > 0 {
		y.FeedTicks--
		if y.FeedTicks == 0 {
			y.Sorted = 3
		}
		return true
	}
	return y.SystemClock%60 == 0 || y.Wounds != oldWounds || y.Interior == nil && y.DogClock%30 == 0
}
func (y *Yard) Actions(o Object) []string {
	if y.Interior != nil && !y.localPanel(o) {
		return nil
	}

	if o.Kind == "Roof ladder" {
		if y.Roof != nil {
			return []string{"Descend to deck"}
		}
		return []string{"Climb to roof"}
	}
	if y.Interior != nil {
		switch o.Kind {
		case engine:
			if y.Output(o) == 0 {
				return []string{"Restore drive component"}
			}
		case "Battery bank":
			if !y.Solar(o.Site) {
				return []string{"Connect solar hull coating"}
			}
		case "CNC mill":
			a := []string{}
			if !y.HasMount(o.Site, false) {
				a = append(a, "Fit projectile PDC")
			}
			if !y.HasMount(o.Site, true) {
				a = append(a, "Fit energy PDC")
			}
			if y.HasMount(o.Site, false) && y.ShipDefense(o.Site).Magazine < 24 {
				a = append(a, "Mill and load six rounds")
			}

			return a
		case "Control network", "Perimeter defense station", "Bridge navigation console":
			if len(y.Mounts(o.Site)) > 0 {
				return nil
			}
		}
	}
	if o.Kind == medical && y.Interior != nil {
		if !y.partWorks(o, "Diagnostic scanner") {
			return nil
		}

		if y.Wounds > 0 && y.doses(o.Site) > 0 && y.partWorks(o, "Medical cartridge") && y.partWorks(o, "Robot arm") && y.partWorks(o, "Treatment tool") {
			return []string{"Treat"}
		}
		return nil
	}
	switch o.Kind {
	case "hatch":
		return []string{"Return to yard"}
	case "Ship AI core":
		if !y.Owned() {
			return nil
		}
		var options []string
		if y.ExtraCPU < 1 {
			options = append(options, "Install CPU")
		}
		if y.ExtraRAM < 2 {
			options = append(options, "Install RAM")
		}
		return options
	case "bench":
		if o.Slot == Donor {
			return nil
		}
		if y.Home == nil {
			return []string{"Move workbench aboard"}
		}
		if !y.Owned() {
			return nil
		}
		if y.Sorted < 2 {
			return nil
		}
		if !y.Feeder {
			return []string{"Build gravity feeder"}
		}
		if y.Sorted < 3 {
			return nil
		}
		if !y.Tug {
			return []string{"Build padded cargo tug"}
		}
		a := []string{"Fit winch", "Fit defender"}
		if y.Home.Slot == Stealth {
			a = append(a, "Borrow stern emitter")
		}
		return a
	case "Water recycler":
		if y.Tug && !y.Cassette && !y.Repaired {
			switch y.Rig {
			case "defender":
				return []string{"Drive off dog and load"}
			case "cloak":
				if !same(y.QuietAt, o.Site) {
					return []string{"Cut motor and coast"}
				}
			case "winch":
				if !same(y.RampAt, Site{o.Site.X, o.Site.Y, Ramp}) {
					return nil
				}
			default:
				return nil
			}
			return []string{"Load water filter"}
		}
	case "pump":
		if y.Owned() && !y.HasPump() && y.Sorted == 3 {
			return []string{"Rewind pump motor"}
		}
		if y.Owned() && y.HasPump() && y.Cassette && !y.Repaired {
			return []string{"Install water filter"}
		}
		if y.Owned() && y.Repaired {
			return []string{"Test flush", "Supply parts washer", "Filter nearby pond"}
		}
		return []string{"Test flush"}
	case "scrap":
		var a []string
		if y.Home != nil && (y.ScrapSite == nil || same(y.ScrapSite, o.Site)) && (y.Sorted < 2 || y.Sorted == 2 && y.Feeder && y.FeedTicks == 0) {
			a = append(a, "Sort galley scrap")
		}
		if y.Rations < 3 {
			a = append(a, "Gather rations")
		}
		return a
	case "ramp":
		if y.Tug && y.Rig == "winch" {
			return []string{"Winch over ramp"}
		}
	case "pond":
		if y.Filtered(o.Site) && !y.Shoot {
			return []string{"Tend clear inlet"}
		}
	case "dog":
		if y.Rations > 0 && y.TrustAt(o.Site) < 3 && y.DogMode(o.Site) != "eating" && dist(y.Player, o.Point) <= 2.1 {
			return []string{"Leave food and back away"}
		}
	}
	if y.Interior != nil && len(o.Slots()) > 0 {
		return []string{"Check operating status"}
	}
	return nil
}
func (y *Yard) Use(o Object, choice int) string {
	actions := y.Actions(o)
	if choice < 0 || choice >= len(actions) {
		return ""
	}
	a := actions[choice]
	switch a {
	case "Check operating status":
		return fmt.Sprintf("%s: %.0f%% output", o.MachineName(), 100*y.Output(o))
	case "Climb to roof":
		y.LadderArrival = true
		s := o.Site
		y.Roof = &s
		y.LastBerth = &s
		y.Interior = nil
		y.Player = s.Ladder()
	case "Descend to deck":
		y.Enter(o.Site)
		y.Cabin = decks[o.Slot].ladder
		y.LadderArrival = true
	case "Restore drive component":
		arm := y.arm(o.Site)
		arm.Drives = append(arm.Drives, o.Point)
	case "Fit projectile PDC":
		y.arm(o.Site).Projectile = true
	case "Fit energy PDC":
		y.arm(o.Site).Energy = true
	case "Connect solar hull coating":
		y.arm(o.Site).Solar = true
	case "Mill and load six rounds":
		arm := y.arm(o.Site)
		arm.Magazine = min(24, arm.Magazine+6)
	case "Treat":
		y.useDose(o.Site)
		y.Wounds--
		return y.Diagnostic(o)
	case "Install CPU":
		y.ExtraCPU++
		return "CPU online. Second drone deployed."
	case "Install RAM":
		y.ExtraRAM++
		return "Memory installed."
	case "Return to yard":
		y.Leave()
	case "Move workbench aboard":
		s := *y.Interior
		y.Power = y.Bank(s)
		y.Home = &s
	case "Gather rations":
		y.Rations = 3
		return "Recovered three food rations."
	case "Sort galley scrap":
		s := o.Site
		y.ScrapSite = &s
		if y.Sorted == 2 {
			y.FeedTicks = 60
			return "Batch loaded. Feeder sorting motors."
		}
		y.Sorted++
		return []string{"", "Drawer slides recovered", "Slides ready for the feeder", "Feeder separated motors and housings"}[y.Sorted]
	case "Build gravity feeder":
		y.Feeder = true
	case "Build padded cargo tug":
		y.Tug = true
	case "Fit winch":
		y.Rig = "winch"
	case "Fit defender":
		y.Rig = "defender"
	case "Borrow stern emitter":
		y.Rig = "cloak"
	case "Winch over ramp":
		dest := (Site{o.Site.X, o.Site.Y, Donor}).Object(y.Seed)
		y.Player = dest.Point
		s := o.Site
		y.RampAt = &s
	case "Cut motor and coast":
		s := o.Site
		y.QuietAt = &s
		return "The dog searches the rattle. Route clear."
	case "Drive off dog and load", "Load water filter":
		s := o.Site
		y.SalvagedAt = &s
		y.Cassette = true
	case "Rewind pump motor":
		y.Pump = true
	case "Install water filter":
		y.Cassette = false
		y.Repaired = true
		return "Clear water holds. Level 1 complete."
	case "Test flush":
		if y.Owned() && y.Repaired {
			return "Clear water holds in the glass."
		}
		if y.Interior.Slot == Stealth && !(y.Owned() && y.Pump) {
			return "Silent pump. Rewind a salvaged motor."
		}
		return "Glass drains. Recover a passenger water filter."
	case "Supply parts washer":
		y.Hose = "washer"
		y.Bearing = true
	case "Filter nearby pond":
		y.Hose = "pond"
		s := Site{y.Home.X, y.Home.Y, Pond}
		y.FilterAt = &s
	case "Tend clear inlet":
		y.Shoot = true
	case "Leave food and back away":
		y.Rations--
		y.gainTrust(o.Site)
		e := y.encounter(o.Site)
		if e == nil {
			y.Dogs = append(y.Dogs, Encounter{Site: o.Site, At: o.Point})
			e = &y.Dogs[len(y.Dogs)-1]
		}
		e.Mode = "eating"
		e.Ticks = 240
		return "Dog eating. You have time to move away."
	}
	return a
}
func (y *Yard) Hint(o Object) string {
	switch o.Kind {
	case "bench":
		if !y.Owned() && y.Home != nil {
			return "Your bench is aboard another ship."
		}
		if y.Sorted < 2 {
			return "Recover drawer slides at the scrap pile."
		}
		return "Run scrap through your feeder for motors."
	case "scrap":
		if y.Home == nil {
			return "Claim a ship at its workbench first."
		}
		if y.Sorted == 2 {
			return "Assemble the feeder at your bench."
		}
		return "Use the motors at your workbench."
	case "Water recycler":
		if y.Cassette || y.Repaired {
			return "Water filter recovered."
		}
		if y.Rig == "winch" {
			return "Winch across the nearby ramp first."
		}
		return "Bring a padded tug and fit expedition gear."
	case "pond":
		if y.Shoot && y.Filtered(o.Site) {
			return "Reeds among the bolts."
		}
		return "Pipe clean water here from your ship."
	case "hose":
		return "Repair the recycler to supply clean water."
	case "dog":
		if y.TrustAt(o.Site) == 3 {
			return y.EntityName(o) + " rests while you unload."
		}
		if y.DogMode(o.Site) == "eating" {
			return "Eating the ration."
		}
		if y.Rations == 0 {
			return "Gather food at a galley scrap pile."
		}
		return "Leave a ration to gain its trust."
	}
	return "Inspect nearby equipment."
}
func (y *Yard) Valid() bool {
	if y.SystemClock < 0 || y.SystemClock >= 1000000000 || y.ExtraCPU < 0 || y.ExtraCPU > 1 || y.ExtraRAM < 0 || y.ExtraRAM > 2 || !(y.Power >= 0 && y.Power <= 100 && y.CleanWater >= 0 && y.CleanWater <= 100) {
		return false
	}
	if !y.validExterior() || !y.validDogs() || y.LastBerth != nil && !y.LastBerth.Boardable() {
		return false
	}
	for _, p := range []Point{y.Player, y.Cabin} {
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.Abs(p.X) > 1e14 || math.Abs(p.Y) > 1e14 {
			return false
		}
	}
	if (y.Home != nil && !y.Home.Ship()) || (y.Interior != nil && !y.Interior.Boardable()) {
		return false
	}
	for k, s := range map[int]*Site{Pile: y.ScrapSite, Ramp: y.RampAt, Donor: y.QuietAt, Pond: y.FilterAt, Dog: y.FriendAt} {
		if s != nil && s.Slot != k {
			return false
		}
	}
	if y.DeckVersion != 6 || (y.Interior != nil && !y.canStand(y.Cabin)) {
		return false
	}
	if y.FeedTicks < 0 || y.FeedTicks > 60 || (y.FeedTicks > 0 && (!y.Feeder || y.Sorted != 2)) {
		return false
	}
	if y.SalvagedAt != nil && y.SalvagedAt.Slot != Donor {
		return false
	}
	if (y.Sorted > 0) != (y.ScrapSite != nil) || y.Sorted > 0 && y.Home == nil || y.Feeder && y.Sorted < 2 || y.Tug && (!y.Feeder || y.Sorted < 3) || y.Rig != "" && !y.Tug {
		return false
	}
	if y.Pump && (y.Home == nil || y.Home.Slot != Stealth || y.Sorted < 3) || y.Rig == "cloak" && (y.Home == nil || y.Home.Slot != Stealth) {
		return false
	}
	if (y.Repaired || y.Cassette) != (y.SalvagedAt != nil) || y.Cassette && y.Repaired || y.SalvagedAt != nil && !y.Tug {
		return false
	}
	if y.Hose != "" && !y.Repaired || y.Shoot && y.FilterAt == nil || (y.FriendAt != nil) != (y.Trust > 0) {
		return false
	}
	return y.Sorted >= 0 && y.Sorted <= 3 && y.Trust >= 0 && y.Trust <= 3 && (y.Rig == "" || y.Rig == "winch" || y.Rig == "defender" || y.Rig == "cloak") && (y.Hose == "" || y.Hose == "washer" || y.Hose == "pond") && (!y.Repaired || y.HasPump())
}
