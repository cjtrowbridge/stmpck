package arcology

import (
	"encoding/json"
	"testing"
)

func TestLiftServesPassengerDemand(t *testing.T) {
	s := New(true)
	s.LiftUnlocked = true
	s.Build(Street*Cols, Lift)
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
	s.LiftUnlocked = true
	s.Build(Street*Cols, Lift)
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

func TestLobbyStairs(t *testing.T) {
	for _, coop := range []bool{true, false} {
		for _, home := range []int{5, 9, 17} {
			s := New(coop)
			before := s.Cash
			if !s.Build(home, Apartment) || s.Cash != before-s.Quote(Apartment) {
				t.Fatal("stair-accessible housing", home)
			}
			if !coop {
				s.Build(7, Franchise)
			}
			s.NextDay()
			for range EntryWalk + 15 {
				s.Tick()
			}
			if s.People[0].Travel.StairTick == 0 {
				t.Fatal("arrival did not take stairs")
			}
			raw, err := json.Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			var resumed Settlement
			if err = json.Unmarshal(raw, &resumed); err != nil || !resumed.Valid() {
				t.Fatal("save on stairs", err)
			}
			for resumed.DayTick < DayTicks/3 {
				resumed.Tick()
			}
			if resumed.People[0].Travel.Level != home/Cols-Street {
				t.Fatal("arrival missed home")
			}
			for resumed.DayTick < DayTicks*3/4 {
				resumed.Tick()
			}
			workLevel := 0
			if !coop {
				workLevel = 7/Cols - Street
			}
			if resumed.People[0].Travel.Level != workLevel || resumed.CarPosition != 0 || !resumed.Valid() {
				t.Fatal("commute missed workplace")
			}
		}
	}
	s := New(true)
	s.Build(9, Apartment)
	s.Build(s.RoofDeckRow()*Cols, Beds)
	s.NextDay()
	for s.DayTick < DayTicks*3/4 {
		s.Tick()
	}
	if s.People[0].Travel.Level != s.RoofDeckRow()-Street || !s.Valid() {
		t.Fatal("roof grower missed garden level")
	}
}

func TestUtilityRoomAndOptionalLift(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		if !s.Valid() || s.Rooms[Street*Cols] != Utility || s.Has(Lift) || s.Build(8, Lift) {
			t.Fatal("invalid founding shell")
		}
		s.NextDay()
		if s.Last.PowerUsed != 3 || s.Last.Power != 0 {
			t.Fatal("founding utility load", s.Last)
		}
		s.LiftUnlocked = true
		cash := s.Cash
		if !s.Build(Street*Cols, Lift) || s.Build(Street*Cols, Lift) || s.Cash != cash-s.Quote(Lift) || !s.Build(8, Lift) || !s.Valid() {
			t.Fatal("install and extend")
		}
		s.NextDay()
		if s.Last.PowerUsed != 5 {
			t.Fatal("lift and landing load", s.Last)
		}
		// The previous release stored its street machinery as the room itself.
		s.Rooms[Street*Cols] = Lift
		s.StreetLift = false
		data, _ := json.Marshal(s)
		var old Settlement
		if err := json.Unmarshal(data, &old); err != nil || !old.Valid() || old.Rooms[12] != Utility || !old.LiftStop(Street) || !old.LiftStop(2) {
			t.Fatal("legacy lift lost", err)
		}
	}
}

func TestLegacyRoofOnLoad(t *testing.T) {
	s := New(true)
	s.Rooms[0], s.Rooms[3] = Beds, Tank
	data, _ := json.Marshal(s)
	var got Settlement
	if err := json.Unmarshal(data, &got); err != nil || got.Rooms[8] != Beds || got.Rooms[11] != Tank || got.Rooms[0] != Empty || !got.Valid() {
		t.Fatal("founding roof migration", err)
	}
}
