package main

import "fmt"

func main() {
	day := "Wednesday"
	if day == "sunday" {
		fmt.Println("Its the weekend:", day)
	} else if day == "Monday" {
		fmt.Println("Ist monday")
	} else if day == "Tuesday" {
		fmt.Println("Its tuesday")
	} else if day == "Wednesday" {
		fmt.Println("Yes its the wednesday match found")
	} else {
		fmt.Println("Its not a weekend", day)
	}
}
