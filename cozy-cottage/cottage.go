// Package cottage holds the offline rules for Cozy Cottage.
package cottage

import "image"

const (
	Dress = iota
	Trail
	Visit
	Home
	Wardrobe
	ForestWalk
	Arrange
)

var Names = [...]string{"Gothic folly", "Thatched cottage", "Rammed-earth pyramid", "Superadobe cottage", "Brick cottage", "Log cabin", "Underground home"}

const (
	BrewEnd = 180
	WalkEnd = 300
	Cycle   = 1800
	Steps   = 48
)

type State struct {
	Scene, Skin, Hair, Coat int
	HairStyle, EyeColor     int
	House, Chair, Facing    int
	// Travel is a signed countdown to the adjacent cottage.
	Travel, Ritual int
	Explore, Item  int
	Placement      [4]image.Point
}

func New() State { return State{Chair: 0} }

func (s State) Valid() bool {
	for _, p := range s.Placement {
		if p != (image.Point{}) && !onFloor(p) {
			return false
		}
	}
	return s.Item >= 0 && s.Item < len(Furniture) && s.Explore >= 0 && s.Explore < ExploreCycle && s.Scene >= Dress && s.Scene <= Arrange && s.HairStyle >= 0 && s.HairStyle < len(styles) && s.EyeColor >= 0 && s.EyeColor < len(eyes) && s.Skin >= 0 && s.Skin < 5 && s.Hair >= 0 && s.Hair < 4 && s.Coat >= 0 && s.Coat < 5 && s.House >= 0 && s.House < len(Names) && s.Chair >= 0 && s.Chair < 6 && s.Facing >= 0 && s.Facing < 4 && s.Ritual >= 0 && s.Ritual < Cycle && s.Travel >= -Steps && s.Travel <= Steps && (s.Scene == Trail || s.Travel == 0)
}

func (s State) Dressing() bool { return s.Scene == Dress || s.Scene == Wardrobe }

type tint struct {
	name string
	rgb  int
}

var hairColors = [...]tint{{"Espresso", 0x45323a}, {"Auburn", 0x955735}, {"Honey", 0xc59b65}, {"Silver", 0x9992a0}}
var eyes = [...]tint{{"Brown", 0x65402e}, {"Blue", 0x4585c2}, {"Green", 0x518558}, {"Hazel", 0xa27b39}, {"Grey", 0x7c8792}}
var styles = [...]string{"Crop", "Bob", "Curls", "Bun", "Braid"}

func (s State) AppearanceName(slot int) string {
	switch slot {
	case 1:
		return hairColors[s.Hair].name
	case 2:
		return styles[s.HairStyle]
	case 3:
		return eyes[s.EyeColor].name
	}
	return ""
}
func (s State) Actions() []string {
	switch s.Scene {
	case Dress, Wardrobe:
		done := "Set out"
		if s.Scene == Wardrobe {
			done = "Done"
		}
		return []string{"Skin", "Hair color", "Hair style", "Eye color", "Coat", done}
	case Trail:
		return []string{"Previous", "Inspect", "Next", ""}
	case Visit:
		return []string{"Outside", "Buy home", "", ""}
	case Arrange:
		return []string{Furniture[s.Item], "Turn chair", "Done", ""}
	case ForestWalk:
		return []string{"Head home", "", "", ""}
	default:
		actions := []string{"Arrange", "Turn chair", "Make cocoa", "Dress", "Forest walk", ""}
		if s.Ritual < BrewEnd {
			actions[3] = "Stir"
		}
		return actions
	}
}
func (s *State) Act(slot int) bool {
	if slot < 0 || slot >= len(s.Actions()) || s.Travel != 0 {
		return false
	}
	switch s.Scene {
	case Dress, Wardrobe:
		switch slot {
		case 0:
			s.Skin = (s.Skin + 1) % 5
		case 1:
			s.Hair = (s.Hair + 1) % 4
		case 2:
			s.HairStyle = (s.HairStyle + 1) % len(styles)
		case 3:
			s.EyeColor = (s.EyeColor + 1) % len(eyes)
		case 4:
			s.Coat = (s.Coat + 1) % 5
		case 5:
			if s.Scene == Dress {
				s.Scene = Trail
			} else {
				s.Scene = Home
			}
		}
	case Trail:
		switch slot {
		case 0:
			s.Travel = -Steps
		case 1:
			s.Scene = Visit
			s.Explore = 0
		case 2:
			s.Travel = Steps
		default:
			return false
		}
	case Visit:
		switch slot {
		case 0:
			s.Scene = Trail
		case 1:
			s.Scene = Home
		default:
			return false
		}
	case ForestWalk:
		if slot != 0 {
			return false
		}
		s.Scene = Home
		s.Explore = 0
	case Arrange:
		switch slot {
		case 0:
			s.Item = (s.Item + 1) % len(Furniture)
		case 1:
			s.Facing = (s.Facing + 1) % 4
		case 2:
			s.Scene = Home
		default:
			return false
		}
	case Home:
		switch slot {
		case 0:
			s.Scene = Arrange
		case 1:
			s.Facing = (s.Facing + 1) % 4
		case 2:
			s.Ritual = 0
		case 3:
			if s.Ritual >= BrewEnd {
				s.Scene = Wardrobe
				return true
			}
			s.Ritual = min(BrewEnd, s.Ritual+40)
		case 4:
			s.Scene = ForestWalk
			s.Explore = 0
		default:
			return false
		}
	}
	return true
}

// Tick reports milestones worth checkpointing. No elapsed-wall-time catch-up.
func (s *State) Tick() bool {
	if s.Travel != 0 {
		dir := 1
		if s.Travel < 0 {
			dir = -1
		}
		s.Travel -= dir
		if s.Travel == 0 {
			s.House = (s.House + dir + len(Names)) % len(Names)
			return true
		}
	}
	if s.Scene == Visit || s.Scene == ForestWalk {
		s.Explore = (s.Explore + 1) % ExploreCycle
	}
	if s.Scene == Home {
		s.Ritual = (s.Ritual + 1) % Cycle
		return s.Ritual == BrewEnd || s.Ritual == WalkEnd || s.Ritual == 0
	}
	return false
}

var Furniture = [...]string{"Chair", "Cot", "Stove", "Rug"}
var origins = [...]image.Point{{61, 82}, {106, 71}, {72, 65}, {64, 85}}

const ExploreCycle = 1440

func (s State) Location(item int) image.Point {
	if p := s.Placement[item]; p != (image.Point{}) {
		return p
	}
	if item == 0 {
		return seats[s.Chair]
	}
	return origins[item]
}

func onFloor(p image.Point) bool {
	span := 60 - abs(p.X-72)
	return span >= 0 && p.Y >= 74-span/2 && p.Y <= 74+span*36/60
}
func (s *State) Place(p image.Point) bool {
	if s.Scene != Arrange || !onFloor(p) {
		return false
	}
	s.Placement[s.Item] = p
	return true
}
