// Package cottage holds the offline rules for Cozy Cottage.
package cottage

import (
	"image"
	"math/rand/v2"
)

const (
	Dress = iota
	Trail
	Visit
	Home
	Wardrobe
	ForestWalk
	Arrange
	Decorate
	Activities
	CatPicker
	CatReturn
	LegacyRadioControls // Saved by build 100. Decode restores these rooms to Home.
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
	Travel, Ritual                int
	Explore, Item                 int
	Doorway                       int
	Placement                     [6]image.Point
	Radio, FairyLights, Bookshelf bool
	Reading                       int // Active reading routine tick, zero while idle.
	Cat, Dog                      bool
	Feline                        CatLife
	Candidates                    [CatCardCount]int
	Recipe                        int
	Cooking                       bool   // An explicitly started meal, eligible for the history on completion.
	Recency                       [5]int // Zero means untried. One is the most recently completed.
	Wait, Suggested               int    // Remaining active ticks and one-based activity choice.
}

func New() State { return State{Chair: 0} }

func (s State) Valid() bool {
	if s.Doorway < -doorWalkTicks || s.Doorway > doorWalkTicks || (s.Doorway != 0 && s.Scene != ForestWalk) {
		return false
	}
	for _, p := range s.Placement {
		if p != (image.Point{}) && !onFloor(p) {
			return false
		}
	}
	ids := s.catIDs()
	for i, id := range ids {
		if id < 1 || id > len(Cats) {
			return false
		}
		for _, other := range ids[:i] {
			if id == other {
				return false
			}
		}
	}
	if s.Reading < 0 || s.Reading >= readingEnd || (s.Cooking && s.Reading != 0) || (!s.Bookshelf && (s.Item == ShelfItem || s.Reading != 0 || s.Placement[ShelfItem] != (image.Point{}))) {
		return false
	}
	if !s.Radio && (s.Item == RadioItem || s.Placement[RadioItem] != (image.Point{})) {
		return false
	}
	if s.Scene == CatReturn && !s.Cat {
		return false
	}
	if !s.Feline.valid() {
		return false
	}
	if s.Recipe < 0 || s.Recipe >= 4 || s.Wait < 0 || s.Wait > SuggestionDelay || s.Suggested < 0 || s.Suggested > len(s.Recency) {
		return false
	}
	var seen [6]bool
	for _, rank := range s.Recency {
		if rank < 0 || rank > len(s.Recency) || (rank > 0 && seen[rank]) {
			return false
		}
		seen[rank] = true
	}
	for rank := 2; rank < len(seen); rank++ {
		if seen[rank] && !seen[rank-1] {
			return false
		}
	}
	if s.Suggested > 0 && (s.Recency[s.Suggested-1] == 0 || s.Wait != 0 || s.Cooking) {
		return false
	}
	return s.Item >= 0 && s.Item < len(Furniture) && s.Explore >= 0 && s.Explore < ExploreCycle && s.Scene >= Dress && s.Scene <= CatReturn && s.HairStyle >= 0 && s.HairStyle < len(styles) && s.EyeColor >= 0 && s.EyeColor < len(eyes) && s.Skin >= 0 && s.Skin < 5 && s.Hair >= 0 && s.Hair < 4 && s.Coat >= 0 && s.Coat < 5 && s.House >= 0 && s.House < len(Names) && s.Chair >= 0 && s.Chair < 6 && s.Facing >= 0 && s.Facing < 4 && s.Ritual >= 0 && s.Ritual < Cycle && s.Travel >= -Steps && s.Travel <= Steps && (s.Scene == Trail || s.Travel == 0)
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
		remove := ""
		if s.Item == ShelfItem {
			remove = "Remove shelf"
		}
		return []string{Furniture[s.Item], remove, "Done", ""}
	case ForestWalk:
		if s.Doorway < 0 {
			return []string{"", "", "", ""}
		}
		return []string{"Head home", "", "", ""}
	case CatPicker:
		return []string{s.CatCard(0).Name, s.CatCard(1).Name, s.CatCard(2).Name, "Reshuffle", "Back"}
	case CatReturn:
		return []string{"Keep cat", "Return cat"}
	case Decorate:
		cat, dog := "Adopt cat", "Adopt dog"
		if s.Cat {
			cat = s.Feline.profile().Name
			if s.Feline.Profile == 0 {
				cat = "Choose cat"
			}
		}
		if s.Dog {
			dog = "Dog adopted"
		}
		radio := "Add lofi radio"
		if s.Radio {
			radio = "Move radio"
		}
		lights := "Add fairy lights"
		if s.FairyLights {
			lights = "Remove fairy lights"
		}
		shelf := "Add bookshelf"
		if s.Bookshelf {
			shelf = "Move bookshelf"
		}
		actions := []string{"Move chair", "Turn chair", "Dress", cat, dog, "Done", "", radio, lights, shelf}
		if s.Cat {
			actions[6] = "Return cat"
		}
		return actions
	case Activities:
		stir := ""
		if s.Ritual < BrewEnd {
			stir = "Stir"
		}
		call := ""
		if s.Cat {
			call = "Pspsps"
		}
		return []string{ActivityNames[0], ActivityNames[1], ActivityNames[2], ActivityNames[3], ActivityNames[4], stir, call, "Done"}
	default:
		suggestion := ""
		if s.Suggested > 0 {
			suggestion = ActivityNames[s.Suggested-1]
		}
		return []string{"Decorate", "Actions", suggestion}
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
		if slot != 0 || s.Doorway < 0 {
			return false
		}
		s.Doorway = -max(1, s.Doorway)
		s.Explore = 0
	case Arrange:
		switch slot {
		case 0:
			for {
				s.Item = (s.Item + 1) % len(Furniture)
				if (s.Item != RadioItem || s.Radio) && (s.Item != ShelfItem || s.Bookshelf) {
					break
				}
			}
		case 1:
			if s.Item != ShelfItem {
				return false
			}
			s.Bookshelf = false
			s.Reading = 0
			s.Placement[ShelfItem] = image.Point{}
			s.Item = 0
			s.Scene = Home
		case 2:
			s.Scene = Home
		default:
			return false
		}
	case CatPicker:
		if slot == CatCardCount {
			s.shuffleCats()
			return true
		}
		if slot < CatCardCount {
			s.Cat = true
			s.Feline.Profile = s.catIDs()[slot]
			s.EnterCottage()
		}
		s.Scene = Decorate
	case CatReturn:
		if slot == 1 {
			s.Cat = false
			s.Feline = CatLife{Seed: s.Feline.Seed}
		}
		s.Scene = Decorate
	case Decorate:
		switch slot {
		case 0:
			s.Item = 0
			s.Scene = Arrange
		case 1:
			s.Facing = (s.Facing + 1) % 4
		case 2:
			s.leaveLap()
			s.Scene = Wardrobe
		case 3:
			if s.Cat && s.Feline.Profile != 0 {
				return false
			}
			s.Scene = CatPicker
		case 4:
			if s.Dog {
				return false
			}
			s.Dog = true
		case 5:
			s.Scene = Home
		case 6:
			if !s.Cat {
				return false
			}
			s.Scene = CatReturn
		case 7:
			s.Radio = true
			s.Item = RadioItem
			s.Scene = Arrange
		case 8:
			s.FairyLights = !s.FairyLights
		case 9:
			s.Bookshelf = true
			s.Item = ShelfItem
			s.Scene = Arrange
		}
	case Activities:
		switch {
		case slot < 5:
			s.start(slot)
		case slot == 5 && s.Ritual < BrewEnd:
			s.Ritual = min(BrewEnd, s.Ritual+40)
			s.Scene = Home
		case slot == 6 && s.Cat:
			s.callCat()
		case slot == 7:
			s.Scene = Home
		default:
			return false
		}
	case Home:
		switch slot {
		case 0:
			s.Scene = Decorate
		case 1:
			s.Scene = Activities
		case 2:
			if s.Suggested == 0 {
				return false
			}
			s.start(s.Suggested - 1)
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
	if s.Doorway != 0 {
		s.Doorway--
		if s.Doorway <= -doorWalkTicks {
			s.Doorway = 0
			s.Scene = Home
			s.Explore = 0
			s.finish(4)
			return true
		}
		return s.Doorway == 0
	}
	if s.Scene == Visit || s.Scene == ForestWalk {
		s.Explore = (s.Explore + 1) % ExploreCycle
	}
	if s.Scene >= Home && !s.Cooking && s.Scene != ForestWalk && s.Wait > 0 {
		s.Wait--
		if s.Wait == 0 {
			total := 0
			for _, weight := range s.Recency {
				total += weight
			}
			if total > 0 {
				s.Suggested = s.pick(rand.IntN(total))
				return true
			}
		}
	}
	if s.Scene == Home {
		wasOnLap := s.Feline.Mode == catOnLap
		if s.Cat {
			s.tickCat()
		}
		settling := s.Cat && (s.Feline.Mode == catOnLap || s.Feline.Mode >= catLooking && s.Feline.Accept)
		if s.Reading != 0 {
			if settling && s.Reading == returnBook-1 {
				return !wasOnLap && s.Feline.Mode == catOnLap
			}
			s.Reading++
			if s.Reading == readingEnd {
				s.Reading = 0
			}
			return s.Reading == takeBook || s.Reading == readBook || s.Reading == returnBook || s.Reading == shelveBook || s.Reading == 0
		}
		if settling && !s.Cooking && s.Ritual >= WalkEnd {
			return !wasOnLap && s.Feline.Mode == catOnLap
		}
		s.Ritual = (s.Ritual + 1) % Cycle
		if s.Bookshelf && !s.Cooking && s.Ritual == WalkEnd+300 && rand.IntN(2) == 0 {
			s.Reading = 1
			return true
		}
		if s.Ritual == 0 && s.Cooking {
			s.finish(s.Recipe)
			if settling {
				s.Ritual = WalkEnd
			}
		}
		return s.Ritual == BrewEnd || s.Ritual == WalkEnd || s.Ritual == 0
	}
	return false
}

var Furniture = [...]string{"Chair", "Cot", "Stove", "Rug", "Radio", "Bookshelf"}

const RadioItem = 4
const ShelfItem = 5

var origins = [...]image.Point{{61, 82}, {106, 71}, {72, 65}, {64, 85}, {44, 74}, {39, 66}}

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

const SuggestionDelay = 5 * 60 * 60

var ActivityNames = [...]string{"Make cocoa", "Make soup", "Make tea", "Make coffee", "Forest walk"}
var Recipes = [...]string{"Cocoa", "Soup", "Tea", "Coffee"}

func (s State) Panel() bool {
	return s.Scene == Decorate || s.Scene == Activities || s.Scene == CatPicker || s.Scene == CatReturn
}
func (s *State) start(i int) {
	s.leaveLap()
	s.Suggested = 0
	s.Wait = 0
	s.Cooking = i != 4
	if i == 4 {
		s.Scene = ForestWalk
		s.Doorway = doorWalkTicks
		s.Explore = 0
		return
	}
	s.Scene = Home
	s.Reading = 0
	s.Ritual = 0
	s.Recipe = i
}
func (s *State) finish(i int) {
	old := s.Recency[i]
	for j, rank := range s.Recency {
		if rank > 0 && (old == 0 || rank < old) {
			s.Recency[j]++
		}
	}
	s.Recency[i] = 1
	s.Cooking = false
	s.Wait = SuggestionDelay
	s.Suggested = 0
}
func (s State) pick(ticket int) int {
	for i, weight := range s.Recency {
		if ticket < weight {
			return i + 1
		}
		ticket -= weight
	}
	return 0
}
