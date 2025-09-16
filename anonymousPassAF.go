package main

import "fmt"

func apply(f func(int) int, value int) int {
	return f(value)
}
func main() {
	square := func(n int) int {
		return n * n
	}
	value := 7
	res := apply(square, value)
	fmt.Println(res)
}
