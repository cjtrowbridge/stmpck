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
// shell, utility room, charter rooms and roof beds are contributed assets.
var projectCosts = [...]int{
	Lift: 150_000, Apartment: 1_800_000, Tank: 24_000, Recycler: 180_000,
	Biogas: 380_000, Treatment: 300_000, Franchise: 480_000, Utility: 0,
}

func (s *Settlement) Quote(r Room) int {
	if s.BudgetVersion == 0 {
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
	if record.Capital < 0 || record.Cash < 0 || record.Capital > math.MaxInt-record.Cash {
		return errors.New("invalid settlement balance")
	}
	*s = Settlement(record.saved)
	if s.Rooms[Street*Cols] == Lift {
		s.Rooms[Street*Cols] = Utility
		s.StreetLift = true
	}
	s.moveRoof(0, s.RoofDeckRow()) // Earlier saves kept rooftop equipment in the top grid row.
	s.LiftUnlocked = s.liftAvailable()
	s.Cash += record.Capital
	return nil
}

type rates struct{ arrival, coopWage, corpWage, coopRent, corpRent, food, meal, exportPrice int }

func (s *Settlement) dailyRates() rates {
	if s.BudgetVersion == 0 {
		return rates{8, 3, 5, 1, 2, 1, 2, 1}
	}
	return rates{arrival: 480, coopWage: 116, corpWage: 144, coopRent: 12, corpRent: 16, food: 16, meal: 29, exportPrice: 12}
}
