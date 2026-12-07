package arcology

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestUnservedHoistAndExtension(t *testing.T) {
	for _, r := range []Room{Lift, FreightShaft} {
		s := New(true)
		col := FirstCol - 1
		s.PeakResidents = 50
		i := (Street-1)*Cols + col
		if !s.Build(i, r) {
			t.Fatal("shaft")
		}
		// Model an installed shaft in a settlement below the height unlock.
		s.PeakResidents = 1
		if !s.Build(i-Cols, r) || !s.MachineryAt(col, Street-3) || s.ShaftStop(col, Street-3) || s.ToggleStop(col, Street-3) {
			t.Fatal("unserved floor four machinery", r)
		}
		if len(s.Options(i-2*Cols)) != 0 || slices.Contains(s.Options(i-2*Cols-1), TwoBed) {
			t.Fatal("occupied overhead offered")
		}
		s.PeakResidents = 50
		if !s.Build(i-2*Cols, r) || !s.ShaftStop(col, Street-3) || !s.MachineryAt(col, Street-4) {
			t.Fatal("new landing or hoist", r)
		}
	}
}
func TestAutomaticWell(t *testing.T) {
	s := New(true)
	i := (Street+1)*Cols + FirstCol
	if !s.Build(i, Well) || s.AutoRedrill {
		t.Fatal("new well")
	}
	s.NextDay()
	if s.Last.Pumped != 24 {
		t.Fatal(s.Last.Pumped)
	}
	s.Drawn = 4 * waterPerMeter
	s.NextDay()
	if s.Last.Pumped != 0 || s.WellDepth != 11 {
		t.Fatal("manual default")
	}
	s.AutoRedrill = true
	s.Cash = 0
	s.NextDay()
	if s.WellDepth != 11 {
		t.Fatal("unfunded drilling")
	}
	cost := s.DrillCost()
	s.Cash = cost
	s.Water = 0
	s.NextDay()
	if s.Last.Pumped != 24 || s.accounts().Drilling != cents(cost) {
		t.Fatal("funded redrill", s.Last)
	}
	raw, _ := json.Marshal(s)
	var copy Settlement
	if json.Unmarshal(raw, &copy) != nil || !copy.AutoRedrill || copy.Table() != s.Table() {
		t.Fatal("well resume")
	}
}

func TestOldWellKeepsWaterTable(t *testing.T) {
	s := New(true)
	s.WellYieldVersion = 0
	s.Drawn = 5*5478 + 12
	for range 2 {
		raw, _ := json.Marshal(s)
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		if s.Table() != 13 || s.AutoRedrill || s.Drawn != (5*5478+12)*4 {
			t.Fatal("historical drawdown changed", s.Drawn)
		}
	}
}

func TestAddedStairServesWing(t *testing.T) {
	s := New(true)
	col := s.East + 1
	if !s.Build(Street*Cols+col, Stairwell) {
		t.Fatal("install")
	}
	top, bottom, ok := s.StairSpan(col)
	if !ok || top != s.FoundingStairTop(1) || bottom != s.BasementBottom(s.StairEast) {
		t.Fatal(top, bottom)
	}
	// Extend beside this core, including a roof landing above the new room.
	s.Cash = 20_000_000
	if !s.Build((Street-1)*Cols+col+1, Apartment) || !s.Build((Street-2)*Cols+col+1, Apartment) {
		t.Fatal("wing")
	}
	s.PeakResidents = 50
	if !s.Build(Rows*Cols+col+1, Apartment) {
		t.Fatal("basement")
	}
	top, bottom, _ = s.StairSpan(col)
	if top != Street-3 || bottom != Rows {
		t.Fatal("reach", top, bottom)
	}
	p := Resident{Home: (Street-1)*Cols + col + 1, Travel: Passenger{Level: bottom - Street}}
	s.request(&p, top)
	if p.Travel.StairBay != col+1 || p.Travel.StairTick != 1 {
		t.Fatal("did not choose added stairwell", p.Travel)
	}
	s.People = []Resident{p}
	for range (bottom - top) * StairFloorTicks {
		s.tickLift()
	}
	if s.People[0].Travel.Level != top-Street {
		t.Fatal("missed roof")
	}
}

func TestOlderStairwellKeepsOccupiedBays(t *testing.T) {
	s := New(true)
	col := s.East + 1
	s.expandTo(col, Stairwell)
	s.fillLobby()
	s.Rooms[Street*Cols+col] = Stairwell
	s.Rooms[(Street-1)*Cols+col] = Apartment
	s.FullStairwells = false
	for range 2 {
		s.UpgradeStairs()
		top, bottom, ok := s.StairSpan(col)
		if !ok || top != Street || bottom != Rows-1 || s.Rooms[(Street-1)*Cols+col] != Apartment {
			t.Fatal("occupied overhead or missing basement", top, bottom)
		}
	}
}
