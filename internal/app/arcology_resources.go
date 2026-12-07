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
}{{"1f4b0", arcBudget}, {"", arcBudget}, {"1f33e", arcTrade}, {"1f4a7", arcWater}, {"26a1", arcPower}, {"1f465", arcPopulation}, {"", arcPopulation}, {"", arcTech}}

func (g *Game) metricRect(n int) image.Rectangle {
	x, y, _, h := g.gameRect()
	height := min(21, max(14, int(h)/len(arcMetrics)))
	left, top := int(x)+3, int(y)+2
	return image.Rect(left, top+n*height, left+119, top+(n+1)*height)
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
			if len(str) > 12 {
				str = fmt.Sprintf("%.1fk", float64(v)/100000)
			}
		case 1:
			str = arcMoney(s.Cash, s.CreditCents)
		case 2:
			v = int64(s.Last.FoodNet)
		case 3:
			v = int64(s.Last.WaterNet)
		case 4:
			v = int64(s.Last.Power - s.Last.PowerUsed)
		case 5:
			v = int64(m.Arrivals - m.Departures)
			str = fmt.Sprintf("%d (%d)", v, len(s.People))
		case 7:
			have, total := techCount(s.Technology())
			str = fmt.Sprintf("Tech %d/%d", have, total)
		case 6:
			str = "Unemployed  --"
			if len(s.People) > 0 {
				str = fmt.Sprintf("Unemployed %.0f%%", 100*float64(jobseekers(s))/float64(len(s.People)))
			}
		}
		if str == "" {
			str = fmt.Sprint(v)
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
	case arcPower:
		q.title = "Electric grid"
		info("Solar", l.SolarPower)
		info("Wind", l.WindPower)
		info("Biogas", l.Power-l.SolarPower-l.WindPower)
		info("Demand", l.PowerUsed)
		info("Imported", l.GridIn)
		info("Exported", l.GridOut)
		info("Unmet demand", l.GridShort)
	case arcWater:
		q.title = "Water"
		info("Reserve (m3)", s.Water)
		info("Rain collected", l.Rain)
		info("Pumped", l.Pumped)
		info("Net change", l.WaterNet)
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
