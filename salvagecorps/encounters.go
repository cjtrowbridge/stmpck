package salvagecorps

import (
	"image"
	"math"
)

// One hull at most in each ordinary sector, with three guaranteed early finds.
func (y *Yard) hullPresent(s Site) bool {
	// A saved berth from an older yard takes precedence over a generated hull at this site.
	for _, p := range [...]*Site{y.Interior, y.Roof, y.Home, y.LastBerth, y.SalvagedAt, y.QuietAt} {
		if p != nil && p.X == s.X && p.Y == s.Y && p.Boardable() {
			return *p == s
		}
	}
	if y.RampAt != nil && y.RampAt.X == s.X && y.RampAt.Y == s.Y {
		return s.Slot == Donor
	}
	switch {
	case s.X == 0 && s.Y == 0:
		return s.Slot == Shuttle
	case s.X == 1 && s.Y == 0:
		return s.Slot == Stealth
	case s.X == 0 && s.Y == 1:
		return s.Slot == Donor
	}
	h := Ground(y.Seed, s.X, s.Y)
	if h%24 == 1 {
		return s.Slot == [...]int{Survey, Hauler, Tugship, Corvette, Battleship}[(h>>8)%5]
	}
	if h%12 == 0 {
		return s.Slot == [...]int{Shuttle, Stealth, Donor}[(h>>8)%3]
	}
	return h%3 == 2 && s.Slot == hullClasses[(h>>16)%8]
}

type DogBond struct {
	Site  Site
	Trust int
}

const chaseLimit = 300 // five seconds of pursuit at 60 ticks per second
const disengageTicks = 240

type Encounter struct {
	Water   Point
	Site    Site
	At      Point
	Mode    string
	Ticks   int
	Facing  int
	Alerted bool
	Barking bool
	route   []image.Point
}

func (y *Yard) TrustAt(s Site) int {
	if same(y.FriendAt, s) {
		return y.Trust
	}
	for _, b := range y.Bonds {
		if b.Site == s {
			return b.Trust
		}
	}
	return 0
}
func (y *Yard) gainTrust(s Site) {
	if y.FriendAt == nil {
		y.FriendAt = &s
	}
	if same(y.FriendAt, s) {
		y.Trust++
		return
	}
	for j := range y.Bonds {
		if y.Bonds[j].Site == s {
			y.Bonds[j].Trust++
			return
		}
	}
	y.Bonds = append(y.Bonds, DogBond{s, 1})
}
func dist(a, b Point) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
func toward(a, b Point, speed float64) Point {
	d := dist(a, b)
	if d <= speed {
		return b
	}
	return Point{a.X + (b.X-a.X)*speed/d, a.Y + (b.Y-a.Y)*speed/d}
}
func (y *Yard) patrol(s Site) Point {
	p := y.groundPoint(s.Object(y.Seed).Point)
	phase := y.dogPhase(s)
	// Pause at the den before walking the next circuit.
	t := 2 * math.Pi * float64(max(0, phase-160)) / 560
	q := Point{p.X + .82*math.Sin(t), p.Y + .48*math.Cos(t)}
	if _, onRoof := y.hullAt(q); onRoof {
		return p
	}
	return q
}
func (y *Yard) dogPhase(s Site) int { return (y.DogClock + int(Ground(y.Seed, s.X, s.Y)%720)) % 720 }
func direction(dx, dy float64) int  { return (int(math.Round(math.Atan2(dy, dx)/(math.Pi/4))) + 8) % 8 }

// DogAppearance shares the encounter state between the yard and inspection sheet.
func (y *Yard) DogAppearance(s Site) (pose string, facing, coat int) {
	seed := Ground(y.Seed, s.X, s.Y)
	phase := y.dogPhase(s)
	pose = "walking"
	facing = int(seed >> 16 & 7)
	coat = int(seed >> 24 & 7)
	if e := y.encounter(s); e != nil {
		switch e.Mode {
		case "attacking":
			return "attack", e.Facing, coat
		case "chasing":
			if phase%96 < 18 {
				return "bark", e.Facing, coat
			}
			return "aggressive", e.Facing, coat
		case "returning":
			dest := y.patrol(s)
			return pose, direction(dest.X-e.At.X, dest.Y-e.At.Y), coat
		case "thirsty":
			return "walking", e.Facing, coat
		case "drinking", "eating":
			return "feeding", e.Facing, coat
		}
	}
	if phase < 160 {
		if y.TrustAt(s) > 0 && phase < 82 {
			return "belly", facing, coat
		}
		if phase < 30 {
			return "bark", facing, coat
		}
		return "sitting", facing, coat
	}
	t := 2 * math.Pi * float64(phase-160) / 560
	return pose, direction(.82*math.Cos(t), -.48*math.Sin(t)), coat
}
func (y *Yard) encounter(s Site) *Encounter {
	for i := range y.Dogs {
		if y.Dogs[i].Site == s {
			return &y.Dogs[i]
		}
	}
	return nil
}
func (y *Yard) DogMode(s Site) string {
	if e := y.encounter(s); e != nil {
		return e.Mode
	}
	if y.TrustAt(s) == 3 {
		return "tame"
	}
	return "patrol"
}
func (y *Yard) dogTick() {
	y.DogClock = (y.DogClock + 1) % 720
	if y.SafeTicks > 0 {
		y.SafeTicks--
	}
	y.waterVisits()
	if y.Interior == nil && y.SafeTicks == 0 {
		y.nearDogs(y.Player, 2.35, func(o Object) {
			e := y.encounter(o.Site)
			if e != nil && e.Mode != "thirsty" && e.Mode != "drinking" || y.TrustAt(o.Site) == 3 {
				return
			}
			radius := 2.35 - .45*float64(y.TrustAt(o.Site))
			if y.Rig == "cloak" {
				radius *= .45
			}
			if dist(y.Player, o.Point) < radius {
				if e != nil {
					e.Mode = "chasing"
					e.Ticks = 0
					e.route = nil
				} else {
					y.Dogs = append(y.Dogs, Encounter{Site: o.Site, At: o.Point, Mode: "chasing"})
				}
			}
		})
	}
	sources := len(y.Dogs)
	for i := 0; i < sources; i++ {
		e := &y.Dogs[i]
		barking := e.Mode == "chasing" && y.dogPhase(e.Site)%96 < 18
		onset := barking && !e.Barking
		e.Barking = barking
		if onset {
			y.broadcast(e.Site, e.At)
		}
	}
	for i := len(y.Dogs) - 1; i >= 0; i-- {
		e := &y.Dogs[i]
		switch e.Mode {
		case "thirsty":
			e.Ticks--
			e.Facing = direction(e.Water.X-e.At.X, e.Water.Y-e.At.Y)
			y.dogWalk(e, e.Water, .04)
			if dist(e.At, e.Water) < .8 {
				e.Mode = "drinking"
				e.Ticks = 100
				e.route = nil
			} else if e.Ticks == 0 {
				e.Mode = "returning"
				e.route = nil
			}
		case "drinking", "eating", "attacking":
			e.Ticks--
			if e.Ticks == 0 {
				if e.Mode == "attacking" {
					e.Ticks = disengageTicks
				}
				e.Mode = "returning"
			}
		case "returning":
			e.Ticks = max(0, e.Ticks-1)
			dest := y.patrol(e.Site)
			y.dogWalk(e, dest, .035)
			if e.At == dest && e.Ticks == 0 {
				y.Dogs = append(y.Dogs[:i], y.Dogs[i+1:]...)
			}
		case "chasing":
			reach, leash := 3.6, 5.5
			if e.Alerted {
				reach, leash = 14, 18
			}
			e.Ticks++
			if e.Ticks >= chaseLimit || y.Interior != nil || dist(y.Player, e.At) > reach || dist(e.At, y.patrol(e.Site)) > leash {
				e.route = nil
				e.Mode = "returning"
				e.Ticks = disengageTicks
				e.Alerted = false
				continue
			}
			if e.At != y.Player {
				e.Facing = direction(y.Player.X-e.At.X, y.Player.Y-e.At.Y)
			}
			if dist(e.At, y.Player) < .42 || y.dogPhase(e.Site)%96 >= 18 {
				y.dogWalk(e, y.Player, .032)
			}
			_, dogRoof := y.hullAt(e.At)
			if y.SafeTicks == 0 && dogRoof == (y.Roof != nil) && dist(y.Player, e.At) < .38 {
				y.Wounds++
				y.SafeTicks = 120
				e.Mode = "attacking"
				e.Ticks = 18
				if y.Wounds == 3 {
					y.Wounds = 0
					y.SafeTicks = 240
					if y.Home != nil {
						y.Enter(*y.Home)
					} else {
						y.Roof = nil
						y.Player = Point{}
					}
					y.Dogs = nil
					return
				}
			}
		}
	}

}
func (y *Yard) validDogs() bool {
	if y.DogClock < 0 || y.DogClock >= 720 || y.Wounds < 0 || y.Wounds > 2 || y.SafeTicks < 0 || y.SafeTicks > 240 || y.Rations < 0 || y.Rations > 3 {
		return false
	}
	active := map[Site]bool{}
	for _, e := range y.Dogs {
		if active[e.Site] || e.Facing < 0 || e.Facing > 7 {
			return false
		}
		active[e.Site] = true
		if e.Site.Slot != Dog || !(dist(e.At, y.patrol(e.Site)) < 22) {
			return false
		}
		switch e.Mode {
		case "attacking":
			if e.Ticks < 1 || e.Ticks > 18 {
				return false
			}
		case "chasing":
			if e.Ticks < 0 || e.Ticks >= chaseLimit {
				return false
			}
		case "returning":
			if e.Ticks < 0 || e.Ticks > disengageTicks {
				return false
			}
		case "thirsty":
			if e.Ticks < 1 || e.Ticks > 450 || !(dist(e.At, e.Water) < 22) {
				return false
			}
		case "drinking", "eating":
			if e.Ticks < 1 || e.Ticks > 240 {
				return false
			}
		default:
			return false
		}
	}
	seen := map[Site]bool{}
	for _, b := range y.Bonds {
		if b.Site.Slot != Dog || b.Trust < 1 || b.Trust > 3 || same(y.FriendAt, b.Site) || seen[b.Site] {
			return false
		}
		seen[b.Site] = true
	}
	return true
}

func (y *Yard) broadcast(s Site, at Point) {
	y.nearDogs(at, 9, func(o Object) {
		if o.Site == s || y.TrustAt(o.Site) == 3 || dist(y.Player, y.patrol(o.Site)) >= 18 {
			return
		}
		f := y.encounter(o.Site)
		if f == nil {
			y.Dogs = append(y.Dogs, Encounter{Site: o.Site, At: o.Point, Mode: "chasing", Alerted: true})
		} else if f.Mode == "returning" && f.Ticks == 0 || f.Mode == "thirsty" || f.Mode == "drinking" {
			f.Ticks = 0
			f.Mode = "chasing"
			f.Alerted = true
			f.route = nil
		}
	})
}

func (y *Yard) encounterPosition(s Site) Point {
	if e := y.encounter(s); e != nil {
		return e.At
	}
	return y.patrol(s)
}

// Stagger visits between engine pools. A dog heads for the bank, lowers its
// head for a drink, then returns to its own patrol.
func (y *Yard) waterVisits() {
	if y.DogClock%60 != 0 {
		return
	}
	origin := y.Player
	if y.Interior != nil {
		origin = y.Interior.World(y.Cabin)
	}
	x, z := sector(origin)
	for j := z - 1; j <= z+1; j++ {
		for i := x - 1; i <= x+1; i++ {
			y.ponds(i, j, func(pond Object) {
				if dist(pond.Point, origin) > 24 || (int(Ground(y.Seed, i, j)%6)+pond.Unit+y.DogClock/60)%6 != 0 {
					return
				}
				best := 10.
				var dog Object
				y.nearDogs(pond.Point, best, func(o Object) {
					d := dist(o.Point, pond.Point)
					if y.encounter(o.Site) == nil && d < best {
						best = d
						dog = o
					}
				})
				if dog.Kind != "" {
					y.Dogs = append(y.Dogs, Encounter{Site: dog.Site, At: dog.Point, Mode: "thirsty", Ticks: 450, Water: pond.Point})
				}
			})
		}
	}
}
