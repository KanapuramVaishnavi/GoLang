package main

import "fmt"

func multiply(a int, b float64) int {
	fmt.Println("The multiplication value is given by:", a*int(b))
	res := a * int(b)
	return res
}
func main() {
	var a int
	var b float64
	fmt.Println("Enter the value of a:")
	fmt.Scan(&a)
	fmt.Println("Enter the value of b:")
	fmt.Scan(&b)
	res := multiply(a, b)
	fmt.Println(res)
}
