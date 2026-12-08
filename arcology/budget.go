package arcology

import (
	"encoding/json"
	"errors"
	"math"
)

const WaterLitresPerUnit = 1_000
const SewageLitresPerResident = 150
const TreatmentLoads = 120
const TankUnits = 12

// Fit-outs use the existing structure and service connections. The founding
// shell, utility room and charter rooms are contributed assets.
var projectCosts = [...]int{
	Mycoculture: 850_000, ChemicalFactory: 1_200_000, Hydroponics: 1_000_000, Aquaculture: 1_100_000, Spirulina: 900_000, Hostel: 1_000_000, Cafe: 95_000, FreightShaft: 240_000, Stairwell: 35_000, Lift: 150_000, OneBed: 450_000, TwoBed: 625_000, ThreeBed: 800_000, Pub: 240_000, Theater: 360_000, Library: 180_000, ArtistStudio: 320_000, Office: 400_000, SolarGarden: 18_000, Apartment: 400_000, Beds: 250, FreightLift: 240_000, LobbySeating: 5_000, Lobby: 0, Tank: 24_000, Recycler: 180_000,
	CommunityAILab: 1_000_000, Datacenter: 1_000_000, LargeBiogas: 1_520_000, Biogas: 380_000, Treatment: 300_000, Franchise: 480_000, Utility: 0,
}

func (s *Settlement) Quote(r Room) int {
	if r.Manufacturing() {
		return catalog[r].Cost
	}
	if r == Solar {
		return 12000
	}
	if r == Wind {
		return 18000
	}
	if s.BudgetVersion == 0 && int(r) < len(legacyCosts) {
		return legacyCosts[r]
	}
	if r == Well {
		return 12_000 + (s.Table()+3)*600
	}
	return projectCosts[r]
}
func (s *Settlement) commitProject(cost int) bool {
	if cost > s.Cash {
		return false
	}
	s.Cash -= cost
	return true
}

// Release 28 saved municipal money in two accounts. Read the retired field
// only during loading so subsequent saves carry the combined balance once.
func (s *Settlement) UnmarshalJSON(data []byte) error {
	type saved Settlement
	var record struct {
		saved
		Capital int
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	if record.UpperRows < 0 || record.UpperRows > max(0, len(record.Rooms)/Cols-Rows-1) {
		return errors.New("invalid upper floor count")
	}
	if record.Capital < 0 || record.Cash < 0 || record.Capital > math.MaxInt-record.Cash {
		return errors.New("invalid settlement balance")
	}
	*s = Settlement(record.saved)
	// Older saves omit unused equipment and price arrays.
	n := len(s.Rooms)
	if s.LayoutVersion < 2 {
		minimum := 20
		if s.LayoutVersion == 1 {
			minimum = 16 * Rows
		}
		if n != 0 && n < minimum {
			return errors.New("incomplete historical floor")
		}
		if n == 0 {
			s.Rooms = make([]Room, Cells)
			n = Cells
		}
	} else if n < Cells || n%Cols != 0 {
		return errors.New("invalid settlement floor size")
	}
	if len(s.Paid) == 0 {
		s.Paid = make([]int, n)
	}
	if len(s.GardenPower) == 0 {
		s.GardenPower = make([]uint8, n)
	}
	if len(s.Paid) != n || len(s.GardenPower) != n {
		return errors.New("inconsistent settlement floor sizes")
	}
	if s.LayoutVersion == 1 {
		const oldCols = 16
		const offset = FirstCol - 6
		index := func(i int) int {
			if i < 0 || i >= oldCols*Rows {
				return Cells
			}
			return (i/oldCols)*Cols + i%oldCols + offset
		}
		if s.West < 0 || s.East >= oldCols {
			return errors.New("invalid old settlement bounds")
		}
		oldRooms, oldPaid, oldPower, oldAccess := s.Rooms, s.Paid, s.GardenPower, s.AccessFloors
		s.Rooms, s.Paid, s.GardenPower, s.AccessFloors = make([]Room, Cells), make([]int, Cells), make([]uint8, Cells), [Cols]int{}
		for i := 0; i < oldCols*Rows; i++ {
			j := index(i)
			s.Rooms[j], s.Paid[j], s.GardenPower[j] = oldRooms[i], oldPaid[i], oldPower[i]
		}
		copy(s.AccessFloors[offset:offset+oldCols], oldAccess[:oldCols])
		for i := range s.People {
			p := &s.People[i]
			p.Home = index(p.Home)
			if p.WorkBay != 0 {
				p.WorkBay = index(p.WorkBay-1) + 1
			}
			if p.VisitBay != 0 {
				p.VisitBay = index(p.VisitBay-1) + 1
			}
			if p.Delivery.Amount > 0 {
				p.Delivery.Garden = index(p.Delivery.Garden)
				p.Delivery.Outlet = index(p.Delivery.Outlet)
			}
		}
		s.West += offset
		s.East += offset
		s.LayoutVersion = 2
	}
	if record.LayoutVersion < 2 {
		if s.Drawn < 0 || s.Drawn > math.MaxInt/waterPerMeter {
			return errors.New("invalid historical groundwater draw")
		}
		s.Drawn = s.Drawn * waterPerMeter / 24
	}
	if record.LayoutVersion >= 2 && s.WellYieldVersion == 0 {
		if s.Drawn < 0 || s.Drawn > math.MaxInt/4 {
			return errors.New("invalid historical groundwater draw")
		}
		s.Drawn *= 4
	}
	s.WellYieldVersion = 1
	if s.LayoutVersion == 0 && s.Rooms[12] != Empty {
		old := s.Rooms
		s.Rooms, s.Paid, s.GardenPower = make([]Room, Cells), make([]int, Cells), make([]uint8, Cells)
		s.LayoutVersion, s.West, s.East = 2, FirstCol, FirstCol+3
		index := func(i int) int {
			row := i / 4
			if row == 4 {
				row = Street + 1
			}
			return row*Cols + FirstCol + i%4
		}
		for i, r := range old[:20] {
			j := index(i)
			if r > Utility {
				return errors.New("invalid legacy room")
			}
			s.Rooms[j] = r
			if r != Empty {
				s.Paid[j] = s.Quote(r)
				if r == Apartment && s.BudgetVersion != 0 {
					s.Paid[j] = 1_800_000
				}
				if r == Well && s.BudgetVersion != 0 {
					s.Paid[j] = 18600
				}
				if r == Beds || (i == 12 && r == Lift) {
					s.Paid[j] = 0
				}
			}
		}
		for i := range s.People {
			p := &s.People[i]
			if p.Home < 0 || p.Home >= 20 {
				return errors.New("invalid legacy home")
			}
			p.Home = index(p.Home)
			t := &p.Travel
			if t.EntryTicks == 0 && t.Level <= 0 {
				t.Level--
			}
			if t.Destination == 4 {
				t.Destination = Street + 1
			}
		}
		if s.StreetLift || old[12] == Lift {
			if s.CarPosition <= 0 {
				s.CarPosition -= FloorTicks
			} else {
				s.CarPosition = 2*s.CarPosition - FloorTicks
			}
		}
		s.fillLobby()
		if s.StreetLift {
			s.Rooms[Founding] = Utility
		}
		for col := s.West; col <= s.East; col++ {
			r := s.Rooms[col]
			if r == Beds || r == Tank {
				s.Rooms[col] = Empty
				deck := s.RoofDeckAt(col)
				s.Rooms[col] = r
				s.moveGarden(col, 0, deck)
			}
		}
		s.LegacyStairLevels = Street - s.RoofDeckRow()
	}
	if len(s.Rooms) < Cells {
		return errors.New("incomplete settlement floor")
	}
	if s.StairEast == 0 {
		s.StairWest, s.StairEast = s.West, s.East
		if s.Rooms[Founding] == Lift {
			s.Rooms[Founding] = Utility
			s.StreetLift = true
		}

	}
	for i := range s.People {
		p := &s.People[i]
		if p.Shift == OffShift && (p.Job == "Cafeteria crew" || p.Job == "Franchise crew" || p.Job == "Roof grower") {
			p.Shift = DayShift
		}
	}
	s.PeakResidents = max(s.PeakResidents, len(s.People))
	s.LiftUnlocked = s.liftAvailable()
	s.Cash += record.Capital
	// Shared freight upgrades were purchased separately from their host shaft.
	// Return their full cost so the player chooses the dedicated shaft location.
	for col := 0; col < Cols; col++ {
		car := s.Cars[col]
		legacy := col == FirstCol && s.Freight
		if !legacy && (car == nil || !car.Freight) {
			continue
		}
		if legacy {
			s.Freight = false
			s.FreightPosition = 0
		}
		if car != nil {
			car.Freight = false
			car.FreightPosition = 0
		}
		refund := s.Quote(FreightLift)
		if service := s.ShaftServices[col]; service != nil {
			refund += len(service.Freight) * ExtraCarCost
			service.Freight = nil
		}
		s.Cash += refund
		s.accounts().Refunds += cents(refund)
		for i := range s.People {
			d := &s.People[i].Delivery
			if d.Column() == col && d.Freight {
				d.Freight = false
				d.Car = 0
				if d.Stage == InTransit {
					d.Walk = 0
				}
			}
		}
	}
	if s.LayoutVersion == 2 {
		// Previously excavated floors were full-width purchases.
		for c := s.West; c <= s.East; c++ {
			if c < 0 || c >= Cols {
				return errors.New("invalid basement bounds")
			}
			s.BasementDepth[c] = len(s.Rooms)/Cols - Rows
		}
		s.appendGround()
		s.LayoutVersion = 3
	}
	return nil
}

type rates struct{ arrival, food, meal, exportPrice int }

func (s *Settlement) dailyRates() rates {
	if s.BudgetVersion == 0 {
		return rates{8, 1, 2, 1}
	}
	return rates{arrival: 480, food: 16, meal: 29, exportPrice: 12}
}
