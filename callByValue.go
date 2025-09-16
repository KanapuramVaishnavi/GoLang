package main

import "fmt"

func multipl(x, y int) int {
	fmt.Println("The multiplication of the value:", x*y)
	x = x * 2
	return x * y
}
func main() {
	fmt.Println("Call by value")
	a := 2
	c := 4
	fmt.Printf("the value of a and c is %d and %d respectively", a, c)
	res := multipl(a, c)
	fmt.Println("Multiplication:", res)
	fmt.Printf("the value of a and c is respectively after the pass by value :%d and %d ", a, c)
}
