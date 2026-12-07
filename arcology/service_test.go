package arcology

import (
	"encoding/json"
	"testing"
)

func TestFleetStopsAndApproach(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	col := FirstCol + 4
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
	col := FirstCol + 4
	garden := Founding - Cols
	outlet := Founding + 2
	if !s.Build(garden, Beds) || !s.Build(garden+4, FreightShaft) || !s.AddCar(col, true) {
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
	if s.Build(Founding+5, Cafe) {
		t.Fatal("early café")
	}
	s.PeakResidents = 15
	if !s.Build(Founding+5, Cafe) || Cafe.Width() != 1 || Cafe.LeisureReward() == 0 {
		t.Fatal("café unlock")
	}
}

func TestHeightMilestoneAndShaftExclusion(t *testing.T) {
	s := New(true)
	s.PeakResidents = 49
	col := FirstCol + 4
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
	col := FirstCol + 4
	if !s.Build(garden, Beds) || !s.Build(garden+4, Lift) || !s.Build(Founding-1, Apartment) {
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
