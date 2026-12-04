package salvagecorps

import "math"

// One hull at most in each ordinary sector, with three guaranteed early finds.
func (y *Yard) hullPresent(s Site) bool {
	if same(y.LastBerth, s) || same(y.Home, s) || same(y.Interior, s) || same(y.SalvagedAt, s) || same(y.QuietAt, s) || s.Slot == Donor && same(y.RampAt, Site{s.X, s.Y, Ramp}) {
		return true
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
	return h%12 == 0 && s.Slot == [...]int{Shuttle, Stealth, Donor}[(h>>8)%3]
}

type DogBond struct {
	Site  Site
	Trust int
}
type Encounter struct {
	Site   Site
	At     Point
	Mode   string
	Ticks  int
	Facing int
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
	p := s.Object(y.Seed).Point
	phase := y.dogPhase(s)
	// Pause at the den before walking the next circuit.
	t := 2 * math.Pi * float64(max(0, phase-160)) / 560
	return Point{p.X + .82*math.Sin(t), p.Y + .48*math.Cos(t)}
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
		case "eating":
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
	rx, ry := int(math.Round(y.Player.X/12)), int(math.Round(y.Player.Y/10))
	for j := ry - 1; j <= ry+1; j++ {
		for i := rx - 1; i <= rx+1; i++ {
			s := Site{i, j, Dog}
			if y.SafeTicks > 0 || y.encounter(s) != nil {
				continue
			}
			p := y.patrol(s)
			trust := y.TrustAt(s)
			radius := 2.35 - .45*float64(trust)
			if y.Rig == "cloak" {
				radius *= .45
			}
			if trust < 3 && dist(y.Player, p) < radius {
				y.Dogs = append(y.Dogs, Encounter{Site: s, At: p, Mode: "chasing"})
			}
		}
	}
	for i := len(y.Dogs) - 1; i >= 0; i-- {
		e := &y.Dogs[i]
		switch e.Mode {
		case "eating", "attacking":
			e.Ticks--
			if e.Ticks == 0 {
				e.Mode = "returning"
			}
		case "returning":
			dest := y.patrol(e.Site)
			e.At = toward(e.At, dest, .035)
			if e.At == dest {
				y.Dogs = append(y.Dogs[:i], y.Dogs[i+1:]...)
			}
		case "chasing":
			if dist(y.Player, e.At) > 3.6 || dist(e.At, e.Site.Object(y.Seed).Point) > 5.5 {
				e.Mode = "returning"
				continue
			}
			if e.At != y.Player {
				e.Facing = direction(y.Player.X-e.At.X, y.Player.Y-e.At.Y)
			}
			if dist(e.At, y.Player) < .42 || y.dogPhase(e.Site)%96 >= 18 {
				e.At = toward(e.At, y.Player, .032)
			}
			if y.SafeTicks == 0 && dist(y.Player, e.At) < .38 {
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
		if e.Site.Slot != Dog || !(dist(e.At, e.Site.Object(y.Seed).Point) < 10) {
			return false
		}
		switch e.Mode {
		case "attacking":
			if e.Ticks < 1 || e.Ticks > 18 {
				return false
			}
		case "chasing", "returning":
			if e.Ticks != 0 {
				return false
			}
		case "eating":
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
