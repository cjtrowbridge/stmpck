package arcology

const (
	FloorTicks      = 54
	EntryWalk       = 60
	StairFloorTicks = 72
	LiftCapacity    = 8
)

// The zero value places a resident at street level, including on legacy saves.
type Passenger struct {
	Car, Approach    int `json:",omitempty"`
	OriginBay        int `json:",omitempty"`
	Shaft            int `json:",omitempty"`
	StairBay         int `json:",omitempty"`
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

func (s *Settlement) foundingStairs(row int) bool {
	return (row >= 0 && row < s.Floors() && row >= s.LobbyRow()-max(s.StairRise[0], s.StairRise[1])) || LobbyStairs(row-s.UpperRows) || (row >= 0 && row < s.LobbyRow() && s.LobbyRow()-row <= s.LegacyStairLevels)
}
func (s *Settlement) legacyStop(row int) bool {
	if row < 0 || row >= s.Floors() || !s.StreetLift {
		return false
	}
	if row == s.LobbyRow() || row == s.LobbyRow()-1 {
		return true
	}
	step := 1
	if row > s.LobbyRow() {
		step = -1
	}
	deck := s.roofDeckWithoutHoist(FirstCol)
	for floor := row; floor != s.LobbyRow() && floor != s.LobbyRow()-1; floor += step {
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
	from := t.Level + s.LobbyRow()
	if from == floor {
		return
	}
	near := p.departureColumn()
	if col := s.routeShaft(from, floor, near, false); col >= 0 {
		s.assignPassenger(p, from, floor, near, col)

		t.Destination = floor
		t.Wait = 1
	} else if col, ok := s.stairRoute(from, floor, near); ok {
		t.Destination = floor
		t.StairTick = 1
		t.StairBay = col + 1
	}
}

func (p *Resident) departureColumn() int {
	if d := p.Delivery; d.Amount > 0 && d.Stage == InTransit {
		return d.Garden % Cols
	}
	if p.Travel.OriginBay > 0 {
		return p.Travel.OriginBay - 1
	}
	return p.Home % Cols
}

// Compare queues at the boarding floor in the requested direction. Break ties
// with total assigned trips, then walking distance. A gap separates banks.
func (s *Settlement) bankShaft(from, to, near, start int, freight bool, rider *Resident) int {
	left, right := start, start
	for s.BuiltStop(left-1, from) && s.FreightOnly(left-1) == freight {
		left--
	}
	for s.BuiltStop(right+1, from) && s.FreightOnly(right+1) == freight {
		right++
	}
	if left == right {
		return start
	}
	var queues, total [Cols]int
	for i := range s.People {
		p := &s.People[i]
		if p == rider {
			continue
		}
		if freight {
			d := p.Delivery
			if !d.Freight || (d.Stage != ToShaft && d.Stage != InTransit) {
				continue
			}
			c := d.Column()
			total[c]++
			if (d.Stage == ToShaft || d.Walk == 0) && d.Garden/Cols == from && direction(from, d.Outlet/Cols) == direction(from, to) {
				queues[c]++
			}
		} else {
			t := p.Travel
			if t.Wait == 0 && !t.Riding {
				continue
			}
			c := t.Column()
			total[c]++
			if t.Wait > 0 && t.Level+s.LobbyRow() == from && direction(from, t.Destination) == direction(from, to) {
				queues[c]++
			}
		}
	}
	best := start
	for c := left; c <= right; c++ {
		if !s.ShaftStop(c, from) || !s.ShaftStop(c, to) {
			continue
		}
		if queues[c] < queues[best] || queues[c] == queues[best] && (total[c] < total[best] || total[c] == total[best] && absDistance(c, near) < absDistance(best, near)) {
			best = c
		}
	}
	return best
}

func (s *Settlement) assignPassenger(p *Resident, from, to, near, start int) {
	col := s.bankShaft(from, to, near, start, false, p)
	t := &p.Travel
	t.Shaft = col + 1
	t.Approach = -1
	if near > col {
		t.Approach = 1
	}
	t.Car = 0
	if cars := s.CarCount(col, false); cars > 1 {
		var load [MaxCars]int
		for i := range s.People {
			other := &s.People[i]
			u := other.Travel
			if other != p && u.Column() == col && (u.Wait > 0 || u.Riding) {
				load[u.Car]++
			}
		}
		for n := 1; n < cars; n++ {
			if load[n] < load[t.Car] {
				t.Car = n
			}
		}
	}
	if d := &p.Delivery; d.Amount > 0 && d.Stage == InTransit && !d.Freight {
		d.Elevator = true
		d.Shaft = t.Shaft
		d.Car = t.Car
	}
}

// Revisit waiting assignments after construction or loading an older queue.
func (s *Settlement) BalanceLiftQueues() {
	if len(s.Cars) == 0 {
		return
	}
	for i := range s.People {
		p := &s.People[i]
		t := p.Travel
		from := s.LobbyRow() + t.Level
		if t.Wait > 0 && s.ShaftStop(t.Column(), from) && s.ShaftStop(t.Column(), t.Destination) &&
			(s.BuiltStop(t.Column()-1, from) || s.BuiltStop(t.Column()+1, from)) {
			s.assignPassenger(p, from, t.Destination, p.departureColumn(), t.Column())
		}
	}
}

func (s *Settlement) Workplace(p *Resident) int {
	var room Room
	switch p.Job {
	case "Factory operator":
		if i := p.WorkBay - 1; i >= 0 && i < len(s.Rooms) && s.Rooms[i].Manufacturing() {
			return i
		}
		return p.Home
	case "Plant operator":
		if i := p.WorkBay - 1; i >= 0 && i < len(s.Rooms) && s.Rooms[i].Industry() {
			return i
		}
		return p.Home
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
	if i := p.WorkBay - 1; i >= 0 && i < len(s.Rooms) && s.Rooms[i] == room {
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
	for i := range s.People {
		p := &s.People[i]
		t := &p.Travel
		switch {
		case t.StairTick > 0:
			t.StairTick++
			if t.StairTick > StairFloorTicks {
				if t.Destination < t.Level+s.LobbyRow() {
					t.Level--
				} else {
					t.Level++
				}
				t.StairTick = 1
				if t.Level+s.LobbyRow() == t.Destination {
					t.StairTick = 0
				}
			}
		case t.Riding:
			if s.CarPositionAt(t.Column(), false, t.Car) == (t.Destination-s.LobbyRow())*FloorTicks {
				t.Riding = false
				t.Level = t.Destination - s.LobbyRow()
			}
		case t.Wait > 0:
			t.Wait = min(t.Wait+1, DayTicks*100)
		case t.EntryTicks > 0:
			t.EntryTicks--
			if t.EntryTicks == 0 {
				t.OriginBay = s.West + 1
				s.request(p, p.Home/Cols)
			}
		case s.DeliveryActive(p):
		// Delivery routing owns this employee until the load is handed over.
		default:
			dest := s.Destination(p)
			if t.Level+s.LobbyRow() != dest/Cols {
				s.request(p, dest/Cols)
			} else {
				t.OriginBay = dest%Cols + 1
				if p.VisitBay == dest+1 && !p.Admitted {
					s.admit(p, dest)
				}
			}
		}
	}
	run := func(col int) {
		for n := 0; n < s.CarCount(col, false); n++ {
			s.dispatchCar(col, n, s.carPosition(col, false, n))
		}
	}
	if s.StreetLift {
		run(FirstCol)
	}
	for col := range s.Cars {
		if !s.FreightOnly(col) {
			run(col)
		}
	}
}
func direction(from, to int) int { return max(-1, min(1, to-from)) }

func (s *Settlement) dispatchCar(col, car int, position *int) {
	oldest, aboard, dir := -1, 0, 0
	for i := range s.People {
		t := &s.People[i].Travel
		if t.Column() != col || t.Car != car {
			continue
		}
		if t.Riding {
			aboard++
			dir = direction(t.Level+s.LobbyRow(), t.Destination)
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
		pickup := first.Level * FloorTicks
		if *position != pickup {
			*position += direction(*position, pickup)
			return
		}
		if first.Wait < 30 {
			return
		}
		dir = direction(first.Level+s.LobbyRow(), first.Destination)
	}
	// Riders alight individually in tickLift. Fill open seats at each landing.
	if *position%FloorTicks == 0 && s.ShaftStop(col, s.LobbyRow()+*position/FloorTicks) {
		for aboard < LiftCapacity {
			next := -1
			for i := range s.People {
				t := &s.People[i].Travel
				if t.Column() == col && t.Car == car && t.Wait > 0 && t.Level*FloorTicks == *position && direction(t.Level+s.LobbyRow(), t.Destination) == dir && (next < 0 || t.Wait > s.People[next].Travel.Wait) {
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
	if aboard > 0 {
		*position += dir
	}
}

func (s *Settlement) validLift() bool {
	if !s.validServices() {
		return false
	}
	if !s.StreetLift && s.CarPosition != 0 {
		return false
	}
	for col, car := range s.Cars {
		if car == nil || col < 0 || col >= Cols || (s.Rooms[s.LobbyRow()*Cols+col] != Lift && !s.FreightOnly(col)) {
			return false
		}
		for _, pos := range []int{car.Position, car.FreightPosition} {
			if pos < -s.LobbyRow()*FloorTicks || pos >= (s.Floors()-s.LobbyRow()-1)*FloorTicks+1 {
				return false
			}
			if !s.BuiltStop(col, s.LobbyRow()+pos/FloorTicks) {
				return false
			}
		}
	}
	var aboard, directions [Cols][MaxCars]int
	for _, p := range s.People {
		t := p.Travel
		if t.Car < 0 || t.Car >= MaxCars || t.OriginBay < 0 || t.OriginBay > Cols {
			return false
		}
		if t.Shaft < 0 || t.Shaft > Cols || t.StairBay < 0 || t.StairBay > Cols {
			return false
		}
		if t.Level < -s.LobbyRow() || t.Level >= s.Floors()-s.LobbyRow() || (!s.Stairs(t.Level+s.LobbyRow()) && !s.BuiltStop(t.Column(), t.Level+s.LobbyRow())) || t.Wait < 0 || t.Wait > 100*DayTicks || t.EntryTicks < 0 || t.EntryTicks > EntryWalk {
			return false
		}
		if t.StairTick < 0 || t.StairTick > StairFloorTicks {
			return false
		}
		if t.StairTick > 0 && (!s.Stairs(t.Destination) || !s.Stairs(t.Level+s.LobbyRow()) || t.Level+s.LobbyRow() == t.Destination || t.Riding || t.Wait != 0 || t.EntryTicks != 0) {
			return false
		}
		if t.Riding || t.Wait > 0 {
			if t.Car >= s.CarCount(t.Column(), false) || s.FreightOnly(t.Column()) || !s.BuiltStop(t.Column(), t.Level+s.LobbyRow()) || !s.BuiltStop(t.Column(), t.Destination) || t.EntryTicks != 0 || t.Destination == t.Level+s.LobbyRow() {
				return false
			}
		}
		if t.Riding {
			col := t.Column()
			aboard[col][t.Car]++
			if t.Wait != 0 || aboard[col][t.Car] > LiftCapacity || directions[col][t.Car] != 0 && directions[col][t.Car] != direction(t.Level+s.LobbyRow(), t.Destination) {
				return false
			}
			directions[col][t.Car] = direction(t.Level+s.LobbyRow(), t.Destination)
		}
	}
	return true
}
