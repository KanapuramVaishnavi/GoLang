package main

import "fmt"

func main() {
	i := 0
	for i < 4 {
		if i == 3 {
			continue
		}
		fmt.Println(i)
		i++
	}
}
