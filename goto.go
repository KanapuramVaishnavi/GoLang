package main

import "fmt"

func main() {
	i := 0
Label:
	for i < 8 {
		if i == 3 {
			fmt.Println(i)
			i++
			goto Label
		}
		fmt.Println(i)
		i++
	}
}
