package arcology

// One paid operator runs one batch per facility per day.
type Recipe struct {
	Description                                string
	Water, Recycling, Chemicals, Power, Output int
}

var recipes = [...]Recipe{
	{"1 water + 1 recycling to fungi", 1, 1, 0, 2, 48},
	{"2 water to 8 chemicals", 2, 0, 0, 6, 8},
	{"3 water + 2 chemicals to crops", 3, 0, 2, 6, 64},
	{"4 water + 3 recycling to fish", 4, 3, 0, 4, 80},
	{"2 water + 2 recycling to dried spirulina", 2, 2, 0, 3, 56},
}

const ChemicalPrice = 12

type ProductionBatch struct{ Output, Ready, Drying int }

func (r Room) Industry() bool { return r >= Mycoculture && r <= Spirulina }
func (r Room) Recipe() Recipe { return recipes[r-Mycoculture] }

func (s *Settlement) runIndustry(sites []int, staffed int, produce func(int, int, int) int) int {
	if len(sites) == 0 {
		return 0
	}
	if s.Production == nil {
		s.Production = make(map[int]ProductionBatch)
	}
	power := 0
	// Manufacture first so imported chemicals only cover the actual shortfall.
	for _, manufacturing := range []bool{true, false} {
		for n, i := range sites {
			r := s.Rooms[i]
			if (r == ChemicalFactory) != manufacturing {
				continue
			}
			recipe := r.Recipe()
			b := s.Production[i]
			b.Ready += b.Drying // also handles whole-day simulation advances
			b.Output, b.Drying = 0, 0
			deficit := max(0, recipe.Chemicals-s.Chemicals)
			cost := deficit * ChemicalPrice
			if n < staffed && s.Water >= recipe.Water && s.Recycling >= recipe.Recycling && s.Cash >= cost {
				if cost > 0 {
					m := s.accounts()
					s.Cash -= cost
					m.ChemicalImports += deficit
					m.ChemicalPurchases += cents(cost)
					m.ImportValue += cents(cost)
				}
				s.Water -= recipe.Water
				s.Recycling -= recipe.Recycling
				s.Chemicals += deficit - recipe.Chemicals
				power += recipe.Power
				if r == Hydroponics && i/Cols > s.LobbyRow() {
					power += 4
				}
				if manufacturing {
					b.Output = produce(AIChemicals, recipe.Output, recipe.Output)
					s.Chemicals += b.Output
				} else {
					meals := recipe.Output * s.farmQuarters() / 4
					b.Output = produce(AIFood, meals, meals)
					if r == Spirulina {
						b.Drying = b.Output
					} else {
						b.Ready += b.Output
					}
					s.Last.Harvest += b.Output
				}
			}
			s.Production[i] = b
		}
	}
	s.dispatchIndustryFood()
	return power
}

func (s *Settlement) releaseIndustryFood() {
	if len(s.Production) == 0 {
		return
	}
	for i, b := range s.Production {
		if b.Drying > 0 {
			b.Ready += b.Drying
			b.Drying = 0
			s.Production[i] = b
		}
	}
	s.dispatchIndustryFood()
}
func (s *Settlement) dispatchIndustryFood() {
	outlet := -1
	for j, room := range s.Rooms {
		if room == Kitchen || room == Franchise {
			outlet = j
			break
		}
	}
	if outlet < 0 {
		return
	}
	for n := range s.People {
		p := &s.People[n]
		i := p.WorkBay - 1
		b := s.Production[i]
		if p.Job != "Plant operator" || p.Delivery.Amount != 0 || b.Ready == 0 {
			continue
		}
		p.Delivery = Delivery{Amount: b.Ready, Garden: i, Outlet: outlet, Stage: ToGarden}
		b.Ready = 0
		s.Production[i] = b
	}
}
