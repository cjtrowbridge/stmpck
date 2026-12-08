package arcology

import (
	"strings"
	"time"
)

// Goods cross the settlement boundary regardless of who paid. The budget
// includes only the settlement treasury. Monetary entries are in cents.
type MonthAccounts struct {
	SiteFunding, SiteInvestment                    int64 `json:",omitempty"`
	FactoryImports, FactorySales, Processing       int64 `json:",omitempty"`
	ChemicalSales                                  int64 `json:",omitempty"`
	ChemicalExports                                int   `json:",omitempty"`
	ChemicalPurchases                              int64 `json:",omitempty"`
	ChemicalImports                                int   `json:",omitempty"`
	CommercialRent                                 int64 `json:",omitempty"`
	Admissions                                     int64 `json:",omitempty"`
	Arrivals, Departures                           int
	GridSales, GridCosts                           int64
	GridIn, GridOut                                int
	Month, Since                                   string
	ImportMeals, ExportMeals                       int
	ImportValue, ExportValue                       int64
	Rent, LocalSales, ImportDuties, Refunds        int64
	Payroll, FoodPurchases, Construction, Drilling int64
}

func (m MonthAccounts) Income() int64 {
	return m.SiteFunding + m.CommercialRent + m.Admissions + m.Rent + m.LocalSales + m.ImportDuties + m.ExportValue + m.Refunds + m.GridSales
}
func (m MonthAccounts) Expenses() int64 {
	return m.SiteInvestment + m.FactoryImports + m.Processing + m.ChemicalPurchases + m.Payroll + m.FoodPurchases + m.Construction + m.Drilling + m.GridCosts
}
func (s *Settlement) TransferCapital(amount int) {
	s.Cash += amount
	m := s.accounts()
	if amount > 0 {
		m.SiteFunding += cents(amount)
	} else {
		m.SiteInvestment -= cents(amount)
	}
}
func cents(dollars int) int64 { return int64(dollars) * 100 }

// add includes each ledger entry once, regardless of who paid.
func (m *MonthAccounts) add(v MonthAccounts) {
	m.SiteFunding += v.SiteFunding
	m.SiteInvestment += v.SiteInvestment
	m.FactoryImports += v.FactoryImports
	m.FactorySales += v.FactorySales
	m.Processing += v.Processing
	m.CommercialRent += v.CommercialRent
	m.Admissions += v.Admissions
	m.ChemicalSales += v.ChemicalSales
	m.ChemicalExports += v.ChemicalExports
	m.ChemicalPurchases += v.ChemicalPurchases
	m.ChemicalImports += v.ChemicalImports
	m.Arrivals += v.Arrivals
	m.Departures += v.Departures
	m.GridSales += v.GridSales
	m.GridCosts += v.GridCosts
	m.GridIn += v.GridIn
	m.GridOut += v.GridOut
	m.ImportMeals += v.ImportMeals
	m.ExportMeals += v.ExportMeals
	m.ImportValue += v.ImportValue
	m.ExportValue += v.ExportValue
	m.Rent += v.Rent
	m.LocalSales += v.LocalSales
	m.ImportDuties += v.ImportDuties
	m.Refunds += v.Refunds
	m.Payroll += v.Payroll
	m.FoodPurchases += v.FoodPurchases
	m.Construction += v.Construction
	m.Drilling += v.Drilling
}

// addYear receives statements in simulation order.
func addYear(years []MonthAccounts, m MonthAccounts) []MonthAccounts {
	year, _, _ := strings.Cut(m.Month, "-")
	if len(years) == 0 || years[len(years)-1].Month != year {
		years = append(years, MonthAccounts{Month: year, Since: m.Since})
	}
	years[len(years)-1].add(m)
	return years
}

// CompactAccounts converts older saves which retained every monthly statement.
func (s *Settlement) CompactAccounts() {
	if len(s.Months) <= 1 {
		return
	}
	for _, m := range s.Months[:len(s.Months)-1] {
		s.Years = addYear(s.Years, m)
	}
	s.Months = []MonthAccounts{s.Months[len(s.Months)-1]}
}

func (s *Settlement) accounts() *MonthAccounts {
	date := s.civilDate()
	month := date.Format("2006-01")
	if len(s.Months) == 0 {
		s.Months = make([]MonthAccounts, 1)
	}
	m := &s.Months[0]
	if m.Month != month {
		if m.Month != "" {
			s.Years = addYear(s.Years, *m)
		}
		*m = MonthAccounts{Month: month, Since: date.Format(time.DateOnly)}
	}
	return m
}

// AccountReports returns annual totals through today, followed by the live month.
func (s *Settlement) AccountReports() []MonthAccounts {
	reports := append(make([]MonthAccounts, 0, len(s.Years)+2), s.Years...)
	if len(s.Months) > 0 {
		m := s.Months[0]
		reports = addYear(reports, m)
		reports = append(reports, m)
	}
	return reports
}
