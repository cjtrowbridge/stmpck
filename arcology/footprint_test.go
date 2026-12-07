package arcology

import (
	"encoding/json"
	"testing"
)

func TestOldFootprintAndNames(t *testing.T) {
	var rooms [96]Room
	for i := 69; i <= 73; i++ {
		rooms[i] = Lobby
	}
	rooms[54], rooms[55], rooms[56], rooms[53], rooms[38] = Utility, Center, Kitchen, Apartment, Beds
	raw, _ := json.Marshal(map[string]any{"LayoutVersion": 1, "Rooms": rooms, "West": 5, "East": 9, "People": []Resident{{ID: 1, Home: 53, Job: "Roof grower", WorkBay: 39, Delivery: Delivery{Amount: 1, Garden: 38, Outlet: 56, Stage: ToGarden}}}, "Drawn": 96})
	var s Settlement
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	p := s.People[0]
	if !s.Valid() || s.Rooms[p.Home] != Apartment || s.Rooms[p.WorkBay-1] != Beds || s.Rooms[p.Delivery.Garden] != Beds || s.Rooms[p.Delivery.Outlet] != Kitchen || s.Table() != 12 {
		t.Fatal("lost bay reference or table")
	}
	s = New(true)
	for s.West > 0 {
		if !s.Build(Street*Cols+s.West-1, Lobby) {
			t.Fatal("west expansion")
		}
	}
	for s.East < Cols-1 {
		if !s.Build(Street*Cols+s.East+1, Lobby) {
			t.Fatal("east expansion")
		}
	}
	if s.East-s.West+1 != 50 || !s.Valid() {
		t.Fatal("site limit")
	}
	seen := map[string]bool{}
	for i := 1; i <= 8192; i++ {
		name := s.ResidentName(i)
		if seen[name] {
			t.Fatal("duplicate", name)
		}
		seen[name] = true
	}
}
func TestWellPumpingInterval(t *testing.T) {
	s := New(true)
	i := Founding - 1
	s.Build(i, Well)
	for n := 0; n < 3652; n++ {
		if s.Fault(i) != "" {
			t.Fatal("early failure", n)
		}
		s.Water = 0
		s.NextDay()
	}
	if s.Fault(i) == "" || !s.Redrill() || s.Fault(i) != "" {
		t.Fatal("fault did not track redrilling")
	}
}

func TestExcavatedFloors(t *testing.T) {
	s := New(true)
	s.PeakResidents = 75
	s.Cash = 12_000_000
	for row := Rows; row <= Rows+12; row++ {
		i := row*Cols + FirstCol + 1
		balance := s.Cash
		if !s.Build(i, Apartment) || s.Cash != balance-s.Quote(Apartment) || s.Build(i, Apartment) || s.BasementBottom(s.StairEast) != Rows-1 {
			t.Fatal("excavation", row)
		}
	}
	row := s.Floors() - 1
	i := row*Cols + FirstCol
	if !s.Replace(Founding, Empty) {
		t.Fatal("clear hoist site")
	}
	if !s.Build(i, Lift) || !s.ToggleStop(FirstCol, row) || s.ShaftStop(FirstCol, row) || !s.Stairs(row) {
		t.Fatal("deep fit-out")
	}
	s.NextDay()
	raw, err := json.Marshal(s)
	var loaded Settlement
	if err != nil || json.Unmarshal(raw, &loaded) != nil || !loaded.Valid() || loaded.Rooms[i+1] != Apartment || loaded.ShaftStop(FirstCol, row) || !loaded.ToggleStop(FirstCol, row) || !loaded.ShaftStop(FirstCol, row) {
		t.Fatal("deep save")
	}
	loaded.Cash = 0
	if loaded.Build((row+1)*Cols+FirstCol+1, Apartment) || loaded.Floors() != s.Floors() {
		t.Fatal("unfunded excavation")
	}
}

func TestBuild60BasementMigration(t *testing.T) {
	old := New(true)
	old.PeakResidents = 50
	old.LayoutVersion = 2 // Last allocated row was a paid, empty concrete floor.
	data, _ := json.Marshal(old)
	var s Settlement
	if err := json.Unmarshal(data, &s); err != nil || !s.Valid() || s.Cash != old.Cash || s.BasementBottom(s.East) != Rows || !s.Build((Rows+1)*Cols+s.West, Apartment) {
		t.Fatal("lost purchased basement", err)
	}
}
