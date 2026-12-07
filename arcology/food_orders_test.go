package arcology

import (
	"encoding/json"
	"testing"
)

func TestOutletOrdersThroughNextDelivery(t *testing.T) {
	for _, coop := range []bool{true, false} {
		for _, venue := range []Room{Kitchen, Franchise, Cafe, Pub} {
			s := New(coop)
			// Fixed population and one counter isolate replenishment from immigration.
			i := Founding + 2
			s.Rooms[i] = venue
			s.People = []Resident{{ID: 1, Home: Founding, Cash: 2000}}
			s.NextDay()
			if s.OutletMealOrder(i) != 2 || s.Last.Imported != 2 || s.Last.Served != 1 || s.PurchasedFood != 1 || s.Last.Exported != 0 {
				t.Fatalf("first order %v %v %+v", coop, venue, s.Last)
			}
			raw, err := json.Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			var loaded Settlement
			if err = json.Unmarshal(raw, &loaded); err != nil {
				t.Fatal(err)
			}
			loaded.NextDay()
			if loaded.PurchasedFood != 0 || loaded.Last.Imported != 0 || loaded.Last.Served != 1 || loaded.accounts().LocalSales != 0 {
				t.Fatalf("prepaid service %v %v %+v", coop, venue, loaded.Last)
			}
			loaded.Food = 10
			loaded.NextDay()
			if loaded.Last.Imported != 0 || loaded.Last.Exported != 7 || loaded.Food != 2 || loaded.Last.Served != 1 {
				t.Fatalf("surplus %v %v %+v", coop, venue, loaded.Last)
			}
		}
	}
}

func TestLocalPickupFillsOutstandingMealOrderOnce(t *testing.T) {
	s := New(true)
	garden := Founding - Cols
	if !s.Build(garden, Beds) {
		t.Fatal("garden")
	}
	s.RoofStock = 20
	s.DayTick = shiftStart
	for n := 0; n < 8; n++ {
		s.People = append(s.People, Resident{})
	}
	for n := 0; n < 2; n++ {
		p := &s.People[n]
		p.Travel.Level = garden/Cols - s.LobbyRow()
		p.Delivery = Delivery{Amount: 2, Garden: garden, Outlet: Founding + 2, Stage: ToGarden, Walk: WalkTicks - 1}
	}
	s.tickDeliveries()
	first, second := s.People[0].Delivery, s.People[1].Delivery
	if first.Stage != ToShaft || second.Stage != ToShaft || first.Amount != 16 || second.Amount != 2 || s.RoofStock != 6 || s.Food != 0 {
		t.Fatal(first, second, s.RoofStock, s.Food)
	}
}
