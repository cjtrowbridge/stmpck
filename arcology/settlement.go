// Package arcology models the opening settlement and its daily accounts.
package arcology

import (
	"fmt"
	"time"
)

type Room uint8

const (
	Empty Room = iota
	Lift
	Board
	Chamber
	Center
	Kitchen
	Apartment
	Beds
	Tank
	Well
	Recycler
	Biogas
	Treatment
	Franchise
	Utility
	Lobby
	FreightLift
	LobbySeating
	Solar
	Wind
	OneBed
	TwoBed
	ThreeBed
	SolarGarden
	Pub
	Theater
	Library
	ArtistStudio
	Office
	Stairwell
	FreightShaft
	Cafe
	LargeBiogas
	CommunityAILab
	Datacenter
	Hostel
	Mycoculture
	ChemicalFactory
	Hydroponics
	Aquaculture
	Spirulina
)
const ApartmentPlaces = 3
const FarmJobs = 4
const cafeteriaJobs = 4
const franchiseJobs = 8
const Cols = 50
const Rows = 6
const Cells = Cols * Rows
const Street = 4
const FirstCol = (Cols - 4) / 2
const Founding = (Street-1)*Cols + FirstCol

var names = [...]string{"Open bay", "Elevator shaft", "Boardroom", "Chamber of Commerce", "Community center", "Community Cafeteria", "Studio apt", "Roof garden", "Rain tank", "Well", "Recycling", "Biogas", "Treatment", "Grist's Lunch", "Utility room", "Lobby", "Freight elevator", "Lobby seating", "Solar array", "Wind turbine", "1b apt", "2b apt", "3b apt", "Solarpunk rooftop garden", "Pub", "Movie theater", "Library", "Artist studios", "Office space", "Stairwell", "Freight shaft", "Cafe", "Large biogas reactor", "Community AI lab", "Datacenter", "Hostel", "Mycoculture", "Chemical factory", "Hydroponic farm", "Aquaculture", "Spirulina bioreactor"}
var legacyCosts = [...]int{0, 6, 0, 0, 0, 0, 12, 0, 9, 12, 14, 18, 18, 10, 0, 0, 10, 1}

func (r Room) Name() string {
	if r.Manufacturing() {
		return catalog[r].Name
	}
	return names[r]
}

type Resident struct {
	MonthlyLeisurePoints                      int       `json:",omitempty"`
	Shift                                     WorkShift `json:",omitempty"`
	VisitBay                                  int       `json:",omitempty"` // One-based evening destination.
	Admitted                                  bool      `json:",omitempty"`
	MonthlyLeisure                            int       `json:",omitempty"`
	WorkBay                                   int       `json:",omitempty"` // One-based bay assigned at payroll; zero for older saves.
	SpendingMonth                             string
	MonthlyFood, MonthlyHousing, MonthlyWages int
	Delivery                                  Delivery
	Travel                                    Passenger
	ID, Home, Cash, Wage, Rent, Meal, Hungry  int
	Job                                       string
}
type Ledger struct {
	IndoorMeals                                                                                [5]int
	FoodDemand, FoodTradeDollars, ProcessWater, IndustryWater, IndustryPower                   int
	FactoryChemicalDemand, ChemicalMade, ChemicalUsed, ChemicalDemand, ChemicalIn, ChemicalOut int

	AI                                                                                                                                                     [AIKinds]AIOutput
	GridIn, GridOut, GridShort, WaterNet, FoodNet, SolarPower, WindPower                                                                                   int
	Harvest, Imported, Exported, Served, Arrivals, Departures, Payroll, Rent, Sales, Duties, Dividends, Pumped, Rain, Treated, Recovered, Power, PowerUsed int
}
type Settlement struct {
	Site          int            `json:",omitempty"`
	Manufacture   *Manufacturing `json:",omitempty"`
	PurchasedFood int            `json:",omitempty"` // Unsold wholesale meals already paid for by the food operator.

	ChemicalMarket, ExportChemicals bool                    `json:",omitempty"`
	Chemicals                       int                     `json:",omitempty"`
	Production                      map[int]ProductionBatch `json:",omitempty"`
	MonthlyHostels                  map[int]bool            `json:",omitempty"`
	AICarry                         [AIKinds]AIFraction
	UpperRows                       int  `json:",omitempty"`
	FullStairwells                  bool `json:",omitempty"`
	HarvestRemainder                int  `json:",omitempty"` // Fraction of a meal in units of 1/64.

	GarageBays    uint64                `json:",omitempty"`
	ShaftServices map[int]*ShaftService `json:",omitempty"`

	// Saved founding boundaries keep the original stairs at their built locations.
	StairWest, StairEast int
	Cars                 map[int]*ElevatorCar `json:",omitempty"`

	NameSeed                 uint32 `json:",omitempty"`
	PeakResidents            int    `json:",omitempty"`
	LeisureCoopCash          int    `json:",omitempty"` // Separate operator in a partnership settlement.
	HourlyCents, MonthlyRent int
	DontPause                bool `json:",omitempty"`
	RentSet                  bool
	Patrons                  map[int]uint64 `json:",omitempty"`
	GardenPower              []uint8
	Years                    []MonthAccounts `json:",omitempty"` // Closed months grouped by calendar year.
	WellYieldVersion         int             `json:",omitempty"`
	AutoRedrill              bool            `json:",omitempty"`
	Months                   []MonthAccounts `json:",omitempty"`
	// Heights above the lobby. Zero is the original, unextended shell.
	AccessFloors                                                                 [Cols]int
	BasementDepth                                                                [Cols]int
	StairRise                                                                    [2]int
	CalendarStart                                                                string
	Speed                                                                        int
	LegacyStairLevels                                                            int
	CreditCents                                                                  int
	LayoutVersion, West, East                                                    int
	Paid                                                                         []int
	Freight                                                                      bool
	FreightPosition, RoofStock                                                   int
	LiftUnlocked, StreetLift                                                     bool
	CarPosition                                                                  int // Distance from street level in lift ticks, positive downward.
	BudgetVersion                                                                int
	DayTick                                                                      int
	Coop                                                                         bool
	Rooms                                                                        []Room
	People                                                                       []Resident
	ShopCash                                                                     int
	Day, Cash, Food, Water, Sewage, Garbage, Recycling, WellDepth, Drawn, Serial int
	Harvested, Export                                                            bool
	Last                                                                         Ledger
	Departure                                                                    string
}

func New(coop bool) Settlement {
	s := Settlement{Rooms: make([]Room, Cells), Paid: make([]int, Cells), GardenPower: make([]uint8, Cells), StairWest: FirstCol, StairEast: FirstCol + 5, LayoutVersion: 3, West: FirstCol, East: FirstCol + 5, Coop: coop, Export: true, Cash: 10_000_000, BudgetVersion: 1}
	s.appendGround()
	if !coop {
		s.ShopCash = 50_000
	}
	s.FullStairwells = true
	s.WellYieldVersion = 1
	s.Rooms[Founding] = Utility
	s.Rooms[Founding+4] = Office
	s.fillLobby()
	s.GarageBays = 1 << FirstCol
	if coop {
		s.Cash = 5_000_000
		s.Rooms[Founding+1] = Center
		s.Rooms[Founding+2] = Kitchen
	} else {
		s.Rooms[Founding+1] = Board
		s.Rooms[Founding+2] = Chamber
	}
	return s
}
func (s *Settlement) Has(r Room) bool {
	if r == Lift && s.StreetLift {
		return true
	}
	for _, v := range s.Rooms {
		if v == r {
			return true
		}
	}
	return false
}

const WellDailyYield = 24
const waterPerMeter = 21912      // Four meters at full yield lasts 3,652 pumping days.
func (s *Settlement) Table() int { return 8 + s.Drawn/waterPerMeter }
func (s *Settlement) DrillCost() int {
	depth := s.Table() + 3
	if s.BudgetVersion == 0 {
		return 2 * depth
	}
	// Mobilize the rig, then pay for added casing and the deeper lift.
	return 6_000 + max(0, depth-s.WellDepth)*600 + depth*100
}

// An occupied eastern bay from an older save keeps its own fit-out.
func (s *Settlement) RoomAnchor(i int) int {
	if i >= 0 && i < len(s.Rooms) && s.Rooms[i] == Empty {
		for below := 1; below <= 2 && i+below*Cols < len(s.Rooms); below++ {
			for dx := 0; dx <= min(i%Cols, 3); dx++ {
				anchor := i + below*Cols - dx
				r := s.Rooms[anchor]
				if r.Height() > below && r.Width() > dx {
					return anchor
				}
			}
		}
		for offset := 1; offset <= min(i%Cols, 3); offset++ {
			r := s.Rooms[i-offset]
			if r.Width() > offset {
				return i - offset
			}
			if r != Empty {
				break
			}
		}
	}
	return i
}
func (s *Settlement) validFootprint(i int) bool {
	r := s.Rooms[i]
	row := i / Cols
	top := row - r.Height() + 1
	if top < 0 || i%Cols+r.Width() > Cols || (top <= s.LobbyRow() && row >= s.LobbyRow()) {
		return false
	}
	for dy := 0; dy < r.Height(); dy++ {
		for dx := 0; dx < r.Width(); dx++ {
			j := i - dy*Cols + dx
			if s.RoomAnchor(j) != i {
				return false
			}
		}
	}
	return true
}
func (r Room) Width() int {
	if r.Manufacturing() {
		return catalog[r].Width
	}
	switch r {
	case Kitchen, Chamber, TwoBed, Library, ArtistStudio, Office, LargeBiogas, Spirulina:
		return 2
	case ThreeBed, Pub, Theater, Hostel:
		return 3
	case CommunityAILab, Datacenter, Mycoculture, Hydroponics, ChemicalFactory, Aquaculture:
		return 4
	}
	return 1
}
func (r Room) Height() int {
	if r.Manufacturing() {
		return catalog[r].Height
	}
	if r == Spirulina {
		return 3
	}
	if r == LargeBiogas || r.Industry() {
		return 2
	}
	return 1
}
func (r Room) Housing() bool { return r == Apartment || r == Hostel || r >= OneBed && r <= ThreeBed }
func (s *Settlement) RoomName(i int) string {
	if s.IsGarage(i) {
		return "Garage"
	}
	if s.Rooms[i] == Beds && s.GardenPower[i] == 3 {
		return SolarGarden.Name()
	}
	return s.Rooms[i].Name()
}
func (s *Settlement) fits(i int, r Room) bool {
	col := i % Cols
	end := col + r.Width() - 1
	if col < s.StairWest && end >= s.StairWest || col <= s.StairEast && end > s.StairEast {
		return false
	}
	if i%Cols+r.Width() > Cols {
		return false
	}
	if r.Height() > 1 {
		row := i / Cols
		top := row - r.Height() + 1
		if top < 0 || s.Rooms[i] != Empty || (top <= s.LobbyRow() && row >= s.LobbyRow()) {
			return false
		}
		for j := 0; j < r.Width(); j++ {
			if row > s.BasementBottom(col+j)+1 {
				return false
			}
			for y := top; y < row; y++ {
				upper := y*Cols + col + j
				if s.Rooms[upper] != Empty || s.RoomAnchor(upper) != upper || s.MachineryAt(col+j, y) {
					return false
				}
			}
		}
	}
	for j := 1; j < r.Width(); j++ {
		if s.MachineryAt((i+j)%Cols, i/Cols) || s.Rooms[i+j] != Empty || s.RoomAnchor(i+j) != i+j {
			return false
		}
	}
	return true
}

// RoofDeckAt returns the outdoor bay above the local shell (-1 above the map).
// Existing garden beds also establish a slab in older flat-roof settlements.
func (s *Settlement) RoofDeckAt(col int) int {
	deck := s.roofDeckWithoutHoist(col)
	if head := s.MachineryRow(col); head < s.LobbyRow() {
		return min(deck, head-1)
	}
	return deck
}
func (s *Settlement) roofDeckWithoutHoist(col int) int {
	for row := 0; row < s.LobbyRow(); row++ {
		r := s.Rooms[s.RoomAnchor(row*Cols+col)]
		if r == Beds || r == Tank {
			return min(row, s.LobbyRow()-1-s.AccessFloors[col])
		}
		if r != Empty {
			return min(row-1, s.LobbyRow()-1-s.AccessFloors[col])
		}
	}
	return s.LobbyRow() - 1 - s.AccessFloors[col]
}
func (s *Settlement) RoofDeckRow() int {
	deck := s.LobbyRow() - 1
	for col := s.West; col <= s.East; col++ {
		deck = min(deck, s.RoofDeckAt(col))
	}
	return deck
}

func (s *Settlement) liftAvailable() bool {
	return s.PeakResidents >= 50 || s.LiftUnlocked || s.StreetLift || len(s.People) >= 50
}

func (s *Settlement) Options(i int) []Room {
	if i < 0 || i >= len(s.Rooms) || s.RoomAnchor(i) != i {
		return nil
	}
	row, col := i/Cols, i%Cols
	if s.MachineryAt(col, row) {
		r := Lift
		if s.FreightOnly(col) {
			r = FreightShaft
		}
		if row < s.LobbyRow()-2 && !s.liftAvailable() {
			return nil
		}
		for _, opt := range s.transportOptions(i) {
			if opt == r {
				return []Room{r}
			}
		}
		return nil
	}
	if row > s.BasementBottom(col) && !s.liftAvailable() {
		return nil
	}
	if row > s.BasementBottom(col)+1 {
		return nil
	}
	if row < s.LobbyRow()-3 && !s.liftAvailable() {
		if col < s.West || col > s.East || row != s.RoofDeckAt(col) {
			return nil
		}
		switch s.Rooms[i] {
		case Empty:
			return []Room{Beds, SolarGarden, Tank}
		case Beds:
			if s.GardenPower[i] != 3 {
				return []Room{SolarGarden}
			}
		}
		return nil
	}
	if s.Rooms[i] == Lobby || s.Rooms[i] == LobbySeating {
		return s.transportOptions(i)
	}
	if s.Rooms[i] != Empty && s.Rooms[i] != Beds {
		return nil
	}
	if col < s.West-1 || col > s.East+1 {
		return nil
	}
	if row == s.LobbyRow() {
		return append([]Room{Lobby, LobbySeating}, s.transportOptions(i)...)
	}
	tech := s.Technology()
	rooms := []Room{Apartment}
	for _, r := range []Room{Franchise, Well, Recycler, Biogas, Treatment, LargeBiogas, Mycoculture, ChemicalFactory, Hydroponics, Aquaculture, Spirulina} {
		if tech.Unlocked(r) && s.fits(i, r) && (r != Well || !s.Has(Well)) {
			rooms = append(rooms, r)
		}
	}
	rooms = append(rooms, s.transportOptions(i)...)
	for _, r := range []Room{Utility, Center, Board, Kitchen, Chamber, CommunityAILab, Datacenter} {
		if tech.Unlocked(r) && !s.Has(r) && s.fits(i, r) {
			rooms = append(rooms, r)
		}
	}
	for _, r := range []Room{OneBed, TwoBed, ThreeBed, Pub, Theater, Library, ArtistStudio, Office, Cafe, Hostel} {
		if tech.Unlocked(r) && s.fits(i, r) {
			rooms = append(rooms, r)
		}
	}
	for r := WaferShop; r < RoomCount; r++ {
		if !tech.Unlocked(r) || !s.fits(i, r) || r >= CopperMine && !s.OnDeposit(i, r) || r.Fab() && !s.FabReady(r) {
			continue
		}
		rooms = append(rooms, r)
	}
	rooms = append(rooms, Tank)
	if col >= s.West && col <= s.East && row == s.RoofDeckAt(col) {
		if s.Rooms[i] == Empty {
			rooms = append(rooms, Beds)
		}
		if s.GardenPower[i] != 3 {
			rooms = append(rooms, SolarGarden)
		}
	}
	return rooms
}
func (s *Settlement) raiseGarden(i int) {
	col := i % Cols
	deck := s.RoofDeckAt(col)
	if deck >= i/Cols && (s.Rooms[deck*Cols+col] == Beds || s.Rooms[deck*Cols+col] == Tank) {
		s.moveGarden(col, deck, i/Cols-1)
	}
}
func (s *Settlement) Build(i int, r Room) bool {
	for _, v := range s.Options(i) {
		if v == r && s.commitProject(s.Quote(r)) {
			s.fitFab(r)
			s.extendBasement(i, r)
			s.accounts().Construction += cents(s.Quote(r))
			if r == SolarGarden {
				s.Rooms[i] = Beds
				s.GardenPower[i] = 3
				s.Paid[i] += s.Quote(r)
			} else if r == Lift || r == Stairwell || r == FreightShaft {
				s.buildTransport(i, r)
				if r == Lift {
					s.BalanceLiftQueues()
				}
			} else {
				s.connectRoof(i-(r.Height()-1)*Cols, r)
				if r != Beds {
					for j := 0; j < r.Width(); j++ {
						s.raiseGarden(i + j)
					}
				}
				s.Rooms[i] = r
				s.Paid[i] = s.Quote(r)
				s.expandTo(i%Cols, r)
				s.fillLobby()
			}
			if r == Well {
				s.WellDepth = s.Table() + 3
			}
			return true
		}
	}
	return false
}
func (s *Settlement) moveGarden(col, from, to int) {
	if from == to {
		return
	}
	src, dst := from*Cols+col, to*Cols+col
	for i := range s.People {
		p := &s.People[i]
		if p.Job == "Roof grower" && p.WorkBay == src+1 {
			if to >= 0 {
				p.WorkBay = dst + 1
			} else {
				p.Job = "Seeking work"
				p.Shift = OffShift
				p.WorkBay = 0
			}
		}
		d := &p.Delivery
		if d.Amount == 0 || d.Garden != src {
			continue
		}
		if d.Stage == ToGarden && to >= 0 {
			d.Garden = dst
		} else {
			s.RoofStock += d.Amount
			*d = Delivery{}
		}
	}
	if to < 0 {
		// There is no plantable bay above the top of the map.
		s.Cash += s.Paid[src]
		s.accounts().Refunds += cents(s.Paid[src])
	} else {
		s.GardenPower[dst] = s.GardenPower[src]
		s.Rooms[dst], s.Paid[dst] = s.Rooms[src], s.Paid[src]
	}
	s.GardenPower[src] = 0
	s.Rooms[src], s.Paid[src] = Empty, 0
}
func (s *Settlement) Redrill() bool {
	if !s.Has(Well) || s.Table() <= s.WellDepth || !s.commitProject(s.DrillCost()) {
		return false
	}

	s.accounts().Drilling += cents(s.DrillCost())
	s.WellDepth = s.Table() + 3
	return true
}

// A day spans twelve seconds at the simulation's fixed 60 updates per second.
const DayTicks = 720

func (s *Settlement) Tick() bool {
	if s.DayTick == shiftEnd {
		s.planVisits()
	}
	if s.DayTick == DayTicks/2 {
		s.releaseIndustryFood()
	}
	s.tickLift()
	s.tickDeliveries()
	s.DayTick++
	if s.DayTick < DayTicks {
		return false
	}
	s.DayTick = 0
	s.NextDay()
	return true
}
func (s *Settlement) NextDay() {
	s.releaseIndustryFood()
	rates := s.dailyRates()
	s.Day++
	m := s.accounts()
	s.Last = Ledger{}
	l := &s.Last
	s.completeProduction()
	counts := [RoomCount]int{}
	for _, r := range s.Rooms {
		counts[r]++
	}
	// One arriving household can fill a connected apartment each day.
	if counts[Apartment]+counts[OneBed]+counts[TwoBed]+counts[ThreeBed]+counts[Hostel] > 0 {
		occupancy := make([]int, len(s.Rooms))
		for _, p := range s.People {
			occupancy[p.Home]++
		}
		for i, r := range s.Rooms {
			if r.Housing() && occupancy[i] < r.Places() {
				s.Serial++
				s.People = append(s.People, Resident{Travel: Passenger{EntryTicks: EntryWalk}, ID: s.Serial, Home: i, Cash: rates.arrival})
				l.Arrivals++
				break
			}
		}
	}
	s.PeakResidents = max(s.PeakResidents, len(s.People))
	if len(s.People) >= 50 {
		s.LiftUnlocked = true
	}
	ai := counts[CommunityAILab]+counts[Datacenter] > 0
	produce := func(kind, base, roomForBonus int) int {
		if !ai {
			return base
		}
		return s.aiProduction(kind, base, roomForBonus)
	}
	waterBefore := s.Water
	space := max(0, 24+counts[Tank]*TankUnits-s.Water)
	if s.Day%3 != 0 {
		base := min(space, 4*counts[Tank])
		l.Rain = produce(AIWater, base, space-base)
	}
	if counts[Well] > 0 && s.AutoRedrill && s.Table() > s.WellDepth {
		s.Redrill()
	}
	if counts[Well] > 0 && s.Table() <= s.WellDepth {
		base := min(space-l.Rain, WellDailyYield)
		priorFee := l.AI[AIWater].Fee
		l.Pumped = produce(AIWater, base, space-l.Rain-base)
		s.Drawn += l.Pumped + l.AI[AIWater].Fee - priorFee
	}
	s.Water += l.Rain + l.Pumped
	shiftPay := (8*s.WageRate() + 99) / 100
	date := s.civilDate()
	days := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	dailyCharge := func(monthly int) int { return monthly*date.Day()/days - monthly*(date.Day()-1)/days }
	rentDaily := dailyCharge(s.RentRate())
	occupants, seen := make([]int, len(s.Rooms)), make([]int, len(s.Rooms))
	for _, p := range s.People {
		occupants[p.Home]++
	}
	// Commercial tenants fund their own payroll and pay the cooperative twice the residential unit rate.
	lease := (counts[ArtistStudio] + counts[Office]) * dailyCharge(s.CommercialRentRate())
	if s.Coop {
		s.Cash += lease
		m.CommercialRent += cents(lease)
	} else {
		s.LeisureCoopCash += lease
	}
	var tenants []int
	var farms, kitchens, shops, outlets, facilities, factories []int
	for i, room := range s.Rooms {
		if room.Manufacturing() {
			factories = append(factories, i)
		}
		switch room {
		case Mycoculture, ChemicalFactory, Hydroponics, Aquaculture, Spirulina:
			facilities = append(facilities, i)
		case Beds:
			farms = append(farms, i)
		case Cafe, Pub:
			outlets = append(outlets, i)
		case Kitchen:
			kitchens = append(kitchens, i)
			outlets = append(outlets, i)
		case ArtistStudio, Office:
			tenants = append(tenants, i)
		case Franchise:
			shops = append(shops, i)
			outlets = append(outlets, i)
		}
	}
	tenantIndex, filled := 0, 0
	var studioPay, officePay int
	if len(tenants) > 0 {
		studioPay = (8*s.TenantHourlyPay(ArtistStudio) + 99) / 100
		officePay = (8*s.TenantHourlyPay(Office) + 99) / 100
	}
	growers, cooks, clerks, operators, makers := 0, 0, 0, 0, 0
	for i := range s.People {
		p := &s.People[i]
		p.Shift, p.VisitBay, p.Admitted = OffShift, 0, false
		p.Wage, p.WorkBay, p.Job = 0, 0, "Seeking work"
		pay := shiftPay
		payer := &s.Cash
		switch {
		case growers < len(farms)*FarmJobs && s.Cash >= shiftPay:
			p.Job, p.WorkBay = "Roof grower", farms[growers/FarmJobs]+1
			growers++
		case s.Coop && cooks < len(kitchens)*cafeteriaJobs && s.Cash >= shiftPay:
			p.Job, p.WorkBay = "Cafeteria crew", kitchens[cooks/cafeteriaJobs]+1
			cooks++
		case !s.Coop && clerks < len(shops)*franchiseJobs && s.ShopCash >= shiftPay:
			p.Job, p.WorkBay = "Franchise crew", shops[clerks/franchiseJobs]+1
			clerks++
			payer = &s.ShopCash
		case operators < len(facilities) && s.Cash >= shiftPay:
			p.Job, p.WorkBay = "Plant operator", facilities[operators]+1
			operators++
		case makers < len(factories) && s.Cash >= shiftPay:
			p.Job, p.WorkBay = "Factory operator", factories[makers]+1
			makers++
		case tenantIndex < len(tenants):
			bay := tenants[tenantIndex]
			p.Job = "Office worker"
			pay = officePay
			if s.Rooms[bay] == ArtistStudio {
				p.Job = "Artist"
				pay = studioPay
			}
			p.WorkBay = bay + 1
			payer = nil
			filled++
			if filled == s.Rooms[bay].TenantJobs() {
				tenantIndex++
				filled = 0
			}
		}
		if p.WorkBay != 0 {
			p.Shift = DayShift
			p.Wage = pay
			if payer != nil {
				*payer -= p.Wage
			}
			if payer == &s.Cash {
				m.Payroll += cents(p.Wage)
			}
			p.Cash += p.Wage
			l.Payroll += p.Wage
		}
	}
	// Sixteen growers produce 150 baseline meals per day. Keep partial
	// meals across harvests so even a single grower gets the full adjustment.
	yield := growers*150*s.farmQuarters() + s.HarvestRemainder
	l.Harvest, s.HarvestRemainder = yield/64, yield%64
	l.Harvest = produce(AIFood, l.Harvest, l.Harvest)
	s.assignHarvest(l.Harvest)
	if l.Harvest > 0 {
		s.Harvested = true
	}
	l.FoodDemand = len(s.People)
	industryPower := s.runIndustry(facilities, operators, produce) + s.runFactories(factories, makers)
	diners := 0
	if len(outlets) > 0 {
		diners = len(s.People)
	}
	payer := &s.Cash
	if !s.Coop {
		payer = &s.ShopCash
	}
	// All food counters place one pooled order, net of pantry stock. Between
	// wholesale deliveries buy only meals needed to avoid missing this service.
	covers := diners
	if s.Day%FoodDeliveryDays == 1 {
		covers *= FoodDeliveryDays
	}
	l.Imported = min(*payer/rates.food, max(0, covers-s.Food))
	s.Food += l.Imported
	s.PurchasedFood += l.Imported
	*payer -= l.Imported * rates.food
	m.ImportMeals += l.Imported
	imports := cents(l.Imported * rates.food)
	m.ImportValue += imports
	if payer == &s.Cash {
		m.FoodPurchases += imports
	}
	// Serve prepaid stock first. A franchise pays the farm only for local meals sold.
	prepaid := s.PurchasedFood
	local := s.Food - prepaid
	if !s.Coop {
		local = min(local, s.ShopCash/rates.food)
	}
	available := prepaid + local
	staying := s.People[:0]
	for _, p := range s.People {
		rent, price := rentDaily, 0
		// Divide the unit rent exactly, rotating the extra dollars between tenants.
		n := occupants[p.Home]
		tenant := (seen[p.Home] + date.Day()) % n
		seen[p.Home]++
		rent = rentDaily / n
		if tenant < rentDaily%n {
			rent++
		}
		if s.Rooms[p.Home] == Hostel {
			rent = 10
			if s.MonthlyHostels[p.Home] {
				rent = dailyCharge(300)
			}
		}
		if p.SpendingMonth != m.Month {
			p.SpendingMonth = m.Month
			p.MonthlyLeisurePoints = 0
			p.MonthlyLeisure = 0
			p.MonthlyFood = 0
			p.MonthlyHousing = 0
			p.MonthlyWages = 0
		}
		p.MonthlyWages += p.Wage
		if !s.Coop {
			price = rates.meal
		}
		p.Rent = min(rent, p.Cash)
		p.MonthlyHousing += p.Rent
		p.Cash -= p.Rent
		s.Cash += p.Rent
		l.Rent += p.Rent
		p.Meal = 0
		if available > 0 && p.Cash >= price {
			available--
			p.Cash -= price
			p.Meal = price
			p.MonthlyFood += p.Meal
			s.Food--
			if len(outlets) > 0 {
				// Meals draw from the shared pantry. Rotate service across open counters.
				s.countPatron(outlets[(s.Day+l.Served)%len(outlets)])
			}
			l.Served++
			l.Sales += price
			p.Hungry = 0
		} else {
			p.Hungry++
		}
		if p.Hungry >= 3 {
			s.Departure = fmt.Sprintf("%s left after 3 missed meals", s.ResidentName(p.ID))
			l.Departures++
			s.returnHarvest(p.Delivery)
		} else {
			staying = append(staying, p)
		}
	}
	s.PurchasedFood -= min(prepaid, l.Served)
	s.People = staying
	m.Arrivals += l.Arrivals
	m.Departures += l.Departures
	m.Rent += cents(l.Rent)
	if !s.Coop {
		s.ShopCash += l.Sales
		// Unsold local meals stay in the community pantry.
		usedLocal := max(0, l.Served-prepaid)
		s.ShopCash -= usedLocal * rates.food
		s.Cash += usedLocal * rates.food
		m.LocalSales += cents(usedLocal * rates.food)
		duties := min(s.ShopCash, l.Imported*rates.food/5)
		s.ShopCash -= duties
		s.Cash += duties
		m.ImportDuties += cents(duties)
		l.Duties = duties
		shopWages := 0
		for _, p := range s.People {
			if p.Job == "Franchise crew" {
				shopWages += p.Wage
			}
		}
		profit := max(0, l.Sales-l.Served*rates.food-shopWages-duties)
		l.Dividends = min(s.ShopCash, (profit*3)/4)
		s.ShopCash -= l.Dividends
	}
	if s.Export {
		l.Exported = max(0, s.Food-max(s.PurchasedFood, diners*FoodDeliveryDays))
		s.Food -= l.Exported
		s.Cash += l.Exported * rates.exportPrice
		m.ExportMeals += l.Exported
		m.ExportValue += cents(l.Exported * rates.exportPrice)
	}
	if !s.Coop {
		l.Duties += l.Exported * rates.exportPrice / 5 // Export receipts include the board’s duty.
	}
	s.Sewage += len(s.People)
	s.Garbage += l.Served
	largeCapacity := counts[LargeBiogas] * 4 * TreatmentLoads
	plants := counts[Biogas] + counts[Treatment]
	if s.BudgetVersion == 0 {
		l.Treated = min(s.Water, s.Sewage, plants*6+largeCapacity)
		s.Water -= l.Treated
	} else {
		// One cubic meter of process water supports up to twenty resident loads.
		l.Treated = min(s.Water*20, s.Sewage, plants*TreatmentLoads+largeCapacity)
		s.Water -= (l.Treated + 19) / 20
	}
	if s.BudgetVersion == 0 {
		l.ProcessWater = l.Treated
	} else {
		l.ProcessWater = (l.Treated + 19) / 20
	}
	l.IndustryPower = industryPower
	l.FoodTradeDollars = l.Exported*rates.exportPrice - l.Imported*rates.food
	s.Sewage -= l.Treated
	sorted := min(counts[Recycler]*6, s.Garbage)
	s.Garbage -= sorted
	l.Recovered = sorted
	if s.Coop {
		l.Power = l.Treated + 2*min(l.Treated, largeCapacity)
		l.Recovered += l.Treated
	}
	l.Recovered = produce(AIRecycling, l.Recovered, l.Recovered)
	s.Recycling += l.Recovered
	// Prototype electricity units for lighting occupied rooms, households and operating machinery.
	l.PowerUsed = industryPower + len(s.Rooms) - counts[Empty] + len(s.People) + l.Pumped + l.Treated + sorted
	if s.StreetLift {
		l.PowerUsed++
	}
	l.WaterNet = s.Water - waterBefore
	l.FoodNet = l.Harvest - l.FoodDemand
	for _, equipment := range s.GardenPower {
		if equipment&1 != 0 {
			l.SolarPower += 12
		}
		if equipment&2 != 0 {
			l.WindPower += 8 + s.Day%5
		}
	}
	l.Power = produce(AIPower, l.Power, l.Power)
	l.SolarPower = produce(AIPower, l.SolarPower, l.SolarPower)
	l.WindPower = produce(AIPower, l.WindPower, l.WindPower)
	l.Power += l.SolarPower + l.WindPower
	l.GridOut = max(0, l.Power-l.PowerUsed)
	need := max(0, l.PowerUsed-l.Power)
	l.GridIn = min(need, s.Cash)
	l.GridShort = need - l.GridIn
	s.Cash += l.GridOut - l.GridIn
	m.GridSales += cents(l.GridOut)
	m.GridCosts += cents(l.GridIn)
	m.GridIn += l.GridIn
	m.GridOut += l.GridOut
}
func (s *Settlement) farmQuarters() int {
	if s.Coop {
		return 5
	}
	return 3
}
func (s *Settlement) Valid() bool {
	if !s.validManufacture() {
		return false
	}
	if s.UpperRows < 0 || s.UpperRows > s.Floors()-Rows || len(s.Rooms) < Cells+Cols || len(s.Rooms)%Cols != 0 || len(s.Rooms) != len(s.Paid) || len(s.Rooms) != len(s.GardenPower) {
		return false
	}
	for _, f := range s.AICarry {
		if f.Half > 1 || f.Tenths > 9 {
			return false
		}
	}
	if s.Chemicals < 0 {
		return false
	}
	for i, b := range s.Production {
		if i < 0 || i >= len(s.Rooms) || !s.Rooms[i].Industry() || b.Packing < 0 || b.Ready < 0 || b.Drying < 0 || b.Output < 0 {
			return false
		}
	}
	if s.HarvestRemainder < 0 || s.HarvestRemainder >= 64 {
		return false
	}
	if s.West < 0 || s.East >= Cols || s.StairWest < s.West || s.StairEast > s.East || s.StairWest > s.StairEast {
		return false
	}
	for _, depth := range s.BasementDepth {
		if depth < 0 || depth > s.Floors()-Rows-s.UpperRows {
			return false
		}
	}
	for _, r := range s.Rooms[len(s.Rooms)-Cols:] {
		if r != Empty {
			return false
		}
	}
	for i := range s.Patrons {
		if i < 0 || i >= len(s.Rooms) || !s.Rooms[i].ServesPatrons() {
			return false
		}
	}
	for _, h := range s.AccessFloors {
		if h < 0 || h > s.LobbyRow() {
			return false
		}
	}
	for _, h := range s.StairRise {
		if h < 0 || h > s.LobbyRow() {
			return false
		}
	}
	for i, v := range s.GardenPower {
		if v > 3 || v != 0 && s.Rooms[i] != Beds {
			return false
		}
	}
	if s.MonthlyRent < 0 || s.HourlyCents < 0 {
		return false
	}
	if s.LayoutVersion != 3 || s.Freight && !s.StreetLift || s.CreditCents < 0 || s.CreditCents >= 100 || s.RoofStock < 0 || !s.validLift() || s.DayTick < 0 || s.DayTick >= DayTicks || s.BudgetVersion < 0 || s.BudgetVersion > 1 || s.Day < 0 || s.ShopCash < 0 || s.Cash < 0 || s.PurchasedFood < 0 || s.PurchasedFood > s.Food || s.Food < 0 || s.Water < 0 || s.Drawn < 0 || s.Sewage < 0 || s.Garbage < 0 || s.Recycling < 0 || len(s.People) > len(s.Rooms)*24 || s.West < 0 || s.East >= Cols || s.West > FirstCol || s.East < FirstCol+3 {
		return false
	}
	for i, r := range s.Rooms {
		if r >= RoomCount {
			return false
		}
		if r.Width() > 1 && r != Chamber && r != Kitchen {
			for j := 1; j < r.Width(); j++ {
				if i%Cols+j >= Cols || s.RoomAnchor(i+j) != i {
					return false
				}
			}
		}
		if s.Paid[i] < 0 || (i/Cols == s.LobbyRow() && i%Cols >= s.West && i%Cols <= s.East && r != Lobby && r != LobbySeating && r != Lift && r != FreightShaft && r != Stairwell) {
			return false
		}
		if r == CommunityAILab || r == Datacenter {
			if (r == CommunityAILab) != s.Coop {
				return false
			}
			continue
		}
		if r.Height() > 1 {
			if !s.validFootprint(i) {
				return false
			}
			continue
		}
		if !r.Manufacturing() && r != FreightShaft && r != Stairwell && r > LobbySeating && !r.Housing() && r.LeisureReward() == 0 && r.TenantJobs() == 0 {
			return false
		}
	}
	var freightCount, freightDirection [Cols][MaxCars]int
	for _, p := range s.People {
		if p.Shift > DayShift || p.VisitBay < 0 || p.VisitBay > len(s.Rooms) {
			return false
		}
		if d := p.Delivery; d.Car < 0 || d.Car >= MaxCars || d.Freight && d.Car >= s.CarCount(d.Column(), true) || d.Shaft < 0 || d.Shaft > Cols || d.Amount < 0 || (d.Amount > 0 && (d.Garden < 0 || d.Garden >= len(s.Rooms) || d.Outlet < 0 || d.Outlet >= len(s.Rooms) || d.Stage < ToGarden || d.Stage > ToOutlet)) {
			return false
		}
		if d := p.Delivery; d.Freight && d.Stage == InTransit && d.Walk > 0 {
			if d.Amount <= 0 {
				return false
			}
			col := d.Column()
			dir := direction(d.Garden/Cols, d.Outlet/Cols)
			freightCount[col][d.Car]++
			if freightCount[col][d.Car] > LiftCapacity || (freightCount[col][d.Car] > 1 && freightDirection[col][d.Car] != dir) {
				return false
			}
			freightDirection[col][d.Car] = dir
		}
		if p.Home < 0 || p.Home >= len(s.Rooms) || !s.Rooms[p.Home].Housing() {
			return false
		}
	}
	return true
}

// RivalDay runs the other charter’s small founding settlement through the same economy.
func (s *Settlement) RivalTick() bool {
	if s.DayTick != 0 {
		return s.Tick()
	}
	switch s.Day {
	case 0:
		s.Build(s.UpperRows*Cols+Founding-1, Apartment)
		if !s.Coop {
			s.Build((s.LobbyRow()-1)*Cols+s.StairEast+1, Franchise)
		}
	case 1:
		s.Build(s.RoofDeckAt(FirstCol)*Cols+FirstCol, Beds)
		s.Export = true
	case 2:
		s.Build(s.RoofDeckAt(FirstCol+3)*Cols+FirstCol+3, Tank)
	case 3:
		if s.Coop {
			s.Build(s.UpperRows*Cols+Founding-2, Biogas)
		} else {
			s.Build(s.UpperRows*Cols+Founding-2, Treatment)
		}
	case 4:
		s.Build((s.LobbyRow()+1)*Cols+FirstCol+1, Recycler)
	}
	return s.Tick()
}

func (s *Settlement) RivalDay() {
	for !s.RivalTick() {
	}
}
