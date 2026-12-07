package arcology

import (
	"encoding/json"
	"testing"
)

func TestLiftServesPassengerDemand(t *testing.T) {
	s := New(true)
	s.Build(8, Lift)
	s.Build(9, Apartment)
	for range DayTicks - 1 {
		s.Tick()
		if s.CarPosition != 0 {
			t.Fatal("empty car moved")
		}
	}
	s.Tick()
	for range EntryWalk {
		s.Tick()
	}
	if s.People[0].Travel.Wait != 1 {
		t.Fatal("arrival did not join line")
	}
	for range 40 {
		s.Tick()
	}
	if !s.People[0].Travel.Riding || s.CarPosition >= 0 {
		t.Fatal("arrival did not board")
	}
	data, _ := json.Marshal(s)
	var copy Settlement
	if err := json.Unmarshal(data, &copy); err != nil || !copy.Valid() {
		t.Fatal("in-flight save", err)
	}
	for range FloorTicks {
		copy.Tick()
	}
	if copy.People[0].Travel.Level != -1 || copy.People[0].Travel.Riding {
		t.Fatal("did not reach apartment")
	}
	for range 30 {
		copy.Tick()
		if copy.CarPosition != -FloorTicks {
			t.Fatal("unrequested movement")
		}
	}
	for copy.DayTick < DayTicks/3+100 {
		copy.Tick()
	}
	if copy.People[0].Travel.Level != 0 {
		t.Fatal("did not reach kitchen shift")
	}
}
func TestLiftBoardsOldestFirst(t *testing.T) {
	s := New(true)
	s.Build(8, Lift)
	for i := 0; i < 6; i++ {
		s.People = append(s.People, Resident{Travel: Passenger{Wait: 30 + i, Destination: 2}})
	}
	s.tickLift()
	for i, p := range s.People {
		if p.Travel.Riding != (i >= 2) {
			t.Fatal("queue order", i)
		}
	}
	for range 4 * FloorTicks {
		s.tickLift()
	}
	for _, p := range s.People {
		if p.Travel.Level != -1 || p.Travel.Riding || p.Travel.Wait > 0 {
			t.Fatal("waiting rider stranded")
		}
	}
}
