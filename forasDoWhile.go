package main

import "fmt"

func main() {
	i := 0
	for {
		fmt.Println("the value is :", i)
		i++
		if i > 4 {
			break
		}
	}
}
