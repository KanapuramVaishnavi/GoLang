package main

import "fmt"

func multip(x, y *int) int {
	fmt.Println("Multipled value is", *x**y)
	*x = *x + 2
	return *x * *y
}
func main() {
	fmt.Println("call by reference")
	a := 12
	c := 13
	fmt.Println("Before the multiply:%d and %d", a, c)
	res := multip(&a, &c)
	fmt.Println("after the multiplication the function:", res)
	fmt.Println("After the multiply: %d and %d", a, c)
}
