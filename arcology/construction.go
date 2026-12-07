package arcology

import "slices"

// The last row is open ground for normal construction, just below the shell.
func (s *Settlement) Floors() int { return len(s.Rooms)/Cols - 1 }

func (s *Settlement) BasementBottom(col int) int { return Rows - 1 + s.BasementDepth[col] }

func (s *Settlement) appendGround() {
	s.Rooms = append(s.Rooms, make([]Room, Cols)...)
	s.Paid = append(s.Paid, make([]int, Cols)...)
	s.GardenPower = append(s.GardenPower, make([]uint8, Cols)...)
}

func (s *Settlement) extendBasement(i int, r Room) {
	row, col := i/Cols, i%Cols
	if row < Rows {
		return
	}
	if row == s.Floors() {
		s.appendGround()
	}
	last := col + r.Width() - 1
	stair := s.StairWest
	if absDistance(last, s.StairEast) < absDistance(col, stair) {
		stair = s.StairEast
	}
	addedBottom := -1
	for c := s.West; c <= s.East; c++ {
		if c >= col && c <= last || absDistance(c, col) >= absDistance(stair, col) {
			continue
		}
		_, bottom, ok := s.StairSpan(c)
		if !ok {
			continue
		}
		clear := true
		for level := bottom + 1; level <= row; level++ {
			if !s.clearForStairs(level, c) {
				clear = false
				break
			}
		}
		if clear {
			stair = c
			addedBottom = bottom
		}
	}
	if addedBottom >= 0 {
		for level := addedBottom + 1; level <= row; level++ {
			s.Rooms[level*Cols+stair] = Stairwell
		}
	}
	for c := min(col, stair); c <= max(last, stair); c++ {
		s.BasementDepth[c] = max(s.BasementDepth[c], row-Rows+1)
	}
}

func (s *Settlement) fillLobby() {
	for col := s.West; col <= s.East; col++ {
		i := Street*Cols + col
		if s.Rooms[i] == Empty {
			s.Rooms[i] = Lobby
		}
	}
}
func (s *Settlement) RefundCents(i int) int { return (s.Paid[i] % 4) * 75 % 100 }
func (s *Settlement) Refund(i int) int      { return s.Paid[i]/4*3 + (s.Paid[i]%4)*3/4 }

// Preview options without changing the settlement or its residents.
func (s *Settlement) Replacements(i int) []Room {
	if i < 0 || i >= len(s.Rooms) {
		return nil
	}
	old := s.Rooms[i]
	if old == Empty || old == Lift || old == FreightShaft || old == Stairwell {
		return nil
	}
	if old == Lobby {
		return []Room{LobbySeating}
	}
	if old == LobbySeating {
		return []Room{Lobby}
	}
	copy := *s
	copy.Rooms = slices.Clone(s.Rooms)
	copy.Rooms[i] = Empty
	opts := copy.Options(i)
	result := []Room{Empty}
	household := 0
	if old.Housing() {
		for _, p := range s.People {
			if p.Home == i {
				household++
			}
		}
	}
	for _, r := range opts {
		if r.Housing() && household > r.Places() {
			continue
		}
		if r != old && r != Lift && r != FreightLift && r != FreightShaft && r != Stairwell {
			result = append(result, r)
		}
	}
	return result
}
func (s *Settlement) Replace(i int, r Room) bool {
	for _, opt := range s.Replacements(i) {
		if opt != r {
			continue
		}
		cost := s.Quote(r)
		creditCents := s.CreditCents + s.RefundCents(i)
		credit := s.Refund(i) + creditCents/100
		if s.Cash+credit < cost {
			return false
		}
		if s.Rooms[i].Housing() && !r.Housing() {
			// Move households to available homes, then count the displaced residents.
			used := make([]int, len(s.Rooms))
			for _, p := range s.People {
				if p.Home != i {
					used[p.Home]++
				}
			}
			staying := s.People[:0]
			for _, p := range s.People {
				if p.Home == i {
					p.Home = -1
					for j, h := range s.Rooms {
						if j != i && h.Housing() && used[j] < h.Places() {
							p.Home = j
							used[j]++
							break
						}
					}
					if p.Home < 0 {
						s.Last.Departures++
						s.accounts().Departures++
						s.RoofStock += p.Delivery.Amount
						continue
					}
				}
				staying = append(staying, p)
			}
			s.People = staying
		}
		m := s.accounts()
		m.Construction += cents(cost)
		m.Refunds += cents(s.Refund(i)) + int64(s.RefundCents(i))
		s.Cash += credit - cost
		s.CreditCents = creditCents % 100
		if s.Rooms[i] == Lift {
			s.retireShaft()
		}
		if r != Empty {
			s.extendBasement(i, r)
		}
		s.connectRoof(i, r)
		// A replacement can change the eastern bay of a two-bay room too.
		for j := 1; j < r.Width(); j++ {
			s.raiseGarden(i + j)
		}
		s.expandTo(i%Cols, r)
		s.fillLobby()
		old := s.Rooms[i]
		if old == Well {
			s.AutoRedrill = false
		}
		delete(s.Patrons, i)
		if old.LeisureReward() > 0 {
			for n := range s.People {
				p := &s.People[n]
				if p.VisitBay == i+1 {
					p.VisitBay = 0
					p.Admitted = false
				}
			}
		}
		s.GardenPower[i] = 0
		installed := r
		if r == SolarGarden {
			installed = Beds
			s.GardenPower[i] = 3
		}
		s.Rooms[i], s.Paid[i] = installed, cost
		span := max(old.Width(), r.Width())
		for col := i % Cols; col < min(Cols, i%Cols+span); col++ {
			deck := s.RoofDeckAt(col)
			if deck < 0 || deck >= i/Cols || s.Rooms[deck*Cols+col] != Beds {
				continue
			}
			s.Rooms[deck*Cols+col] = Empty
			next := s.RoofDeckAt(col)
			s.Rooms[deck*Cols+col] = Beds
			s.moveGarden(col, deck, next)
		}
		if r == Well {
			s.WellDepth = s.Table() + 3
		}
		return true
	}
	return false
}
func (s *Settlement) retireShaft() {
	// Disconnected stops remain installed. Bring the car and passengers to the lobby.
	s.CarPosition, s.FreightPosition = 0, 0
	for i := range s.People {
		t := &s.People[i].Travel
		if t.Riding || t.Wait > 0 {
			*t = Passenger{}
		}
	}
}

// connectRoof runs before fitting the room, while outdoor installations still
// identify the old deck. Ties choose west. Existing rooms stay fitted.
func (s *Settlement) connectRoof(i int, r Room) {
	row, col := i/Cols, i%Cols
	if row >= Street || col < s.West || col > s.East || row > s.RoofDeckAt(col) || r == Empty || r == Tank || r == Beds || r == SolarGarden || r == FreightLift {
		return
	}
	last := col + r.Width() - 1
	side := 0
	anchor := s.StairWest
	if absDistance(last, s.StairEast) < absDistance(col, s.StairWest) {
		side = 1
		anchor = s.StairEast
	}
	start, end := min(anchor, col), max(anchor+1, last+1)
	for c := s.West; c <= s.East; c++ {
		if (c < col || c > last) && s.Rooms[Street*Cols+c] == Stairwell && absDistance(c, col) < absDistance(anchor, col) {
			clear := true
			for level := max(0, row-1); level < Street; level++ {
				if !s.clearForStairs(level, c) {
					clear = false
					break
				}
			}
			if clear {
				anchor = c
				side = -1
				start, end = min(c, col), max(c+1, last+1)
			}
		}
	}
	for c := start; c < end; c++ {
		if c >= col && c <= last {
			continue
		}
		s.raiseGarden(row*Cols + c)
		s.AccessFloors[c] = max(s.AccessFloors[c], Street-row)
	}
	if side < 0 {
		for level := max(0, row-1); level < Street; level++ {
			s.Rooms[level*Cols+anchor] = Stairwell
		}
		return
	}
	s.StairRise[side] = max(s.StairRise[side], min(Street, Street-row+1))
}

func (s *Settlement) expandTo(col int, r Room) {
	last := col + r.Width() - 1
	s.West = min(s.West, col)
	s.East = max(s.East, last)
}
