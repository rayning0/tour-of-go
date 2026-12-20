package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("When's Saturday?")
	today := time.Now().Weekday()
	switch time.Saturday {
	case today + 0:
		fmt.Println("Today.")
	case today + 1:
		fmt.Println("Tomorrow.")
	case today + 2:
		fmt.Println("In two days.")
	default: // optional
		fmt.Println("Too far away.")
	}

	// can group multiple values on single case line separated by commas.
	day := "Saturday"

	switch day {
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Weekday")
	}
}
