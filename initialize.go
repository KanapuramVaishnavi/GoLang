package main

import "fmt"

func main() {
	// inside the if if we want to initialize a variable

	fmt.Println("Inside the if condition")
	fmt.Println("Variable is declared before checking condition")
	if var1 := 12; var1 < 50 {
		fmt.Println("the value is under 50")
	} else {
		fmt.Println("The value is not under 50")
	}

	//inside the switch if we want to initialize the variable
	fmt.Println("inside the switch condition")
	fmt.Println("The variable declared before checking condition")
	switch i := 10; i {
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		fmt.Println("The value is not in this case")
	case 10:
		fmt.Println("the value os variable is :", i)
	default:
		fmt.Println("The value is not found")
	}
}
