package arcology

import "time"

// Goods cross the settlement boundary regardless of who paid. The budget
// includes only the settlement treasury. Monetary entries are in cents.
type MonthAccounts struct {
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
	return m.CommercialRent + m.Admissions + m.Rent + m.LocalSales + m.ImportDuties + m.ExportValue + m.Refunds + m.GridSales
}
func (m MonthAccounts) Expenses() int64 {
	return m.Payroll + m.FoodPurchases + m.Construction + m.Drilling + m.GridCosts
}
func cents(dollars int) int64 { return int64(dollars) * 100 }

func (s *Settlement) accounts() *MonthAccounts {
	date := s.civilDate()
	month := date.Format("2006-01")
	if len(s.Months) == 0 || s.Months[len(s.Months)-1].Month != month {
		s.Months = append(s.Months, MonthAccounts{Month: month, Since: date.Format(time.DateOnly)})
	}
	return &s.Months[len(s.Months)-1]
}
