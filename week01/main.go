package main

import (
	"fmt"
	"loanapp/loan"
)

func main() {
	defer fmt.Println("done (deferred 1)")
	defer fmt.Println("closing report (deferred 2)")

	var count int
	fmt.Print("How many periods to check? ")
	if _, err := fmt.Scan(&count); err != nil || count <= 0 {
		fmt.Println("invalid count")
		return
	}

	periods := make([]int, count)
	fmt.Printf("Enter %d loan periods: ", count)
	for i := range periods {
		if _, err := fmt.Scan(&periods[i]); err != nil {
			fmt.Println("invalid input")
			return
		}
	}

	for i, days := range periods {
		ok, msg := loan.ValidatePeriod(days)
		fmt.Printf("%d) %3d days -> valid=%t (%s)\n", i+1, days, ok, msg)
	}

	reader := "teacher"
	switch reader {
	case "student":
		fmt.Println("limit: 14 days")
	case "teacher":
		fmt.Println("limit: 30 days")
	default:
		fmt.Println("limit: 7 days")
	}
}
