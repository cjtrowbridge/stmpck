package arcology

import (
	"encoding/json"
	"testing"
)

func TestFleetStopsAndApproach(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	col := FirstCol + 6
	bay := (Street-2)*Cols + col
	if !s.Build(bay, Lift) || !s.Build(bay+1, FreightShaft) || !s.AddCar(col, false) || !s.AddCar(col+1, true) {
		t.Fatal("install passenger and freight fleets")
	}
	if s.PassengerShaft(Street, Street-2, col+1) != col || s.routeShaft(Street, Street-2, col, true) != col+1 {
		t.Fatal("mixed shaft roles")
	}
	s.Build(Founding-1, Apartment)
	for _, origin := range []int{col - 1, col + 1} {
		s.People = append(s.People, Resident{Home: Founding - 1, Travel: Passenger{OriginBay: origin + 1}})
		s.request(&s.People[len(s.People)-1], Street-2)
	}
	if s.People[0].Travel.Approach != -1 || s.People[1].Travel.Approach != 1 || s.People[0].Travel.Car == s.People[1].Travel.Car {
		t.Fatal("approach or car assignment")
	}
	for range 40 {
		s.tickLift()
	}
	if s.CarPositionAt(col, false, 0) >= 0 || s.CarPositionAt(col, false, 1) >= 0 {
		t.Fatal("both cars should move")
	}
	s.ToggleStop(col, Street-2)
	if s.ShaftStop(col, Street-2) || !s.ShaftStop(col+1, Street-2) {
		t.Fatal("independent stops")
	}
	raw, _ := json.Marshal(s)
	var resumed Settlement
	if json.Unmarshal(raw, &resumed) != nil || !resumed.Valid() || resumed.ShaftStop(col, Street-2) {
		t.Fatal("save during committed trip")
	}
	if !resumed.ToggleStop(col, Street-2) || !resumed.ShaftStop(col, Street-2) {
		t.Fatal("restore stop")
	}
}
func TestParallelFreightAndGarage(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	col := FirstCol + 6
	garden := Founding - Cols
	outlet := Founding + 2
	if !s.Build(garden, Beds) || !s.Build(garden+6, FreightShaft) || !s.AddCar(col, true) {
		t.Fatal("freight setup")
	}
	for range 2 {
		s.People = append(s.People, Resident{Travel: Passenger{Level: -2}, Delivery: Delivery{Shaft: col + 1, Garden: garden, Outlet: outlet, Amount: 5, Stage: InTransit, Freight: true, Elevator: true}})
	}
	for range FloorTicks*2 + 1 {
		s.tickDeliveries()
	}
	if s.People[0].Delivery.Car == s.People[1].Delivery.Car || s.People[0].Delivery.Walk != 1 || s.People[1].Delivery.Walk != 1 {
		t.Fatal("simultaneous pickup", s.People)
	}
	s.ToggleStop(col, Street-1)
	for range FloorTicks + WalkTicks + 3 {
		s.tickDeliveries()
	}
	if s.Food != 10 {
		t.Fatal("in-flight cargo lost", s.Food)
	}
	lobby := Street*Cols + FirstCol
	cash := s.Cash
	if !s.IsGarage(lobby) || !s.ToggleGarage(lobby) || s.IsGarage(lobby) || !s.ToggleGarage(lobby) || s.Cash != cash {
		t.Fatal("free frontage change")
	}
	s.PeakResidents = 14
	if s.Build(Founding+7, Cafe) {
		t.Fatal("early café")
	}
	s.PeakResidents = 15
	if !s.Build(Founding+7, Cafe) || Cafe.Width() != 1 || Cafe.LeisureReward() == 0 {
		t.Fatal("café unlock")
	}
}

func TestHeightMilestoneAndShaftExclusion(t *testing.T) {
	s := New(true)
	s.PeakResidents = 49
	col := FirstCol + 6
	if !s.Build((Street-3)*Cols+col, Apartment) || s.Build(col, Apartment) || s.Build(col, Stairwell) || !s.Build(col, Beds) {
		t.Fatal("three enclosed floors plus roof")
	}
	s.PeakResidents = 50
	if !s.Build(col, Apartment) || !s.Build(col+1, Lift) || s.Build(col+1, FreightShaft) || s.Build(col+1, FreightLift) || !s.Build(col+2, FreightShaft) || s.Build(col+2, Lift) {
		t.Fatal("height unlock or shaft overlap")
	}
	car := s.Cars[col+1]
	car.Freight = true
	s.ShaftServices = map[int]*ShaftService{col + 1: {Freight: []int{0}}}
	raw, _ := json.Marshal(s)
	var loaded Settlement
	if err := json.Unmarshal(raw, &loaded); err != nil || !loaded.Valid() || loaded.HasFreight(col+1) || loaded.Cash != s.Cash+s.Quote(FreightLift)+ExtraCarCost {
		t.Fatal("retire old shared upgrade", err)
	}
	raw, _ = json.Marshal(loaded)
	var again Settlement
	if json.Unmarshal(raw, &again) != nil || again.Cash != loaded.Cash {
		t.Fatal("duplicate refund")
	}
}

func TestSharedFreightMigrationCompletesDelivery(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	garden := Founding - Cols
	col := FirstCol + 6
	if !s.Build(garden, Beds) || !s.Build(garden+6, Lift) || !s.Build(Founding-1, Apartment) {
		t.Fatal("setup")
	}
	s.Cars[col].Freight = true
	s.Cars[col].FreightPosition = -FloorTicks
	s.People = []Resident{{Home: Founding - 1, Travel: Passenger{Level: -2}, Delivery: Delivery{Garden: garden, Outlet: Founding + 2, Amount: 5, Stage: InTransit, Walk: 1, Elevator: true, Freight: true, Shaft: col + 1}}}
	data, err := json.Marshal(s)
	var resumed Settlement
	if err != nil || json.Unmarshal(data, &resumed) != nil || !resumed.Valid() {
		t.Fatal("load shared freight trip")
	}
	for range 400 {
		resumed.tickLift()
		resumed.tickDeliveries()
	}
	if resumed.Food != 5 || resumed.People[0].Delivery.Amount != 0 {
		t.Fatal("in-flight cargo lost")
	}
}

func TestDirectionalPassengerStops(t *testing.T) {
	s := New(true)
	col := FirstCol + 6
	s.LiftUnlocked = true
	if !s.Build(col, Lift) {
		t.Fatal("shaft")
	}
	// Seven leave the lobby together. One exits on floor three, where two
	// more people want to go up and a third is waiting to go down.
	for i := 0; i < 10; i++ {
		origin, dest := Street, 0
		if i == 0 {
			dest = 2
		}
		if i >= 7 {
			origin = 2
		}
		if i == 9 {
			dest = 3
		}
		home := dest*Cols + FirstCol - 1
		s.Rooms[home] = Apartment
		s.People = append(s.People, Resident{Home: home, Travel: Passenger{Level: origin - Street, Destination: dest, Shaft: col + 1, Wait: 40 - i}})
	}
	s.tickLift()
	for i := 0; i < 7; i++ {
		if !s.People[i].Travel.Riding {
			t.Fatal("mixed destinations failed to board", i)
		}
	}
	raw, _ := json.Marshal(s)
	var resumed Settlement
	if json.Unmarshal(raw, &resumed) != nil || !resumed.Valid() {
		t.Fatal("mixed destinations failed to resume")
	}
	for range 2 * FloorTicks {
		resumed.tickLift()
	}
	if resumed.People[0].Travel.Riding || resumed.People[0].Travel.Level != -2 || !resumed.People[7].Travel.Riding || !resumed.People[8].Travel.Riding || resumed.People[9].Travel.Wait == 0 {
		t.Fatal("intermediate exchange")
	}
	for range 8 * FloorTicks {
		resumed.tickLift()
	}
	for i, p := range resumed.People {
		if p.Travel.Riding || p.Travel.Wait != 0 || p.Travel.Level+Street != p.Home/Cols {
			t.Fatal("unserved passenger", i)
		}
	}
}

func TestDirectionalFreightAndOverflow(t *testing.T) {
	s := New(true)
	col := FirstCol + 6
	s.LiftUnlocked = true
	if !s.Build(col, FreightShaft) {
		t.Fatal("shaft")
	}
	s.StairRise = [2]int{4, 4}
	garden := FirstCol
	kitchen := Founding + 2
	shop := Cols + FirstCol + 1
	home := Founding - 1
	s.Rooms[garden], s.Rooms[shop], s.Rooms[home] = Beds, Franchise, Apartment
	for i := 0; i < 9; i++ {
		outlet := kitchen
		if i%2 == 0 {
			outlet = shop
		}
		s.People = append(s.People, Resident{Home: home, Travel: Passenger{Level: -Street}, Delivery: Delivery{Amount: 3, Garden: garden, Outlet: outlet, Shaft: col + 1, Stage: InTransit, Freight: true, Elevator: true}})
	}
	for range Street * FloorTicks {
		s.tickLift()
		s.tickDeliveries()
	}
	for i, p := range s.People {
		if i < 8 && (!p.Delivery.Freight || p.Delivery.Walk != 1) {
			t.Fatal("mixed freight pickup", i)
		}
	}
	if s.People[8].Delivery.Freight {
		t.Fatal("overflow still waiting for freight")
	}
	raw, _ := json.Marshal(s)
	var resumed Settlement
	if json.Unmarshal(raw, &resumed) != nil || !resumed.Valid() {
		t.Fatal("loaded car failed to resume")
	}
	for range FloorTicks {
		resumed.tickLift()
		resumed.tickDeliveries()
	}
	if resumed.People[0].Delivery.Stage != ToOutlet || resumed.People[1].Delivery.Stage != InTransit {
		t.Fatal("deliveries missed individual stops")
	}
	for range DayTicks {
		resumed.tickLift()
		resumed.tickDeliveries()
	}
	if resumed.Food != 27 {
		t.Fatal("lost or duplicated meals", resumed.Food)
	}
}
