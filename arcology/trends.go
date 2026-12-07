package arcology

import (
	"math"
	"time"
)

// Annual Sacramento metro implicit regional price deflator, BEA IRPD40900.
var prices = [...]float64{98.506, 99.362, 103.592, 111.141, 111.164, 111.949, 115.806, 127.599, 131.467, 131.915}

const firstPriceYear = 2015

type line struct{ intercept, slope float64 }

func (l line) at(x float64) float64 { return l.intercept + l.slope*x }

func leastSquares(x, y []float64) line {
	var sx, sy, xx, xy float64
	for i, v := range x {
		sx += v
		sy += y[i]
		xx += v * v
		xy += v * y[i]
	}
	n := float64(len(x))
	slope := (n*xy - sx*sy) / (n*xx - sx*sx)
	return line{(sy - slope*sx) / n, slope}
}

var priceTrend = func() line {
	var years, logs []float64
	for i, p := range prices {
		years = append(years, float64(i))
		logs = append(logs, math.Log(p))
	}
	return leastSquares(years, logs)
}()

// January raise events use the last completed calendar year's price change
// as predictor. Keep the two employer schedules separate during their phase-in.
type wageFit struct{ raise, months line }

func fitWages(workers int) wageFit {
	var inflation, raises, intervals []float64
	previous := 1 // Both groups received a raise in January 2016.
	for i := 2; i < len(prices); i++ {
		rate := func(j int) float64 {
			return float64(wageFloor(time.Date(firstPriceYear+j, 1, 1, 0, 0, 0, 0, time.UTC), workers))
		}
		if rate(i) == rate(previous) {
			continue
		}
		inflation = append(inflation, 100*(prices[i-1]/prices[i-2]-1))
		// Change in purchasing power between raise years, using annual price levels.
		raises = append(raises, 100*(rate(i)/rate(previous)*prices[previous]/prices[i]-1))
		intervals = append(intervals, float64(12*(i-previous)))
		previous = i
	}
	return wageFit{leastSquares(inflation, raises), leastSquares(inflation, intervals)}
}

var smallFit, largeFit = fitWages(1), fitWages(26)

type EconomicTrends struct{ PricesSince2016, RealRaisePercent, MonthsBetweenRaises float64 }

func (s *Settlement) EconomicTrends() EconomicTrends {
	year := s.civilDate().Year()
	fit := smallFit
	if s.employerSize() >= 26 {
		fit = largeFit
	}
	// Outside the observed window use the fitted annual growth rate.
	inflation := 100 * math.Expm1(priceTrend.slope)
	i := year - firstPriceYear
	if i >= 2 && i <= len(prices) {
		inflation = 100 * (prices[i-1]/prices[i-2] - 1)
	}
	return EconomicTrends{100 * math.Expm1(priceTrend.slope*float64(year-2016)), fit.raise.at(inflation), fit.months.at(inflation)}
}
