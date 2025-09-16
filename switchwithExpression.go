package main

import "fmt"

func main() {
	var1 := 0
	switch var1 {
	case 0:
		fmt.Println("It is a digit")
	case 1:
		fmt.Println("It is a digit")
	case 2:
		fmt.Println("It is a digit")
	case 3:
		fmt.Println("It is a digit")
	case 4:
		fmt.Println("It is a digit")
	case 5:
		fmt.Println("It is a digit")
	case 6:
		fmt.Println("It is a digit")
	case 7:
		fmt.Println("It is a digit")
	case 8:
		fmt.Println("It is a digit")
	case 9:
		fmt.Println("It is a digit")
	default:
		fmt.Println("Its not a digit")
	}

	//can be written as
	var2 := 9
	switch var2 {
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		fmt.Println("Its a digit")
	default:
		fmt.Println("its not a digit")
	}
}
