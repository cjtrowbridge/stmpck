package app

import (
	a "ebe-boilerplate/arcology"
	"fmt"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
)

var arcMetrics = [...]struct {
	icon   string
	report int
}{{"1f4b0", arcBudget}, {"", arcBudget}, {"1f33e", arcFood}, {"1f4a7", arcWater}, {"26a1", arcPower}, {"1f9ea", arcChemicals}, {"1f465", arcPopulation}, {"", arcPopulation}, {"", arcTech}}

const chemicalMetricRow = 5

func stockMetric(s *a.Settlement, report int) (int, int) {
	if report == arcFood {
		return s.Last.FoodNet, s.Food
	}
	return s.Last.ChemicalMade - s.Last.ChemicalDemand, s.Chemicals
}

func (g *Game) metricRect(n int) image.Rectangle {
	s := &g.games.Arcology
	stat := arcMetrics[n].report
	width := 119
	if stat == arcFood || stat == arcChemicals {
		change, total := stockMetric(s, stat)
		width = max(width, 24+7*len(fmt.Sprintf("%+d (%d)", change, total)))
	}
	if !s.ChemicalMarket {
		if stat == arcChemicals {
			return image.Rectangle{}
		}
		if n > chemicalMetricRow {
			n--
		}
	}
	x, y, _, h := g.gameRect()
	height := min(21, max(14, int(h)/len(arcMetrics)))
	left, top := int(x)+3, int(y)+2
	return image.Rect(left, top+n*height, left+width, top+(n+1)*height)
}

func jobseekers(s *a.Settlement) int {
	count := 0
	for _, person := range s.People {
		if person.Job == "Seeking work" {
			count++
		}
	}
	return count
}
func (g *Game) drawArcHUD(dst *ebiten.Image, s *a.Settlement, p palette) {
	x, y, w, _ := g.gameRect()
	date := fmt.Sprintf("%s  %02d:%02d", s.CalendarDate(), s.DayTick*24/a.DayTicks, s.DayTick*1440/a.DayTicks%60)
	label(dst, date, int(x+w)-3-7*len(date), int(y)+13, p.ink)
	var m a.MonthAccounts
	if len(s.Months) > 0 {
		m = s.Months[len(s.Months)-1]
	}
	for i, metric := range arcMetrics {
		r := g.metricRect(i)
		if r.Empty() {
			continue
		}
		rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()-1), p.background)
		mid := (r.Min.Y + r.Max.Y) / 2
		if metric.icon != "" {
			emoji(dst, metric.icon, float64(r.Min.X+11), float64(mid), float64(min(18, r.Dy()-2)))
		}
		var v int64
		var str string
		switch i {
		case 0:
			v = m.Income() - m.Expenses()
			str = arcCents(v)
			if v >= 100000 || v <= -100000 {
				str = compactCurrency(float64(v) / 100)
			}
		case 1:
			str = arcMoney(s.Cash, s.CreditCents)
			if s.Cash >= 1000 {
				str = compactCurrency(float64(s.Cash))
			}
		case 2, chemicalMetricRow:
			change, total := stockMetric(s, metric.report)
			v = int64(change)
			str = compactNumber(float64(change)) + " (" + compactNumber(float64(total)) + ")"
		case 3:
			v = int64(s.Last.WaterNet)
		case 4:
			v = int64(s.Last.Power - s.Last.PowerUsed)
		case 6:
			v = int64(m.Arrivals - m.Departures)
			str = compactNumber(float64(v)) + " (" + compactNumber(float64(len(s.People))) + ")"
		case 8:
			have, total := techCount(s.Technology())
			str = fmt.Sprintf("Tech %d/%d", have, total)
		case 7:
			str = "Unemployed  --"
			if len(s.People) > 0 {
				str = fmt.Sprintf("Unemployed %.0f%%", 100*float64(jobseekers(s))/float64(len(s.People)))
			}
		}
		if str == "" {
			str = compactNumber(float64(v))
		}
		ink := p.ink
		if v > 0 {
			str = "+" + str
			ink = rgb(0x93df98)
		} else if v < 0 {
			ink = rgb(0xff9494)
		}
		label(dst, str, r.Max.X-7*len(str)-2, mid+4, ink)
	}
}
func (g *Game) arcResourceReport(kind int) {
	s := &g.games.Arcology
	q := &g.arcInspect
	q.resident = kind
	q.page = 0
	q.lines = q.lines[:0]
	add := func(label string, c int) { q.lines = append(q.lines, arcEntry{label: label, choice: c}) }
	info := func(label string, v int) { add(fmt.Sprintf("%s   %d", label, v), arcInfoLine) }
	l := s.Last
	switch kind {
	case arcFood, arcWater, arcPower, arcChemicals:
		q.title = map[int]string{arcFood: "Food / meals", arcWater: "Water / m3", arcPower: "Electricity / grid units", arcChemicals: "Chemicals / units"}[kind]
		heading := func(text string) { add(text, arcInfoLine) }
		row := func(name string, value int) { add(fmt.Sprintf("%s\t%d", name, value), arcInfoLine) }
		sold, bought, tradeValue := 0, 0, 0
		heading("Daily account   " + s.CalendarDate())
		switch kind {
		case arcFood:
			totalIndoor := 0
			for _, v := range l.IndoorMeals {
				totalIndoor += v
			}
			row("Roof gardens", l.Harvest-totalIndoor)
			for _, r := range []a.Room{a.Mycoculture, a.Hydroponics, a.Aquaculture, a.Spirulina} {
				row(r.Name(), l.IndoorMeals[r-a.Mycoculture])
			}
			row("Total local harvest", l.Harvest)
			row("Consumption (meals eaten)", -l.Served)
			row("Local output less consumption", l.Harvest-l.Served)
			row("Unserved demand", max(0, l.FoodDemand-l.Served))
			row("Local surplus vs demand", l.FoodNet)
			pending, pickup, transit := 0, s.RoofStock, 0
			for i, b := range s.Production {
				if s.Rooms[i] != a.ChemicalFactory {
					pending += b.Packing + b.Drying
					pickup += b.Ready
				}
			}
			for _, p := range s.People {
				if p.Delivery.Stage == a.ToGarden {
					pickup += p.Delivery.Amount
				} else {
					transit += p.Delivery.Amount
				}
			}
			heading("STOCK NOW")
			row("In production", pending)
			row("Awaiting pickup", pickup)
			row("In transit", transit)
			row("Pantry", s.Food)
			row("Reserved for meal service", min(s.Food, l.FoodDemand*a.FoodDeliveryDays))
			row("Days to wholesale delivery", 1+s.Day%a.FoodDeliveryDays)
			sold, bought, tradeValue = l.Exported, l.Imported, l.FoodTradeDollars
		case arcWater:
			row("Rain catchment", l.Rain)
			row("Wells", l.Pumped)
			row("Total local supply", l.Rain+l.Pumped)
			row("Indoor production", -l.IndustryWater)
			row("Sewage processing", -l.ProcessWater)
			row("Total consumed", -(l.IndustryWater + l.ProcessWater))
			row("Local water surplus", l.WaterNet)
			row("Stored now", s.Water)
		case arcPower:
			row("Solar", l.SolarPower)
			row("Wind", l.WindPower)
			row("Biogas", l.Power-l.SolarPower-l.WindPower)
			row("Total local generation", l.Power)
			row("Industrial processes", -l.IndustryPower)
			row("Other grid demand", -(l.PowerUsed - l.IndustryPower))
			row("Total demand", -l.PowerUsed)
			row("Electricity consumed", -(l.PowerUsed - l.GridShort))
			row("Local surplus", l.Power-l.PowerUsed)
			row("Unmet demand", l.GridShort)
			sold, bought, tradeValue = l.GridOut, l.GridIn, l.GridOut-l.GridIn
		case arcChemicals:
			row("Chemical factories", l.ChemicalMade)
			row("Total local production", l.ChemicalMade)
			row("Hydroponic demand", l.ChemicalDemand-l.FactoryChemicalDemand)
			if l.FactoryChemicalDemand > 0 {
				row("Manufacturing demand", l.FactoryChemicalDemand)
			}
			row("Actually consumed", -l.ChemicalUsed)
			row("Local surplus vs demand", l.ChemicalMade-l.ChemicalDemand)
			row("Stored now", s.Chemicals)
			sold, bought = l.ChemicalOut, l.ChemicalIn
			tradeValue = sold*a.ChemicalSalePrice - bought*a.ChemicalPrice
		}
		heading("TRADE")
		row("Imported", bought)
		row("Total exported", sold)
		row("Net exports", sold-bought)
		add("Trade balance\t"+arcCents(int64(tradeValue)*100), arcInfoLine)
		if kind == arcFood {
			add("Trade policy", arcTrade)
		}
		if kind == arcChemicals {
			action := "Export surplus chemicals"
			if s.ExportChemicals {
				action = "Store surplus chemicals"
			}
			add(action, arcChemicalPolicy)
		}
	case arcPopulation:
		q.title = "Population"
		info("Residents", len(s.People))
		info("Seeking work", jobseekers(s))
		if len(s.Months) > 0 {
			m := s.Months[len(s.Months)-1]
			info("Arrivals this month", m.Arrivals)
			info("Departures this month", m.Departures)
		}
		info("Meals served", l.Served)
	case arcRents, arcWages:
		wage := kind == arcWages
		if wage {
			q.title = "Hourly wage"
			add("Sacramento minimum   "+arcCents(int64(s.MinimumWage())), arcInfoLine)
			add("Hourly rate   "+arcCents(int64(s.WageRate())), arcInfoLine)
		} else {
			q.title = "Apartment rent"
			add("Monthly apartment rent   "+arcDollars(s.RentRate()), arcInfoLine)
			add("Office / studio lease   "+arcDollars(s.CommercialRentRate()), arcInfoLine)
		}
		big, small := "$100", "$1"
		if wage {
			big, small = "$1", "$0.01"
		}
		add("Decrease "+big, arcMinusBig)
		add("Decrease "+small, arcMinusSmall)
		add("Increase "+small, arcPlusSmall)
		add("Increase "+big, arcPlusBig)
		add("Reset to default", arcResetRate)
		if wage {
			t := s.EconomicTrends()
			add(fmt.Sprintf("Price trend vs 2016   %+.1f%%", t.PricesSince2016), arcInfoLine)
			add(fmt.Sprintf("Fitted real raise   %+.1f%%", t.RealRaisePercent), arcInfoLine)
			add(fmt.Sprintf("Fitted interval   %.1f months", t.MonthsBetweenRaises), arcInfoLine)
		}
	}
	g.arcMenu = true
	g.arcSpeedMenu = false
	g.arcReplacing = false
	g.showArcInspection()
}

func isFlowReport(kind int) bool {
	return kind == arcFood || kind == arcWater || kind == arcPower || kind == arcChemicals
}
