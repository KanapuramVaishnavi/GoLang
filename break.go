package main

import "fmt"

func main() {
	for i := 0; i < 5; i++ {
		fmt.Printf("The value of i is given by: %d", i)
		i++
		if i == 4 {
			break

		}
		fmt.Println("after the end of break statement")
	}
}
