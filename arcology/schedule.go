package arcology

type WorkShift uint8

const (
	OffShift WorkShift = iota
	DayShift
)
const (
	hour       = DayTicks / 24
	shiftStart = 8 * hour
	shiftEnd   = 16 * hour
	bedtime    = 22 * hour
)

func (r Room) Places() int {
	if r == Hostel {
		return 40
	}
	if r.Housing() {
		return ApartmentPlaces * r.Width()
	}
	return 0
}
func (r Room) LeisureReward() int {
	switch r {
	case Library, Cafe:
		return 1
	case Pub, Theater:
		return 2
	}
	return 0
}
func (r Room) TenantJobs() int {
	switch r {
	case ArtistStudio:
		return 5
	case Office:
		return 10
	}
	return 0
}
func (r Room) EntryFee() int {
	switch r {
	case Cafe:
		return 3
	case Pub:
		return 8
	case Theater:
		return 12
	}
	return 0
}
func (s *Settlement) Sleeping() bool { return s.DayTick >= bedtime || s.DayTick < 6*hour }
func (s *Settlement) DeliveryActive(p *Resident) bool {
	return p.Delivery.Amount > 0 && (p.Delivery.Stage != ToGarden || (s.DayTick >= shiftStart && s.DayTick < shiftEnd))
}
func returnTicks(home, venue int) int {
	floors := home/Cols - venue/Cols
	return max(floors, -floors)*StairFloorTicks + hour/4
}

// Destination is shared by the commute, inspection and occupied-room art.
func (s *Settlement) Destination(p *Resident) int {
	if p.Shift == DayShift && s.DayTick >= 6*hour && s.DayTick < shiftEnd {
		job := s.Workplace(p)
		floors := job/Cols - p.Home/Cols
		commute := min(2*hour, max(floors, -floors)*StairFloorTicks)
		if s.DayTick >= shiftStart-commute {
			return job
		}
	}
	if p.VisitBay > 0 && s.DayTick >= shiftEnd {
		i := p.VisitBay - 1
		if s.Rooms[i].LeisureReward() > 0 && s.DayTick < bedtime-returnTicks(p.Home, i) {
			return i
		}
	}
	return p.Home
}
func (s *Settlement) planVisits() {
	var venues []int
	for i, r := range s.Rooms {
		if r.LeisureReward() > 0 {
			venues = append(venues, i)
		}
	}
	if len(venues) == 0 {
		return
	}
	for n := range s.People {
		p := &s.People[n]

		for j := range venues {
			i := venues[(max(0, p.ID)%len(venues)+s.Day%len(venues)+j)%len(venues)]
			out := returnTicks((s.LobbyRow()+p.Travel.Level)*Cols, i)
			back := returnTicks(p.Home, i)
			fee := s.Rooms[i].EntryFee()
			if shiftEnd+out+hour/2+back > bedtime || fee > 0 && (p.Shift != DayShift || p.Hungry != 0 || p.Cash < fee+p.Rent+p.Meal) {
				continue
			}
			row := p.Travel.Level + s.LobbyRow()
			if row != i/Cols && !(s.Stairs(row) && s.Stairs(i/Cols) || s.LiftStop(row) && s.LiftStop(i/Cols)) {
				continue
			}
			p.VisitBay = i + 1
			break
		}
	}
}
func (r Room) ServesPatrons() bool { return r.LeisureReward() > 0 || r == Kitchen || r == Franchise }

func (s *Settlement) countPatron(i int) {
	if s.Patrons == nil {
		s.Patrons = make(map[int]uint64)
	}
	s.Patrons[i]++
}

func (s *Settlement) admit(p *Resident, i int) {
	if p.Admitted {
		return
	}
	fee := s.Rooms[i].EntryFee()
	reward := s.Rooms[i].LeisureReward()
	if reward == 0 || fee > 0 && p.Cash < fee+p.Rent+p.Meal {
		p.VisitBay = 0
		return
	}
	p.Cash -= fee
	p.MonthlyLeisurePoints += reward
	p.MonthlyLeisure += fee
	p.Admitted = true
	s.countPatron(i)
	if fee == 0 {
		return
	}
	if s.Coop {
		s.Cash += fee
		s.accounts().Admissions += cents(fee)
	} else {
		s.LeisureCoopCash += fee
	}
}
