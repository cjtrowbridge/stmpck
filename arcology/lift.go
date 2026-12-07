package arcology

const (
	FloorTicks   = 54
	EntryWalk    = 60
	liftCapacity = 4
)

// The zero value places a resident at street level, including on legacy saves.
type Passenger struct {
	Level            int // Floor relative to the street.
	Destination      int // Absolute floor for an outstanding trip.
	EntryTicks, Wait int
	Riding           bool
}

func (s *Settlement) request(p *Resident, floor int) {
	t := &p.Travel
	if t.Level+Street != floor && s.Rooms[floor*Cols] == Lift {
		t.Destination = floor
		t.Wait = 1
	}
}

func (s *Settlement) workFloor(p *Resident) int {
	var room Room
	switch p.Job {
	case "Cafeteria crew":
		room = Kitchen
	case "Franchise crew":
		room = Franchise
	case "Roof grower":
		room = Beds
	default:
		return p.Home / Cols
	}
	for i, r := range s.Rooms {
		if r == room {
			floor := i / Cols
			// Roof workers walk the remaining stairs from the highest served landing.
			for floor < Street && s.Rooms[floor*Cols] != Lift {
				floor++
			}
			return floor
		}
	}
	return p.Home / Cols
}

func (s *Settlement) tickLift() {
	oldest := -1
	target := -1
	aboard := 0
	for i := range s.People {
		p := &s.People[i]
		t := &p.Travel
		switch {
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
		case s.DayTick == DayTicks/3:
			s.request(p, s.workFloor(p))
		case s.DayTick == DayTicks*3/4:
			s.request(p, p.Home/Cols)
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
	low, high := Street, Street
	for low > 0 && s.Rooms[(low-1)*Cols] == Lift {
		low--
	}
	for high < Rows-1 && s.Rooms[(high+1)*Cols] == Lift {
		high++
	}
	if s.CarPosition < (low-Street)*FloorTicks || s.CarPosition > (high-Street)*FloorTicks {
		return false
	}
	aboard, destination := 0, -1
	for _, p := range s.People {
		t := p.Travel
		if t.Level < low-Street || t.Level > high-Street || t.Wait < 0 || t.Wait > 100*DayTicks || t.EntryTicks < 0 || t.EntryTicks > EntryWalk {
			return false
		}
		if t.Riding || t.Wait > 0 {
			if t.Destination < low || t.Destination > high || t.EntryTicks != 0 || t.Destination == t.Level+Street {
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
