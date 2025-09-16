package main

import "fmt"

var global int = 100

func main() {
	var local_var int = 200
	fmt.Println("the global variable is:", global)
	fmt.Println("the local varaibale is :", local_var)
}
