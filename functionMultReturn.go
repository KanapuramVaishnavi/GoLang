package main

import "fmt"

func func1(a, b int) (int, int) {
	return a + b, a - b
}
func main() {
	x := 10
	y := 12
	var a, b = func1(x, y)
	fmt.Println(a)
	fmt.Println(b)
}
