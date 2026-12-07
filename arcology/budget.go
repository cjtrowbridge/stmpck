package arcology

const OperatingReserve = 150_000
const WaterLitresPerUnit = 1_000
const SewageLitresPerResident = 150
const TreatmentLoads = 120
const TankUnits = 12

// Fit-outs use the existing structure and service connections. The founding
// shell, street lift, charter rooms and roof beds are contributed assets.
var projectCosts = [...]int{
	Lift: 150_000, Apartment: 1_800_000, Tank: 24_000, Recycler: 180_000,
	Biogas: 380_000, Treatment: 300_000, Franchise: 480_000,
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
func (s *Settlement) ConstructionFunds() int {
	if s.BudgetVersion == 0 {
		return s.Cash
	}
	return s.Capital
}
func (s *Settlement) commitProject(cost int) bool {
	if cost > s.ConstructionFunds() {
		return false
	}
	if s.BudgetVersion == 0 {
		s.Cash -= cost
	} else {
		s.Capital -= cost
	}
	return true
}

// Reinvest only earnings above the founding working-capital reserve.
func (s *Settlement) Reinvest() {
	if s.BudgetVersion == 1 && s.Cash > OperatingReserve {
		s.Capital += s.Cash - OperatingReserve
		s.Cash = OperatingReserve
	}
}

type rates struct{ arrival, coopWage, corpWage, coopRent, corpRent, food, meal, exportPrice int }

func (s *Settlement) dailyRates() rates {
	if s.BudgetVersion == 0 {
		return rates{8, 3, 5, 1, 2, 1, 2, 1}
	}
	return rates{arrival: 480, coopWage: 116, corpWage: 144, coopRent: 12, corpRent: 16, food: 16, meal: 29, exportPrice: 12}
}
