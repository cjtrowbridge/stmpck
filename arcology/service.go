package arcology

const MaxCars = 10
const ExtraCarCost = 60_000

type ShaftService struct {
	Disabled           uint8
	DeepDisabled       map[int]bool `json:",omitempty"`
	Passenger, Freight []int        // Positions of cars added after the original car.
}

func (s *Settlement) service(col int) *ShaftService {
	if s.ShaftServices == nil {
		s.ShaftServices = make(map[int]*ShaftService)
	}
	if s.ShaftServices[col] == nil {
		s.ShaftServices[col] = new(ShaftService)
	}
	return s.ShaftServices[col]
}
func (s *Settlement) CarCount(col int, freight bool) int {
	if freight && !s.HasFreight(col) || !freight && s.FreightOnly(col) || !s.BuiltStop(col, s.LobbyRow()) {
		return 0
	}
	v := s.ShaftServices[col]
	if v == nil {
		return 1
	}
	if freight {
		return 1 + len(v.Freight)
	}
	return 1 + len(v.Passenger)
}
func (s *Settlement) AddCar(col int, freight bool) bool {
	n := s.CarCount(col, freight)
	if n == 0 || n >= MaxCars || !s.commitProject(ExtraCarCost) {
		return false
	}
	s.accounts().Construction += cents(ExtraCarCost)
	v := s.service(col)
	if freight {
		v.Freight = append(v.Freight, 0)
	} else {
		v.Passenger = append(v.Passenger, 0)
	}
	return true
}
func (s *Settlement) carPosition(col int, freight bool, car int) *int {
	if car > 0 {
		v := s.ShaftServices[col]
		if freight {
			return &v.Freight[car-1]
		}
		return &v.Passenger[car-1]
	}
	if v := s.Cars[col]; v != nil {
		if freight {
			return &v.FreightPosition
		}
		return &v.Position
	}
	if freight {
		return &s.FreightPosition
	}
	return &s.CarPosition
}
func (s *Settlement) CarPositionAt(col int, freight bool, car int) int {
	if car < 0 || car >= s.CarCount(col, freight) {
		return 0
	}
	return *s.carPosition(col, freight, car)
}

// Finish boarded trips. Waiting passengers reconsider their route on the next tick.
func (s *Settlement) ToggleStop(col, row int) bool {
	if !s.BuiltStop(col, row) {
		return false
	}
	v := s.service(col)
	if row < 8 {
		v.Disabled ^= 1 << row
	} else if v.DeepDisabled[row] {
		delete(v.DeepDisabled, row)
	} else {
		if v.DeepDisabled == nil {
			v.DeepDisabled = make(map[int]bool)
		}
		v.DeepDisabled[row] = true
	}
	if !s.ShaftStop(col, row) {
		for i := range s.People {
			t := &s.People[i].Travel
			if t.Wait > 0 && t.Column() == col && (t.Level+s.LobbyRow() == row || t.Destination == row) {
				t.Wait = 0
			}
		}
	} else if !s.FreightOnly(col) {
		s.BalanceLiftQueues()
	}
	return true
}
func (s *Settlement) IsGarage(i int) bool {
	return i >= 0 && i < len(s.Rooms) && i/Cols == s.LobbyRow() && (s.Rooms[i] == Lobby || s.Rooms[i] == LobbySeating) && s.GarageBays&(1<<(i%Cols)) != 0
}
func (s *Settlement) ToggleGarage(i int) bool {
	if i < 0 || i >= len(s.Rooms) || i/Cols != s.LobbyRow() || (s.Rooms[i] != Lobby && s.Rooms[i] != LobbySeating) {
		return false
	}
	s.GarageBays ^= 1 << (i % Cols)
	return true
}
func (s *Settlement) validServices() bool {
	for col, v := range s.ShaftServices {
		if v == nil || !s.BuiltStop(col, s.LobbyRow()) || len(v.Passenger) >= MaxCars || len(v.Freight) >= MaxCars {
			return false
		}
		for _, cars := range [][]int{v.Passenger, v.Freight} {
			for _, p := range cars {
				if p < -s.LobbyRow()*FloorTicks || p > (s.Floors()-s.LobbyRow()-1)*FloorTicks || !s.BuiltStop(col, s.LobbyRow()+p/FloorTicks) {
					return false
				}
			}
		}
	}
	return true
}
