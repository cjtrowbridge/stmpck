package arcology

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

func TestMonthlyCashAndTrade(t *testing.T) {
	for _, coop := range []bool{false, true} {
		s := New(coop)
		s.StartCalendar(time.Date(2026, 1, 30, 0, 0, 0, 0, time.UTC))
		cash := func() int64 { return cents(s.Cash) + int64(s.CreditCents) }
		opening := cash()
		s.Build(Founding-1, Apartment)
		if !coop {
			s.Build(Founding+6, Franchise)
		}
		s.Build(Founding-Cols, Beds)
		s.Replace(Founding-Cols, Tank)
		s.NextDay()
		jan := s.Months[0]
		if jan.Month != "2016-01" || jan.Income()-jan.Expenses() != cash()-opening || jan.ImportMeals != 2 || jan.ImportValue != 3200 || jan.Refunds != 18750 {
			t.Fatal("January", jan, cash()-opening)
		}
		if (jan.FoodPurchases > 0) != coop || (jan.ImportDuties > 0) == coop {
			t.Fatal("wrong treasury", jan)
		}
		opening = cash()
		s.Food = 9
		s.Export = true
		s.NextDay()
		feb := s.Months[0]
		if feb.Month != "2016-02" || feb.ExportMeals == 0 || feb.ExportValue != cents(feb.ExportMeals*12) || feb.Income()-feb.Expenses() != cash()-opening {
			t.Fatal("February", feb)
		}
		data, _ := json.Marshal(s)
		var resumed Settlement
		if json.Unmarshal(data, &resumed) != nil || resumed.Years[0].Income() != jan.Income() || resumed.Years[0].Expenses() != jan.Expenses() || resumed.Months[0] != feb {
			t.Fatal("saved accounts")
		}
	}
}

func TestSacramentoRatesAndGardenGrid(t *testing.T) {
	for _, tc := range []struct{ year, workers, want int }{{2016, 26, 1000}, {2017, 25, 1000}, {2017, 26, 1050}, {2022, 25, 1400}, {2022, 26, 1500}, {2023, 1, 1550}, {2026, 1, 1690}, {2027, 1, 1740}} {
		if rate := wageFloor(time.Date(tc.year, 1, 1, 0, 0, 0, 0, time.UTC), tc.workers); rate != tc.want {
			t.Fatal(tc, rate)
		}
	}
	s := New(true)
	s.CalendarStart = "2025-12-31"
	s.SetWage(0)
	s.SetRent(0)
	garden := Founding - Cols
	if !s.Build(garden, Beds) || !s.Build(garden, SolarGarden) || s.Build(garden, SolarGarden) {
		t.Fatal("garden upgrade")
	}
	if !s.Build(Founding-1, Apartment) {
		t.Fatal("home")
	}
	s.NextDay()
	if s.People[0].Rent != 0 || s.People[0].Wage < 136 || s.Last.GridOut <= 0 || s.Months[len(s.Months)-1].GridSales != cents(s.Last.GridOut) {
		t.Fatal("rates or surplus", s.Last)
	}
	if !s.Build(garden, Apartment) || s.GardenPower[garden-Cols] != 3 || !s.Valid() {
		t.Fatal("relocated equipment")
	}
	if !s.Replace(garden-Cols, Empty) || s.GardenPower[garden-Cols] != 0 {
		t.Fatal("retired generation")
	}
}

func TestPriceAndWageFits(t *testing.T) {
	for _, tc := range []struct{ got, want float64 }{
		{math.Expm1(priceTrend.slope), .03553068},
		{smallFit.raise.at(4), 2.8066461}, {smallFit.months.at(4), 13.7117094},
		{largeFit.raise.at(4), 2.4050604}, {largeFit.months.at(4), 12},
	} {
		if math.Abs(tc.got-tc.want) > .00001 {
			t.Fatalf("fit %.8f, want %.8f", tc.got, tc.want)
		}
	}
}
func TestMonthlyMigrationAndExportDefault(t *testing.T) {
	s := New(true)
	if !s.Export || !New(false).Export {
		t.Fatal("founding exports")
	}
	s.Export = false
	s.CalendarStart = "2016-01-29"
	s.Build(Founding-1, Apartment)
	for range 3 {
		s.NextDay()
	}
	if s.Years[0].Arrivals != 2 || s.Months[0].Arrivals != 1 {
		t.Fatal(s.Months)
	}
	data, _ := json.Marshal(s)
	var resumed Settlement
	if json.Unmarshal(data, &resumed) != nil || resumed.Export || resumed.Months[0] != s.Months[0] {
		t.Fatal("saved trade policy or migration")
	}
}

func TestAnnualHistoryAtNewYear(t *testing.T) {
	s := New(true)
	s.CalendarStart = "2026-12-31"
	dec := s.accounts()
	dec.Rent = 12345
	dec.ExportMeals = 8
	s.Day++
	jan := s.accounts()
	jan.Construction = 505
	jan.ExportMeals = 2
	s.Day += 31
	feb := s.accounts()
	feb.Payroll = 300
	feb.ExportMeals = 5
	for range 2 {
		s.CompactAccounts()
		reports := s.AccountReports()
		if len(s.Months) != 1 || len(reports) != 3 || reports[0].Month != "2026" || reports[0].Rent != 12345 || reports[0].ExportMeals != 8 || reports[1].Month != "2027" || reports[1].Expenses() != 805 || reports[1].ExportMeals != 7 || reports[2].Month != "2027-02" || reports[2].Expenses() != 300 {
			t.Fatal(reports)
		}
	}
}
