package arcology

// An odd stride permutes all 8192 names before the sequence repeats.
func (s *Settlement) ResidentName(id int) string {
	first := [...]string{"Ada", "Amir", "Arlo", "Aya", "Bea", "Ben", "Cleo", "Cruz", "Dev", "Drew", "Eli", "Esme", "Finn", "Gia", "Hana", "Iris", "Jae", "Kai", "Leila", "Luca", "Mae", "Milo", "Nia", "Noor", "Omar", "Paz", "Remy", "Rosa", "Sam", "Tess", "Uma", "Zoe"}
	root := [...]string{"Alder", "Apple", "Ash", "Birch", "Black", "Bramble", "Brook", "Cedar", "Clay", "Clear", "Cloud", "Copper", "Elm", "Fair", "Fern", "Flint", "Fox", "Gold", "Green", "Grey", "Hawk", "Hazel", "Holly", "Lark", "Oak", "Pine", "Red", "Rose", "Silver", "Stone", "West", "Willow"}
	end := [...]string{"bank", "brook", "dale", "field", "ford", "hill", "ridge", "wood"}
	n := (uint32(id)*(s.NameSeed>>16|4051) + s.NameSeed) & 8191
	return first[n&31] + " " + root[(n>>5)&31] + end[n>>10]
}

// Fault reports an operating problem for a fitted module. Idle capacity is healthy.
func (s *Settlement) Fault(i int) string {
	if s.Rooms[i].Manufacturing() {
		return s.Plant(i).Reason
	}
	if r := s.Rooms[i]; r.Industry() && s.Day > 0 && s.Production[i].Output == 0 {
		staffed := false
		for n := range s.People {
			p := &s.People[n]
			if p.Job == "Plant operator" && p.WorkBay == i+1 {
				staffed = true
				break
			}
		}
		if !staffed {
			return "Needs operator"
		}
		recipe := r.Recipe()
		if s.Water < recipe.Water {
			return "Needs water"
		}
		if s.Recycling < recipe.Recycling && !(r == Mycoculture && s.Goods("sawdust") > 0) {
			return "Needs recycling"
		}
		if s.Cash < ChemicalPrice*max(0, recipe.Chemicals-s.Chemicals) {
			return "Needs chemical imports"
		}
	}
	switch s.Rooms[i] {
	case Well:
		if s.Table() > s.WellDepth {
			return "Dry well — redrill"
		}
	case Biogas, Treatment, LargeBiogas:
		if s.Sewage > 0 && s.Water == 0 && s.Last.Treated == 0 {
			return "Needs process water"
		}
	case Utility:
		if s.Last.GridShort > 0 {
			return "Power shortfall"
		}
	case Kitchen, Franchise:
		if s.Last.Served < len(s.People) && s.Food == 0 && s.Day > 0 {
			return "Meal shortage"
		}
	case Lift:
		if !s.LiftStop(i / Cols) {
			return "Disconnected lift stop"
		}
	case Beds:
		if len(s.People) > 0 && s.Day > 0 {
			for j := range s.People {
				p := &s.People[j]
				if p.Job == "Roof grower" && s.Workplace(p) == i {
					return ""
				}
			}
			return "Needs a grower"
		}
	}
	return ""
}
