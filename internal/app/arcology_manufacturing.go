package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"math"
	"sort"
	"strings"
)

func compactNumber(value float64) string {
	for _, unit := range []struct {
		scale  float64
		suffix string
	}{{1e9, "b"}, {1e6, "m"}, {1e3, "k"}} {
		if math.Abs(value) >= unit.scale-.05*unit.scale/1000 {
			return strings.TrimSuffix(fmt.Sprintf("%.1f", value/unit.scale), ".0") + unit.suffix
		}
	}
	return fmt.Sprintf("%.0f", value)
}
func compactCurrency(v float64) string {
	if v < 0 {
		return "-$" + compactNumber(-v)
	}
	return "$" + compactNumber(v)
}

const factoryTab = 5

func (g *Game) factoryCatalog() {
	b := &g.arcBuild
	entries := b.visible[factoryTab][:0]
	for i, section := range a.Sections {
		entries = append(entries, a.RoomCount+a.Room(i))
		entries = append(entries, section.Rooms...)
	}
	b.visible[factoryTab] = entries
	g.scrollFactories(0)
}

func (g *Game) factoryRowAction(n int) bool {
	b := &g.arcBuild
	if b.tab != factoryTab || n < 0 || n >= len(b.visible[b.tab]) {
		return false
	}
	r := b.visible[b.tab][n]
	if r >= a.RoomCount {
		return true
	}
	if !b.allowed[r] {
		b.message = g.games.Arcology.LockReason(r)
		if b.message == "" {
			b.message = "No eligible bay"
		}
		return true
	}
	return false
}

func factoryDescription(r a.Room) string {
	if r.Fab() {
		return "Uses wafers, chemicals, refined copper and water to make chip dies."
	}
	if r >= a.CopperMine && r <= a.ClayMine {
		return "Extracts " + r.ProcessName(0) + " from underground deposits."
	}
	switch r {
	case a.WaferShop:
		return "Turns silica, chemicals and water into silicon wafers."
	case a.MaskShop:
		return "Uses optical blanks and chemicals to make photomasks."
	case a.PackagingShop:
		return "Packages dies with refined copper and ceramic carriers into tested chips."
	case a.PrintShop:
		return "Prints fittings from polymer and reuses polymer scrap."
	case a.LaserShop:
		return "Cuts plywood into kits, acrylic into signs and sheet metal into panels."
	case a.MetalShop:
		return "Makes frames from aluminum, brackets from steel, and housings from steel and hardware."
	case a.WoodShop:
		return "Cuts lumber into shelving or adds hardware to make furniture, leaving sawdust."
	case a.Pottery:
		return "Fires clay into ceramics, planters, tiles and chip carriers."
	case a.ChemicalFactory:
		return "Uses water and electricity to produce industrial chemicals."
	case a.BronzeForge:
		return "Casts copper and tin into bronze hardware."
	case a.Metalworks:
		return "Smelts iron and recycled material into steel."
	case a.WireMill:
		return "Draws copper into wire or uses chemicals to refine it."
	case a.Glassworks:
		return "Melts silica into glass or optical blanks."
	case a.CableWorks:
		return "Coats wire with insulating chemicals to make cable."
	case a.Smelter:
		return "Refines bauxite into aluminum."
	case a.Foundry:
		return "Recovers aluminum from recycling or remelts clean aluminum scrap."
	case a.PumpWorks:
		return "Builds pumps from hardware, steel and wire."
	case a.ApplianceWorks:
		return "Assembles appliances from steel, cable and glass."
	case a.MotorWorks:
		return "Builds electric motors from wire and steel."
	case a.TransitWorks:
		return "Fits motors to frames to make vehicles."
	}
	return ""
}

const siteAction = -1000
const sendAction = -1010

func (g *Game) factoryStatus(i int) string {
	p := g.games.Arcology.Plant(i)
	if p.Active {
		return "Processing " + g.games.Arcology.Rooms[i].ProcessName(p.Batch)
	}
	if p.Reason != "" {
		return p.Reason
	}
	return "Awaiting shift"
}
func (g *Game) industrialReport(kind int) {
	s := &g.games.Arcology
	q := &g.arcInspect
	q.resident = kind
	q.page = 0
	q.lines = q.lines[:0]
	q.actions = q.actions[:0]
	add := func(msg string, action int) { q.lines = append(q.lines, arcEntry{label: msg, choice: action}) }
	info := func(msg string) { add(msg, arcInfoLine) }
	i := g.cursor
	r := s.Rooms[i]
	f := s.Manufacture
	if kind == arcRegion {
		q.title = "Regional freight"
		info("Operating: " + a.SiteNames[s.Site])
		for id, name := range a.SiteNames {
			if id == s.Site {
				continue
			}
			if g.games.SiteAt(id) != nil {
				add("Visit "+name, siteAction-id)
			} else if id > 0 {
				seams := []string{"", "copper, tin", "iron, bauxite", "silica, clay"}
				info(name + " / " + seams[id])
				if s.PeakResidents >= 200 && s.Cash >= 2500000 {
					add("Found "+name+" / $2.5m", siteAction-id)
				} else {
					info("Requires 200 peak residents and $2.5m")
				}
			}
		}
		for _, v := range g.games.Cargo {
			info(fmt.Sprintf("%d %s to %s", v.Quantity, v.Good, a.SiteNames[v.To]))
		}
	} else {
		q.title = "Manufacturing"
		add("Regional freight / "+a.SiteNames[s.Site], arcRegion)
		if f != nil && f.Retain {
			add("Resume surplus exports", arcMarketPolicy)
		} else {
			add("Hold goods for local projects", arcMarketPolicy)
		}
		if r.Manufacturing() {
			p := s.Plant(i)
			o := r.Orders()[p.Order]
			info(g.factoryStatus(i))
			if r == a.Foundry && p.Order == 0 {
				info("Supply: local and regional recycling")
			} else if len(o.Inputs) > 0 {
				if p.LocalOnly {
					add("Supply: local and regional only", arcSupplyPolicy)
				} else {
					add("Supply: import shortages", arcSupplyPolicy)
				}
			}
			inputs, receipts := o.MarketValues()
			if receipts > 0 {
				info("Gross wholesale value: " + arcDollars(receipts))
				info("Market feedstock cost: " + arcDollars(inputs))
				info("Batch margin before payroll and water: " + arcDollars(receipts-inputs-o.Power-o.Processing))
			}
			if len(r.Orders()) > 1 {
				name := r.ProcessName(p.Order)
				if r == a.Foundry {
					name = "mixed recycling"
					if p.Order == 1 {
						name = "clean aluminum scrap"
					}
				}
				add("Change order: "+name, arcNextOrder)
			}
			for _, m := range o.Inputs {
				info(fmt.Sprintf("%s: %d needed / %d stored", m.Good, m.Qty, s.Goods(m.Good)))
			}
			for _, m := range o.Products {
				info(fmt.Sprintf("%s: %d per batch / %d stored", m.Good, m.Qty, s.Goods(m.Good)))
			}
			info(fmt.Sprintf("Power %d   Water %d", o.Power, o.Water))
			if o.Processing > 0 {
				info("Processing cost: " + arcDollars(o.Processing))
			}
			if r == a.Foundry && p.Order == 1 && f != nil {
				info(fmt.Sprintf("Recovered locally: %d kg", f.LocalScrap))
				info(fmt.Sprintf("Imported scrap: %d kg", f.ImportedScrap))
				if total := f.LocalScrap + f.ImportedScrap; total > 0 {
					info(fmt.Sprintf("Local recovery share: %.0f%%", 100*float64(f.LocalScrap)/float64(total)))
				}
			}
			product := o.Products[0].Good
			if s.Goods(product) > 0 {
				if a.SalePrice(product) > 0 {
					add(fmt.Sprintf("Sell 1 %s / %s", product, arcDollars(a.SalePrice(product))), arcSellGoods)
				}
				for id, name := range a.SiteNames {
					if id != s.Site && g.games.SiteAt(id) != nil {
						add("Ship "+product+" to "+name, sendAction-id)
					}
				}
			}
		}
		if r == a.Datacenter || r == a.CommunityAILab {
			info(fmt.Sprintf("Installed compute bonus: +%d%%", s.StockBonus()))
			add("Install best available chip lot", arcInstallChips)
		}
		if r.Housing() && s.Goods("frame") > 0 {
			add("Install recovered-metal window frame", arcInstallFrame)
		}
		if f != nil {
			keys := []string{}
			for k, v := range f.Stock {
				if v > 0 {
					keys = append(keys, k)
				}
			}
			sort.Strings(keys)
			for _, k := range keys {
				info(fmt.Sprintf("Stock: %s   %d", k, f.Stock[k]))
			}
		}
	}
	g.arcMenu = true
	g.showArcInspection()
}
func (g *Game) chooseIndustrial(choice int) bool {
	s := &g.games.Arcology
	i := g.cursor
	switch {
	case choice == arcManufacture || choice == arcRegion:
		g.industrialReport(choice)
		return true
	case choice == arcSupplyPolicy:
		s.ToggleMarketSupply(i)
	case choice == arcNextOrder:
		s.CycleOrder(i)
	case choice == arcMarketPolicy:
		s.ToggleFactoryExports()
	case choice == arcInstallChips:
		s.InstallChips()
	case choice == arcInstallFrame:
		s.FitWindow(i)
	case choice == arcSellGoods:
		r := s.Rooms[i]
		s.ShipSale(r.ProcessName(s.Plant(i).Order), 1)
	case choice <= siteAction && choice > siteAction-len(a.SiteNames):
		if g.games.VisitSite(siteAction - choice) {
			g.cursor = (s.LobbyRow()-1)*a.Cols + a.FirstCol
			g.arcStair = 0
			g.arcCamera = arcCamera{}
			g.arcBuild = arcBuilder{}
		}
		g.industrialReport(arcRegion)
		g.saveGames()
		return true
	case choice <= sendAction && choice > sendAction-len(a.SiteNames):
		r := s.Rooms[i]
		o := r.Orders()[s.Plant(i).Order].Products[0]
		g.games.SendCargo(s.Site, sendAction-choice, o.Good, min(s.Goods(o.Good), o.Qty))
	default:
		return false
	}
	g.industrialReport(arcManufacture)
	g.saveGames()
	return true
}
