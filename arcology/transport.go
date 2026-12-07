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
		if s.Rooms[i] == Empty && row != s.LobbyRow() && (s.legacyStop(row-1) || s.legacyStop(row+1)) {
			return []Room{Lift}
		}
		return nil
	}
	var opts []Room
	for _, r := range []Room{Stairwell, Lift, FreightShaft} {
		if (r == Lift || r == FreightShaft) && !s.liftAvailable() && !(s.Cars[col] != nil && s.BuiltStop(col, s.LobbyRow()) && row >= s.LobbyRow()-2) {
			continue
		}
		if r == Lift || r == FreightShaft {
			// The hoist occupies the bay immediately above the highest landing.
			landing := min(row, s.LobbyRow())
			if landing < s.TopLanding(col) && landing > 0 && s.Rooms[s.RoomAnchor((landing-1)*Cols+col)] != Empty {
				continue
			}
		}
		if s.Rooms[i] == r {
			continue
		}
		clear := true
		for f := min(row, s.LobbyRow()); f <= max(row, s.LobbyRow()); f++ {
			j := f*Cols + col
			old := s.Rooms[s.RoomAnchor(j)]
			if old != Empty && old != r && !(f == s.LobbyRow() && (old == Lobby || old == LobbySeating)) {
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
	top, bottom := min(row, s.LobbyRow()), max(row, s.LobbyRow())

	for f := top; f <= bottom; f++ {
		s.Rooms[f*Cols+col] = r
	}
	if r == Stairwell {
		s.completeStair(col)
	}
	s.Paid[i] += s.Quote(r)
	s.fillLobby()
}

// Provide the same opening landing range wherever the adjacent bays are clear.
func (s *Settlement) completeStair(col int) {
	top, bottom, ok := s.StairSpan(col)
	if !ok {
		return
	}
	for top > s.LobbyRow()-2 && s.clearForStairs(top-1, col) {
		top--
		s.Rooms[top*Cols+col] = Stairwell
	}
	for bottom < s.BasementBottom(col) && s.clearForStairs(bottom+1, col) {
		bottom++
		s.Rooms[bottom*Cols+col] = Stairwell
	}
}
func (s *Settlement) UpgradeStairs() {
	if s.FullStairwells {
		return
	}
	for col := s.West; col <= s.East; col++ {
		s.completeStair(col)
	}
	s.FullStairwells = true
}
func (s *Settlement) HasFreight(col int) bool {
	return s.FreightOnly(col)
}
func (s *Settlement) FreightOnly(col int) bool {
	return col >= 0 && col < Cols && s.Rooms[s.LobbyRow()*Cols+col] == FreightShaft
}
func (s *Settlement) ShaftStop(col, row int) bool {
	return s.BuiltStop(col, row) && (s.ShaftServices[col] == nil || (s.ShaftServices[col].Disabled&(1<<row) == 0 && !s.ShaftServices[col].DeepDisabled[row]))
}
func (s *Settlement) BuiltStop(col, row int) bool {
	if row < 0 || row >= s.Floors() || col < 0 || col >= Cols {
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

func (s *Settlement) clearForStairs(row, col int) bool {
	i := row*Cols + col
	r := s.Rooms[s.RoomAnchor(i)]
	return (r == Empty || r == Stairwell) && !s.MachineryAt(col, row)
}

// StairSpan returns the continuous player-built stairwell connected to the lobby.
func (s *Settlement) StairSpan(col int) (top, bottom int, ok bool) {
	if col < 0 || col >= Cols || s.Rooms[s.LobbyRow()*Cols+col] != Stairwell {
		return 0, 0, false
	}
	top, bottom = s.LobbyRow(), s.LobbyRow()
	for top > 0 && s.Rooms[(top-1)*Cols+col] == Stairwell {
		top--
	}
	for bottom+1 < s.Floors() && s.Rooms[(bottom+1)*Cols+col] == Stairwell {
		bottom++
	}
	return top, bottom, true
}
func (s *Settlement) stairRoute(from, to, near int) (int, bool) {
	lo, hi := min(from, to), max(from, to)
	distance := Cols + 1
	chosen := -1
	for side, col := range []int{s.StairWest, s.StairEast} {
		if s.FoundingStairTop(side) <= lo && hi <= s.BasementBottom(col) {
			distance = min(distance, absDistance(near, col))
		}
	}
	for col := s.West; col <= s.East; col++ {
		if absDistance(near, col) > distance {
			continue
		}
		top, bottom, ok := s.StairSpan(col)
		if ok && top <= lo && hi <= bottom {
			chosen = col
			distance = absDistance(near, col)
		}
	}
	return chosen, distance <= Cols
}
func (s *Settlement) StairColumn(from, to, near int) int {
	col, _ := s.stairRoute(from, to, near)
	return col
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
	if row < 0 || row >= s.Floors() {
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

// TopLanding is the highest served shaft segment, including disabled stops.
func (s *Settlement) TopLanding(col int) int {
	if col < 0 || col >= Cols || (s.Cars[col] == nil && !(s.StreetLift && col == FirstCol)) {
		return s.LobbyRow() + 1
	}
	for row := 0; row <= s.LobbyRow(); row++ {
		if s.BuiltStop(col, row) {
			return row
		}
	}
	return s.LobbyRow() + 1
}

// Existing buildings can have occupied bays directly over an older shaft.
// Keep their landings and modules; house the winch in the first clear bay above.
func (s *Settlement) MachineryRow(col int) int {
	top := s.TopLanding(col)
	if top > s.LobbyRow() {
		return s.LobbyRow() + 1
	}
	for row := top - 1; row >= 0; row-- {
		if s.Rooms[s.RoomAnchor(row*Cols+col)] == Empty {
			return row
		}
	}
	return -1
}
func (s *Settlement) MachineryAt(col, row int) bool {
	return row >= -1 && row < s.LobbyRow() && s.MachineryRow(col) == row
}
func (s *Settlement) FoundingStairTop(side int) int {
	col := s.StairWest
	if side == 1 {
		col = s.StairEast
	}
	return max(0, min(s.LobbyRow()-s.StairRise[side], max(s.LobbyRow()-max(2, s.LegacyStairLevels), s.RoofDeckAt(col))))
}
func (s *Settlement) CanRaiseFoundingStair(side, top int) bool {
	return side >= 0 && side < 2 && top > 0 && top == s.FoundingStairTop(side) && (top > s.LobbyRow()-3 || s.liftAvailable())
}
func (s *Settlement) RaiseFoundingStair(side, top int) bool {
	if !s.CanRaiseFoundingStair(side, top) || !s.commitProject(s.Quote(Stairwell)) {
		return false
	}
	s.StairRise[side] = s.LobbyRow() - top + 1
	s.accounts().Construction += cents(s.Quote(Stairwell))
	return true
}
