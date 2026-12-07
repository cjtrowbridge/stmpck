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
}{{"1f4b0", arcBudget}, {"1f33e", arcTrade}, {"1f4a7", arcWater}, {"26a1", arcPower}, {"1f465", arcPopulation}}

func (g *Game) metricRect(n int) image.Rectangle {
	x, y, w, h := g.gameRect()
	height := min(28, max(15, int(h-20)/5))
	right := int(x+w) - 3
	return image.Rect(right-90, int(y)+19+n*height, right, int(y)+19+(n+1)*height)
}
func (g *Game) drawArcHUD(dst *ebiten.Image, s *a.Settlement, p palette) {
	_, y, _, _ := g.gameRect()
	right := g.metricRect(0).Max.X
	date := fmt.Sprintf("%s  %02d:%02d", s.CalendarDate(), s.DayTick*24/a.DayTicks, s.DayTick*1440/a.DayTicks%60)
	label(dst, date, right-7*len(date), int(y)+13, p.ink)
	var balance int64
	if len(s.Months) > 0 {
		m := s.Months[len(s.Months)-1]
		balance = m.Income() - m.Expenses()
	}
	values := [...]int64{balance, int64(s.Last.FoodNet), int64(s.Last.WaterNet), int64(s.Last.Power - s.Last.PowerUsed), int64(len(s.People))}
	for i, v := range values {
		r := g.metricRect(i)
		rect(dst, float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy()-1), p.background)
		mid := (r.Min.Y + r.Max.Y) / 2
		emoji(dst, arcMetrics[i].icon, float64(r.Min.X+11), float64(mid), float64(min(18, r.Dy()-2)))
		str := fmt.Sprint(v)
		if i == 0 {
			str = arcCents(v)
			if len(str) > 9 {
				str = fmt.Sprintf("$%.1fk", float64(v)/100000)
				if v < 0 {
					str = fmt.Sprintf("-$%.1fk", -float64(v)/100000)
				}
			}
		}
		ink := p.muted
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
		info("Arrivals", l.Arrivals)
		info("Departures", l.Departures)
		info("Meals served", l.Served)
	case arcRents, arcWages:
		wage := kind == arcWages
		if wage {
			q.title = "Hourly wage"
			add("Sacramento minimum   "+arcCents(int64(s.MinimumWage())), arcInfoLine)
			add("Hourly rate   "+arcCents(int64(s.WageRate())), arcInfoLine)
		} else {
			q.title = "Basic apartment rent"
			add("Monthly rent   "+arcDollars(s.RentRate()), arcInfoLine)
		}
		big, small := "$100", "$1"
		if wage {
			big, small = "$1", "$0.01"
		}
		add("Decrease "+big, arcMinusBig)
		add("Decrease "+small, arcMinusSmall)
		add("Increase "+small, arcPlusSmall)
		add("Increase "+big, arcPlusBig)
	}
	g.arcMenu = true
	g.arcSpeedMenu = false
	g.arcReplacing = false
	g.showArcInspection()
}
