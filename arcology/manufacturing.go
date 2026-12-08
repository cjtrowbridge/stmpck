package arcology

import (
	"fmt"
	"strings"
)

const (
	WaferShop Room = Spirulina + 1 + iota
	MaskShop
	PackagingShop
	Fab1000
	Fab350
	Fab90
	Fab28
	Fab7
	PrintShop
	LaserShop
	MetalShop
	WoodShop
	Pottery
	BronzeForge
	Metalworks
	WireMill
	Glassworks
	CableWorks
	Smelter
	Foundry
	PumpWorks
	ApplianceWorks
	MotorWorks
	TransitWorks
	CopperMine
	TinMine
	IronMine
	BauxiteMine
	SilicaMine
	ClayMine
	RoomCount
)

type Material struct {
	Good string
	Qty  int
}
type Order struct {
	Inputs                   []Material
	Products                 []Material
	Water, Power, Processing int
}

func (o Order) Description() string {
	return materialsText(o.Inputs) + " to " + materialsText(o.Products)
}
func materialsText(items []Material) string {
	var parts []string
	for _, m := range items {
		parts = append(parts, fmt.Sprintf("%d %s", m.Qty, m.Good))
	}
	return strings.Join(parts, " + ")
}

type Blueprint struct {
	Name                string
	Width, Height, Cost int
	Orders              []Order
}

var catalog = map[Room]Blueprint{}
var Grades = [...]string{"1000 nm", "350 nm", "90 nm", "28 nm", "7 nm"}
var ChipPrices = [...]int{100000, 500000, 2500000, 12500000, 62500000}
var ComputeBonus = [...]int{50, 60, 75, 100, 130, 170}
var Sections = [...]struct {
	Name  string
	Rooms []Room
}{
	{"Semiconductor fabricators", []Room{WaferShop, MaskShop, PackagingShop, Fab1000, Fab350, Fab90, Fab28, Fab7}},
	{"Workshops", []Room{PrintShop, LaserShop, MetalShop, WoodShop, Pottery}},
	{"Factories", []Room{ChemicalFactory, BronzeForge, Metalworks, WireMill, Glassworks, CableWorks, Smelter, Foundry, PumpWorks, ApplianceWorks, MotorWorks, TransitWorks}},
	{"Mines", []Room{CopperMine, TinMine, IronMine, BauxiteMine, SilicaMine, ClayMine}},
}

func (r Room) Manufacturing() bool { return r >= WaferShop && r < RoomCount }
func (r Room) Orders() []Order     { return catalog[r].Orders }
func (r Room) Fab() bool           { return r >= Fab1000 && r <= Fab7 }
func Chip(t int) string            { return Grades[t] + " chips" }
func mask(t int) string            { return Grades[t] + " mask" }
func dies(t int) string            { return Grades[t] + " dies" }

// Wholesale reference materialPrices per inventory unit. Aluminum and its scrap are weighed in kg.
var materialPrices = map[string]int{
	"copper": 105, "tin": 160, "iron": 50, "silica": 45, "bauxite": 2, "clay": 35, "polymer": 90, "plywood": 110, "acrylic": 130, "sheet metal": 150, "lumber": 100,
	"aluminum kg": 18, "scrap kg": 2, "chemicals": 12, "recycling": 30, "hardware": 460, "steel": 190, "wire": 280, "glass": 180, "optical blank": 340, "cable": 470, "refined copper": 450, "carrier": 150,
	"fittings": 580, "polymer scrap": 15, "kit": 510, "sign": 560, "panel": 620, "steel offcut": 35, "frame": 2800, "brackets": 1100, "housing": 1350, "shelving": 480, "furniture": 1300, "sawdust": 12, "ceramics": 260, "planters": 310, "tile": 220, "grog": 7,
	"pump": 2200, "appliance": 1750, "motor": 900, "vehicle": 7000,
}

func (o Order) MarketValues() (inputs, products int) {
	for _, m := range o.Inputs {
		inputs += m.Qty * materialPrices[m.Good]
	}
	for _, m := range o.Products {
		products += m.Qty * SalePrice(m.Good)
	}
	return
}
func SalePrice(g string) int {
	for t := range Grades {
		if g == Chip(t) {
			return ChipPrices[t]
		}
	}
	return materialPrices[g] * 8 / 10
}
func (r Room) ProcessName(order int) string {
	o := r.Orders()
	if order < 0 || order >= len(o) {
		return ""
	}
	return o[order].Products[0].Good
}
func init() {
	add := func(r Room, name string, w, h, c int, orders ...Order) { catalog[r] = Blueprint{name, w, h, c, orders} }
	mat := func(g string, n int) Material { return Material{g, n} }
	order := func(g string, n, p int, in ...Material) Order {
		return Order{Inputs: in, Products: []Material{{g, n}}, Power: p}
	}
	by := func(o Order, g string, n int) Order { o.Products = append(o.Products, mat(g, n)); return o }
	wet := func(o Order, n int) Order { o.Water = n; return o }
	add(PrintShop, "3D printing shop", 2, 1, 150000, by(order("fittings", 1, 3, mat("polymer", 2)), "polymer scrap", 1), order("fittings", 1, 4, mat("polymer scrap", 2), mat("polymer", 1)))
	add(LaserShop, "Laser cutting shop", 2, 1, 190000, order("kit", 1, 3, mat("plywood", 2)), order("sign", 1, 3, mat("acrylic", 2)), by(order("panel", 1, 3, mat("sheet metal", 2)), "steel offcut", 1))
	add(MetalShop, "Metal fabrication shop", 2, 1, 220000, by(order("frame", 1, 4, mat("aluminum kg", 100)), "scrap kg", 10), by(order("brackets", 1, 3, mat("steel", 3)), "steel offcut", 1), order("housing", 1, 4, mat("steel", 2), mat("hardware", 1)))
	add(WoodShop, "Wood shop", 2, 1, 120000, by(order("shelving", 1, 2, mat("lumber", 2)), "sawdust", 1), by(order("furniture", 1, 2, mat("lumber", 2), mat("hardware", 1)), "sawdust", 1))
	add(Pottery, "Pottery shop", 2, 1, 110000, wet(by(order("ceramics", 1, 5, mat("clay", 2)), "grog", 1), 1), wet(order("planters", 1, 5, mat("clay", 2)), 1), wet(order("tile", 2, 4, mat("clay", 1), mat("grog", 1)), 1), wet(order("carrier", 2, 6, mat("clay", 2)), 1))
	add(BronzeForge, "Bronze forge", 3, 2, 450000, order("hardware", 1, 8, mat("copper", 1), mat("tin", 1)))
	add(Metalworks, "Metalworks", 3, 2, 650000, order("steel", 2, 10, mat("iron", 2), mat("recycling", 1)))
	add(WireMill, "Wire mill", 3, 1, 380000, order("wire", 1, 3, mat("copper", 1)), order("refined copper", 1, 5, mat("copper", 2), mat("chemicals", 2)))
	add(Glassworks, "Glassworks", 3, 2, 520000, order("glass", 1, 7, mat("silica", 2)), order("optical blank", 1, 9, mat("silica", 3)))
	add(CableWorks, "Cable works", 3, 1, 420000, order("cable", 1, 4, mat("wire", 1), mat("chemicals", 2)))
	primary := order("aluminum kg", 1000, 6000, mat("bauxite", 4000))
	primary.Processing = 4000
	recycled := order("aluminum kg", 980, 58, mat("scrap kg", 1000))
	recycled.Processing = 40
	add(Smelter, "Aluminum smelter", 4, 2, 1800000, primary)
	// A mixed recycling batch contains one ton of recoverable aluminum.
	mixed := recycled
	mixed.Inputs = []Material{mat("recycling", 10)}
	add(Foundry, "Aluminum foundry", 3, 2, 540000, mixed, recycled)
	add(PumpWorks, "Pump works", 3, 2, 630000, order("pump", 1, 6, mat("hardware", 1), mat("steel", 2), mat("wire", 2)))
	add(ApplianceWorks, "Appliance factory", 3, 2, 720000, order("appliance", 1, 8, mat("steel", 2), mat("cable", 1), mat("glass", 1)))
	add(MotorWorks, "Motor works", 3, 1, 580000, order("motor", 1, 5, mat("wire", 1), mat("steel", 1)))
	add(TransitWorks, "Transit equipment works", 4, 2, 1700000, order("vehicle", 1, 12, mat("frame", 1), mat("motor", 2)))
	for n, g := range []string{"copper", "tin", "iron", "bauxite", "silica", "clay"} {
		qty := 10
		if g == "bauxite" {
			qty = 4000
		}
		add(CopperMine+Room(n), strings.ToUpper(g[:1])+g[1:]+" mine", 2, 1, 350000, order(g, qty, 8))
	}
	add(WaferShop, "Wafer workshop", 3, 2, 2300000, wet(order("wafer", 4, 18, mat("silica", 4), mat("chemicals", 4)), 4))
	var masks, packages []Order
	for t, g := range Grades {
		masks = append(masks, order(mask(t), 1, 12+t*4, mat("optical blank", 1+t), mat("chemicals", 4+t)))
		packages = append(packages, order(Chip(t), 1, 8+t*5, mat(dies(t), 1), mat("refined copper", 2+t), mat("carrier", 2+t)))
		cost := int64(25000000) << (2 * t)
		add(Fab1000+Room(t), g+" fab", 4, 2, int(cost), wet(order(dies(t), 1, 24*(t+1), mat("wafer", 2+t), mat("chemicals", 6+t*3), mat("refined copper", 2+t)), 4+t*2))
	}
	add(MaskShop, "Photomask workshop", 2, 2, 3200000, masks...)
	add(PackagingShop, "Packaging and test", 3, 2, 2800000, packages...)
}

var SiteNames = [...]string{"Sacramento", "Copper foothills", "Iron gorge", "Silica basin"}
var siteSeams = [...][2]int{{-1, -1}, {0, 1}, {2, 3}, {4, 5}}

func (s *Settlement) HasDeposit(r Room) bool {
	if s.Site <= 0 || s.Site >= len(SiteNames) || r < CopperMine || r > ClayMine {
		return false
	}
	seam := int(r - CopperMine)
	return siteSeams[s.Site][0] == seam || siteSeams[s.Site][1] == seam
}
func (s *Settlement) OnDeposit(i int, r Room) bool {
	if !s.HasDeposit(r) || i/Cols <= s.LobbyRow() {
		return false
	}
	// The two veins alternate in four-bay bands; stable as sky or basement grows.
	return ((i%Cols)/4+i/Cols-s.LobbyRow()-1)%2 == int(r-CopperMine)%2
}

type FactoryState struct {
	Order     int
	Active    bool
	LocalOnly bool
	Batch     int // Recipe actually charged; adjustable order takes effect next batch.
	Reason    string
}
type Manufacturing struct {
	Stock                                         map[string]int
	Plants                                        map[int]FactoryState
	Qualified, RegionCounts                       [5]int
	Linked                                        bool
	Hardware                                      int
	Remainder                                     [AIKinds]int
	Retain                                        bool
	LocalScrap, ImportedScrap, ImportedScrapStock int
	Frames                                        map[int]int
}

func (s *Settlement) factoryState() *Manufacturing {
	if s.Manufacture == nil {
		s.Manufacture = &Manufacturing{}
	}
	f := s.Manufacture
	if f.Stock == nil {
		f.Stock = map[string]int{}
	}
	if f.Plants == nil {
		f.Plants = map[int]FactoryState{}
	}
	return f
}
func (s *Settlement) Goods(g string) int {
	switch g {
	case "chemicals":
		return s.Chemicals
	case "recycling":
		return s.Recycling
	}
	if s.Manufacture == nil {
		return 0
	}
	return s.Manufacture.Stock[g]
}
func (s *Settlement) moveGoods(g string, n int) {
	switch g {
	case "chemicals":
		s.Chemicals += n
	case "recycling":
		s.Recycling += n
	default:
		s.factoryState().Stock[g] += n
	}
}
func (s *Settlement) Plant(i int) FactoryState {
	if s.Manufacture == nil {
		return FactoryState{}
	}
	return s.Manufacture.Plants[i]
}
func (s *Settlement) ToggleMarketSupply(i int) {
	f := s.factoryState()
	p := f.Plants[i]
	p.LocalOnly = !p.LocalOnly
	f.Plants[i] = p
}
func (s *Settlement) CycleOrder(i int) {
	f := s.factoryState()
	p := f.Plants[i]
	r := s.Rooms[i]
	for j := 1; j <= len(r.Orders()); j++ {
		n := (p.Order + j) % len(r.Orders())
		if (r != MaskShop && r != PackagingShop) || n == 0 || s.Technology().Qualified[n-1] >= 8 {
			p.Order = n
			break
		}
	}
	f.Plants[i] = p
}
func (s *Settlement) StockBonus() int {
	if s.Manufacture == nil {
		return 50
	}
	return ComputeBonus[s.Manufacture.Hardware]
}
func (s *Settlement) InstallChips() bool {
	f := s.factoryState()
	if !s.Has(CommunityAILab) && !s.Has(Datacenter) {
		return false
	}
	for t := 4; t >= f.Hardware; t-- {
		if s.Goods(Chip(t)) > 0 {
			s.moveGoods(Chip(t), -1)
			f.Hardware = t + 1
			return true
		}
	}
	return false
}
func (s *Settlement) ShipSale(g string, n int) bool {
	if n <= 0 || s.Goods(g) < n || SalePrice(g) == 0 {
		return false
	}
	s.moveGoods(g, -n)
	if g == "scrap kg" {
		f := s.factoryState()
		f.ImportedScrapStock = max(0, f.ImportedScrapStock-n)
	}
	dollars := n * SalePrice(g)
	s.Cash += dollars
	m := s.accounts()
	m.FactorySales += cents(dollars)
	m.ExportValue += cents(dollars)
	return true
}
func (s *Settlement) FabKit(r Room) []Material {
	if !r.Fab() {
		return nil
	}
	return []Material{{mask(int(r - Fab1000)), 1}, {"wafer", 1}, {"pump", 1}, {"cable", 2}, {"frame", 1}}
}
func (s *Settlement) FabReady(r Room) bool {
	for _, v := range s.FabKit(r) {
		if s.Goods(v.Good) < v.Qty {
			return false
		}
	}
	return true
}
func (s *Settlement) fitFab(r Room) {
	for _, v := range s.FabKit(r) {
		s.moveGoods(v.Good, -v.Qty)
	}
}

func (s *Settlement) completeProduction() {
	f := s.Manufacture
	if f == nil {
		return
	}
	for i, p := range f.Plants {
		if !p.Active {
			continue
		}
		r := s.Rooms[i]
		o := r.Orders()[p.Batch]
		for _, out := range o.Products {
			s.moveGoods(out.Good, out.Qty)
		}
		if r == PackagingShop {
			f.Qualified[p.Batch]++
		}
		p.Active = false
		f.Plants[i] = p
	}
}
func (s *Settlement) runFactories(sites []int, staff int) int {
	if len(sites) == 0 {
		return 0
	}
	f := s.factoryState()
	power := 0
	for n, i := range sites {
		p := f.Plants[i]
		r := s.Rooms[i]
		o := r.Orders()[p.Order]
		p.Reason = ""
		cost, chemImports := 0, 0
		for _, m := range o.Inputs {
			if m.Good == "chemicals" {
				s.ChemicalMarket = true
				s.Last.ChemicalDemand += m.Qty
				s.Last.FactoryChemicalDemand += m.Qty
			}
		}
		if n >= staff {
			p.Reason = "Needs operator"
		} else if s.Water < o.Water {
			p.Reason = "Needs water"
		} else {
			for _, m := range o.Inputs {
				need := max(0, m.Qty-s.Goods(m.Good))
				if need > 0 && (p.LocalOnly || materialPrices[m.Good] == 0 || m.Good == "recycling") {
					p.Reason = "Awaiting " + m.Good
					break
				}
				cost += need * materialPrices[m.Good]
				if m.Good == "chemicals" {
					chemImports = need
				}
			}
			if p.Reason == "" && s.Cash < cost+o.Processing+o.Power+power {
				p.Reason = "Insufficient funds"
			}
		}
		if p.Reason == "" {
			for _, m := range o.Inputs {
				local := min(s.Goods(m.Good), m.Qty)
				s.moveGoods(m.Good, -local)
				if m.Good == "chemicals" {
					s.Last.ChemicalUsed += m.Qty
				}
				if m.Good == "scrap kg" {
					foreign := min(local, f.ImportedScrapStock)
					f.ImportedScrapStock -= foreign
					f.LocalScrap += local - foreign
					f.ImportedScrap += m.Qty - local + foreign
				}
			}
			s.Cash -= cost + o.Processing
			a := s.accounts()
			a.FactoryImports += cents(cost - chemImports*ChemicalPrice)
			a.ChemicalPurchases += cents(chemImports * ChemicalPrice)
			a.ChemicalImports += chemImports
			s.Last.ChemicalIn += chemImports
			a.ImportValue += cents(cost)
			a.Processing += cents(o.Processing)
			p.Active = true
			p.Batch = p.Order
			power += o.Power
			s.Water -= o.Water
			s.Last.IndustryWater += o.Water
		}
		f.Plants[i] = p
	}
	return power
}
func (s *Settlement) Demand() map[string]int {
	needs := map[string]int{}
	for i, r := range s.Rooms {
		if r == Mycoculture {
			needs["sawdust"]++
		}
		if r == Hydroponics {
			needs["chemicals"] += r.Recipe().Chemicals
		}
		if r.Manufacturing() {
			for _, m := range r.Orders()[s.Plant(i).Order].Inputs {
				needs[m.Good] += m.Qty
			}
		}
	}
	return needs
}

// Keep a day's inputs for local customers. Chip lots and fit-out goods can be held for investment.
func (s *Settlement) ExportGoods() {
	f := s.Manufacture
	if f == nil || f.Retain {
		return
	}
	needs := s.Demand()
	for g, n := range f.Stock {
		if materialPrices[g] == 0 || g == "scrap kg" {
			continue
		}
		s.ShipSale(g, n-needs[g])
	}
}

func (s *Settlement) validManufacture() bool {
	if s.Site < 0 || s.Site >= len(SiteNames) {
		return false
	}
	f := s.Manufacture
	if f == nil {
		return true
	}
	if f.Hardware < 0 || f.Hardware > len(Grades) || f.ImportedScrapStock < 0 || f.ImportedScrapStock > s.Goods("scrap kg") {
		return false
	}
	for _, qty := range f.Stock {
		if qty < 0 {
			return false
		}
	}
	for i, p := range f.Plants {
		if i < 0 || i >= len(s.Rooms) {
			return false
		}
		orders := s.Rooms[i].Orders()
		if p.Order < 0 || p.Order >= len(orders) || p.Batch < 0 || p.Batch >= len(orders) {
			return false
		}
	}
	for i, n := range f.Frames {
		if i < 0 || i >= len(s.Rooms) || !s.Rooms[i].Housing() || n != 90 {
			return false
		}
	}
	return true
}
func (s *Settlement) FitWindow(i int) bool {
	if i < 0 || i >= len(s.Rooms) || !s.Rooms[i].Housing() || s.Goods("frame") < 1 {
		return false
	}
	f := s.factoryState()
	if f.Frames[i] > 0 {
		return false
	}
	if f.Frames == nil {
		f.Frames = map[int]int{}
	}
	s.moveGoods("frame", -1)
	f.Frames[i] = 90
	return true
}

func (s *Settlement) FreightGoods(g string, n, payment int) {
	s.moveGoods(g, n)
	s.Cash += payment
	if g == "scrap kg" {
		f := s.factoryState()
		if n > 0 {
			f.ImportedScrapStock += n
		} else {
			f.ImportedScrapStock = max(0, f.ImportedScrapStock+n)
		}
	}
	if payment > 0 {
		m := s.accounts()
		m.ExportValue += cents(payment)
		m.FactorySales += cents(payment)
	}
}
func (s *Settlement) PayFreight(payment int) {
	s.Cash -= payment
	m := s.accounts()
	m.ImportValue += cents(payment)
	m.FactoryImports += cents(payment)
}
func (s *Settlement) LinkRegion()           { s.factoryState().Linked = true }
func (s *Settlement) ToggleFactoryExports() { f := s.factoryState(); f.Retain = !f.Retain }
func (s *Settlement) LockReason(r Room) string {
	if r >= CopperMine && r < RoomCount {
		if !s.HasDeposit(r) {
			return "These minerals are not present here."
		}
		return "Place on an underground deposit"
	}
	t := s.Technology()
	if r >= WaferShop && r <= Fab7 && !t.Linked {
		return "Complete a regional freight delivery"
	}
	if r.Fab() {
		n := int(r - Fab1000)
		if n > 0 && t.Qualified[n-1] < 8 {
			return fmt.Sprintf("%d/8 tested %s lots", t.Qualified[n-1], Grades[n-1])
		}
		for _, m := range s.FabKit(r) {
			if s.Goods(m.Good) < m.Qty {
				return fmt.Sprintf("Fit-out needs %d %s", m.Qty, m.Good)
			}
		}
	}
	if r == ChemicalFactory && !t.Unlocked(r) {
		return "Requires 200 residents"
	}
	return ""
}
