package main

import "fmt"

func main() {
	str := "He;llo_"
	for i, j := range str {
		fmt.Println(i, j)
		fmt.Printf("The value that we have entered and that index %d and char %c", i, j)
	}
}
