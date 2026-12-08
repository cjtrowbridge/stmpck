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
	if s.People[0].Travel.Approach != -1 || s.People[1].Travel.Approach != 1 {
		t.Fatal("approach or car assignment")
	}
	for range 2 {
		s.tickLift()
	}
	if s.CarPositionAt(col, false, 0) >= 0 || s.CarPositionAt(col, false, 1) != 0 {
		t.Fatal("two passengers share the first car while the other stays available")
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
	for range 3 {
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

func TestAdjacentShaftQueuesAndRemoval(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	col := FirstCol + 6
	bay := (Street-2)*Cols + col
	home := Founding - 1
	if !s.Build(home, Apartment) || !s.Build(bay, Lift) {
		t.Fatal("first shaft")
	}
	for i := 0; i < 12; i++ {
		s.People = append(s.People, Resident{ID: i + 1, Home: home, Travel: Passenger{OriginBay: col}})
		s.request(&s.People[i], Street-2)
		s.People[i].Travel.Wait = 42
	}
	if !s.Build(bay+1, Lift) || !s.AddCar(col+1, false) {
		t.Fatal("adjacent shaft")
	}
	check := func(west, east int) {
		t.Helper()
		var counts [2]int
		for _, p := range s.People {
			if p.Travel.Wait != 42 || p.Travel.Approach != -1 {
				t.Fatal("lost queue age or side", p.Travel)
			}
			counts[p.Travel.Column()-col]++
		}
		if counts != [2]int{west, east} {
			t.Fatal(counts)
		}
	}
	check(6, 6)
	s.ToggleStop(col+1, Street-2)
	for i := range s.People {
		if s.People[i].Travel.Wait == 0 {
			s.request(&s.People[i], Street-2)
			s.People[i].Travel.Wait = 42
		}
	}
	check(12, 0)
	s.ToggleStop(col+1, Street-2)
	check(6, 6)
	for range 2 {
		s.tickLift()
	}
	eastRide := 0
	for _, p := range s.People {
		if p.Travel.Riding && p.Travel.Column() == col+1 {
			eastRide++
		}
	}
	if eastRide != 4 {
		t.Fatal("second shaft idle", eastRide)
	}
	cash := s.Cash
	refund := s.ShaftRefund(col + 1)
	if refund != int64(s.Quote(Lift)+ExtraCarCost)*75 || !s.RemoveShaft(col+1) || s.RemoveShaft(col+1) || s.Cash != cash+int(refund/100) {
		t.Fatal("refund", refund, s.Cash)
	}
	if s.Rooms[Street*Cols+col+1] != Lobby || s.Rooms[bay+1] != Empty || s.MachineryAt(col+1, Street-3) || s.CarCount(col, false) != 1 {
		t.Fatal("wrong footprint")
	}
	aboard := 0
	for _, p := range s.People {
		if p.Travel.Riding {
			if p.Travel.Column() != col {
				t.Fatal("orphaned rider")
			}
			aboard++
		}
	}
	if aboard != 8 || !s.Valid() {
		t.Fatal("other car disturbed", aboard, s.Valid())
	}
	raw, _ := json.Marshal(s)
	var resumed Settlement
	if json.Unmarshal(raw, &resumed) != nil || !resumed.Valid() || !resumed.Build(bay+1, Lift) {
		t.Fatal("reload or rebuild")
	}
}

func TestAdjacentFreightAndRecovery(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	s.DayTick = shiftStart
	col := FirstCol + 6
	bay := (Street-2)*Cols + col
	garden := Founding - Cols
	outlet := Founding + 2
	home := Founding - 1
	if !s.Build(home, Apartment) || !s.Build(garden, Beds) || !s.Build(bay, FreightShaft) || !s.Build(bay+1, FreightShaft) {
		t.Fatal("freight setup")
	}
	for i := range 4 {
		s.People = append(s.People, Resident{ID: i + 1, Home: home, Job: "Roof grower", Travel: Passenger{Level: -2}, Delivery: Delivery{Garden: garden, Outlet: outlet, Amount: 2, Stage: ToGarden, Walk: WalkTicks - 1}})
	}
	s.tickDeliveries()
	var counts [2]int
	for _, p := range s.People {
		d := p.Delivery
		if !d.Freight {
			t.Fatal(d)
		}
		counts[d.Column()-col]++
	}
	if counts != [2]int{2, 2} {
		t.Fatal(counts)
	}
	for i := range s.People {
		d := &s.People[i].Delivery
		if d.Column() == col {
			d.Stage = InTransit
			d.Walk = 1
		}
	}
	if !s.RemoveShaft(col) || s.RoofStock != 4 || !s.Valid() {
		t.Fatal("recover shipment", s.RoofStock, s.Valid())
	}
}

func TestBankSkipsDisabledStopsAndEndsAtGap(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	col := FirstCol + 6
	bay := (Street-2)*Cols + col
	for offset := 0; offset < 5; offset++ {
		room := Lift
		if offset == 3 {
			room = Stairwell
		}
		if !s.Build(bay+offset, room) {
			t.Fatalf("build bay %d", offset)
		}
	}
	s.ToggleStop(col+1, Street)
	for range 10 {
		s.People = append(s.People, Resident{Travel: Passenger{OriginBay: col}})
		s.request(&s.People[len(s.People)-1], Street-2)
	}
	var counts [5]int
	for _, p := range s.People {
		counts[p.Travel.Column()-col]++
	}
	if counts != [5]int{5, 0, 5, 0, 0} {
		t.Fatal(counts)
	}
}

func TestRemoveLegacyLiftPreservesUtility(t *testing.T) {
	s := New(true)
	s.StreetLift = true
	s.Rooms[(Street-2)*Cols+FirstCol] = Lift
	s.Rooms[Founding] = Utility
	if !s.RemoveShaft(FirstCol) || s.StreetLift || s.Rooms[Founding] != Utility || !s.Valid() {
		t.Fatal("legacy founding rooms or lift state")
	}
}

func TestTenthCarReceivesTrips(t *testing.T) {
	for _, kind := range []Room{Lift, FreightShaft} {
		s := New(true)
		s.PeakResidents = 50
		col := FirstCol + 6
		if !s.Build((Street-1)*Cols+col, kind) {
			t.Fatal("install shaft")
		}
		freight := kind == FreightShaft
		for n := 1; n < 10; n++ {
			if !s.AddCar(col, freight) {
				t.Fatal(kind, n)
			}
		}
		riders := 10
		if !freight {
			riders = 10 * LiftCapacity
		}
		for n := 0; n < riders; n++ {
			s.People = append(s.People, Resident{})
			p := &s.People[n]
			if freight {
				p.Delivery = Delivery{Amount: 1, Stage: InTransit, Freight: true, Elevator: true, Shaft: col + 1, Garden: Street*Cols + col, Outlet: (Street-1)*Cols + col}
			} else {
				s.request(p, Street-1)
				p.Travel.Wait = 30
			}
		}
		if freight {
			s.dispatchFreight() // Board at the lobby.
			s.dispatchFreight()
		} else {
			s.tickLift() // Board all ten cars.
			s.tickLift()
		}
		want := -FloorTicks
		if freight {
			want = -1
		}
		for car := 0; car < 10; car++ {
			if s.CarPositionAt(col, freight, car) != want {
				t.Fatalf("car %d in %s did not depart", car+1, kind.Name())
			}
		}
	}
}

func TestStairLoweringRespectsCashAndOccupiedBays(t *testing.T) {
	s := New(true)
	s.PeakResidents = 50
	col := s.StairEast + 1
	if !s.Build((s.LobbyRow()-1)*Cols+col, Stairwell) {
		t.Fatal("stair setup")
	}
	_, bottom, _ := s.StairSpan(col)
	target := (bottom+1)*Cols + col
	if !s.Build(target, Apartment) {
		t.Fatal("occupied landing setup")
	}
	credit := s.Cash
	if s.LowerStair(col, bottom, false) || s.Cash != credit || s.Rooms[target] != Apartment {
		t.Fatal("occupied landing disturbed")
	}
	s.Cash = 0
	col = s.StairWest
	bottom = s.BasementBottom(col)
	floors := s.Floors()
	if s.LowerStair(col, bottom, true) || s.BasementBottom(col) != bottom || s.Floors() != floors {
		t.Fatal("unfunded excavation")
	}
}
