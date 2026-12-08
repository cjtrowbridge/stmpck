package arcology

import (
	"slices"
	"testing"
)

// Release one morning cohort simultaneously at four landings in both directions.
func TestPassengerRush(t *testing.T) {
	lastP90 := 10000
	for _, fleet := range []int{1, 4, 40} {
		s := New(true)
		s.LiftUnlocked = true
		s.Cash = 100_000_000
		first := FirstCol + 6
		shafts := min(4, fleet)
		for col := first; col < first+shafts; col++ {
			if !s.Build(col, Lift) {
				t.Fatal("shaft", col)
			}
			for n := 1; n < fleet/shafts; n++ {
				if !s.AddCar(col, false) {
					t.Fatal("extra car")
				}
			}
		}
		for i := range 160 {
			from := Street - i%4
			to := 0
			if i%4 >= 2 {
				to = Street
			}
			s.People = append(s.People, Resident{Home: to*Cols + FirstCol, Travel: Passenger{Level: from - Street, OriginBay: first + 1}})
			s.request(&s.People[i], to)
		}
		var waits []int
		for tick := 0; tick < 10_000; tick++ {
			var waiting [160]bool
			for i, p := range s.People {
				waiting[i] = p.Travel.Wait > 0
			}
			s.tickLift()
			done := true
			for i, p := range s.People {
				if waiting[i] && p.Travel.Riding {
					waits = append(waits, tick)
				}
				if p.Travel.Level+Street != p.Home/Cols {
					done = false
				}
			}
			if done {
				slices.Sort(waits)
				if len(waits) != 160 {
					t.Fatal("missed rider", len(waits))
				}
				if waits[143] >= lastP90 || fleet == 40 && tick > 15 {
					t.Fatal("rush failed to clear", fleet, tick, waits[143])
				}
				lastP90 = waits[143]
				t.Logf("%d cars: median %d, p90 %d, last arrival %d ticks", fleet, waits[79], waits[143], tick)
				break
			}
			if tick == 9999 {
				t.Fatal("stranded", fleet)
			}
		}
	}
}

// Older saves can have cars partway between floors and waiting riders assigned
// to a car in the neighboring shaft. Only the boarded rider owns a seat.
func TestPassingPassengerCarFromOlderSave(t *testing.T) {
	s := New(true)
	s.LiftUnlocked = true
	col := FirstCol + 6
	if !s.Build((Street-2)*Cols+col, Lift) || !s.Build((Street-2)*Cols+col+1, Lift) {
		t.Fatal("bank")
	}
	s.Cars[col].Position = -FloorTicks + 1
	s.Cars[col+1].Position = -2 * FloorTicks
	home := (Street-2)*Cols + FirstCol
	s.People = []Resident{
		{Home: home, Travel: Passenger{Shaft: col + 1, Riding: true, Destination: Street - 2}},
		{Home: home, Travel: Passenger{Shaft: col + 2, Level: -1, Wait: 20, Destination: Street - 2}},
	}
	s.tickLift()
	if s.Cars[col].Position != -FloorTicks {
		t.Fatal("skipped landing")
	}
	p := s.People[1].Travel
	if !p.Riding || p.Column() != col || p.Car != 0 {
		t.Fatal("passing car left a rider", p)
	}
	s.tickLift()
	s.tickLift()
	for _, p := range s.People {
		if p.Travel.Riding || p.Travel.Level != -2 {
			t.Fatal("missed destination")
		}
	}
}

func TestTwentyFloorPassengerTrip(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	s.Cash = 150_000_000
	col := s.East + 1
	for level := 1; level <= 20; level++ {
		s.ExpandSky()
		if !s.Build((s.LobbyRow()-level)*Cols+col, Lift) {
			t.Fatal("extend shaft", level)
		}
	}
	dest := s.LobbyRow() - 20
	s.People = []Resident{{Home: dest*Cols + col - 1, Travel: Passenger{Shaft: col + 1, Riding: true, Destination: dest}}}
	for tick := 1; tick <= 10; tick++ {
		s.tickLift()
		if pos := s.CarPositionAt(col, false, 0); pos != -2*tick*FloorTicks {
			t.Fatalf("tick %d: position %d", tick, pos)
		}
	}
	s.tickLift()
	if p := s.People[0].Travel; p.Level != -20 || p.Riding {
		t.Fatal("missed twentieth floor", p)
	}
}
