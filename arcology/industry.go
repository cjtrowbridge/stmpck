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
const ChemicalSalePrice = 10

type ProductionBatch struct{ Output, Ready, Drying, Packing int }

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
	// Staffed facilities draw chemicals from finished stock before purchasing imports.
	for n, i := range sites {
		r := s.Rooms[i]

		recipe := r.Recipe()
		b := s.Production[i]
		if recipe.Chemicals > 0 {
			s.ChemicalMarket = true
			s.Last.ChemicalDemand += recipe.Chemicals
		}
		b.Output, b.Drying = 0, 0
		deficit := max(0, recipe.Chemicals-s.Chemicals)
		cost := deficit * ChemicalPrice
		useSawdust := r == Mycoculture && s.Goods("sawdust") > 0
		if useSawdust {
			recipe.Recycling = 0
		}
		if n < staffed && s.Water >= recipe.Water && s.Recycling >= recipe.Recycling && s.Cash >= cost {
			if cost > 0 {
				m := s.accounts()
				s.Cash -= cost
				m.ChemicalImports += deficit
				m.ChemicalPurchases += cents(cost)
				m.ImportValue += cents(cost)
			}
			s.Last.IndustryWater += recipe.Water
			s.Last.ChemicalIn += deficit
			s.Last.ChemicalUsed += recipe.Chemicals
			if useSawdust {
				s.moveGoods("sawdust", -1)
			}
			s.Water -= recipe.Water
			s.Recycling -= recipe.Recycling
			s.Chemicals += deficit - recipe.Chemicals
			power += recipe.Power
			if r == Hydroponics && i/Cols > s.LobbyRow() {
				power += 4
			}
			if r == ChemicalFactory {
				b.Output = produce(AIChemicals, recipe.Output, recipe.Output)
				b.Packing = b.Output
			} else {
				meals := recipe.Output * s.farmQuarters() / 4
				b.Output = produce(AIFood, meals, meals)
				if r == Spirulina {
					b.Drying = b.Output
				} else {
					b.Packing = b.Output
				}
				s.Last.IndoorMeals[r-Mycoculture] += b.Output
				s.Last.Harvest += b.Output
			}
		}
		s.Production[i] = b
	}
	s.dispatchIndustryFood()
	return power
}

func (s *Settlement) finishBatches() {
	for i, b := range s.Production {
		if b.Packing == 0 && b.Drying == 0 {
			continue
		}
		if s.Rooms[i] == ChemicalFactory {
			s.Chemicals += b.Packing
			s.Last.ChemicalMade += b.Packing
		} else {
			b.Ready += b.Packing + b.Drying
		}
		b.Packing, b.Drying = 0, 0
		s.Production[i] = b
	}
}
func (s *Settlement) releaseIndustryFood() {
	s.finishBatches()
	if s.ExportChemicals {
		n := max(0, s.Chemicals-s.Last.ChemicalDemand)
		if n > 0 {
			s.Chemicals -= n
			s.Last.ChemicalOut += n
			s.Cash += n * ChemicalSalePrice
			m := s.accounts()
			m.ChemicalExports += n
			m.ChemicalSales += cents(n * ChemicalSalePrice)
			m.ExportValue += cents(n * ChemicalSalePrice)
		}
	}
	s.dispatchIndustryFood()
}
func (s *Settlement) dispatchIndustryFood() {
	outlets := s.foodOutlets()
	if len(outlets) == 0 {
		return
	}
	for n := range s.People {
		p := &s.People[n]
		i := p.WorkBay - 1
		b := s.Production[i]
		if p.Job != "Plant operator" || p.Delivery.Amount != 0 || b.Ready == 0 {
			continue
		}
		p.Delivery = Delivery{Amount: b.Ready, Garden: i, Outlet: outlets[(s.Day+n)%len(outlets)], Stage: ToGarden}
		b.Ready = 0
		s.Production[i] = b
	}
}
