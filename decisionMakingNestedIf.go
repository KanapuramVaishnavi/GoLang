package main

import "fmt"

func main() {
	v := 1200
	if v > 100 {
		if v > 1000 {
			fmt.Println("The value is greater than 100 and greater than 1000")
		}
	} else {
		fmt.Println("The value is not greater than 100")
	}
	fmt.Println("if condition for Eligilble to vote")
	v2 := 18
	var women int
	women = 21
	if v2 >= 18 {
		fmt.Println("Eligible to vote")
		if women >= 21 {
			fmt.Println("Eligible to marriage")
		}
	} else {
		fmt.Println("NotEligible to vote")
	}
}
