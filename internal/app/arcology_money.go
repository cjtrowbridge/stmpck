package app

import (
	"fmt"
	"strconv"
)

func arcMoney(amount, cents int) string {
	v := arcDollars(amount)
	if cents > 0 {
		return fmt.Sprintf("%s.%02d", v, cents)
	}
	return v
}

func arcDollars(amount int) string {
	digits := strconv.Itoa(amount)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return "$" + digits
}
