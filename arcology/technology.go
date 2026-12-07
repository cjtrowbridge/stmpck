package arcology

// Technology gates describe access independent of money, vacancies and build sites.
type TechnologyState struct {
	Coop, Harvest, Water, Lifts bool
	Peak                        int
}

func (s *Settlement) Technology() TechnologyState {
	return TechnologyState{s.Coop, s.Harvested, s.Has(Tank) || s.Has(Well), s.liftAvailable(), max(s.PeakResidents, len(s.People))}
}
func (t TechnologyState) Unlocked(r Room) bool {
	switch r {
	case Center, Kitchen:
		return t.Coop
	case Board, Chamber, Franchise:
		return !t.Coop
	case Recycler:
		return t.Harvest
	case CommunityAILab:
		return t.Coop && t.Peak >= 100
	case Datacenter:
		return !t.Coop && t.Peak >= 100
	case Mycoculture, Hydroponics, ChemicalFactory, Aquaculture, Spirulina:
		return t.Peak >= 200
	case Hostel:
		return t.Coop || t.Peak >= 200
	case LargeBiogas:
		return t.Peak >= 100 && t.Unlocked(Biogas)
	case Biogas:
		return t.Coop && t.Harvest && t.Water
	case Treatment:
		return !t.Coop && t.Harvest && t.Water
	case Lift, FreightShaft:
		return t.Lifts
	case Cafe, Pub, Library:
		return t.Peak >= 15
	case Theater:
		return t.Peak >= 20
	case ArtistStudio, Office:
		return t.Peak >= 75
	}
	return true
}
