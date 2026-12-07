package arcology

import "testing"

func TestTwoFoundingEconomies(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		if s.Build(15, Recycler) {
			t.Fatal("premature construction")
		}
		if !s.Build(Founding-1, Apartment) {
			t.Fatal("housing")
		}
		if !coop && !s.Build(Founding+6, Franchise) {
			t.Fatal("franchise")
		}
		s.NextDay()
		if s.Last.Imported != 2 || s.PurchasedFood != 1 || s.Last.Served != 1 || len(s.People) != 1 || s.People[0].Wage == 0 || s.People[0].Rent == 0 || (s.People[0].Meal == 0) != coop {
			t.Fatalf("opening %+v", s)
		}
		s.Build(s.RoofDeckRow()*Cols+FirstCol, Beds)
		s.Export = true
		s.NextDay()
		if !s.Harvested || s.Last.Exported != 0 || s.Last.Imported == 0 || s.Food != 0 {
			t.Fatalf("harvest %+v", s.Last)
		}
		waste, wrong := Treatment, Biogas
		if coop {
			waste, wrong = Biogas, Treatment
		}
		if s.Build(Founding-2, waste) || !s.Build((Street+1)*Cols+FirstCol+1, Recycler) || !s.Build(s.RoofDeckRow()*Cols+FirstCol+3, Tank) || s.Build(Founding-2, wrong) || !s.Build(Founding-2, waste) {
			t.Fatal("waste gates", coop)
		}
		s.NextDay()
		if s.Last.Treated != 0 {
			t.Fatal("treatment without water")
		}
		s.NextDay()
		if s.Last.Treated == 0 || s.Recycling == 0 || (s.Last.Power > 0) != coop || !s.Valid() {
			t.Fatal("waste operation", s)
		}
	}
}
func TestWellDrawdownAndDeparture(t *testing.T) {
	s := New(false)
	s.Build((Street+1)*Cols+FirstCol, Well)
	s.Build(Founding-1, Apartment)
	for s.Table() <= s.WellDepth {
		s.NextDay()
		s.Water = 0 // Drain the reservoir to keep drawing from the well.
	}
	s.NextDay()
	if s.Last.Pumped != 0 || s.Departure == "" {
		t.Fatal("dry well or departures", s)
	}
	cash, cost := s.Cash, s.DrillCost()
	if !s.Redrill() || s.Cash != cash-cost || s.Redrill() {
		t.Fatal("drilling price")
	}
	s.NextDay()
	if s.Last.Pumped == 0 {
		t.Fatal("deeper well still dry")
	}
}

func TestConstructionBudgetTrial(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		start := s.Cash
		if !s.Build(Founding-1, Apartment) || s.Cash != start-400_000 {
			t.Fatal("first apartment funding", s)
		}
		s.Cash = 1
		if s.Build(8, Lift) || s.Rooms[8] != Empty || s.Cash != 1 {
			t.Fatal("operating cash spent on lift")
		}
		s = New(coop)
		for d := 0; d < 30; d++ {
			s.RivalDay()
		}
		t.Logf("30 days co-op=%t residents=%d cash=%d franchise=%d", coop, len(s.People), s.Cash, s.ShopCash)
		if len(s.People) == 0 || !s.Harvested || !s.Has(Recycler) || !s.Valid() {
			t.Fatal("opening failed", s)
		}
	}
}
func TestMonthlyGrossRent(t *testing.T) {
	for _, tc := range []struct {
		coop bool
		rent int
	}{{false, 1193}, {true, 1693}} {
		s := New(tc.coop)
		s.CalendarStart = "2016-11-30"
		s.Build(Founding-1, Apartment)
		for i := 0; i < ApartmentPlaces; i++ {
			s.People = append(s.People, Resident{Home: Founding - 1, ID: i + 1, Cash: 5000})
		}
		s.Build(8, Lift)
		if !tc.coop {
			s.Build(Founding+6, Franchise)
		}
		total := 0
		for i := 0; i < 31; i++ {
			s.NextDay()
			total += s.Last.Rent
		}
		if total != tc.rent {
			t.Fatalf("full bay monthly rent %d", total)
		}
	}
}

func TestGardenAndLiftProgression(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		s.Cash = 20_000_000
		if s.Build(0, Beds) || !s.Build(Founding-Cols, Beds) || !s.Build(Founding-Cols+1, Apartment) {
			t.Fatal("starting roof")
		}
		for j := 1; j <= 6; j++ {
			if !s.Build(Founding-j, Apartment) {
				t.Fatal("west expansion", j)
			}
		}
		if !s.Build(Founding+6, Apartment) {
			t.Fatal("east expansion")
		}
		// Populate actual units at three per apartment. Leave one ready for arrival.
		s.expandTo(Cols-1, Apartment)
		s.fillLobby()
		for j := 0; j < Cells && len(s.People) < 49; j++ {
			if j/Cols == Street || j%Cols == FirstCol || j%Cols > s.East || s.Rooms[j] != Empty || s.RoomAnchor(j) != j {
				continue
			}
			s.Rooms[j] = Apartment
			for range min(ApartmentPlaces, 49-len(s.People)) {
				s.People = append(s.People, Resident{Home: j, Cash: 5000})
			}
		}
		if s.Build((Street+1)*Cols+FirstCol+8, Lift) {
			t.Fatal("early elevator")
		}
		s.NextDay()
		if !s.LiftUnlocked || !s.Valid() || !s.Build((Street+1)*Cols+FirstCol+8, Lift) || !s.ShaftStop(FirstCol+8, Street) || s.Rooms[Founding-2*Cols] != Beds {
			t.Fatal("milestone or raised roof")
		}
		s.People = nil
		if !s.liftAvailable() {
			t.Fatal("lost unlock")
		}
	}
}

func TestTerracedConstruction(t *testing.T) {
	for _, coop := range []bool{true, false} {
		s := New(coop)
		s.Cash = 30_000_000
		s.PeakResidents = 50 // Exercise upper terraces after the height unlock.
		i := Founding - Cols
		for _, j := range []int{i, i + 1, i + 3} {
			if !s.Build(j, Beds) {
				t.Fatal("initial roof", j)
			}
		}
		if !s.Build(i, Apartment) || s.Rooms[i-Cols] != Beds || s.Rooms[i+1] != Beds || s.Rooms[i+3] != Beds {
			t.Fatal("local raised garden")
		}
		if !s.Build(i-2*Cols, Apartment) || s.Rooms[i-Cols] != Empty || s.Rooms[i+1] != Beds || s.Build(i-Cols, Beds) {
			t.Fatal("upper floor and neighboring terrace")
		}
		if !s.Build(i-Cols, Apartment) || !s.Build(Founding+Cols*2, Apartment) || s.Build(Founding+Cols, Apartment) {
			t.Fatal("interior/basement/lobby")
		}
		if !s.Build(i+2, Beds) || s.Build(i-Cols+2, Beds) {
			t.Fatal("wide module terrace")
		}
		if !s.Build(i+2, Apartment) || !s.Replace(i+2, Empty) || s.Rooms[i+2] != Beds {
			t.Fatal("replacement lowers local roof")
		}
	}
}

func TestHousingAndPaidShiftsHaveRoomLimits(t *testing.T) {
	s := New(true)
	for j := 1; j <= 8; j++ {
		if !s.Build(Founding-j, Apartment) {
			t.Fatal("home", j)
		}
	}
	first, second := Founding-Cols, Founding-Cols+1
	for _, i := range []int{first, second} {
		if !s.Build(i, Beds) {
			t.Fatal("farm", i)
		}
	}
	for range 25 {
		s.NextDay()
	}
	homes, jobs := map[int]int{}, map[int]int{}
	seeking := 0
	for j := range s.People {
		p := &s.People[j]
		homes[p.Home]++
		if p.Job == "Seeking work" {
			seeking++
			if p.Wage != 0 {
				t.Fatal("unearned wage")
			}
			continue
		}
		site := s.Workplace(p)
		jobs[site]++
		if p.Delivery.Amount > 0 && p.Delivery.Garden != site {
			t.Fatal("delivery assigned to different farm")
		}
	}
	for _, n := range homes {
		if n != 3 {
			t.Fatal(homes)
		}
	}
	if len(homes) != 8 || jobs[first] != 4 || jobs[second] != 4 || jobs[Founding+2] != 4 || jobs[Founding+4] != 10 || seeking != 2 {
		t.Fatal(homes, jobs, seeking)
	}
	if !s.Replace(Founding-1, Empty) || len(s.People) != 21 || s.Last.Departures != 3 {
		t.Fatal("relocation exceeded capacity")
	}
}

func TestApartmentFootprintsAndReplacements(t *testing.T) {
	for _, room := range []Room{Apartment, OneBed, TwoBed, ThreeBed} {
		s := New(true)
		i := Founding + 6
		if !s.Build(i, room) || !s.Valid() || s.East != i%Cols+room.Width()-1 {
			t.Fatalf("could not expand for %s", room.Name())
		}
		for j := 1; j < room.Width(); j++ {
			if s.RoomAnchor(i+j) != i || s.Build(i+j, Apartment) {
				t.Fatal("occupied bay", room.Name(), j)
			}
		}
		s.NextDay()
		if len(s.People) != 1 || s.People[0].Home != i {
			t.Fatal("household placement", room.Name())
		}
		if room != Apartment && (!s.Replace(i, Apartment) || !s.Valid() || s.People[0].Home != i || s.RoomAnchor(i+1) != i+1) {
			t.Fatal("shrink occupied apartment", room.Name())
		}
	}
}
