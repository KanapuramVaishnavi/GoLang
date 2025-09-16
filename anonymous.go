package main

import "fmt"

func main() {
	green := func(msg string) {
		fmt.Println("This is:", msg)
	}
	green("green signal")
}
