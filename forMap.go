package main

import "fmt"

func main() {
	m := map[int]string{1: "A", 2: "B"}
	for i, j := range m {
		fmt.Println(i, j)
		fmt.Printf("The value at the index %d is given that by %s", i, j)
	}
}
