package main

import "fmt"

func main() {
	for {
		var n int
		fmt.Println("1.Say hi")
		fmt.Println("2.Welcome to goLang language")
		fmt.Println("3.Chapter1")
		fmt.Scan(&n)
		if n == 1 {
			fmt.Println("Say hi")
		} else if n == 2 {
			fmt.Println("welcome to goLang language")
		} else if n == 3 {
			fmt.Println("Chapter1")
			break
		}
	}
}
