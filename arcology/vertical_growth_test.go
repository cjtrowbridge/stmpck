package arcology

import (
	"encoding/json"
	"testing"
)

func TestGrowthBeyondOriginalMap(t *testing.T) {
	s := New(true)
	col := s.East + 1
	s.Cash = 150_000_000
	if s.Build(Rows*Cols+col, Apartment) {
		t.Fatal("deep excavation before milestone")
	}
	s.PeakResidents = 50
	if !s.Build((Street-1)*Cols+col, Lift) || !s.ToggleStop(col, Street-1) {
		t.Fatal("initial shaft")
	}
	bay := Founding - 1
	if !s.Build(bay, Apartment) {
		t.Fatal("home")
	}
	s.People = []Resident{{ID: 1, Home: bay, WorkBay: Founding + 2, Travel: Passenger{Destination: Street - 1, Wait: 1, Shaft: col + 1}}}
	s.Patrons = map[int]uint64{Founding + 2: 77}
	for floor := 3; floor <= 24; floor++ {
		s.ExpandSky()
		i := (s.LobbyRow()+1-floor)*Cols + col
		if !s.Build(i, Lift) {
			t.Fatal("failed floor", floor, i)
		}
	}
	for floor := 2; floor <= 12; floor++ {
		if !s.Build((s.LobbyRow()+floor)*Cols+col, Lift) {
			t.Fatal("basement", floor)
		}
	}
	if s.ShaftStop(col, s.LobbyRow()-1) || s.People[0].Travel.Destination != s.LobbyRow()-1 || s.People[0].Home != bay+s.UpperRows*Cols || s.Patrons[Founding+2+s.UpperRows*Cols] != 77 || !s.IsGarage(s.LobbyRow()*Cols+FirstCol) {
		t.Fatal("shifted references")
	}
	raw, _ := json.Marshal(s)
	var loaded Settlement
	if err := json.Unmarshal(raw, &loaded); err != nil || !loaded.Valid() || !loaded.ShaftStop(col, loaded.LobbyRow()-23) || !loaded.ShaftStop(col, loaded.LobbyRow()+12) {
		t.Fatal("round trip", err)
	}
}
func TestLargeReactorFootprintAndPower(t *testing.T) {
	s := New(true)
	s.Cash = 10_000_000
	s.Harvested = true
	s.Build((Street+1)*Cols+FirstCol, Well)
	i := (Street-1)*Cols + s.East + 1
	s.PeakResidents = 99
	if s.Build(i, LargeBiogas) {
		t.Fatal("early reactor")
	}
	s.PeakResidents = 100
	if !s.Build(i, LargeBiogas) {
		t.Fatal("reactor construction")
	}
	for _, j := range []int{i, i + 1, i - Cols, i - Cols + 1} {
		if s.RoomAnchor(j) != i || s.Build(j, Apartment) {
			t.Fatal("footprint", j)
		}
	}
	if !s.Valid() {
		t.Fatal("invalid installed reactor")
	}
	for _, loads := range []int{100, 250, 520} {
		s.Sewage = loads
		s.Water = 24
		s.NextDay()
		if s.Last.Treated != min(480, loads) || s.Last.Power != 3*s.Last.Treated {
			t.Fatal("output", loads, s.Last)
		}
	}
	if !s.Replace(i, Empty) || s.RoomAnchor(i-Cols+1) != i-Cols+1 {
		t.Fatal("release footprint")
	}
}
