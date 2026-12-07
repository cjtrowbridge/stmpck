package arcology

const (
	FloorTicks      = 54
	EntryWalk       = 60
	StairFloorTicks = 72
	liftCapacity    = 4
)

// The zero value places a resident at street level, including on legacy saves.
type Passenger struct {
	Level            int // Floor relative to the street.
	Destination      int // Absolute floor for an outstanding trip.
	EntryTicks, Wait int
	StairTick        int // One-based progress between adjacent landings.
	Riding           bool
}

// The opening settlement has one lobby, at street level.
func LobbyStairs(floor int) bool {
	return floor >= 0 && floor < Rows && floor >= Street-2 && floor <= Street+3
}

func (s *Settlement) Stairs(row int) bool {
	return (row >= 0 && row < Rows && row >= Street-max(s.StairRise[0], s.StairRise[1])) || LobbyStairs(row) || (row >= 0 && row < Street && Street-row <= s.LegacyStairLevels)
}
func (s *Settlement) LiftStop(row int) bool {
	if row < 0 || row >= Rows || !s.StreetLift {
		return false
	}
	if row == Street || row == Street-1 {
		return true
	}
	step := 1
	if row > Street {
		step = -1
	}
	deck := s.RoofDeckAt(FirstCol)
	for floor := row; floor != Street && floor != Street-1; floor += step {
		if floor == deck {
			continue
		}
		if s.Rooms[floor*Cols+FirstCol] != Lift {
			return false
		}
	}
	return true
}

func (s *Settlement) request(p *Resident, floor int) {
	t := &p.Travel
	from := t.Level + Street
	if from == floor {
		return
	}
	if s.LiftStop(from) && s.LiftStop(floor) {
		t.Destination = floor
		t.Wait = 1
	} else if s.Stairs(from) && s.Stairs(floor) {
		t.Destination = floor
		t.StairTick = 1
	}
}

func (s *Settlement) Workplace(p *Resident) int {
	var room Room
	switch p.Job {
	case "Cafeteria crew":
		room = Kitchen
	case "Artist":
		room = ArtistStudio
	case "Office worker":
		room = Office
	case "Franchise crew":
		room = Franchise
	case "Roof grower":
		room = Beds
	default:
		return p.Home
	}
	if i := p.WorkBay - 1; i >= 0 && i < Cells && s.Rooms[i] == room {
		return i
	}
	if p.WorkBay != 0 {
		return p.Home
	}
	// Legacy shifts had no saved workplace.
	for i, r := range s.Rooms {
		if r == room {
			return i
		}
	}
	return p.Home
}

func (s *Settlement) tickLift() {
	oldest := -1
	target := -1
	aboard := 0
	for i := range s.People {
		p := &s.People[i]
		t := &p.Travel
		switch {
		case t.StairTick > 0:
			t.StairTick++
			if t.StairTick > StairFloorTicks {
				if t.Destination < t.Level+Street {
					t.Level--
				} else {
					t.Level++
				}
				t.StairTick = 1
				if t.Level+Street == t.Destination {
					t.StairTick = 0
				}
			}
		case t.Riding:
			if s.CarPosition == (t.Destination-Street)*FloorTicks {
				t.Riding = false
				t.Level = t.Destination - Street
			} else {
				aboard++
				target = t.Destination
			}
		case t.Wait > 0:
			t.Wait = min(t.Wait+1, DayTicks*100)
		case t.EntryTicks > 0:
			t.EntryTicks--
			if t.EntryTicks == 0 {
				s.request(p, p.Home/Cols)
			}
		case s.DeliveryActive(p):
		// Delivery routing owns this employee until the load is handed over.
		default:
			dest := s.Destination(p)
			if t.Level+Street != dest/Cols {
				s.request(p, dest/Cols)
			} else if p.VisitBay == dest+1 && !p.Admitted {
				s.admit(p, dest)
			}
		}
		if t.Wait > 0 && (oldest < 0 || t.Wait > s.People[oldest].Travel.Wait) {
			oldest = i
		}
	}
	if aboard == 0 {
		if oldest < 0 {
			return
		}
		first := s.People[oldest].Travel
		target = first.Level + Street
		if s.CarPosition == first.Level*FloorTicks {
			// Allow a short boarding interval, even when the car is already at this landing.
			if first.Wait < 30 {
				return
			}
			target = first.Destination
			for aboard < liftCapacity {
				next := -1
				for i := range s.People {
					t := s.People[i].Travel
					if t.Wait > 0 && t.Level == first.Level && t.Destination == target && (next < 0 || t.Wait > s.People[next].Travel.Wait) {
						next = i
					}
				}
				if next < 0 {
					break
				}
				t := &s.People[next].Travel
				t.Wait = 0
				t.Riding = true
				aboard++
			}
		}
	}
	goal := (target - Street) * FloorTicks
	s.CarPosition += max(-1, min(1, goal-s.CarPosition))
}

func (s *Settlement) validLift() bool {
	if !s.StreetLift && (s.CarPosition != 0 || s.Has(Lift)) {
		return false
	}
	low, high := Street, Street
	for low > 0 && s.LiftStop(low-1) {
		low--
	}
	for high < Rows-1 && s.LiftStop(high+1) {
		high++
	}
	if s.CarPosition < (low-Street)*FloorTicks || s.CarPosition > (high-Street)*FloorTicks {
		return false
	}
	aboard, destination := 0, -1
	for _, p := range s.People {
		t := p.Travel
		if t.Level < -Street || t.Level >= Rows-Street || (!s.Stairs(t.Level+Street) && (t.Level < low-Street || t.Level > high-Street)) || t.Wait < 0 || t.Wait > 100*DayTicks || t.EntryTicks < 0 || t.EntryTicks > EntryWalk {
			return false
		}
		if t.StairTick < 0 || t.StairTick > StairFloorTicks {
			return false
		}
		if t.StairTick > 0 && (!s.Stairs(t.Destination) || !s.Stairs(t.Level+Street) || t.Level+Street == t.Destination || t.Riding || t.Wait != 0 || t.EntryTicks != 0) {
			return false
		}
		if t.Riding || t.Wait > 0 {
			if !s.StreetLift || t.Level < low-Street || t.Level > high-Street || t.Destination < low || t.Destination > high || t.EntryTicks != 0 || t.Destination == t.Level+Street {
				return false
			}
		}
		if t.Riding {
			aboard++
			if t.Wait != 0 || aboard > liftCapacity || destination >= 0 && destination != t.Destination {
				return false
			}
			destination = t.Destination
		}
	}
	return true
}
