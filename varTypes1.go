package main

import "fmt"

var val int = 10
var globa int = 100

func main() {
	var local int = 200
	var val int = 12
	fmt.Println(globa, local)
	fmt.Println(val)
	fmt.Printf("%d", val)
}
