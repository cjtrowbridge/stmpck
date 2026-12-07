package arcology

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
	if i < 0 || i >= Cells {
		return nil
	}
	old := s.Rooms[i]
	if old == Empty {
		return nil
	}
	if old == Lobby {
		return []Room{LobbySeating}
	}
	if old == LobbySeating {
		return []Room{Lobby}
	}
	copy := *s
	copy.Rooms[i] = Empty
	opts := copy.Options(i)
	result := []Room{Empty}
	for _, r := range opts {
		if r != old && r != Lift && r != FreightLift {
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
		cents := s.CreditCents + s.RefundCents(i)
		credit := s.Refund(i) + cents/100
		if s.Cash+credit < cost {
			return false
		}
		if s.Rooms[i] == Apartment {
			// Move households to available homes, then count the displaced residents.
			var used [Cells]int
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
						if j != i && h == Apartment && used[j] < 24 {
							p.Home = j
							used[j]++
							break
						}
					}
					if p.Home < 0 {
						s.Last.Departures++
						s.RoofStock += p.Delivery.Amount
						continue
					}
				}
				staying = append(staying, p)
			}
			s.People = staying
		}
		s.Cash += credit - cost
		s.CreditCents = cents % 100
		if s.Rooms[i] == Lift {
			s.retireShaft()
		}
		// A replacement can change the eastern bay of a two-bay room too.
		if wideRoom(r) {
			s.raiseGarden(i + 1)
			s.East = max(s.East, i%Cols+1)
			s.fillLobby()
		}
		old := s.Rooms[i]
		s.Rooms[i], s.Paid[i] = r, cost
		span := 1
		if wideRoom(old) || wideRoom(r) {
			span = 2
		}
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
