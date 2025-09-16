package main

import "fmt"

func main() {
	val1 := 12
	val2 := 12.34
	val3 := complex(2, 3)
	val4 := true
	val5 := "string12"
	fmt.Println("the value of variable val1: ", val1)
	fmt.Println("the value of variable val2: ", val2)
	fmt.Println("the value of variable val3: ", val3)
	fmt.Println("The value of variable val4: ", val4)
	fmt.Printf("the type of variable val4 is:%T", val4)
	fmt.Println("The value of variable val5: ", val5)
}
