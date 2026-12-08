package arcology

// Technology gates describe access independent of money, vacancies and build sites.
type TechnologyState struct {
	Coop, Harvest, Water, Lifts bool
	Peak                        int
	Site                        int
	Linked                      bool
	Qualified                   [5]int
}

func (s *Settlement) Technology() TechnologyState {
	t := TechnologyState{Coop: s.Coop, Harvest: s.Harvested, Water: s.Has(Tank) || s.Has(Well), Lifts: s.liftAvailable(), Peak: max(s.PeakResidents, len(s.People)), Site: s.Site}
	if f := s.Manufacture; f != nil {
		t.Linked = f.Linked
		t.Qualified = f.RegionCounts
		for i := range t.Qualified {
			t.Qualified[i] = max(t.Qualified[i], f.Qualified[i])
		}
	}
	return t
}
func (t TechnologyState) Unlocked(r Room) bool {
	if r >= CopperMine && r < RoomCount {
		return (&Settlement{Site: t.Site}).HasDeposit(r)
	}
	if r >= WaferShop && r <= Fab7 {
		return t.Linked && (r <= Fab1000 || t.Qualified[r-Fab1000-1] >= 8)
	}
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
