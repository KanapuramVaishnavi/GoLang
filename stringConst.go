package main

import "fmt"

func main() {
	const A = "hello"
	fmt.Println("the constant string vaue is :", A)
	var str = A + " hi"
	str += " hello"
	fmt.Println(str)
}
