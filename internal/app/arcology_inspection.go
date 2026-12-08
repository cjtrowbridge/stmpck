package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"time"
)

type arcInspection struct {
	month          string
	title          string
	lines, actions []arcEntry
	page, resident int
	tapX, tapY     float64
	opened         time.Time
}

func arcBayName(s *a.Settlement, i int) string {
	if i/a.Cols > s.LobbyRow() {
		return fmt.Sprintf("B%d, bay %d", i/a.Cols-s.LobbyRow(), i%a.Cols+1)
	}
	return fmt.Sprintf("floor %d, bay %d", s.LobbyRow()-i/a.Cols+1, i%a.Cols+1)
}

// Use the same commute and delivery stages that move the residents on screen.
// Apartment membership is listed separately even while the resident is away.
func arcLocation(s *a.Settlement, p *a.Resident) int {
	t, d := p.Travel, p.Delivery
	row := t.Level + s.LobbyRow()
	if t.StairTick > 0 {
		if t.StairBay > 0 {
			return row*a.Cols + t.StairBay - 1
		}
		if arcEastStairs(s, p, min(t.Destination, row)) {
			return eastStair
		}
		return westStair
	}
	if t.Riding || t.Wait > 0 || (d.Amount > 0 && d.Freight && d.Stage == a.InTransit && d.Walk > 0) {
		col := t.Column()
		if t.Riding {
			row = s.LobbyRow() + s.CarPositionAt(col, false, t.Car)/a.FloorTicks
		}
		if d.Freight && d.Walk > 0 {
			col = d.Column()
			row = s.LobbyRow() + s.CarPositionAt(col, true, d.Car)/a.FloorTicks
		}
		return row*a.Cols + col
	}
	if t.EntryTicks > 0 {
		return s.LobbyRow()*a.Cols + s.West
	}
	if s.DeliveryActive(p) {
		if row == d.Outlet/a.Cols && d.Stage == a.ToOutlet {
			return d.Outlet
		}
		if row == d.Garden/a.Cols {
			return d.Garden
		}
	}
	dest := s.Destination(p)
	if row == dest/a.Cols && (s.Rooms[dest].LeisureReward() == 0 || p.Admitted) {
		return dest
	}

	return -1
}
func arcEastStairs(s *a.Settlement, p *a.Resident, top int) bool {
	bottom := max(p.Travel.Level+s.LobbyRow(), p.Travel.Destination)
	if bottom > s.BasementBottom(s.StairWest) {
		return true
	}
	if bottom > s.BasementBottom(s.StairEast) {
		return false
	}
	west, east := arcStairTopRow(s, s.StairWest), arcStairTopRow(s, s.StairEast)
	if top < west {
		return true
	}
	if top < east {
		return false
	}
	return p.Home%a.Cols-s.StairWest > s.StairEast-p.Home%a.Cols
}
func (g *Game) inspectArc(id int) {
	if id == arcManufacture || id == arcRegion {
		g.industrialReport(id)
		return
	}
	if isFlowReport(id) || id <= arcWater && id >= arcRents {
		g.arcResourceReport(id)
		return
	}
	if id == arcTrade || id == arcBudget {
		g.arcAccounts(id)
		return
	}
	s := &g.games.Arcology
	i := g.cursor
	r := s.Rooms[i]
	q := &g.arcInspect
	q.title = s.RoomName(i)
	if s.MachineryAt(i%a.Cols, i/a.Cols) {
		q.title = "Elevator machinery"
	}
	if g.arcStair != 0 {
		q.title = g.arcStairName()
	}
	q.lines = q.lines[:0]
	q.resident = id
	q.actions = q.actions[:0]
	if id == 0 {
		q.actions = g.arcModuleActions(q.actions)
	}
	q.page = 0
	line := func(format string, args ...any) {
		q.lines = append(q.lines, arcEntry{label: fmt.Sprintf(format, args...), choice: arcInfoLine})
	}
	line("As of %s  %02d:%02d", s.CalendarDate(), s.DayTick*24/a.DayTicks, s.DayTick*1440/a.DayTicks%60)
	if id == arcRemoveShaft {
		col := i % a.Cols
		kind := "passenger"
		if s.FreightOnly(col) {
			kind = "freight"
		}
		q.title = fmt.Sprintf("Remove %s shaft in bay %d?", kind, col+1)
		line("All stops, cars and the hoist will be removed.")
		line("Salvage refund (75%%): %s", arcCents(s.ShaftRefund(col)))
		q.lines = append(q.lines, arcEntry{label: "Keep shaft", choice: arcModuleBack}, arcEntry{label: "Remove entire shaft", choice: arcConfirmRemoval})
	} else if id > 0 {
		q.title = s.ResidentName(id)
		found := false
		for j := range s.People {
			p := &s.People[j]
			if p.ID != id {
				continue
			}
			found = true
			line("Home: %s", arcBayName(s, p.Home))
			line("Job: %s", p.Job)
			if p.Shift == a.DayShift {
				line("Day shift: 08:00 to 16:00")
			}
			line("Month leisure: %d points, %s spent", p.MonthlyLeisurePoints, arcDollars(p.MonthlyLeisure))
			if s.Sleeping() && arcLocation(s, p) == p.Home {
				line("Asleep at home")
			}
			if job := s.Workplace(p); job != p.Home {
				line("Work: %s", arcBayName(s, job))
			}
			line("Account: %s", arcDollars(p.Cash))
			line("Last wage: %s", arcDollars(p.Wage))
			line("Rent: %s   Meal: %s", arcDollars(p.Rent), arcDollars(p.Meal))
			line("Month wages: %s", arcDollars(p.MonthlyWages))
			line("Month food / rent: %s / %s", arcDollars(p.MonthlyFood), arcDollars(p.MonthlyHousing))
			line("Days without a meal: %d", p.Hungry)
			t, d := p.Travel, p.Delivery
			loc := arcLocation(s, p)
			switch loc {
			case westStair:
				line("Location: west stairs")
			case eastStair:
				line("Location: east stairs")
			case -1:
				line("Between rooms")
			default:
				line("Location: %s", arcBayName(s, loc))
			}
			switch {
			case t.EntryTicks > 0:
				line("Entering lobby: %d ticks left", t.EntryTicks)
			case t.Wait > 0:
				line("Waiting for lift: %.1fs", float64(t.Wait)/60)
			case t.StairTick > 0:
				line("Stair flight: %d/%d ticks", t.StairTick, a.StairFloorTicks)
			case t.Riding:
				line("Riding passenger lift")
			default:
				line("No passenger trip underway")
			}
			if t.Wait > 0 || t.StairTick > 0 || t.Riding {
				line("Destination: floor %d", s.LobbyRow()-t.Destination+1)
			}
			if d.Amount > 0 {
				line("Carrying / collecting %d meals", d.Amount)
				line("Garden: %s", arcBayName(s, d.Garden))
				line("Outlet: %s", arcBayName(s, d.Outlet))
				stages := []string{"", "To garden", "To transport", "In transit", "To outlet"}
				line("%s   Walk %d/%d", stages[d.Stage], d.Walk, a.WalkTicks)
				mode := "Stairs"
				if d.Freight {
					mode = "Freight lift"
				} else if d.Elevator {
					mode = "Passenger lift"
				}
				line("Delivery route: %s", mode)
			} else {
				line("No delivery assigned")
			}
			break
		}
		if !found {
			line("This resident has left the settlement.")
		}
	} else {
		if id != arcRoster {
			line("%s", arcBayName(s, i))
			l := s.Last
			if g.arcStair != 0 {
				col := s.StairWest
				if g.arcStair == eastStair {
					col = s.StairEast
				}
				line("%s to floor %s", arcFloorName(s.BasementBottom(col)-s.UpperRows), arcFloorName(arcStairTopRow(s, col)-s.UpperRows))
			} else {
				if r.ServesPatrons() {
					line("Lifetime patrons served: %d", s.Patrons[i])
				}
				if fault := s.Fault(i); fault != "" {
					line("%s", fault)
				}
				line("Purchase price: %s", arcDollars(s.Paid[i]))
				if flow := arcFlow(r); flow != "" {
					line("%s", flow)
				}
				if r.Manufacturing() {
					o := r.Orders()[s.Plant(i).Order]
					line("Order: %s", o.Description())
					line("Water %d   Power %d", o.Water, o.Power)
					line("Stage: %s", g.factoryStatus(i))
				}
				if r.FoodOutlet() {
					line("Two-day meal order target: %d", s.OutletMealOrder(i))
					line("Settlement meals served: %d", l.Served)
					line("Pantry stock: %d meals", s.Food)
					line("Food imports: %d", l.Imported)
					incoming := 0
					for _, p := range s.People {
						if p.Delivery.Outlet == i {
							incoming += p.Delivery.Amount
						}
					}
					line("Inbound here: %d meals", incoming)
					if r == a.Franchise {
						line("Franchise sales: %s", arcDollars(l.Sales))
						line("Dividends: %s", arcDollars(l.Dividends))
					}
				}
				switch r {
				case a.Empty:
					if s.MachineryAt(i%a.Cols, i/a.Cols) {
						line("Hoist machinery above the last landing")
						line("No boarding or unloading here")
					} else {
						line("Unfitted floor space")
					}
				case a.Hostel, a.Apartment, a.OneBed, a.TwoBed, a.ThreeBed:
					if r == a.Hostel {
						if s.MonthlyHostels[i] {
							line("Rate: $300 per resident per month")
						} else {
							line("Rate: $10 per resident per night")
						}
					}
					count, rent := 0, 0
					for _, p := range s.People {
						if p.Home == i {
							count++
							rent += p.Rent
						}
					}
					line("%d of %d places occupied", count, r.Places())
					line("Last rent collected: %s", arcDollars(rent))
				case a.ArtistStudio, a.Office:
					staff := 0
					for _, person := range s.People {
						if person.WorkBay == i+1 {
							staff++
						}
					}
					line("Employees: %d / %d", staff, r.TenantJobs())
					line("Hourly pay: %s", arcCents(int64(s.TenantHourlyPay(r))))
					line("Co-op lease (2x 3b rent): %s/month", arcDollars(s.CommercialRentRate()))
				case a.Cafe, a.Library, a.Pub, a.Theater:
					line("Reward per visit: %d leisure points", r.LeisureReward())
					line("Co-op admission: %s", arcDollars(r.EntryFee()))
					if !s.Coop {
						line("Venue co-op balance: %s", arcDollars(s.LeisureCoopCash))
					}
				case a.Utility:
					line("Grid generated / used: %d / %d", l.Power, l.PowerUsed)
					line("Grid imports / exports: %d / %d", l.GridIn, l.GridOut)
					line("Water reserve: %d m3", s.Water)
				case a.Board, a.Center, a.Chamber:
					policy := "Store"
					if s.Export {
						policy = "Export"
					}
					line("Surplus policy: %s", policy)
					line("Settlement cash: %s", arcDollars(s.Cash))
					line("Food imports / exports: %d / %d", l.Imported, l.Exported)
					line("Duties: %s", arcDollars(l.Duties))
					line("Rival population: %d", len(g.games.Rival.People))
				case a.Beds:
					workers := 0
					for j := range s.People {
						p := &s.People[j]
						if p.Job == "Roof grower" && s.Workplace(p) == i {
							workers++
						}
					}
					line("Growers: %d of %d", workers, a.FarmJobs)
					if s.Coop {
						line("Farm output: +25%% (stakeholder buy-in)")
					} else {
						line("Farm output: -25%% (waste, fraud and abuse)")
					}
					line("Settlement harvest: %d meals", l.Harvest)
					line("Unassigned rooftop meals: %d", s.RoofStock)
					loads, meals := 0, 0
					for _, p := range s.People {
						if p.Delivery.Amount > 0 && p.Delivery.Garden == i {
							loads++
							meals += p.Delivery.Amount
						}
					}
					line("This garden: %d loads, %d meals", loads, meals)
				case a.Mycoculture, a.Hydroponics, a.ChemicalFactory, a.Aquaculture, a.Spirulina:
					b := s.Production[i]
					line("%d bays wide, %d floors high", r.Width(), r.Height())
					line("One day-shift operator per batch")
					recipe := r.Recipe()
					line("Water per batch: %d m3 (%d stored)", recipe.Water, s.Water)
					if recipe.Recycling > 0 {
						line("Recycling per batch: %d (%d stored)", recipe.Recycling, s.Recycling)
					}
					if recipe.Chemicals > 0 {
						line("Chemicals per batch: %d (%d stored)", recipe.Chemicals, s.Chemicals)
					}
					line("Base output: %d per batch", recipe.Output)
					power := recipe.Power
					if r == a.Hydroponics && i/a.Cols > s.LobbyRow() {
						power += 4
					}
					line("Power demand per batch: %d", power)
					line("Last batch: %d units", b.Output)
					if r == a.ChemicalFactory {
						line("Finished chemicals in stock: %d", s.Chemicals)
					}
					if r != a.ChemicalFactory {
						line("Ready for delivery: %d meals", b.Ready)
					}
					if r == a.Spirulina {
						line("Drying: %d meals", b.Drying)
					}
				case a.CommunityAILab, a.Datacenter:
					if r == a.CommunityAILab {
						line("Free community-owned AI for all producers")
					} else {
						line("Provider takes 90%% of additional output")
					}
					line("Production bonus: %d%%", s.StockBonus())
					line("Last day: extra / provider / kept locally")
					for k, name := range []string{"Meals", "Water (m3)", "Recycling", "Electricity", "Chemicals"} {
						v := l.AI[k]
						line("%s: %d / %d / %d", name, v.Bonus, v.Fee, v.Bonus-v.Fee)
					}
				case a.Stairwell:
					if top, bottom, ok := s.StairSpan(i % a.Cols); ok {
						line("%s to floor %s", arcFloorName(bottom-s.UpperRows), arcFloorName(top-s.UpperRows))
					}
				case a.Tank:
					line("Tank capacity: %d m3", a.TankUnits)
					line("Settlement rain collected: %d m3", l.Rain)
					line("Water reserve: %d m3", s.Water)
				case a.Well:
					line("Well depth / table: %d / %d m", s.WellDepth, s.Table())
					line("Local well supply: %d m3 today", l.Pumped)
					line("Base pump capacity: %d m3 per day", a.WellDailyYield)
					line("Redrill cost: %s", arcDollars(s.DrillCost()))
				case a.Recycler, a.Biogas, a.LargeBiogas, a.Treatment:
					if r == a.LargeBiogas {
						line("2 x 2 bays; up to 480 sewage loads/day")
						line("3 power units per treated load")
					}
					line("Settlement sewage treated: %d", l.Treated)
					line("Material recovered: %d", l.Recovered)
					line("Sewage / garbage: %d / %d", s.Sewage, s.Garbage)
					line("Recycling stock: %d", s.Recycling)
				case a.Lobby, a.LobbySeating:
					line("Settlement arrivals / exits: %d / %d", l.Arrivals, l.Departures)
				case a.Lift, a.FreightShaft:
					col := i % a.Cols
					freight := s.FreightOnly(col)
					line("Capacity: %d riders per car", a.LiftCapacity)
					for car := 0; car < s.CarCount(col, freight); car++ {
						line("Car %d floor: %.1f", car+1, 1-float64(s.CarPositionAt(col, freight, car))/a.FloorTicks)
					}
				}
			}
		} else {
			q.title = "Residents"
			n := 0
			for j := range s.People {
				p := &s.People[j]
				loc := arcLocation(s, p)
				role := ""
				if g.arcStair != 0 {
					if loc == g.arcStair {
						role = "On stairs"
					}
				} else if r == a.Stairwell && p.Travel.StairTick > 0 && p.Travel.StairBay == i%a.Cols+1 {
					role = "On stairs"
				} else if p.Home == i {
					role = "Lives here"
					if loc == i {
						role = "At home"
					}
				} else if loc == i {
					role = "Here"
				} else if s.Workplace(p) == i {
					role = "Works here"
				}
				if role != "" {
					n++
					q.lines = append(q.lines, arcEntry{label: s.ResidentName(p.ID) + "  " + role, choice: p.ID})
				}
			}
			if n == 0 {
				line("No residents here")
			}
		}
	}
	g.arcMenu = true
	g.arcSpeedMenu = false
	g.arcReplacing = false
	g.showArcInspection()
}

const (
	arcInfoLine = -10 - iota
	arcPrevPage
	arcNextPage
	arcRoster
	arcTrade
	arcBudget
	arcStore
	arcExport
	arcEarlier
	arcLater
	arcWater
	arcPower
	arcPopulation
	arcWages
	arcRents
	arcMinusBig
	arcMinusSmall
	arcPlusSmall
	arcPlusBig
	arcModuleBack
	arcAutoDrill
	arcExtend
	arcTech
	arcRedrill
	arcResetRate
	arcStop
	arcGarage
	arcAddPassenger
	arcAddFreight
	arcHostelRate
	arcFood
	arcChemicals
	arcChemicalPolicy
	arcManufacture
	arcRegion
	arcSupplyPolicy
	arcNextOrder
	arcMarketPolicy
	arcSellGoods
	arcInstallChips
	arcInstallFrame
	arcRemoveShaft
	arcConfirmRemoval
)

func (g *Game) showArcInspection() {
	q := &g.arcInspect
	size := max(1, min(16, (g.height-58)/30-4))
	if q.resident == 0 {
		size = max(1, min(16, (g.height-58)/30-len(q.actions)-3))
	}
	if isFlowReport(q.resident) || q.resident == arcTrade || q.resident == arcBudget {
		size = max(1, (g.height-58)/25-4)
	}
	q.page = min(q.page, (len(q.lines)-1)/size)
	g.arcItems = append(g.arcItems[:0], q.lines[q.page*size:min(len(q.lines), (q.page+1)*size)]...)
	if q.page > 0 {
		g.arcItems = append(g.arcItems, arcEntry{label: "Previous page", choice: arcPrevPage})
	}
	if (q.page+1)*size < len(q.lines) {
		g.arcItems = append(g.arcItems, arcEntry{label: "Next page", choice: arcNextPage})
	}
	if q.resident == arcWages || q.resident == arcRents {
		g.arcItems = append(g.arcItems, arcEntry{label: "Back to budget", choice: arcBudget})
	} else if q.resident > 0 {
		g.arcItems = append(g.arcItems, arcEntry{label: "Back to residents", choice: arcRoster})
	}
	if q.resident == 0 {
		g.arcItems = append(g.arcItems, q.actions...)
	}
	if q.resident == arcRoster {
		g.arcItems = append(g.arcItems, arcEntry{label: "Back to module", choice: arcModuleBack})
	}
	g.arcItems = append(g.arcItems, arcEntry{label: "Close", choice: -1})
	g.arcMenuRow = 0
	for g.arcItems[g.arcMenuRow].choice == arcInfoLine {
		g.arcMenuRow++
	}
}

func arcCents(value int64) string {
	if value < 0 {
		return "-" + arcCents(-value)
	}
	return fmt.Sprintf("%s.%02d", arcDollars(int(value/100)), value%100)
}

func (g *Game) arcAccounts(kind int) {
	q := &g.arcInspect
	s := &g.games.Arcology
	q.title = "Monthly budget"
	if kind == arcTrade {
		q.title = "Trade policy"
	}
	q.lines = q.lines[:0]
	q.page = 0
	q.resident = kind
	add := func(label string, choice int) { q.lines = append(q.lines, arcEntry{label: label, choice: choice}) }
	info := func(label string) { add(label, arcInfoLine) }
	reports := s.AccountReports()
	if len(reports) > 0 {
		n := len(reports) - 1
		if q.month != "" {
			for i := range reports {
				if reports[i].Month == q.month {
					n = i
					break
				}
			}
		}
		m := reports[n]
		period := "Monthly"
		if n == len(reports)-1 {
			info("Reporting month\t" + m.Month)
		} else {
			period = "Annual"
			if kind == arcBudget {
				q.title = "Annual budget"
			}
			info("Reporting year\t" + m.Month)
		}
		amount := func(label string, v int64) { info(label + "\t" + arcCents(v)) }
		if kind == arcTrade {
			info("IMPORTS")
			if m.FactoryImports > 0 {
				amount("Factory materials", m.FactoryImports)
			}
			amount(fmt.Sprintf("Food (%d meals)", m.ImportMeals), m.ImportValue-m.ChemicalPurchases-m.FactoryImports)
			if m.ChemicalImports > 0 {
				amount(fmt.Sprintf("Chemicals (%d units)", m.ChemicalImports), m.ChemicalPurchases)
			}
			amount(fmt.Sprintf("Grid power (%d units)", m.GridIn), m.GridCosts)
			info("EXPORTS")
			if m.FactorySales > 0 {
				amount("Manufactured goods", m.FactorySales)
			}
			amount(fmt.Sprintf("Food (%d meals)", m.ExportMeals), m.ExportValue-m.ChemicalSales-m.FactorySales)
			if m.ChemicalExports > 0 {
				amount(fmt.Sprintf("Chemicals (%d units)", m.ChemicalExports), m.ChemicalSales)
			}
			amount(fmt.Sprintf("Grid power (%d units)", m.GridOut), m.GridSales)
			amount(period+" trade balance", m.ExportValue+m.GridSales-m.ImportValue-m.GridCosts)
			var all int64
			for _, v := range reports[:len(reports)-1] {
				all += v.ExportValue + v.GridSales - v.ImportValue - v.GridCosts
			}
			amount("All recorded trade", all)
		} else {
			if n == len(reports)-1 {
				amount("Available cash", int64(s.Cash)*100+int64(s.CreditCents))
				add("Set hourly wage   "+arcCents(int64(s.WageRate())), arcWages)
				add("Set basic rent   "+arcDollars(s.RentRate()), arcRents)
			}
			info("INCOME")
			if m.SiteFunding > 0 {
				amount("Regional founding capital", m.SiteFunding)
			}
			if m.FactorySales > 0 {
				amount("Manufactured goods", m.FactorySales)
			}
			amount("Rent", m.Rent)
			amount("Food exports", m.ExportValue-m.ChemicalSales-m.FactorySales)
			if m.ChemicalSales > 0 {
				amount("Chemical exports", m.ChemicalSales)
			}
			amount("Local food sales", m.LocalSales)
			if s.Coop {
				amount("Leisure admissions", m.Admissions)
				amount("Commercial rent", m.CommercialRent)
			}
			amount("Grid sales", m.GridSales)
			amount("Import duties", m.ImportDuties)
			amount("Refunds", m.Refunds)
			amount("Total income", m.Income())
			info("EXPENSES")
			if m.SiteInvestment > 0 {
				amount("Regional site investment", m.SiteInvestment)
			}
			if m.FactoryImports > 0 {
				amount("Factory materials", m.FactoryImports)
			}
			if m.Processing > 0 {
				amount("Industrial processing", m.Processing)
			}
			amount("Wages", m.Payroll)
			amount("Food purchases", m.FoodPurchases)
			if m.ChemicalPurchases > 0 {
				amount("Chemical purchases", m.ChemicalPurchases)
			}
			amount("Grid purchases", m.GridCosts)
			amount("Construction", m.Construction)
			amount("Well drilling", m.Drilling)
			amount("Total expenses", m.Expenses())
			amount(period+" balance", m.Income()-m.Expenses())
		}
		if n > 0 {
			add("Year "+reports[n-1].Month, arcEarlier)
		}
		if n < len(reports)-1 {
			label := "Year " + reports[n+1].Month
			if n+1 == len(reports)-1 {
				label = "Current month"
			}
			add(label, arcLater)
		}
	} else {
		info("No transactions recorded")
	}
	if kind == arcTrade {
		store, export := "Store surplus", "Export surplus"
		if s.Export {
			export += " (current)"
		} else {
			store += " (current)"
		}
		add(store, arcStore)
		add(export, arcExport)
	}
	g.arcMenu = true
	g.arcSpeedMenu = false
	g.arcReplacing = false
	g.showArcInspection()
}
