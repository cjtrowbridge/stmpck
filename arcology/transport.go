package arcology

type ElevatorCar struct {
	Position, FreightPosition int
	Freight                   bool
}

func absDistance(a, b int) int { return max(a-b, b-a) }

// A blueprint builds a continuous module from the lobby to the selected landing.
func (s *Settlement) transportOptions(i int) []Room {
	row, col := i/Cols, i%Cols
	if s.StreetLift && col == FirstCol {
		if s.Rooms[i] == Empty && row != Street && (s.legacyStop(row-1) || s.legacyStop(row+1)) {
			return []Room{Lift}
		}
		return nil
	}
	var opts []Room
	for _, r := range []Room{Stairwell, Lift, FreightShaft} {
		if (r == Lift || r == FreightShaft) && !s.liftAvailable() {
			continue
		}
		if s.Rooms[i] == r {
			continue
		}
		clear := true
		for f := min(row, Street); f <= max(row, Street); f++ {
			j := f*Cols + col
			old := s.Rooms[s.RoomAnchor(j)]
			if old != Empty && old != r && !(f == Street && (old == Lobby || old == LobbySeating)) {
				clear = false
				break
			}
		}
		if clear {
			opts = append(opts, r)
		}
	}
	return opts
}
func (s *Settlement) buildTransport(i int, r Room) {
	col, row := i%Cols, i/Cols
	if r == FreightLift {
		if car := s.Cars[col]; car != nil {
			car.Freight = true
		} else {
			s.Freight = true
		}
		return
	}
	if r == Lift && s.StreetLift && col == FirstCol {
		s.Rooms[i] = Lift
		s.Paid[i] = s.Quote(r)
		return
	}
	if (r == Lift || r == FreightShaft) && s.Cars[col] == nil {
		if s.Cars == nil {
			s.Cars = make(map[int]*ElevatorCar)
		}
		s.Cars[col] = new(ElevatorCar)
	}
	s.expandTo(col, r)
	for f := min(row, Street); f <= max(row, Street); f++ {
		s.Rooms[f*Cols+col] = r
	}
	s.Paid[i] += s.Quote(r)
	s.fillLobby()
}
func (s *Settlement) HasFreight(col int) bool {
	if car := s.Cars[col]; car != nil {
		return car.Freight || s.FreightOnly(col)
	}
	return col == FirstCol && s.Freight
}
func (s *Settlement) FreightOnly(col int) bool {
	return col >= 0 && col < Cols && s.Rooms[Street*Cols+col] == FreightShaft
}
func (s *Settlement) ShaftStop(col, row int) bool {
	return s.BuiltStop(col, row) && (s.ShaftServices[col] == nil || s.ShaftServices[col].Disabled&(1<<row) == 0)
}
func (s *Settlement) BuiltStop(col, row int) bool {
	if row < 0 || row >= Rows || col < 0 || col >= Cols {
		return false
	}
	if s.Cars[col] != nil {
		return s.Rooms[row*Cols+col] == Lift || s.Rooms[row*Cols+col] == FreightShaft
	}
	return col == FirstCol && s.legacyStop(row)
}
func (s *Settlement) LiftStop(row int) bool {
	if s.StreetLift && s.ShaftStop(FirstCol, row) {
		return true
	}
	for col := range s.Cars {
		if s.ShaftStop(col, row) {
			return true
		}
	}
	return false
}
func (s *Settlement) routeShaft(from, to, near int, freight bool) int {
	best := -1
	consider := func(col int) {
		if s.ShaftStop(col, from) && s.ShaftStop(col, to) && (freight && s.HasFreight(col) || !freight && !s.FreightOnly(col)) && (best < 0 || absDistance(col, near) < absDistance(best, near) || absDistance(col, near) == absDistance(best, near) && col < best) {
			best = col
		}
	}
	if s.StreetLift {
		consider(FirstCol)
	}
	for col := range s.Cars {
		consider(col)
	}
	return best
}
func (s *Settlement) StairColumn(from, to, near int) int {
	best := -1
	if s.foundingStairs(from) && s.foundingStairs(to) {
		best = s.StairWest
		if absDistance(near, s.StairEast) < absDistance(near, best) {
			best = s.StairEast
		}
	}
	chosen := -1
	for c := s.West; c <= s.East; c++ {
		if s.Rooms[from*Cols+c] == Stairwell && s.Rooms[to*Cols+c] == Stairwell && (best < 0 || absDistance(near, c) <= absDistance(near, best)) {
			best = c
			chosen = c
		}
	}
	return chosen
}
func shaftColumn(slot int) int {
	if slot == 0 {
		return FirstCol
	}
	return slot - 1
}
func (p Passenger) Column() int { return shaftColumn(p.Shaft) }
func (d Delivery) Column() int  { return shaftColumn(d.Shaft) }
func (s *Settlement) Position(col int, freight bool) int {
	if car := s.Cars[col]; car != nil {
		if freight {
			return car.FreightPosition
		}
		return car.Position
	}
	if freight {
		return s.FreightPosition
	}
	return s.CarPosition
}
func (s *Settlement) Stairs(row int) bool {
	if s.foundingStairs(row) {
		return true
	}
	if row < 0 || row >= Rows {
		return false
	}
	for c := s.West; c <= s.East; c++ {
		if s.Rooms[row*Cols+c] == Stairwell {
			return true
		}
	}
	return false
}

func (s *Settlement) PassengerShaft(from, to, near int) int {
	return s.routeShaft(from, to, near, false)
}
