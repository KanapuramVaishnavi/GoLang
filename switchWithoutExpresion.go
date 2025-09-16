package main

import "fmt"

func main() {
	var1 := 25
	switch {
	case var1 < 0:
		fmt.Println("Its the negative number")
	case var1 > 0 && var1 < 100:
		fmt.Println("The value is under the 100 num")
	case var1 == 100:
		fmt.Println("The value si exactly 100")
	default:
		fmt.Println("Out of scope")
	}
}
