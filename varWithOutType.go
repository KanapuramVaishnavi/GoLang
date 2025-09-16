package main

import "fmt"

func main() {
	var val = 12
	var val1 = 23.345
	var val2 = complex(2, 3)
	fmt.Println("the val os val is ", val)
	fmt.Println("the val of val1 is ", val1)
	fmt.Println("The val of val2 is", val2)
	fmt.Printf("The val os val2 and the type is:%T ", val2)
	val3 := 23.3455555555556
	fmt.Println("the value of val4 is:", val3)
	fmt.Printf("the type of the val4 is:%T", val3)
	var val4 string
	val4 = "string"
	fmt.Printf("the value of the variable is:%s", val4)
}
