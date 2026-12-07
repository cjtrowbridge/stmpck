package arcology

import (
	"encoding/json"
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
			s.Build(Founding+4, Franchise)
		}
		s.Build(Founding-Cols, Beds)
		s.Replace(Founding-Cols, Tank)
		s.NextDay()
		jan := s.Months[0]
		if jan.Month != "2016-01" || jan.Income()-jan.Expenses() != cash()-opening || jan.ImportMeals != 1 || jan.ImportValue != 1600 || jan.Refunds != 18750 {
			t.Fatal("January", jan, cash()-opening)
		}
		if (jan.FoodPurchases > 0) != coop || (jan.ImportDuties > 0) == coop {
			t.Fatal("wrong treasury", jan)
		}
		opening = cash()
		s.Food = 9
		s.Export = true
		s.NextDay()
		feb := s.Months[1]
		if feb.Month != "2016-02" || feb.ExportMeals == 0 || feb.ExportValue != cents(feb.ExportMeals*12) || feb.Income()-feb.Expenses() != cash()-opening {
			t.Fatal("February", feb)
		}
		data, _ := json.Marshal(s)
		var resumed Settlement
		if json.Unmarshal(data, &resumed) != nil || resumed.Months[0] != jan || resumed.Months[1] != feb {
			t.Fatal("saved accounts")
		}
	}
}
