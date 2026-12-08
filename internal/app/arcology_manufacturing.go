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
const catalogMore = a.RoomCount + 4

func (g *Game) factoryCatalog() {
	b := &g.arcBuild
	entries := b.visible[factoryTab][:0]
	// Page within a section so controls stay large enough on a phone.
	per := max(2, (g.height-140)/43-5)
	for i, section := range a.Sections {
		entries = append(entries, a.RoomCount+a.Room(i))
		if b.section != i {
			continue
		}
		b.catalogPage = min(b.catalogPage, (len(section.Rooms)-1)/per)
		start := b.catalogPage * per
		entries = append(entries, section.Rooms[start:min(start+per, len(section.Rooms))]...)
		if len(section.Rooms) > per {
			entries = append(entries, catalogMore)
		}
	}
	b.visible[factoryTab] = entries
}
func (g *Game) factoryHeader(r a.Room) string {
	if r == catalogMore {
		return fmt.Sprintf("More blueprints   (page %d)", g.arcBuild.catalogPage+1)
	}
	n := int(r - a.RoomCount)
	prefix := "+ "
	if g.arcBuild.section == n {
		prefix = "- "
	}
	return prefix + a.Sections[n].Name
}
func (g *Game) factoryRowAction(n int) bool {
	b := &g.arcBuild
	if b.tab != factoryTab || n < 0 || n >= len(b.visible[b.tab]) {
		return false
	}
	r := b.visible[b.tab][n]
	if r < a.RoomCount {
		if !b.allowed[r] {
			b.message = g.games.Arcology.LockReason(r)
			if b.message == "" {
				b.message = "No eligible bay"
			}
			return true
		}
		return false
	}
	if r == catalogMore {
		per := max(2, (g.height-140)/43-5)
		b.catalogPage = (b.catalogPage + 1) % ((len(a.Sections[b.section].Rooms) + per - 1) / per)
	} else {
		section := int(r - a.RoomCount)
		if section == b.section {
			section = -1
		}
		b.section = section
		b.catalogPage = 0
	}
	b.message = ""
	b.selected = a.Empty
	g.refreshBlueprints()
	return true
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
			if len(o.Inputs) > 0 {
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
				add("Change order: "+r.ProcessName(p.Order), arcNextOrder)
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
			if r == a.Foundry && f != nil {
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
