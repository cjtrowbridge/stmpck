package arcology

import (
	"encoding/json"
	"testing"
)

func TestLiftServesPassengerDemand(t *testing.T) {
	s := New(true)
	s.LiftUnlocked = true
	s.Build(Founding+6, Lift)
	s.Build(Founding-Cols+6, Lift)
	s.Build(Founding-1, Apartment)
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
	if !s.People[0].Travel.Riding || s.People[0].Travel.Wait != 0 {
		t.Fatal("idle lobby car did not board immediately")
	}
	s.Tick()
	if !s.People[0].Travel.Riding || s.Position(FirstCol+6, false) != -FloorTicks {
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
		if copy.Position(FirstCol+6, false) != -FloorTicks {
			t.Fatal("unrequested movement")
		}
	}
	for copy.DayTick < DayTicks/3+100 {
		copy.Tick()
	}
	if copy.People[0].Travel.Level != -1 {
		t.Fatal("did not reach kitchen shift")
	}
}
func TestLiftBoardsOldestFirst(t *testing.T) {
	s := New(true)
	s.LiftUnlocked = true
	s.Build(Founding+6, Lift)
	s.Build(Founding-Cols+6, Lift)
	for i := 0; i < 10; i++ {
		s.People = append(s.People, Resident{Travel: Passenger{Shaft: FirstCol + 7, Wait: 30 + i, Destination: Street - 1}})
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
		for _, home := range []int{Founding - 1, Founding + 6} {
			s := New(coop)
			before := s.Cash
			if !s.Build(home, Apartment) || s.Cash != before-s.Quote(Apartment) {
				t.Fatal("stair-accessible housing", home)
			}
			if !coop {
				s.Build(Founding+7, Franchise)
				if !s.Has(Franchise) {
					s.Build(Founding+6, Franchise)
				}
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
			workLevel := -1
			if !coop {
				workLevel = -1
			}
			if resumed.People[0].Travel.Level != workLevel || resumed.CarPosition != 0 || !resumed.Valid() {
				t.Fatal("commute missed workplace")
			}
		}
	}
	s := New(true)
	s.Build(Founding-1, Apartment)
	s.Build(s.RoofDeckRow()*Cols+FirstCol, Beds)
	s.NextDay()
	for s.DayTick < DayTicks-1 {
		s.Tick()
	}
	if s.Food == 0 || s.People[0].Delivery.Amount != 0 || !s.Valid() {
		t.Fatal("roof grower missed garden level")
	}
}

func TestUtilityRoomAndOptionalLift(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		if !s.Valid() || s.Rooms[Founding] != Utility || s.Has(Lift) || s.Build(Founding-Cols, Lift) {
			t.Fatal("invalid founding shell")
		}
		s.NextDay()
		if s.Last.PowerUsed != 10 || s.Last.Power != 0 {
			t.Fatal("founding utility load", s.Last)
		}
		s.LiftUnlocked = true
		cash := s.Cash
		if s.Build(Founding, Lift) || !s.Build(Founding+6, Lift) || s.Build(Founding+6, Lift) || s.Cash != cash-s.Quote(Lift) || !s.Build(Founding-Cols+6, Lift) || !s.Valid() {
			t.Fatal("install and extend")
		}
		s.NextDay()
		if s.Last.PowerUsed != 13 {
			t.Fatal("lift and landing load", s.Last)
		}
		// The previous release stored its street machinery as the room itself.
		s.StairEast = 0
		s.Rooms[Founding] = Lift
		s.StreetLift = false
		data, _ := json.Marshal(s)
		var old Settlement
		if err := json.Unmarshal(data, &old); err != nil || !old.Valid() || old.Rooms[Founding] != Utility || !old.LiftStop(Street) || !old.LiftStop(2) {
			t.Fatal("legacy lift lost", err)
		}
	}
}

func TestLegacyRoofOnLoad(t *testing.T) {
	var rooms [20]Room
	rooms[0], rooms[3], rooms[12], rooms[13], rooms[14] = Beds, Tank, Utility, Center, Kitchen
	data, _ := json.Marshal(map[string]any{"Rooms": rooms, "Cash": 12345, "Coop": true, "BudgetVersion": 1})
	var got Settlement
	if err := json.Unmarshal(data, &got); err != nil || got.Rooms[Founding-Cols] != Beds || got.Rooms[Founding-Cols+3] != Tank || !got.Valid() {
		t.Fatal("legacy founding roof", err)
	}
}

func TestIndependentShaftsAndFixedStairs(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	west, east := FirstCol-1, FirstCol+6
	if !s.Build((Street-1)*Cols+west, Lift) || !s.Build((Street-1)*Cols+east, Lift) || s.Build(Founding, Lift) {
		t.Fatal("independent shafts require clear bays")
	}
	if !s.Build((Street-2)*Cols+west-1, Stairwell) || !s.Build((Street-1)*Cols+east+1, Apartment) || !s.Build((Street-1)*Cols+west-2, Apartment) {
		t.Fatal("expansion")
	}
	if s.StairWest != FirstCol || s.StairEast != FirstCol+5 || s.StairColumn(Street, Street-2, west-2) != west-1 {
		t.Fatal("stairs shifted or failed to serve new wing")
	}
	for _, home := range []int{west - 2, east + 1} {
		p := Resident{Home: (Street-1)*Cols + home}
		s.request(&p, Street-1)
		s.People = append(s.People, p)
	}
	if s.People[0].Travel.Column() != west || s.People[1].Travel.Column() != east {
		t.Fatal("wrong queues")
	}
	for range 2 {
		s.tickLift()
	}
	if !s.People[0].Travel.Riding || !s.People[1].Travel.Riding || s.Position(west, false) >= 0 || s.Position(east, false) >= 0 {
		t.Fatal("independent cars failed to board")
	}
	if s.Build((Street-1)*Cols+east, FreightLift) || s.HasFreight(west) || s.HasFreight(east) {
		t.Fatal("freight assignment")
	}
	raw, _ := json.Marshal(s)
	var resumed Settlement
	if err := json.Unmarshal(raw, &resumed); err != nil || !resumed.Valid() || resumed.Position(east, false) != s.Position(east, false) {
		t.Fatal("multiple shaft save", err)
	}
}
