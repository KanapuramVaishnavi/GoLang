package main

import "fmt"

func func2(x, y int) (addition int, subtraction int) {
	addition = x + y
	subtraction = x - y
	return addition, subtraction
}
func main() {
	x := 10
	y := 12
	a, b := func2(x, y)
	fmt.Println(a, b)
}
